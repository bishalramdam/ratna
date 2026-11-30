package compiler

import "ratna/internal/ast"

// funcScope is what the compiler knows about one function's names before it
// compiles the function.
//
// रत्न decides scope at run time (internal/object/environment.go): reading looks
// outward through every scope, and "x = ..." changes an existing x or makes a
// new one. Bytecode needs each name settled before it runs (local slot, outer
// variable, global, or builtin), so the analyzer below walks every function
// first and decides, following the same rules:
//
//   - काम नाम(...) is "isolated", like Ruby's def: a name set inside it is a
//     local of that function.
//   - काम(...) is a closure, like a Ruby block: setting a name changes the
//     outer variable if an outer function (up to the nearest काम नाम, or the
//     global scope) has it. Otherwise it is a new local.
//   - Reading a name looks outward through every function, then the globals,
//     then the builtins.
//
// A local that an inner function uses is "captured". It lives in a Cell, so
// the outer function and the closure share it.
type funcScope struct {
	parent   *funcScope
	isolated bool
	global   bool
	vars     map[string]*localVar
	order    []string // locals in slot order: parameters first
}

type localVar struct {
	index    int
	captured bool
}

func newScope(parent *funcScope, isolated bool) *funcScope {
	return &funcScope{parent: parent, isolated: isolated, vars: map[string]*localVar{}}
}

func (s *funcScope) define(name string) {
	if _, ok := s.vars[name]; ok {
		return
	}
	s.vars[name] = &localVar{index: len(s.order)}
	s.order = append(s.order, name)
}

// analyzer runs once over a program before it is compiled.
type analyzer struct {
	globals *SymbolTable
	scopes  map[*ast.FunctionLiteral]*funcScope
}

func (a *analyzer) program(p *ast.Program, global *funcScope) {
	defines, assigns := declarations(p.Statements)
	for _, n := range defines {
		a.globals.Define(n)
	}
	for _, n := range assigns {
		a.globals.Define(n)
	}
	for _, s := range p.Statements {
		a.walk(s, global)
	}
}

func (a *analyzer) function(fl *ast.FunctionLiteral, parent *funcScope, isolated bool) {
	s := newScope(parent, isolated)
	a.scopes[fl] = s
	for _, p := range fl.Parameters {
		s.define(p.Value)
	}
	defines, assigns := declarations(fl.Body.Statements)
	for _, n := range defines {
		s.define(n)
	}
	for _, n := range assigns {
		if _, ok := s.vars[n]; ok {
			continue
		}
		if isolated || !a.outerHas(s, n) {
			s.define(n)
		}
	}
	for _, st := range fl.Body.Statements {
		a.walk(st, s)
	}
}

// outerHas tells whether "n = ..." inside closure s changes an outer variable.
// It looks outward until an isolated function (checked, then stop) or the
// global scope.
func (a *analyzer) outerHas(s *funcScope, n string) bool {
	for p := s.parent; p != nil; p = p.parent {
		if p.global {
			_, ok := a.globals.store[n]
			return ok
		}
		if v, ok := p.vars[n]; ok {
			v.captured = true
			return true
		}
		if p.isolated {
			return false
		}
	}
	return false
}

// read marks an outer function's local as captured when an inner function uses it.
func (a *analyzer) read(s *funcScope, n string) {
	for p := s; p != nil && !p.global; p = p.parent {
		if v, ok := p.vars[n]; ok {
			if p != s {
				v.captured = true
			}
			return
		}
	}
}

// walk visits a statement or expression of scope s. It goes into nested
// functions as new scopes.
func (a *analyzer) walk(node ast.Node, s *funcScope) {
	switch n := node.(type) {
	case *ast.Identifier:
		a.read(s, n.Value)
	case *ast.MethodCall:
		a.read(s, n.Name.Value)
	case *ast.AssignStatement:
		if id, ok := n.Target.(*ast.Identifier); ok {
			a.read(s, id.Value) // an outer variable that this closure changes is captured too
		}
	case *ast.EachStatement:
		a.read(s, n.Var.Value)
		if n.Second != nil {
			a.read(s, n.Second.Value)
		}
	case *ast.FunctionStatement:
		a.function(n.Function, s, true)
		return
	case *ast.FunctionLiteral:
		a.function(n, s, false)
		return
	}
	children(node, func(c ast.Node) { a.walk(c, s) })
}

// declarations finds the names a function's body creates, without looking
// inside nested functions. defines: "काम नाम" statements (always local).
// assigns: "x = ...", "x += ..." and "हरेक" loop variables.
func declarations(stmts []ast.Statement) (defines, assigns []string) {
	var visit func(ast.Node)
	visit = func(node ast.Node) {
		switch n := node.(type) {
		case *ast.FunctionStatement:
			defines = append(defines, n.Name.Value)
			return
		case *ast.FunctionLiteral:
			return
		case *ast.AssignStatement:
			if id, ok := n.Target.(*ast.Identifier); ok {
				assigns = append(assigns, id.Value)
			}
		case *ast.EachStatement:
			assigns = append(assigns, n.Var.Value)
			if n.Second != nil {
				assigns = append(assigns, n.Second.Value)
			}
		}
		children(node, visit)
	}
	for _, s := range stmts {
		visit(s)
	}
	return defines, assigns
}

// children calls f for each direct child node. It does not go into a
// function's body (those are walked as their own scopes).
func children(node ast.Node, f func(ast.Node)) {
	switch n := node.(type) {
	case *ast.Block:
		for _, s := range n.Statements {
			f(s)
		}
	case *ast.ExpressionStatement:
		f(n.Expression)
	case *ast.AssignStatement:
		if _, ok := n.Target.(*ast.Identifier); !ok {
			f(n.Target)
		}
		f(n.Value)
	case *ast.ReturnStatement:
		if n.Value != nil {
			f(n.Value)
		}
	case *ast.WhileStatement:
		f(n.Condition)
		f(n.Body)
	case *ast.EachStatement:
		f(n.Iterable)
		f(n.Body)
	case *ast.InterpolatedString:
		for _, p := range n.Parts {
			f(p)
		}
	case *ast.ArrayLiteral:
		for _, e := range n.Elements {
			f(e)
		}
	case *ast.HashLiteral:
		for _, p := range n.Pairs {
			f(p.Key)
			f(p.Value)
		}
	case *ast.PrefixExpression:
		f(n.Right)
	case *ast.InfixExpression:
		f(n.Left)
		f(n.Right)
	case *ast.IfExpression:
		for _, b := range n.Branches {
			f(b.Condition)
			f(b.Body)
		}
		if n.Else != nil {
			f(n.Else)
		}
	case *ast.CallExpression:
		f(n.Function)
		for _, a := range n.Arguments {
			f(a)
		}
	case *ast.MethodCall:
		f(n.Receiver)
		for _, a := range n.Arguments {
			f(a)
		}
	case *ast.IndexExpression:
		f(n.Left)
		f(n.Index)
	}
}
