// Package compiler turns a रत्न AST into bytecode for the VM ("Writing A
// Compiler In Go", chapters 2–9), plus what रत्न adds: loops, closures that
// change outer variables, x.नाम calls, and line numbers for error messages.
package compiler

import (
	"fmt"
	"ratna/internal/ast"
	"ratna/internal/code"
	"ratna/internal/core"
	"ratna/internal/object"
	"strings"
)

type symbolKind int

const (
	globalSym symbolKind = iota
	builtinSym
	localSym // a plain local slot
	cellSym  // a local slot holding a Cell (a closure uses this local)
	freeSym  // a variable of an outer function, reached through a Cell
)

type symbol struct {
	kind    symbolKind
	index   int
	builtin int // for globalSym: the builtin with the same name + 1, or 0
}

// freeVar is one outer variable a function uses: where the outer function
// finds its Cell.
type freeVar struct {
	name  string
	outer symbol // cellSym or freeSym in the outer function
}

type loop struct {
	continueTo int   // where "अर्को" jumps
	breaks     []int // "रोक" jumps, patched when the loop ends
}

// fnState is the function being compiled right now.
type fnState struct {
	scope        *funcScope
	parent       *fnState
	instructions code.Instructions
	lines        []int
	free         []freeVar
	freeIndex    map[string]int
	loops        []*loop
}

type Compiler struct {
	constants []object.Object
	globals   *SymbolTable
	builtins  map[string]int
	scopes    map[*ast.FunctionLiteral]*funcScope
	cur       *fnState
}

type Bytecode struct {
	Main        *object.CompiledFunction
	Constants   []object.Object
	GlobalNames []string
}

func New() *Compiler { return NewWithState(NewSymbolTable(), nil) }

// NewWithState keeps globals and constants from earlier REPL lines.
func NewWithState(globals *SymbolTable, constants []object.Object) *Compiler {
	b := map[string]int{}
	for i, bi := range core.BuiltinList {
		b[bi.Name] = i
	}
	return &Compiler{constants: constants, globals: globals, builtins: b}
}

func (c *Compiler) Compile(p *ast.Program) *Bytecode {
	global := &funcScope{global: true, isolated: true, vars: map[string]*localVar{}}
	c.scopes = map[*ast.FunctionLiteral]*funcScope{}
	(&analyzer{globals: c.globals, scopes: c.scopes}).program(p, global)

	c.cur = &fnState{scope: global, freeIndex: map[string]int{}}
	c.statements(p.Statements, true, 1)
	c.emit(lastLine(p.Statements), code.OpReturnValue)

	main := &object.CompiledFunction{Instructions: c.cur.instructions, Lines: c.cur.lines}
	return &Bytecode{Main: main, Constants: c.constants, GlobalNames: c.globals.Names}
}

func (c *Compiler) Constants() []object.Object { return c.constants }

// ─── emitting ───────────────────────────────────────────────────────────────

func (c *Compiler) emit(line int, op code.Opcode, operands ...int) int {
	ins := code.Make(op, operands...)
	pos := len(c.cur.instructions)
	c.cur.instructions = append(c.cur.instructions, ins...)
	for range ins {
		c.cur.lines = append(c.cur.lines, line)
	}
	return pos
}

func (c *Compiler) here() int { return len(c.cur.instructions) }

// patch sets the 2-byte jump target of the instruction at pos.
func (c *Compiler) patch(pos, target int) {
	c.cur.instructions[pos+1] = byte(target >> 8)
	c.cur.instructions[pos+2] = byte(target)
}

func (c *Compiler) constant(o object.Object) int {
	c.constants = append(c.constants, o)
	return len(c.constants) - 1
}

func lastLine(stmts []ast.Statement) int {
	if len(stmts) == 0 {
		return 1
	}
	return stmts[len(stmts)-1].Line()
}

// ─── statements ─────────────────────────────────────────────────────────────

// statements compiles a list. With keep, the value of the last statement is
// left on the stack (रत्न returns the last value, like Ruby). Without, the
// stack is left as it was.
func (c *Compiler) statements(stmts []ast.Statement, keep bool, line int) {
	if len(stmts) == 0 {
		if keep {
			c.emit(line, code.OpNil)
		}
		return
	}
	for i, s := range stmts {
		c.statement(s, keep && i == len(stmts)-1)
	}
}

func (c *Compiler) statement(s ast.Statement, keep bool) {
	line := s.Line()
	switch s := s.(type) {
	case *ast.ExpressionStatement:
		c.expression(s.Expression)
		if !keep {
			c.emit(line, code.OpPop)
		}

	case *ast.AssignStatement:
		c.assign(s, keep)

	case *ast.FunctionStatement:
		c.function(s.Function, s.Name.Value, line)
		if keep {
			c.emit(line, code.OpDup)
		}
		c.set(c.resolve(s.Name.Value), line)

	case *ast.ReturnStatement:
		if s.Value != nil {
			c.expression(s.Value)
		} else {
			c.emit(line, code.OpNil)
		}
		c.emit(line, code.OpReturnValue)

	case *ast.BreakStatement:
		if l := c.innerLoop(); l != nil {
			l.breaks = append(l.breaks, c.emit(line, code.OpJump, 0))
		} else {
			c.emit(line, code.OpError, 0)
		}

	case *ast.NextStatement:
		if l := c.innerLoop(); l != nil {
			c.emit(line, code.OpJump, l.continueTo)
		} else {
			c.emit(line, code.OpError, 1)
		}

	case *ast.WhileStatement:
		//   start: <शर्त>  OpJumpNotTruthy end   <body>  OpJump start   end:
		start := c.here()
		c.expression(s.Condition)
		exit := c.emit(line, code.OpJumpNotTruthy, 0)
		l := c.pushLoop(start)
		c.statements(s.Body.Statements, false, line)
		c.emit(line, code.OpJump, start)
		c.patch(exit, c.here())
		c.popLoop(l, c.here())
		if keep {
			c.emit(line, code.OpNil)
		}

	case *ast.EachStatement:
		//   <सूची> OpIterStart
		//   next: OpIterNext done   <set vars>  <body>  OpJump next
		//   done: OpPop (the iterator)
		c.expression(s.Iterable)
		c.emit(line, code.OpIterStart)
		next := c.here()
		two := 0
		if s.Second != nil {
			two = 1
		}
		done := c.emit(line, code.OpIterNext, 0, two)
		if s.Second != nil {
			c.set(c.resolve(s.Second.Value), line)
		}
		c.set(c.resolve(s.Var.Value), line)
		l := c.pushLoop(next)
		c.statements(s.Body.Statements, false, line)
		c.emit(line, code.OpJump, next)
		c.patch(done, c.here())
		c.popLoop(l, c.here())
		c.emit(line, code.OpPop)
		if keep {
			c.emit(line, code.OpNil)
		}
	}
}

func (c *Compiler) pushLoop(continueTo int) *loop {
	l := &loop{continueTo: continueTo}
	c.cur.loops = append(c.cur.loops, l)
	return l
}

func (c *Compiler) popLoop(l *loop, breakTo int) {
	for _, pos := range l.breaks {
		c.patch(pos, breakTo)
	}
	c.cur.loops = c.cur.loops[:len(c.cur.loops)-1]
}

func (c *Compiler) innerLoop() *loop {
	if n := len(c.cur.loops); n > 0 {
		return c.cur.loops[n-1]
	}
	return nil
}

var compoundOps = map[string]code.Opcode{
	"+=": code.OpAdd, "-=": code.OpSub, "*=": code.OpMul, "/=": code.OpDiv,
}

func (c *Compiler) assign(s *ast.AssignStatement, keep bool) {
	line := s.Line()
	op, compound := compoundOps[s.Operator]
	switch t := s.Target.(type) {
	case *ast.Identifier:
		sym := c.resolve(t.Value)
		if compound {
			c.get(sym, t.Value, line)
		}
		c.expression(s.Value)
		if compound {
			c.emit(line, op)
		}
		if keep {
			c.emit(line, code.OpDup)
		}
		c.set(sym, line)
	case *ast.IndexExpression:
		c.expression(t.Left)
		c.expression(t.Index)
		if compound {
			c.emit(line, code.OpDup2)
			c.emit(line, code.OpIndex)
		}
		c.expression(s.Value)
		if compound {
			c.emit(line, op)
		}
		c.emit(line, code.OpSetIndex)
		if !keep {
			c.emit(line, code.OpPop)
		}
	}
}

// ─── expressions ────────────────────────────────────────────────────────────

var infixOps = map[string]code.Opcode{
	"+": code.OpAdd, "-": code.OpSub, "*": code.OpMul, "/": code.OpDiv, "%": code.OpMod,
	"==": code.OpEqual, "!=": code.OpNotEqual, "<": code.OpLess, ">": code.OpGreater,
	"<=": code.OpLessEqual, ">=": code.OpGreaterEqual, "..": code.OpRange,
}

func (c *Compiler) expression(e ast.Expression) {
	line := e.Line()
	switch e := e.(type) {
	case *ast.Identifier:
		c.get(c.resolve(e.Value), e.Value, line)
	case *ast.IntegerLiteral:
		c.emit(line, code.OpConstant, c.constant(&object.Integer{Value: e.Value}))
	case *ast.FloatLiteral:
		c.emit(line, code.OpConstant, c.constant(&object.Float{Value: e.Value}))
	case *ast.StringLiteral:
		c.emit(line, code.OpConstant, c.constant(&object.String{Value: e.Value}))
	case *ast.BooleanLiteral:
		if e.Value {
			c.emit(line, code.OpTrue)
		} else {
			c.emit(line, code.OpFalse)
		}
	case *ast.NilLiteral:
		c.emit(line, code.OpNil)

	case *ast.InterpolatedString:
		for _, p := range e.Parts {
			c.expression(p)
		}
		c.emit(line, code.OpInterp, len(e.Parts))
	case *ast.ArrayLiteral:
		for _, el := range e.Elements {
			c.expression(el)
		}
		c.emit(line, code.OpArray, len(e.Elements))
	case *ast.HashLiteral:
		for _, p := range e.Pairs {
			c.expression(p.Key)
			c.expression(p.Value)
		}
		c.emit(line, code.OpHash, len(e.Pairs))

	case *ast.PrefixExpression:
		c.expression(e.Right)
		if e.Operator == "-" {
			c.emit(line, code.OpMinus)
		} else {
			c.emit(line, code.OpNot)
		}

	case *ast.InfixExpression:
		// "र" and "वा" stop early and give back one of their sides:
		//   <बायाँ>  OpJumpFalsyKeep end  <दायाँ>  end:
		if e.Operator == "र" || e.Operator == "वा" {
			c.expression(e.Left)
			jop := code.OpJumpFalsyKeep
			if e.Operator == "वा" {
				jop = code.OpJumpTruthyKeep
			}
			j := c.emit(line, jop, 0)
			c.expression(e.Right)
			c.patch(j, c.here())
			return
		}
		c.expression(e.Left)
		c.expression(e.Right)
		c.emit(line, infixOps[e.Operator])

	case *ast.IfExpression:
		//   <शर्त> OpJumpNotTruthy next  <ब्लक> OpJump end   next: … end:
		var ends []int
		for _, b := range e.Branches {
			c.expression(b.Condition)
			next := c.emit(b.Condition.Line(), code.OpJumpNotTruthy, 0)
			c.statements(b.Body.Statements, true, line)
			ends = append(ends, c.emit(line, code.OpJump, 0))
			c.patch(next, c.here())
		}
		if e.Else != nil {
			c.statements(e.Else.Statements, true, line)
		} else {
			c.emit(line, code.OpNil)
		}
		for _, pos := range ends {
			c.patch(pos, c.here())
		}

	case *ast.FunctionLiteral:
		c.function(e, "", line)

	case *ast.CallExpression:
		c.expression(e.Function)
		for _, a := range e.Arguments {
			c.expression(a)
		}
		c.emit(line, code.OpCall, len(e.Arguments))

	case *ast.MethodCall:
		// x.नाम(क) means नाम(x, क). For a शब्दकोश, x.नाम without
		// parentheses first tries the key "नाम". The function may not exist
		// then, so it is loaded "softly": not found is not an error yet.
		name := e.Name.Value
		c.getSoft(c.resolve(name), name, line)
		c.expression(e.Receiver)
		for _, a := range e.Arguments {
			c.expression(a)
		}
		parens := 0
		if e.HasParens {
			parens = 1
		}
		c.emit(line, code.OpMethod, c.constant(&object.String{Value: name}), len(e.Arguments), parens)

	case *ast.IndexExpression:
		c.expression(e.Left)
		c.expression(e.Index)
		c.emit(line, code.OpIndex)
	}
}

// function compiles a function body as a new CompiledFunction, then emits
// the code that makes a closure of it.
func (c *Compiler) function(fl *ast.FunctionLiteral, name string, line int) {
	scope := c.scopes[fl]
	parent := c.cur
	c.cur = &fnState{scope: scope, parent: parent, freeIndex: map[string]int{}}

	// Locals that closures share start in a Cell.
	for i, n := range scope.order {
		if !scope.vars[n].captured {
			continue
		}
		if i < len(fl.Parameters) {
			c.emit(line, code.OpBoxLocal, i)
		} else {
			c.emit(line, code.OpNewCell, i)
		}
	}
	c.statements(fl.Body.Statements, true, line)
	c.emit(lastLine(fl.Body.Statements), code.OpReturnValue)

	fs := c.cur
	c.cur = parent

	params := make([]string, len(fl.Parameters))
	for i, p := range fl.Parameters {
		params[i] = p.Value
	}
	freeNames := make([]string, len(fs.free))
	for i, f := range fs.free {
		freeNames[i] = f.name
	}
	fn := &object.CompiledFunction{
		Instructions: fs.instructions, Lines: fs.lines,
		NumLocals: len(scope.order), NumParams: len(params),
		Name: name, Params: params, LocalNames: scope.order, FreeNames: freeNames,
	}
	for _, f := range fs.free {
		if f.outer.kind == cellSym {
			c.emit(line, code.OpLoadCell, f.outer.index)
		} else {
			c.emit(line, code.OpLoadFree, f.outer.index)
		}
	}
	c.emit(line, code.OpClosure, c.constant(fn), len(fs.free))
}

// ─── names ──────────────────────────────────────────────────────────────────

func (c *Compiler) resolve(name string) symbol { return c.resolveIn(c.cur, name) }

func (c *Compiler) resolveIn(fs *fnState, name string) symbol {
	s := fs.scope
	if s.global {
		b := c.builtinIndex(name)
		if i, ok := c.globals.Resolve(name); ok {
			return symbol{kind: globalSym, index: i, builtin: b}
		}
		if b > 0 {
			return symbol{kind: builtinSym, index: b - 1}
		}
		// Not defined anywhere: an empty global slot. Reading it gives the
		// usual "'x' नाम भेटिएन" error, at run time, like the evaluator.
		return symbol{kind: globalSym, index: c.globals.Define(name)}
	}
	if v, ok := s.vars[name]; ok {
		if v.captured {
			return symbol{kind: cellSym, index: v.index}
		}
		return symbol{kind: localSym, index: v.index}
	}
	if i, ok := fs.freeIndex[name]; ok {
		return symbol{kind: freeSym, index: i}
	}
	outer := c.resolveIn(fs.parent, name)
	if outer.kind == globalSym || outer.kind == builtinSym {
		return outer
	}
	i := len(fs.free)
	fs.free = append(fs.free, freeVar{name: name, outer: outer})
	fs.freeIndex[name] = i
	return symbol{kind: freeSym, index: i}
}

func (c *Compiler) builtinIndex(name string) int {
	if i, ok := c.builtins[name]; ok {
		return i + 1
	}
	return 0
}

func (c *Compiler) get(s symbol, name string, line int) {
	switch s.kind {
	case globalSym:
		if s.builtin > 0 {
			c.emit(line, code.OpGetGlobalOr, s.index, s.builtin-1)
		} else {
			c.emit(line, code.OpGetGlobal, s.index)
		}
	case builtinSym:
		c.emit(line, code.OpGetBuiltin, s.index)
	case localSym:
		// The evaluator creates a local only when it is set. Before that,
		// the same name still means the global or builtin:
		//     y = ५
		//     काम f()  y भन  (५)   y = १  (now local)
		if kind, i, ok := c.fallback(name); ok {
			c.emit(line, code.OpGetLocalOr, s.index, kind, i)
		} else {
			c.emit(line, code.OpGetLocal, s.index)
		}
	case cellSym:
		c.emit(line, code.OpGetCell, s.index)
	case freeSym:
		c.emit(line, code.OpGetFree, s.index)
	}
}

// fallback finds what name means outside the current function, if it is a
// global (kind 1) or a builtin (kind 2). An outer function's local is not
// used as a fallback.
func (c *Compiler) fallback(name string) (kind, index int, ok bool) {
	for fs := c.cur.parent; fs != nil; fs = fs.parent {
		if fs.scope.global {
			break
		}
		if _, ok := fs.scope.vars[name]; ok {
			return 0, 0, false
		}
	}
	if i, ok := c.globals.Resolve(name); ok {
		return 1, i, true
	}
	if b := c.builtinIndex(name); b > 0 {
		return 2, b - 1, true
	}
	return 0, 0, false
}

// getSoft loads the function for x.नाम. If x is a शब्दकोश with the key
// "नाम", the function is not needed, so "not found" must not be an error yet.
func (c *Compiler) getSoft(s symbol, name string, line int) {
	kinds := map[symbolKind]int{globalSym: 0, localSym: 1, cellSym: 2, freeSym: 3}
	if k, ok := kinds[s.kind]; ok {
		c.emit(line, code.OpGetSoft, k, s.index, c.builtinIndex(name))
		return
	}
	c.get(s, name, line) // a builtin is always there
}

func (c *Compiler) set(s symbol, line int) {
	switch s.kind {
	case globalSym:
		c.emit(line, code.OpSetGlobal, s.index)
	case localSym:
		c.emit(line, code.OpSetLocal, s.index)
	case cellSym:
		c.emit(line, code.OpSetCell, s.index)
	case freeSym:
		c.emit(line, code.OpSetFree, s.index)
	case builtinSym:
		// The analyzer always gives an assigned name a variable, so this
		// cannot happen.
		panic("compiler: assignment to a builtin")
	}
}

// Disassemble shows the bytecode of a program and of every function in it,
// with the source line of each instruction:
//
//	== मुख्य ==
//	0000 OpConstant 0        लाइन १
func Disassemble(bc *Bytecode) string {
	var out strings.Builder
	dis := func(title string, fn *object.CompiledFunction) {
		fmt.Fprintf(&out, "== %s ==\n", title)
		for _, l := range strings.Split(strings.TrimRight(fn.Instructions.String(), "\n"), "\n") {
			var pos int
			fmt.Sscanf(l, "%d", &pos)
			fmt.Fprintf(&out, "%-36s लाइन %s\n", l, core.Num(int64(fn.Lines[pos])))
		}
		out.WriteString("\n")
	}
	dis("मुख्य (main)", bc.Main)
	for i, c := range bc.Constants {
		if fn, ok := c.(*object.CompiledFunction); ok {
			fmt.Fprintf(&out, "-- constant %d --\n", i)
			dis(fn.Inspect(), fn)
		}
	}
	return out.String()
}
