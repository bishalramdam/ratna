package compiler

// SymbolTable holds the global names. It lives across REPL lines, so a
// global defined on one line is found on the next.
type SymbolTable struct {
	store map[string]int
	Names []string // Names[i] is the name of global slot i
}

func NewSymbolTable() *SymbolTable {
	return &SymbolTable{store: map[string]int{}}
}

// Define gives a name a global slot (or returns the slot it already has).
func (t *SymbolTable) Define(name string) int {
	if i, ok := t.store[name]; ok {
		return i
	}
	i := len(t.Names)
	t.store[name] = i
	t.Names = append(t.Names, name)
	return i
}

func (t *SymbolTable) Resolve(name string) (int, bool) {
	i, ok := t.store[name]
	return i, ok
}
