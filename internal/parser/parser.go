// Package parser builds an AST from tokens. Statements are parsed by
// recursive descent; expressions with a Pratt parser, exactly like the book.
package parser

import (
	"fmt"
	"ratna/internal/ast"
	"ratna/internal/lexer"
	"ratna/internal/nepali"
	"ratna/internal/token"
	"strconv"
	"strings"
)

// ─── precedence ─────────────────────────────────────────────────────────────

const (
	_ int = iota
	LOWEST
	CONDITION   // "… भने": the whole condition comes first, like spoken Nepali
	OR          // वा
	AND         // र
	NOT         // होइन x == y  means  होइन (x == y), like Ruby's "not"
	EQUALS      // == !=
	LESSGREATER // < > <= >=
	RANGE       // १..१०
	SUM         // + -
	PRODUCT     // * / %
	PREFIX      // -x  !x
	CALL        // f(x)  x[i]  x.f
)

var precedences = map[token.Type]int{
	token.THEN:     CONDITION,
	token.OR:       OR,
	token.AND:      AND,
	token.EQ:       EQUALS,
	token.NOT_EQ:   EQUALS,
	token.LT:       LESSGREATER,
	token.GT:       LESSGREATER,
	token.LT_EQ:    LESSGREATER,
	token.GT_EQ:    LESSGREATER,
	token.DOTDOT:   RANGE,
	token.PLUS:     SUM,
	token.MINUS:    SUM,
	token.STAR:     PRODUCT,
	token.SLASH:    PRODUCT,
	token.PERCENT:  PRODUCT,
	token.LPAREN:   CALL,
	token.LBRACKET: CALL,
	token.DOT:      CALL,
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

type Parser struct {
	l          *lexer.Lexer
	cur, peek  token.Token
	errors     []string
	incomplete bool // the input stopped in the middle of something (REPL)

	prefixFns map[token.Type]prefixParseFn
	infixFns  map[token.Type]infixParseFn
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l}

	p.prefixFns = map[token.Type]prefixParseFn{
		token.IDENT:    p.parseIdentifier,
		token.INT:      p.parseInteger,
		token.FLOAT:    p.parseFloat,
		token.STRING:   p.parseString,
		token.TRUE:     p.parseBoolean,
		token.FALSE:    p.parseBoolean,
		token.NIL:      p.parseNil,
		token.MINUS:    func() ast.Expression { return p.parsePrefix(PREFIX) },
		token.BANG:     func() ast.Expression { return p.parsePrefix(PREFIX) },
		token.NOT:      func() ast.Expression { return p.parsePrefix(NOT) },
		token.LPAREN:   p.parseGrouped,
		token.LBRACKET: p.parseArray,
		token.LBRACE:   p.parseHash,
		token.FUNCTION: p.parseFunctionLiteral,
	}

	p.infixFns = map[token.Type]infixParseFn{
		token.THEN:     p.parseIf, // "शर्त भने": the condition is the left side
		token.LPAREN:   p.parseCall,
		token.LBRACKET: p.parseIndex,
		token.DOT:      p.parseMethodCall,
	}
	for _, t := range []token.Type{token.OR, token.AND, token.EQ, token.NOT_EQ,
		token.LT, token.GT, token.LT_EQ, token.GT_EQ, token.DOTDOT,
		token.PLUS, token.MINUS, token.STAR, token.SLASH, token.PERCENT} {
		p.infixFns[t] = p.parseInfix
	}

	p.next()
	p.next()
	return p
}

func (p *Parser) Errors() []string { return p.errors }

// Incomplete reports that the input ended inside a block, a bracket or an
// expression. The REPL then asks for another line instead of failing.
func (p *Parser) Incomplete() bool { return p.incomplete }

// ─── token helpers ──────────────────────────────────────────────────────────

func (p *Parser) next() {
	p.cur = p.peek
	p.peek = p.l.NextToken()
}

func (p *Parser) curIs(t token.Type) bool  { return p.cur.Type == t }
func (p *Parser) peekIs(t token.Type) bool { return p.peek.Type == t }

func (p *Parser) curIsAny(ts ...token.Type) bool {
	for _, t := range ts {
		if p.cur.Type == t {
			return true
		}
	}
	return false
}

func (p *Parser) peekIsAny(ts ...token.Type) bool {
	for _, t := range ts {
		if p.peek.Type == t {
			return true
		}
	}
	return false
}

func (p *Parser) expectPeek(t token.Type) bool {
	if p.peekIs(t) {
		p.next()
		return true
	}
	if p.peekIs(token.EOF) {
		p.incomplete = true
	}
	p.errorf(p.peek.Line, "%s चाहिएको थियो, तर %s भेटियो", describeType(t), describe(p.peek))
	return false
}

func (p *Parser) skipNewlines() {
	for p.curIs(token.NEWLINE) {
		p.next()
	}
}

// skipPeekNewlines lets an expression continue on the next line inside
// brackets, after a comma and after an operator.
func (p *Parser) skipPeekNewlines() {
	for p.peekIs(token.NEWLINE) {
		p.next()
	}
}

func (p *Parser) peekPrecedence() int {
	if pr, ok := precedences[p.peek.Type]; ok {
		return pr
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if pr, ok := precedences[p.cur.Type]; ok {
		return pr
	}
	return LOWEST
}

// ─── errors (in Nepali) ─────────────────────────────────────────────────────

func (p *Parser) errorf(line int, format string, args ...any) {
	msg := fmt.Sprintf("लाइन %s: ", nepali.Digits(strconv.Itoa(line))) + fmt.Sprintf(format, args...)
	p.errors = append(p.errors, msg)
}

func describe(t token.Token) string {
	switch t.Type {
	case token.EOF:
		return "फाइलको अन्त्य"
	case token.NEWLINE:
		return "लाइनको अन्त्य"
	case token.STRING:
		return `शब्द "` + t.Literal + `"`
	case token.INT, token.FLOAT:
		return "संख्या " + nepali.Digits(t.Literal)
	}
	return "'" + t.Literal + "'"
}

func describeType(t token.Type) string {
	switch t {
	case token.IDENT:
		return "एउटा नाम"
	case token.NEWLINE:
		return "नयाँ लाइन"
	}
	return "'" + string(t) + "'"
}

func (p *Parser) illegalError(t token.Token) {
	if t.Literal == "unterminated" {
		p.errorf(t.Line, `शब्द बन्द गर्न अन्त्यमा " चाहिन्छ`)
	} else {
		p.errorf(t.Line, "'%s' चिन्ह बुझिएन", t.Literal)
	}
}

func (p *Parser) noPrefixError() {
	t := p.cur
	switch t.Type {
	case token.EOF:
		p.incomplete = true
		p.errorf(t.Line, "कोड अधुरो छ")
	case token.NEWLINE:
		p.errorf(t.Line, "लाइन अधुरो छ, यहाँ कुनै मान चाहिन्छ")
	case token.END:
		p.errorf(t.Line, "यहाँ 'सकियो' किन? यसले कुनै ब्लक बन्द गर्दैन")
	case token.ELSE:
		p.errorf(t.Line, "'नत्र' भन्दा अगाडि '… भने' चाहिन्छ")
	case token.THEN:
		p.errorf(t.Line, "'भने' भन्दा अगाडि शर्त चाहिन्छ, जस्तै: उमेर > १८ भने")
	case token.ILLEGAL:
		p.illegalError(t)
	default:
		p.errorf(t.Line, "%s बाट सुरु गर्न मिल्दैन", describe(t))
	}
}

// ─── program, blocks, statements ────────────────────────────────────────────

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	for {
		p.skipNewlines()
		if p.curIs(token.EOF) {
			return program
		}
		if s := p.parseStatementLine(); s != nil {
			program.Statements = append(program.Statements, s)
		}
	}
}

// parseStatementLine parses one statement and checks that it ends the line
// (or ends right before one of the block terminators). Afterwards cur is on
// the NEWLINE, EOF or terminator.
func (p *Parser) parseStatementLine(terms ...token.Type) ast.Statement {
	before := len(p.errors)
	s := p.parseStatement()
	p.next()
	if p.curIsAny(token.NEWLINE, token.EOF) || p.curIsAny(terms...) {
		if len(p.errors) > before {
			return nil
		}
		return s
	}
	if len(p.errors) == before && p.curIs(token.ILLEGAL) {
		p.illegalError(p.cur)
	} else if len(p.errors) == before {
		p.errorf(p.cur.Line, "%s यहाँ मिलेन। एउटा लाइनमा एउटै कुरा लेख्नुस्", describe(p.cur))
	}
	for !p.curIsAny(token.NEWLINE, token.EOF) {
		p.next()
	}
	return nil
}

// parseBlock reads statements until one of terms (usually सकियो or नत्र).
// It starts on the last token of the block's header and stops ON the
// terminator, so the caller can see which one ended the block.
func (p *Parser) parseBlock(opener token.Token, terms ...token.Type) *ast.Block {
	block := &ast.Block{Base: ast.At(p.cur)}
	p.next()
	return p.continueBlock(block, opener, terms...)
}

func (p *Parser) continueBlock(block *ast.Block, opener token.Token, terms ...token.Type) *ast.Block {
	for {
		p.skipNewlines()
		if p.curIsAny(terms...) {
			return block
		}
		if p.curIs(token.EOF) {
			p.incomplete = true
			p.errorf(opener.Line, "'%s' को ब्लक बन्द गर्न 'सकियो' लेख्नुस्", opener.Literal)
			return block
		}
		if s := p.parseStatementLine(terms...); s != nil {
			block.Statements = append(block.Statements, s)
		}
	}
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.cur.Type {
	case token.FUNCTION:
		if p.peekIs(token.IDENT) {
			return p.parseFunctionStatement()
		}
	case token.RETURN:
		return p.parseReturn()
	case token.BREAK:
		return &ast.BreakStatement{Base: ast.At(p.cur)}
	case token.NEXT:
		return &ast.NextStatement{Base: ast.At(p.cur)}
	}
	return p.parseExpressionStatement()
}

// काम नाम(क, ख) ... सकियो
func (p *Parser) parseFunctionStatement() ast.Statement {
	tok := p.cur
	p.next()
	name := &ast.Identifier{Base: ast.At(p.cur), Value: p.cur.Literal}
	fn := &ast.FunctionLiteral{Base: ast.At(tok), Parameters: []*ast.Identifier{}}
	if p.peekIs(token.LPAREN) {
		p.next()
		if fn.Parameters = p.parseParameters(); fn.Parameters == nil {
			return nil
		}
	}
	fn.Body = p.parseBlock(tok, token.END)
	return &ast.FunctionStatement{Base: ast.At(tok), Name: name, Function: fn}
}

func (p *Parser) parseParameters() []*ast.Identifier {
	params := []*ast.Identifier{}
	p.skipPeekNewlines()
	if p.peekIs(token.RPAREN) {
		p.next()
		return params
	}
	for {
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		params = append(params, &ast.Identifier{Base: ast.At(p.cur), Value: p.cur.Literal})
		p.skipPeekNewlines()
		if !p.peekIs(token.COMMA) {
			break
		}
		p.next()
		p.skipPeekNewlines()
	}
	if !p.expectPeek(token.RPAREN) {
		return nil
	}
	return params
}

// A bare "फर्काउ" returns खाली. With a value, the value comes first
// (Nepali puts the verb last): "न * २ फर्काउ".
func (p *Parser) parseReturn() ast.Statement {
	s := &ast.ReturnStatement{Base: ast.At(p.cur)}
	if !p.peekIsAny(token.NEWLINE, token.EOF, token.END, token.ELSE) {
		p.errorf(p.cur.Line, "फर्काउने मान 'फर्काउ' भन्दा अगाडि लेख्नुस्, जस्तै: न * २ फर्काउ")
		return nil
	}
	return s
}

func (p *Parser) parseExpressionStatement() ast.Statement {
	tok := p.cur
	expr := p.parseExpression(LOWEST)
	if expr == nil {
		return nil
	}
	return p.finishStatement(tok, expr)
}

// finishStatement looks at what follows an expression. In Nepali the verb
// comes last, so most statements are decided by their LAST word:
//
//	x = ५                    assignment
//	न < ५ हुन्जेल  …  सकियो     while
//	सूची मा हरेक x  …  सकियो     each
//	न * २ फर्काउ               return
//	"नमस्ते" भन                call: भन("नमस्ते")
//	"उमेर:", उमेर भन            call with two values
func (p *Parser) finishStatement(tok token.Token, expr ast.Expression) ast.Statement {
	switch {
	case p.peekIs(token.WHILE):
		p.next()
		body := p.parseBlock(p.cur, token.END)
		return &ast.WhileStatement{Base: ast.At(p.cur), Condition: expr, Body: body}
	case p.peekIs(token.IN):
		return p.parseEach(expr)
	case p.peekIs(token.RETURN):
		p.next()
		return &ast.ReturnStatement{Base: ast.At(p.cur), Value: expr}
	}

	// Assignment: x = ५, x += १, x *= २, सूची[०] = ५, मान्छे.नाम = "राम"
	if p.peekIsAny(token.ASSIGN, token.PLUS_ASSIGN, token.MINUS_ASSIGN, token.STAR_ASSIGN, token.SLASH_ASSIGN) {
		switch e := expr.(type) {
		case *ast.Identifier, *ast.IndexExpression:
		case *ast.MethodCall:
			if e.HasParens || len(e.Arguments) > 0 {
				p.errorf(e.Line(), "%s मा मान राख्न मिल्दैन", e.String())
				return nil
			}
			key := &ast.StringLiteral{Base: ast.At(e.Name.Token), Value: e.Name.Value}
			expr = &ast.IndexExpression{Base: ast.At(e.Token), Left: e.Receiver, Index: key}
		default:
			p.errorf(tok.Line, "%s मा मान राख्न मिल्दैन", expr.String())
			return nil
		}
		p.next()
		op := p.cur
		p.skipPeekNewlines()
		p.next()
		value := p.parseExpression(LOWEST)
		if value == nil {
			return nil
		}
		// Verb last on the right side too: x = "गणित" ल्याउ  means  x = ल्याउ("गणित")
		if p.peekIs(token.IDENT) {
			p.next()
			verb := &ast.Identifier{Base: ast.At(p.cur), Value: p.cur.Literal}
			value = &ast.CallExpression{Base: ast.At(p.cur), Function: verb, Arguments: []ast.Expression{value}}
		}
		return &ast.AssignStatement{Base: ast.At(op), Target: expr, Operator: op.Literal, Value: value}
	}

	// Verb last: "नमस्ते" भन   →   भन("नमस्ते")
	args := []ast.Expression{expr}
	for p.peekIs(token.COMMA) {
		p.next()
		p.skipPeekNewlines()
		p.next()
		a := p.parseExpression(LOWEST)
		if a == nil {
			return nil
		}
		args = append(args, a)
	}
	if p.peekIs(token.IDENT) {
		p.next()
		verb := &ast.Identifier{Base: ast.At(p.cur), Value: p.cur.Literal}
		call := &ast.CallExpression{Base: ast.At(p.cur), Function: verb, Arguments: args}
		return &ast.ExpressionStatement{Base: ast.At(tok), Expression: call}
	}
	if len(args) > 1 {
		p.errorf(p.peek.Line, "मानहरूपछि अन्त्यमा क्रिया चाहिन्छ, जस्तै: \"उमेर:\", उमेर भन")
		return nil
	}
	return &ast.ExpressionStatement{Base: ast.At(tok), Expression: expr}
}

// सूची मा हरेक x … सकियो   (also: शब्दकोश मा हरेक साँचो, मान)
// "मा" comes after the collection, the way Nepali puts postpositions after
// the noun: "सूची मा हरेक फल" = "each fruit in the list".
func (p *Parser) parseEach(iterable ast.Expression) ast.Statement {
	p.next() // मा
	if !p.expectPeek(token.EACH) {
		return nil
	}
	tok := p.cur
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	s := &ast.EachStatement{Base: ast.At(tok), Iterable: iterable}
	s.Var = &ast.Identifier{Base: ast.At(p.cur), Value: p.cur.Literal}
	if p.peekIs(token.COMMA) {
		p.next()
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		s.Second = &ast.Identifier{Base: ast.At(p.cur), Value: p.cur.Literal}
	}
	s.Body = p.parseBlock(tok, token.END)
	return s
}

// ─── expressions: the Pratt loop ────────────────────────────────────────────

func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixFns[p.cur.Type]
	if prefix == nil {
		p.noPrefixError()
		return nil
	}
	left := prefix()
	if left == nil {
		return nil
	}

	for !p.peekIs(token.NEWLINE) && precedence < p.peekPrecedence() {
		infix := p.infixFns[p.peek.Type]
		if infix == nil {
			return left
		}
		p.next()
		if left = infix(left); left == nil {
			return nil
		}
	}
	return left
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Base: ast.At(p.cur), Value: p.cur.Literal}
}

func (p *Parser) parseInteger() ast.Expression {
	v, err := strconv.ParseInt(p.cur.Literal, 10, 64)
	if err != nil {
		p.errorf(p.cur.Line, "संख्या %s धेरै ठूलो छ", nepali.Digits(p.cur.Literal))
		return nil
	}
	return &ast.IntegerLiteral{Base: ast.At(p.cur), Value: v}
}

func (p *Parser) parseFloat() ast.Expression {
	v, err := strconv.ParseFloat(p.cur.Literal, 64)
	if err != nil {
		p.errorf(p.cur.Line, "दशमलव संख्या %s बुझिएन", nepali.Digits(p.cur.Literal))
		return nil
	}
	return &ast.FloatLiteral{Base: ast.At(p.cur), Value: v}
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.BooleanLiteral{Base: ast.At(p.cur), Value: p.curIs(token.TRUE)}
}

func (p *Parser) parseNil() ast.Expression {
	return &ast.NilLiteral{Base: ast.At(p.cur)}
}

func (p *Parser) parsePrefix(precedence int) ast.Expression {
	e := &ast.PrefixExpression{Base: ast.At(p.cur), Operator: p.cur.Literal}
	p.next()
	if e.Right = p.parseExpression(precedence); e.Right == nil {
		return nil
	}
	return e
}

func (p *Parser) parseInfix(left ast.Expression) ast.Expression {
	e := &ast.InfixExpression{Base: ast.At(p.cur), Left: left, Operator: p.cur.Literal}
	precedence := p.curPrecedence()
	p.skipPeekNewlines()
	p.next()
	if e.Right = p.parseExpression(precedence); e.Right == nil {
		return nil
	}
	return e
}

func (p *Parser) parseGrouped() ast.Expression {
	p.skipPeekNewlines()
	p.next()
	e := p.parseExpression(LOWEST)
	if e == nil {
		return nil
	}
	p.skipPeekNewlines()
	if !p.expectPeek(token.RPAREN) {
		return nil
	}
	return e
}

func (p *Parser) parseArray() ast.Expression {
	a := &ast.ArrayLiteral{Base: ast.At(p.cur)}
	if a.Elements = p.parseExpressionList(token.RBRACKET); a.Elements == nil {
		return nil
	}
	return a
}

// {"नाम": "राम", उमेर: २५}  — a bare name before ":" is a string key.
func (p *Parser) parseHash() ast.Expression {
	h := &ast.HashLiteral{Base: ast.At(p.cur)}
	p.skipPeekNewlines()
	for !p.peekIs(token.RBRACE) {
		p.next()
		var key ast.Expression
		if p.curIs(token.IDENT) && p.peekIs(token.COLON) {
			key = &ast.StringLiteral{Base: ast.At(p.cur), Value: p.cur.Literal}
		} else if key = p.parseExpression(LOWEST); key == nil {
			return nil
		}
		if !p.expectPeek(token.COLON) {
			return nil
		}
		p.skipPeekNewlines()
		p.next()
		value := p.parseExpression(LOWEST)
		if value == nil {
			return nil
		}
		h.Pairs = append(h.Pairs, ast.HashPair{Key: key, Value: value})
		p.skipPeekNewlines()
		if !p.peekIs(token.RBRACE) {
			if !p.expectPeek(token.COMMA) {
				return nil
			}
			p.skipPeekNewlines()
		}
	}
	p.next()
	return h
}

func (p *Parser) parseExpressionList(end token.Type) []ast.Expression {
	list := []ast.Expression{}
	p.skipPeekNewlines()
	if p.peekIs(end) {
		p.next()
		return list
	}
	for {
		p.next()
		e := p.parseExpression(LOWEST)
		if e == nil {
			return nil
		}
		list = append(list, e)
		p.skipPeekNewlines()
		if !p.peekIs(token.COMMA) {
			break
		}
		p.next()
		p.skipPeekNewlines()
		if p.peekIs(end) { // trailing comma
			break
		}
	}
	if !p.expectPeek(end) {
		return nil
	}
	return list
}

// शर्त भने … नत्र शर्त भने … नत्र … सकियो
//
// Spoken Nepali puts the condition first: "पानी पर्‍यो भने छाता लेऊ".
// So "भने" is an infix operator: when the Pratt loop meets it, everything
// parsed so far is the condition (the left side).
func (p *Parser) parseIf(cond ast.Expression) ast.Expression {
	tok := p.cur
	e := &ast.IfExpression{Base: ast.At(tok)}
	body := p.parseBlock(tok, token.END, token.ELSE)
	e.Branches = append(e.Branches, ast.IfBranch{Condition: cond, Body: body})

	for p.curIs(token.ELSE) {
		elseTok := p.cur
		if p.peekIsAny(token.NEWLINE, token.EOF) { // plain "नत्र" on its own line
			e.Else = p.parseBlock(elseTok, token.END)
			break
		}
		// Either "नत्र <शर्त> भने" (else-if) or "नत्र <मान>" on one line.
		p.next()
		start := p.cur
		c := p.parseExpression(CONDITION)
		if c == nil {
			return nil
		}
		if p.peekIs(token.THEN) {
			p.next()
			b := p.parseBlock(p.cur, token.END, token.ELSE)
			e.Branches = append(e.Branches, ast.IfBranch{Condition: c, Body: b})
			continue
		}
		block := &ast.Block{Base: ast.At(elseTok)}
		if first := p.finishStatement(start, c); first != nil {
			block.Statements = append(block.Statements, first)
		}
		p.next()
		e.Else = p.continueBlock(block, elseTok, token.END)
		break
	}
	if !p.curIs(token.END) {
		return nil
	}
	return e
}

// काम(क, ख) ... सकियो
func (p *Parser) parseFunctionLiteral() ast.Expression {
	tok := p.cur
	fn := &ast.FunctionLiteral{Base: ast.At(tok)}
	if !p.expectPeek(token.LPAREN) {
		return nil
	}
	if fn.Parameters = p.parseParameters(); fn.Parameters == nil {
		return nil
	}
	fn.Body = p.parseBlock(tok, token.END)
	if !p.curIs(token.END) {
		return nil
	}
	return fn
}

func (p *Parser) parseCall(fn ast.Expression) ast.Expression {
	c := &ast.CallExpression{Base: ast.At(p.cur), Function: fn}
	if c.Arguments = p.parseExpressionList(token.RPAREN); c.Arguments == nil {
		return nil
	}
	return c
}

func (p *Parser) parseIndex(left ast.Expression) ast.Expression {
	e := &ast.IndexExpression{Base: ast.At(p.cur), Left: left}
	p.skipPeekNewlines()
	p.next()
	if e.Index = p.parseExpression(LOWEST); e.Index == nil {
		return nil
	}
	p.skipPeekNewlines()
	if !p.expectPeek(token.RBRACKET) {
		return nil
	}
	return e
}

// x.नाम  or  x.नाम(क, ख)
func (p *Parser) parseMethodCall(receiver ast.Expression) ast.Expression {
	m := &ast.MethodCall{Base: ast.At(p.cur), Receiver: receiver}
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	m.Name = &ast.Identifier{Base: ast.At(p.cur), Value: p.cur.Literal}
	if p.peekIs(token.LPAREN) && !p.peek.Spaced {
		p.next()
		m.HasParens = true
		if m.Arguments = p.parseExpressionList(token.RPAREN); m.Arguments == nil {
			return nil
		}
	}
	return m
}

// ─── strings and "#{...}" interpolation ─────────────────────────────────────

func (p *Parser) parseString() ast.Expression {
	tok := p.cur
	raw := []rune(tok.Literal)
	var parts []ast.Expression
	var sb strings.Builder
	interpolated := false

	flush := func() {
		if sb.Len() > 0 {
			parts = append(parts, &ast.StringLiteral{Base: ast.At(tok), Value: sb.String()})
			sb.Reset()
		}
	}

	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch == '\\' && i+1 < len(raw) {
			i++
			switch raw[i] {
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case '\\', '"', '\'', '#':
				sb.WriteRune(raw[i])
			default:
				sb.WriteRune('\\')
				sb.WriteRune(raw[i])
			}
			continue
		}
		if ch == '#' && i+1 < len(raw) && raw[i+1] == '{' {
			end := matchingBrace(raw, i+2)
			code := string(raw[i+2 : end])
			flush()
			sub := New(lexer.NewAt(code, tok.Line))
			sub.skipNewlines()
			e := sub.parseExpression(LOWEST)
			if len(sub.errors) == 0 && (e == nil || !sub.peekIsAny(token.EOF, token.NEWLINE)) {
				sub.errorf(tok.Line, `"#{%s}" भित्र एउटा मात्र अभिव्यक्ति लेख्नुहोस्`, code)
			}
			p.errors = append(p.errors, sub.errors...)
			if e == nil {
				return nil
			}
			parts = append(parts, e)
			interpolated = true
			i = end
			continue
		}
		sb.WriteRune(ch)
	}

	if !interpolated {
		return &ast.StringLiteral{Base: ast.At(tok), Value: sb.String()}
	}
	flush()
	return &ast.InterpolatedString{Base: ast.At(tok), Parts: parts}
}

// matchingBrace finds the "}" that closes a "#{" whose content starts at i.
func matchingBrace(raw []rune, i int) int {
	depth := 1
	for i < len(raw) {
		switch c := raw[i]; c {
		case '"', '\'':
			i++
			for i < len(raw) && raw[i] != c {
				if raw[i] == '\\' {
					i++
				}
				i++
			}
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return len(raw)
}
