// Package evaluator walks the AST and runs the program (a tree-walking
// interpreter, like Chapter 3 of the book).
package evaluator

import (
	"ratna/internal/ast"
	"ratna/internal/core"
	"ratna/internal/object"
	"strings"
)

// The rules shared with the bytecode VM (operators, [ ], builtins, error
// messages) live in package core. Printing goes to core.Out.
var (
	NIL   = core.NIL
	TRUE  = core.TRUE
	FALSE = core.FALSE
)

// curModule is the module whose code is running (for file names in errors).
var curModule *object.Module

// enterModule makes m the running module and returns how to go back.
func enterModule(m *object.Module) func() {
	prev, prevFile, prevInLibrary := curModule, core.File, core.InLibrary
	curModule, core.File, core.InLibrary = m, core.ModuleFile(m), m != nil && m.Library
	return func() { curModule, core.File, core.InLibrary = prev, prevFile, prevInLibrary }
}

// caller lets builtins call back into the evaluator: बदल calls a रत्न
// function, ल्याउ loads a module. mod is the module of the code that called
// the builtin, so "./x.ra" is found next to that code's file.
type caller struct{ mod *object.Module }

func (c caller) Call(line int, fn object.Object, args []object.Object) object.Object {
	return apply(c.mod, line, fn, args)
}

func (c caller) Import(line int, spec string) object.Object {
	if c.mod == nil || c.mod.Importer == nil {
		return core.NoImporter(line)
	}
	return c.mod.Importer.Import(line, c.mod, spec)
}

var callDepth int

func Eval(node ast.Node, env *object.Environment) object.Object {
	switch node := node.(type) {

	// ── statements ──
	case *ast.Program:
		return evalProgram(node, env)
	case *ast.Block:
		return evalBlock(node, env)
	case *ast.ExpressionStatement:
		return Eval(node.Expression, env)
	case *ast.AssignStatement:
		return evalAssign(node, env)
	case *ast.FunctionStatement:
		fn := &object.Function{Name: node.Name.Value, Parameters: node.Function.Parameters,
			Body: node.Function.Body, Env: env, Isolated: true}
		env.Define(node.Name.Value, fn)
		return fn
	case *ast.ReturnStatement:
		var val object.Object = NIL
		if node.Value != nil {
			if val = Eval(node.Value, env); core.IsError(val) {
				return val
			}
		}
		return &object.ReturnValue{Value: val}
	case *ast.BreakStatement:
		return &object.Break{Line: node.Line()}
	case *ast.NextStatement:
		return &object.Next{Line: node.Line()}
	case *ast.WhileStatement:
		return evalWhile(node, env)
	case *ast.EachStatement:
		return evalEach(node, env)

	// ── expressions ──
	case *ast.Identifier:
		return evalIdentifier(node, env)
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.FloatLiteral:
		return &object.Float{Value: node.Value}
	case *ast.StringLiteral:
		return &object.String{Value: node.Value}
	case *ast.InterpolatedString:
		var sb strings.Builder
		for _, part := range node.Parts {
			v := Eval(part, env)
			if core.IsError(v) {
				return v
			}
			sb.WriteString(object.Display(v))
		}
		return &object.String{Value: sb.String()}
	case *ast.BooleanLiteral:
		return core.Bool(node.Value)
	case *ast.NilLiteral:
		return NIL
	case *ast.ArrayLiteral:
		elems, err := evalExpressions(node.Elements, env)
		if err != nil {
			return err
		}
		return &object.Array{Elements: elems}
	case *ast.HashLiteral:
		return evalHash(node, env)
	case *ast.PrefixExpression:
		right := Eval(node.Right, env)
		if core.IsError(right) {
			return right
		}
		return core.Prefix(node.Line(), node.Operator, right)
	case *ast.InfixExpression:
		return evalInfixExpression(node, env)
	case *ast.IfExpression:
		return evalIf(node, env)
	case *ast.FunctionLiteral:
		return &object.Function{Parameters: node.Parameters, Body: node.Body, Env: env}
	case *ast.CallExpression:
		fn := Eval(node.Function, env)
		if core.IsError(fn) {
			return fn
		}
		args, err := evalExpressions(node.Arguments, env)
		if err != nil {
			return err
		}
		return apply(env.Module(), node.Line(), fn, args)
	case *ast.MethodCall:
		return evalMethodCall(node, env)
	case *ast.IndexExpression:
		left := Eval(node.Left, env)
		if core.IsError(left) {
			return left
		}
		index := Eval(node.Index, env)
		if core.IsError(index) {
			return index
		}
		return core.Index(node.Line(), left, index)
	}
	return core.NewError(node.Line(), "यो कुरा चलाउन आएन: %s", node.String())
}

// ─── statements ─────────────────────────────────────────────────────────────

func evalProgram(p *ast.Program, env *object.Environment) object.Object {
	// A program (the main one, or a module's top level) names its own file in errors.
	defer enterModule(env.Module())()
	var result object.Object = NIL
	for _, s := range p.Statements {
		result = Eval(s, env)
		switch r := result.(type) {
		case *object.ReturnValue:
			return r.Value
		case *object.Error:
			return r
		case *object.Break:
			return core.BreakOutsideLoop(r.Line)
		case *object.Next:
			return core.NextOutsideLoop(r.Line)
		}
	}
	return result
}

// evalBlock returns the value of the last statement (Ruby's implicit
// return), or stops early on a return, break, next or error signal.
func evalBlock(b *ast.Block, env *object.Environment) object.Object {
	var result object.Object = NIL
	for _, s := range b.Statements {
		result = Eval(s, env)
		switch result.(type) {
		case *object.ReturnValue, *object.Error, *object.Break, *object.Next:
			return result
		}
	}
	return result
}

func evalAssign(node *ast.AssignStatement, env *object.Environment) object.Object {
	val := Eval(node.Value, env)
	if core.IsError(val) {
		return val
	}
	if node.Operator != "=" { // += -= *= /=
		current := Eval(node.Target, env)
		if core.IsError(current) {
			return current
		}
		if val = core.Infix(node.Line(), strings.TrimSuffix(node.Operator, "="), current, val); core.IsError(val) {
			return val
		}
	}

	switch t := node.Target.(type) {
	case *ast.Identifier:
		env.Assign(t.Value, val)
	case *ast.IndexExpression:
		container := Eval(t.Left, env)
		if core.IsError(container) {
			return container
		}
		index := Eval(t.Index, env)
		if core.IsError(index) {
			return index
		}
		if err := core.SetIndex(node.Line(), container, index, val); err != nil {
			return err
		}
	}
	return val
}

func evalWhile(node *ast.WhileStatement, env *object.Environment) object.Object {
	for {
		cond := Eval(node.Condition, env)
		if core.IsError(cond) {
			return cond
		}
		if !object.Truthy(cond) {
			return NIL
		}
		res := Eval(node.Body, env)
		switch res.(type) {
		case *object.Error, *object.ReturnValue:
			return res
		case *object.Break:
			return NIL
		}
	}
}

func evalEach(node *ast.EachStatement, env *object.Environment) object.Object {
	iterable := Eval(node.Iterable, env)
	if core.IsError(iterable) {
		return iterable
	}

	items, err := core.Items(node.Line(), iterable)
	if err != nil {
		return err
	}

	for _, it := range items {
		env.Assign(node.Var.Value, it.First)
		if node.Second != nil {
			env.Assign(node.Second.Value, it.Second)
		}
		res := Eval(node.Body, env)
		switch res.(type) {
		case *object.Error, *object.ReturnValue:
			return res
		case *object.Break:
			return NIL
		}
	}
	return NIL
}

// ─── expressions ────────────────────────────────────────────────────────────

func evalIdentifier(node *ast.Identifier, env *object.Environment) object.Object {
	if val, ok := env.Get(node.Value); ok {
		return val
	}
	if b, ok := core.Builtins[node.Value]; ok {
		return b
	}
	return core.NameNotFound(node.Line(), node.Value)
}

func evalExpressions(exps []ast.Expression, env *object.Environment) ([]object.Object, object.Object) {
	result := make([]object.Object, 0, len(exps))
	for _, e := range exps {
		v := Eval(e, env)
		if core.IsError(v) {
			return nil, v
		}
		result = append(result, v)
	}
	return result, nil
}

func evalHash(node *ast.HashLiteral, env *object.Environment) object.Object {
	h := object.NewHash()
	for _, p := range node.Pairs {
		k := Eval(p.Key, env)
		if core.IsError(k) {
			return k
		}
		v := Eval(p.Value, env)
		if core.IsError(v) {
			return v
		}
		if !h.Set(k, v) {
			return core.NotHashable(node.Line(), k)
		}
	}
	return h
}

func evalInfixExpression(node *ast.InfixExpression, env *object.Environment) object.Object {
	left := Eval(node.Left, env)
	if core.IsError(left) {
		return left
	}
	// "र" and "वा" stop early and give back one of their sides, like Ruby.
	switch node.Operator {
	case "र":
		if !object.Truthy(left) {
			return left
		}
		return Eval(node.Right, env)
	case "वा":
		if object.Truthy(left) {
			return left
		}
		return Eval(node.Right, env)
	}
	right := Eval(node.Right, env)
	if core.IsError(right) {
		return right
	}
	return core.Infix(node.Line(), node.Operator, left, right)
}

func evalIf(node *ast.IfExpression, env *object.Environment) object.Object {
	for _, br := range node.Branches {
		cond := Eval(br.Condition, env)
		if core.IsError(cond) {
			return cond
		}
		if object.Truthy(cond) {
			return Eval(br.Body, env)
		}
	}
	if node.Else != nil {
		return Eval(node.Else, env)
	}
	return NIL
}

// x.f(a) means f(x, a). For a hash, x.नाम (no parentheses) reads key "नाम".
func evalMethodCall(node *ast.MethodCall, env *object.Environment) object.Object {
	recv := Eval(node.Receiver, env)
	if core.IsError(recv) {
		return recv
	}
	args, err := evalExpressions(node.Arguments, env)
	if err != nil {
		return err
	}
	name := node.Name.Value

	h, isHash := recv.(*object.Hash)
	if isHash {
		v, found := h.Get(&object.String{Value: name})
		switch {
		case found && !node.HasParens && len(args) == 0:
			return v // मान्छे.नाम reads the key
		case found && node.HasParens && core.IsCallable(v):
			return apply(env.Module(), node.Line(), v, args) // गणित.वर्गमूल(८१) calls the function in the key
		}
	}

	var fn object.Object
	if v, ok := env.Get(name); ok {
		fn = v
	} else if b, ok := core.Builtins[name]; ok {
		fn = b
	} else {
		return core.MethodNotFound(node.Line(), name, isHash)
	}
	return apply(env.Module(), node.Line(), fn, append([]object.Object{recv}, args...))
}

// ─── calling functions ──────────────────────────────────────────────────────

// apply calls a function. mod is the module of the calling code; builtins get
// it (through caller) so that ल्याउ knows where it was called from.
func apply(mod *object.Module, line int, fn object.Object, args []object.Object) object.Object {
	switch f := fn.(type) {
	case *object.Function:
		if len(args) != len(f.Parameters) {
			return core.ArityError(line, f.Name, len(f.Parameters), len(args))
		}
		// Errors are values here, never panics, so a plain decrement on each
		// way out is enough (a defer costs a few % on every call).
		callDepth++
		if callDepth > core.MaxCallDepth {
			callDepth--
			return core.TooDeep(line)
		}
		env := object.NewEnclosedEnvironment(f.Env, f.Isolated)
		for i, p := range f.Parameters {
			env.Define(p.Value, args[i])
		}
		// Only now does the code move into f's module: the two errors above
		// are the caller's mistakes, so they name the caller's file. (No
		// defer here: a conditional defer made every call ~7% slower.)
		var prevModule *object.Module
		var prevFile string
		var prevInLibrary, entering bool
		m := f.Env.Module()
		switched := m != curModule
		if switched {
			prevModule, prevFile, prevInLibrary = curModule, core.File, core.InLibrary
			// From your code into library code: errors there point at this line.
			entering = m != nil && m.Library && !prevInLibrary
			if entering {
				core.EnterLibrary(line)
			}
			curModule, core.File, core.InLibrary = m, core.ModuleFile(m), m != nil && m.Library
		}
		var result object.Object
		switch r := Eval(f.Body, env).(type) {
		case *object.ReturnValue:
			result = r.Value
		case *object.Break:
			result = core.BreakOutsideLoop(r.Line)
		case *object.Next:
			result = core.NextOutsideLoop(r.Line)
		default:
			result = r
		}
		if switched {
			if entering {
				core.LeaveLibrary()
			}
			curModule, core.File, core.InLibrary = prevModule, prevFile, prevInLibrary
		}
		callDepth--
		return result
	case *object.Builtin:
		return f.Fn(caller{mod}, line, args...)
	}
	return core.NotCallable(line, fn)
}
