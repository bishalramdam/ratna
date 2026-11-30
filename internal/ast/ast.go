// Package ast defines the tree the parser builds.
package ast

import (
	"ratna/internal/token"
	"strings"
)

type Node interface {
	TokenLiteral() string
	Line() int
	String() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

// Base is embedded in every node, so each one knows its token and line.
type Base struct{ Token token.Token }

func (b Base) TokenLiteral() string { return b.Token.Literal }
func (b Base) Line() int            { return b.Token.Line }

// ─── Program & blocks ───────────────────────────────────────────────────────

type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string { return "" }
func (p *Program) Line() int            { return 1 }
func (p *Program) String() string       { return joinStmts(p.Statements, "\n") }

type Block struct {
	Base
	Statements []Statement
}

func (b *Block) String() string { return joinStmts(b.Statements, "; ") }

func joinStmts(ss []Statement, sep string) string {
	parts := make([]string, len(ss))
	for i, s := range ss {
		parts[i] = s.String()
	}
	return strings.Join(parts, sep)
}

// ─── Statements ─────────────────────────────────────────────────────────────

type ExpressionStatement struct {
	Base
	Expression Expression
}

func (s *ExpressionStatement) statementNode() {}
func (s *ExpressionStatement) String() string { return s.Expression.String() }

// AssignStatement: x = 5, x += 1, x *= 2, सूची[०] = ५
type AssignStatement struct {
	Base
	Target   Expression // *Identifier or *IndexExpression
	Operator string     // "=", "+=", "-=", "*=" or "/="
	Value    Expression
}

func (s *AssignStatement) statementNode() {}
func (s *AssignStatement) String() string {
	return s.Target.String() + " " + s.Operator + " " + s.Value.String()
}

// FunctionStatement: काम नाम(क, ख) ... सकियो
type FunctionStatement struct {
	Base
	Name     *Identifier
	Function *FunctionLiteral
}

func (s *FunctionStatement) statementNode() {}
func (s *FunctionStatement) String() string {
	return "काम " + s.Name.String() + s.Function.paramString() + " " + s.Function.Body.String() + " सकियो"
}

type ReturnStatement struct {
	Base
	Value Expression // may be nil
}

func (s *ReturnStatement) statementNode() {}
func (s *ReturnStatement) String() string {
	if s.Value == nil {
		return "फर्काउ"
	}
	return s.Value.String() + " फर्काउ"
}

type BreakStatement struct{ Base }

func (s *BreakStatement) statementNode() {}
func (s *BreakStatement) String() string { return "रोक" }

type NextStatement struct{ Base }

func (s *NextStatement) statementNode() {}
func (s *NextStatement) String() string { return "अर्को" }

// WhileStatement: शर्त हुन्जेल ... सकियो
type WhileStatement struct {
	Base
	Condition Expression
	Body      *Block
}

func (s *WhileStatement) statementNode() {}
func (s *WhileStatement) String() string {
	return s.Condition.String() + " हुन्जेल " + s.Body.String() + " सकियो"
}

// EachStatement: सूची मा हरेक x ... सकियो   (also: शब्दकोश मा हरेक साँचो, मान)
type EachStatement struct {
	Base
	Var      *Identifier
	Second   *Identifier // index for arrays, value for hashes; may be nil
	Iterable Expression
	Body     *Block
}

func (s *EachStatement) statementNode() {}
func (s *EachStatement) String() string {
	vars := s.Var.String()
	if s.Second != nil {
		vars += ", " + s.Second.String()
	}
	return s.Iterable.String() + " मा हरेक " + vars + " " + s.Body.String() + " सकियो"
}

// ─── Expressions ────────────────────────────────────────────────────────────

type Identifier struct {
	Base
	Value string
}

func (e *Identifier) expressionNode() {}
func (e *Identifier) String() string  { return e.Value }

type IntegerLiteral struct {
	Base
	Value int64
}

func (e *IntegerLiteral) expressionNode() {}
func (e *IntegerLiteral) String() string  { return e.Token.Literal }

type FloatLiteral struct {
	Base
	Value float64
}

func (e *FloatLiteral) expressionNode() {}
func (e *FloatLiteral) String() string  { return e.Token.Literal }

type StringLiteral struct {
	Base
	Value string
}

func (e *StringLiteral) expressionNode() {}
func (e *StringLiteral) String() string  { return `"` + e.Value + `"` }

// InterpolatedString: "नमस्ते #{नाम}"
type InterpolatedString struct {
	Base
	Parts []Expression // *StringLiteral pieces and embedded expressions
}

func (e *InterpolatedString) expressionNode() {}
func (e *InterpolatedString) String() string {
	var sb strings.Builder
	sb.WriteString(`"`)
	for _, p := range e.Parts {
		if s, ok := p.(*StringLiteral); ok {
			sb.WriteString(s.Value)
		} else {
			sb.WriteString("#{" + p.String() + "}")
		}
	}
	sb.WriteString(`"`)
	return sb.String()
}

type BooleanLiteral struct {
	Base
	Value bool
}

func (e *BooleanLiteral) expressionNode() {}
func (e *BooleanLiteral) String() string  { return e.Token.Literal }

type NilLiteral struct{ Base }

func (e *NilLiteral) expressionNode() {}
func (e *NilLiteral) String() string  { return "खाली" }

type ArrayLiteral struct {
	Base
	Elements []Expression
}

func (e *ArrayLiteral) expressionNode() {}
func (e *ArrayLiteral) String() string  { return "[" + joinExprs(e.Elements) + "]" }

type HashPair struct {
	Key   Expression
	Value Expression
}

// HashLiteral keeps pairs in source order, so printing is predictable.
type HashLiteral struct {
	Base
	Pairs []HashPair
}

func (e *HashLiteral) expressionNode() {}
func (e *HashLiteral) String() string {
	parts := make([]string, len(e.Pairs))
	for i, p := range e.Pairs {
		parts[i] = p.Key.String() + ": " + p.Value.String()
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

type PrefixExpression struct {
	Base
	Operator string
	Right    Expression
}

func (e *PrefixExpression) expressionNode() {}
func (e *PrefixExpression) String() string {
	if e.Operator == "होइन" {
		return "(होइन " + e.Right.String() + ")"
	}
	return "(" + e.Operator + e.Right.String() + ")"
}

type InfixExpression struct {
	Base
	Left     Expression
	Operator string
	Right    Expression
}

func (e *InfixExpression) expressionNode() {}
func (e *InfixExpression) String() string {
	return "(" + e.Left.String() + " " + e.Operator + " " + e.Right.String() + ")"
}

type IfBranch struct {
	Condition Expression
	Body      *Block
}

// IfExpression: शर्त भने ... नत्र शर्त भने ... नत्र ... सकियो
// Like Ruby, "if" is an expression and gives back a value.
type IfExpression struct {
	Base
	Branches []IfBranch
	Else     *Block // may be nil
}

func (e *IfExpression) expressionNode() {}
func (e *IfExpression) String() string {
	var sb strings.Builder
	for i, b := range e.Branches {
		if i > 0 {
			sb.WriteString(" नत्र ")
		}
		sb.WriteString(b.Condition.String() + " भने " + b.Body.String())
	}
	if e.Else != nil {
		sb.WriteString(" नत्र " + e.Else.String())
	}
	sb.WriteString(" सकियो")
	return sb.String()
}

// FunctionLiteral: काम(क, ख) ... सकियो
type FunctionLiteral struct {
	Base
	Parameters []*Identifier
	Body       *Block
}

func (e *FunctionLiteral) expressionNode() {}
func (e *FunctionLiteral) String() string {
	return "काम" + e.paramString() + " " + e.Body.String() + " सकियो"
}
func (e *FunctionLiteral) paramString() string {
	ps := make([]string, len(e.Parameters))
	for i, p := range e.Parameters {
		ps[i] = p.Value
	}
	return "(" + strings.Join(ps, ", ") + ")"
}

type CallExpression struct {
	Base
	Function  Expression
	Arguments []Expression
}

func (e *CallExpression) expressionNode() {}
func (e *CallExpression) String() string {
	return e.Function.String() + "(" + joinExprs(e.Arguments) + ")"
}

// MethodCall: सूची.लम्बाइ  or  सूची.थप(५)
// It is sugar: x.f(a) means f(x, a). For a hash, x.नाम also reads key "नाम".
type MethodCall struct {
	Base
	Receiver  Expression
	Name      *Identifier
	Arguments []Expression
	HasParens bool
}

func (e *MethodCall) expressionNode() {}
func (e *MethodCall) String() string {
	s := e.Receiver.String() + "." + e.Name.Value
	if e.HasParens || len(e.Arguments) > 0 {
		s += "(" + joinExprs(e.Arguments) + ")"
	}
	return s
}

type IndexExpression struct {
	Base
	Left  Expression
	Index Expression
}

func (e *IndexExpression) expressionNode() {}
func (e *IndexExpression) String() string {
	return "(" + e.Left.String() + "[" + e.Index.String() + "])"
}

func joinExprs(es []Expression) string {
	parts := make([]string, len(es))
	for i, e := range es {
		parts[i] = e.String()
	}
	return strings.Join(parts, ", ")
}

// At lets the parser fill the embedded token of a node.
func At(t token.Token) Base { return Base{Token: t} }
