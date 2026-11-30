package object

// Module is one रत्न file while it runs: the main program, or a file brought
// in with ल्याउ. Each module has its own global variables.
//
// The bytecode VM refers to globals and constants by slot number. Slot 3 in
// module A is not slot 3 in the main program. So every Closure remembers its
// Module, and the VM reads globals and constants through it:
//
//	frame ─► Closure ─► Mod ─► Globals, Constants
//
// (The tree-walking evaluator does not need this: its Environment chain
// already keeps each module's names apart.)
type Module struct {
	Name     string   // "" for the main program, else the file, e.g. "सहायक.ra"
	Dir      string   // "./x.ra" imports are found from here ("" = current folder)
	Importer Importer // runs ल्याउ for code in this module (nil: ल्याउ not available)
	Library  bool     // a standard-library module (built into ratna, no folder)

	// Bytecode VM only:
	Constants   []Object
	Globals     []Object // Globals[i] == nil: not set yet
	GlobalNames []string // for "'x' नाम भेटिएन"
}

// Importer loads a module for ल्याउ and returns its exports as a शब्दकोश
// (or an *Error). internal/engine/module.go has the one implementation.
type Importer interface {
	Import(line int, from *Module, spec string) Object
}
