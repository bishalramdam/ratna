package engine

import (
	"os"
	"path/filepath"
	"ratna/internal/ast"
	"ratna/internal/core"
	"ratna/internal/lexer"
	"ratna/internal/object"
	"ratna/internal/parser"
	"ratna/stdlib"
	"sort"
	"strings"
)

// runModuleFunc runs a parsed module in m, on one engine. The predefined
// names (a library module's Go part) are set before the module's code runs.
// It returns a way to read the module's top-level names afterwards.
type runModuleFunc func(line int, p *ast.Program, m *object.Module, predefined []core.Native) (lookup func(string) (object.Object, bool), err *object.Error)

// loader is ल्याउ. Each engine has one, so a module runs once per engine:
//
//	स = "./सहायक.ra" ल्याउ      a file, found next to the importing file
//
// The result is a शब्दकोश of the module's top-level names, except names
// that start with "_" (private). Every ल्याउ gets its own copy, so one
// importer can't change what another one sees.
type loader struct {
	run     runModuleFunc
	cache   map[string]*object.Hash // absolute path → exports
	loading []string                // modules being loaded right now, to find cycles
}

func newLoader(run runModuleFunc) *loader {
	return &loader{run: run, cache: map[string]*object.Hash{}}
}

// isPath tells a file ("./सहायक.ra") from a library name ("गणित").
func isPath(spec string) bool {
	return strings.Contains(spec, "/") || strings.HasSuffix(spec, ".ra")
}

func (l *loader) Import(line int, from *object.Module, spec string) object.Object {
	if !isPath(spec) {
		return l.importLibrary(line, spec)
	}
	if from != nil && from.Library {
		return core.NewError(line, "भित्री मोड्युलबाट फाइल ल्याउन मिल्दैन: %s", spec)
	}
	path := spec
	if !filepath.IsAbs(path) && from != nil {
		path = filepath.Join(from.Dir, spec)
	}
	key, err := filepath.Abs(path)
	if err != nil {
		key = filepath.Clean(path)
	}

	for _, k := range l.loading {
		if k == key {
			chain := []string{"मुख्य"}
			for _, c := range l.loading {
				chain = append(chain, shortName(c))
			}
			chain = append(chain, shortName(key))
			return core.NewError(line, "मोड्युलहरूले एकअर्कालाई ल्याए: %s", strings.Join(chain, " → "))
		}
	}
	if h, ok := l.cache[key]; ok {
		return copyHash(h)
	}

	src, err := os.ReadFile(key)
	if err != nil {
		return core.NewError(line, "मोड्युल फाइल खोल्न सकिएन: %s", spec)
	}
	p := parser.New(lexer.New(string(src)))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return core.NewError(line, "'%s' मा गल्ती: %s", spec, p.Errors()[0])
	}

	m := &object.Module{Name: filepath.Base(key), Dir: filepath.Dir(key), Importer: l}
	return l.load(line, key, program, m, nil)
}

// importLibrary loads a standard-library module: "गणित" ल्याउ. Its रत्न part
// is built into ratna (stdlib/), its Go part comes from core (core.Natives).
func (l *loader) importLibrary(line int, name string) object.Object {
	key := "std:" + name
	if h, ok := l.cache[key]; ok {
		return copyHash(h)
	}
	src, hasSource := stdlib.Source(name)
	natives := core.Natives(name)
	if !hasSource && len(natives) == 0 {
		return core.NewError(line, "'%s' नामको मोड्युल छैन। भएका: %s", name, strings.Join(LibraryNames(), ", "))
	}
	p := parser.New(lexer.New(src))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 { // a bug in ratna itself: tests check every library module parses
		return core.NewError(line, "'%s' मा गल्ती: %s", name, p.Errors()[0])
	}
	m := &object.Module{Name: name, Importer: l, Library: true}
	return l.load(line, key, program, m, append(core.LibraryHelpers(), natives...))
}

// LibraryNames lists the standard-library modules, sorted.
func LibraryNames() []string {
	seen := map[string]bool{}
	var names []string
	for n := range stdlib.Modules {
		seen[n] = true
		names = append(names, n)
	}
	for _, n := range core.NativeModules() {
		if !seen[n] {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// load runs a parsed module once (with its predefined names) and caches the
// शब्दकोश of what it exports: predefined names first, then the names its
// code creates, in source order.
func (l *loader) load(line int, key string, program *ast.Program, m *object.Module, predefined []core.Native) object.Object {
	l.loading = append(l.loading, key)
	lookup, e := l.run(line, program, m, predefined)
	l.loading = l.loading[:len(l.loading)-1]
	if e != nil {
		return e // not cached: in the REPL you can fix the file and try again
	}

	var names []string
	for _, n := range predefined {
		if !strings.HasPrefix(n.Name, "_") {
			names = append(names, n.Name)
		}
	}
	exports := object.NewHash()
	for _, name := range append(names, exportNames(program)...) {
		if v, ok := lookup(name); ok && v != nil {
			if _, dup := exports.Get(&object.String{Value: name}); !dup {
				exports.Set(&object.String{Value: name}, v)
			}
		}
	}
	l.cache[key] = exports
	return copyHash(exports)
}

func copyHash(h *object.Hash) *object.Hash {
	c := object.NewHash()
	for _, k := range h.Order {
		p := h.Pairs[k]
		c.Set(p.Key, p.Value)
	}
	return c
}

// exportNames lists the names a module's top level creates, in the order
// they first appear, without "_" names and without looking inside function
// bodies. Both engines use this list, so their शब्दकोश keys agree.
func exportNames(p *ast.Program) []string {
	var names []string
	seen := map[string]bool{}
	add := func(n string) {
		if !seen[n] && !strings.HasPrefix(n, "_") {
			seen[n] = true
			names = append(names, n)
		}
	}
	var stmts func([]ast.Statement)
	var expr func(ast.Expression)
	expr = func(e ast.Expression) {
		if ife, ok := e.(*ast.IfExpression); ok { // a top-level "भने" block sets globals too
			for _, b := range ife.Branches {
				stmts(b.Body.Statements)
			}
			if ife.Else != nil {
				stmts(ife.Else.Statements)
			}
		}
	}
	stmts = func(list []ast.Statement) {
		for _, s := range list {
			switch s := s.(type) {
			case *ast.FunctionStatement:
				add(s.Name.Value)
			case *ast.AssignStatement:
				if id, ok := s.Target.(*ast.Identifier); ok {
					add(id.Value)
				}
				expr(s.Value)
			case *ast.EachStatement:
				add(s.Var.Value)
				if s.Second != nil {
					add(s.Second.Value)
				}
				stmts(s.Body.Statements)
			case *ast.WhileStatement:
				stmts(s.Body.Statements)
			case *ast.ExpressionStatement:
				expr(s.Expression)
			}
		}
	}
	stmts(p.Statements)
	return names
}

// shortName is how a module appears in messages: its file name, or a
// library module's name.
func shortName(key string) string {
	if strings.HasPrefix(key, "std:") {
		return strings.TrimPrefix(key, "std:")
	}
	return filepath.Base(key)
}
