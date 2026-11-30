package object

// Environment stores variables. Each function call gets a new one that
// points to the environment where the function was created (a closure).
type Environment struct {
	store    map[string]Object
	outer    *Environment
	isolated bool
	mod      *Module // the file this code belongs to (for ल्याउ)
}

func NewEnvironment() *Environment {
	return &Environment{store: map[string]Object{}}
}

func NewEnclosedEnvironment(outer *Environment, isolated bool) *Environment {
	env := NewEnvironment()
	env.outer = outer
	env.isolated = isolated
	env.mod = outer.mod
	return env
}

// NewModuleEnvironment is the top scope of a module (the main program or a
// file brought in with ल्याउ). It has no outer scope, so a module cannot see
// the importer's variables.
func NewModuleEnvironment(m *Module) *Environment {
	env := NewEnvironment()
	env.mod = m
	return env
}

// Module is the module this code runs in (nil for a plain NewEnvironment).
func (e *Environment) Module() *Module { return e.mod }

// Own reads a name from this scope only, without looking outward. ल्याउ
// uses it to collect a module's top-level names.
func (e *Environment) Own(name string) (Object, bool) {
	obj, ok := e.store[name]
	return obj, ok
}

// Get reads a variable, looking outward through all scopes.
func (e *Environment) Get(name string) (Object, bool) {
	for env := e; env != nil; env = env.outer {
		if obj, ok := env.store[name]; ok {
			return obj, true
		}
	}
	return nil, false
}

// Define creates a variable in this scope (function parameters).
func (e *Environment) Define(name string, val Object) {
	e.store[name] = val
}

// Assign changes an existing variable if one is visible, without crossing
// the wall of an isolated (named) function. Otherwise it creates a new
// variable in this scope.
func (e *Environment) Assign(name string, val Object) {
	for env := e; env != nil; env = env.outer {
		if _, ok := env.store[name]; ok {
			env.store[name] = val
			return
		}
		if env.isolated {
			break
		}
	}
	e.store[name] = val
}
