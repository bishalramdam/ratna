// Package engine runs a parsed रत्न program on one of two engines:
//
//	vm    compile to bytecode, then run it on the stack VM (fast, the default)
//	eval  walk the AST directly (the first interpreter, kept for comparison)
//
// An Engine keeps its globals between Run calls, so the REPL can use one
// engine for a whole session.
package engine

import (
	"fmt"
	"ratna/internal/ast"
	"ratna/internal/compiler"
	"ratna/internal/core"
	"ratna/internal/evaluator"
	"ratna/internal/object"
	"ratna/internal/vm"
)

type Engine interface {
	// Run returns the value of the program's last statement, or the runtime
	// error. The error message already contains "लाइन N: ".
	Run(program *ast.Program) (object.Object, *object.Error)
}

const Default = "vm"

// New makes an engine whose ल्याउ finds "./x.ra" files from the current folder.
func New(name string) (Engine, error) { return NewIn(name, "") }

// NewIn makes an engine for a program in folder dir: the main program's
// ल्याउ "./x.ra" is found there. Each engine has its own module cache.
func NewIn(name, dir string) (Engine, error) {
	switch name {
	case "vm":
		e := &vmEngine{symbols: compiler.NewSymbolTable(), machine: vm.New()}
		main := e.machine.Main()
		main.Dir, main.Importer = dir, newLoader(e.runModule)
		return e, nil
	case "eval":
		main := &object.Module{Dir: dir, Importer: newLoader(runEvalModule)}
		return &evalEngine{env: object.NewModuleEnvironment(main)}, nil
	}
	return nil, fmt.Errorf("engine %q छैन: vm वा eval लेख्नुस्", name)
}

// runEvalModule runs a module on the tree-walking evaluator: a new top-level
// scope, so the module can't see the importer's variables.
func runEvalModule(line int, p *ast.Program, m *object.Module, predefined []core.Native) (func(string) (object.Object, bool), *object.Error) {
	if m.Library && !core.InLibrary { // like a call into library code (the VM does this in callClosure)
		core.EnterLibrary(line)
		defer core.LeaveLibrary()
	}
	env := object.NewModuleEnvironment(m)
	for _, n := range predefined {
		env.Define(n.Name, n.Value)
	}
	if err, ok := evaluator.Eval(p, env).(*object.Error); ok {
		return nil, err
	}
	return env.Own, nil
}

// runModule runs a module on the VM: compiled on its own (its own global
// slots and constants, kept in m), then run as a nested call.
func (e *vmEngine) runModule(line int, p *ast.Program, m *object.Module, predefined []core.Native) (func(string) (object.Object, bool), *object.Error) {
	// Predefined names get the first global slots, so the module's code
	// finds them like any global it set itself.
	symbols := compiler.NewSymbolTable()
	for _, n := range predefined {
		symbols.Define(n.Name)
	}
	bc := compiler.NewWithState(symbols, nil).Compile(p)
	m.Constants, m.GlobalNames = bc.Constants, bc.GlobalNames
	m.Globals = make([]object.Object, len(bc.GlobalNames))
	for _, n := range predefined {
		i, _ := symbols.Resolve(n.Name)
		m.Globals[i] = n.Value
	}
	if err := e.machine.RunModule(line, m, bc.Main); err != nil {
		return nil, err
	}
	slot := make(map[string]int, len(m.GlobalNames))
	for i, n := range m.GlobalNames {
		slot[n] = i
	}
	return func(name string) (object.Object, bool) {
		i, ok := slot[name]
		if !ok || m.Globals[i] == nil {
			return nil, false
		}
		return m.Globals[i], true
	}, nil
}

type evalEngine struct{ env *object.Environment }

func (e *evalEngine) Run(p *ast.Program) (object.Object, *object.Error) {
	result := evaluator.Eval(p, e.env)
	if err, ok := result.(*object.Error); ok {
		return nil, err
	}
	return result, nil
}

type vmEngine struct {
	symbols   *compiler.SymbolTable
	constants []object.Object
	machine   *vm.VM
}

func (e *vmEngine) Run(p *ast.Program) (object.Object, *object.Error) {
	c := compiler.NewWithState(e.symbols, e.constants)
	bc := c.Compile(p)
	e.constants = c.Constants()
	result, err := e.machine.Run(bc)
	if err != nil {
		return nil, &object.Error{Message: err.Error()}
	}
	return result, nil
}
