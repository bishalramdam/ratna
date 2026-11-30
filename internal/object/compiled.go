package object

import (
	"ratna/internal/code"
	"strings"
)

// CompiledFunction is a function turned into bytecode by the compiler.
type CompiledFunction struct {
	Instructions code.Instructions
	Lines        []int // Lines[i] is the source line of the instruction byte i (for error messages)
	NumLocals    int
	NumParams    int
	Name         string   // "" for काम(...) values
	Params       []string // shown by Inspect: काम नाम(क, ख)
	LocalNames   []string // for "'x' नाम भेटिएन" when a local is read before it is set
	FreeNames    []string // the same for variables from outer functions
}

func (f *CompiledFunction) Type() string    { return FUNCTION }
func (f *CompiledFunction) Inspect() string { return inspectFunction(f.Name, f.Params) }

// Closure is a CompiledFunction plus the outer variables it uses.
//
// Unlike Monkey, a रत्न closure can change an outer variable:
//
//	गन = ०
//	थपिने = काम() गन += १ सकियो
//
// So outer variables are not copied into the closure. The closure and the
// outer function share one Cell, and both read and write through it.
type Closure struct {
	Fn   *CompiledFunction
	Free []*Cell
	Mod  *Module // the module the function was made in: its globals and constants
}

func (c *Closure) Type() string    { return FUNCTION }
func (c *Closure) Inspect() string { return c.Fn.Inspect() }

// Cell is a box for a variable shared between a function and its closures.
// Value == nil means the variable has not been set yet.
type Cell struct{ Value Object }

func (c *Cell) Type() string    { return "cell" }
func (c *Cell) Inspect() string { return "cell" }

func inspectFunction(name string, params []string) string {
	if name == "" {
		name = "(बेनामी)"
	}
	return "काम " + name + "(" + strings.Join(params, ", ") + ")"
}
