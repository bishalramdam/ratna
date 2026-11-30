// Package object defines the values a रत्न program works with.
package object

import (
	"math"
	"ratna/internal/ast"
	"ratna/internal/nepali"
	"strconv"
	"strings"
)

// Type names are shown to the user, so they are in Nepali.
const (
	INTEGER  = "संख्या"
	FLOAT    = "दशमलव"
	STRING   = "शब्द"
	BOOLEAN  = "सही-गलत"
	NIL      = "खाली"
	ARRAY    = "सूची"
	HASH     = "शब्दकोश"
	FUNCTION = "काम"
	BUILTIN  = "भित्री काम"

	RETURN_VALUE = "RETURN"
	BREAK        = "BREAK"
	NEXT         = "NEXT"
	ERROR        = "त्रुटि"
)

type Object interface {
	Type() string
	Inspect() string // how the value looks in the REPL and inside lists
}

type Integer struct{ Value int64 }

func (i *Integer) Type() string    { return INTEGER }
func (i *Integer) Inspect() string { return nepali.Digits(strconv.FormatInt(i.Value, 10)) }

type Float struct{ Value float64 }

func (f *Float) Type() string { return FLOAT }
func (f *Float) Inspect() string {
	if math.IsInf(f.Value, 0) || math.IsNaN(f.Value) {
		return "अपरिभाषित"
	}
	s := strconv.FormatFloat(f.Value, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return nepali.Digits(s)
}

type String struct{ Value string }

func (s *String) Type() string    { return STRING }
func (s *String) Inspect() string { return strconv.Quote(s.Value) }

type Boolean struct{ Value bool }

func (b *Boolean) Type() string { return BOOLEAN }
func (b *Boolean) Inspect() string {
	if b.Value {
		return "सही"
	}
	return "गलत"
}

type Nil struct{}

func (n *Nil) Type() string    { return NIL }
func (n *Nil) Inspect() string { return "खाली" }

// Array is a pointer type, so lists are shared and can change, like Ruby.
type Array struct{ Elements []Object }

func (a *Array) Type() string { return ARRAY }
func (a *Array) Inspect() string {
	parts := make([]string, len(a.Elements))
	for i, e := range a.Elements {
		parts[i] = e.Inspect()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// ─── hashes ─────────────────────────────────────────────────────────────────

type HashKey struct {
	Type  string
	Value string
}

// KeyOf returns the key for values that can be used in a शब्दकोश.
func KeyOf(o Object) (HashKey, bool) {
	switch v := o.(type) {
	case *String:
		return HashKey{STRING, v.Value}, true
	case *Integer:
		return HashKey{INTEGER, strconv.FormatInt(v.Value, 10)}, true
	case *Boolean:
		return HashKey{BOOLEAN, strconv.FormatBool(v.Value)}, true
	}
	return HashKey{}, false
}

type HashPair struct {
	Key   Object
	Value Object
}

// Hash keeps insertion order (like Ruby), so printing and looping are
// predictable.
type Hash struct {
	Order []HashKey
	Pairs map[HashKey]HashPair
}

func NewHash() *Hash { return &Hash{Pairs: map[HashKey]HashPair{}} }

func (h *Hash) Set(key Object, value Object) bool {
	k, ok := KeyOf(key)
	if !ok {
		return false
	}
	if _, exists := h.Pairs[k]; !exists {
		h.Order = append(h.Order, k)
	}
	h.Pairs[k] = HashPair{Key: key, Value: value}
	return true
}

func (h *Hash) Get(key Object) (Object, bool) {
	k, ok := KeyOf(key)
	if !ok {
		return nil, false
	}
	pair, found := h.Pairs[k]
	return pair.Value, found
}

func (h *Hash) Type() string { return HASH }
func (h *Hash) Inspect() string {
	parts := make([]string, 0, len(h.Order))
	for _, k := range h.Order {
		pair := h.Pairs[k]
		parts = append(parts, pair.Key.Inspect()+": "+pair.Value.Inspect())
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// ─── functions ──────────────────────────────────────────────────────────────

type Function struct {
	Name       string
	Parameters []*ast.Identifier
	Body       *ast.Block
	Env        *Environment
	// Isolated is true for "काम नाम(...)" definitions. Like Ruby's def,
	// assigning inside one creates a local variable instead of changing a
	// variable outside. Anonymous "काम(...)" values are closures that can
	// change outer variables, like Ruby blocks.
	Isolated bool
}

func (f *Function) Type() string { return FUNCTION }
func (f *Function) Inspect() string {
	ps := make([]string, len(f.Parameters))
	for i, p := range f.Parameters {
		ps[i] = p.Value
	}
	name := f.Name
	if name == "" {
		name = "(बेनामी)"
	}
	return "काम " + name + "(" + strings.Join(ps, ", ") + ")"
}

// Caller runs a रत्न function. Builtins like बदल and छान call the function
// they are given through it, so the same builtin works in the tree-walking
// evaluator and in the bytecode VM.
type Caller interface {
	Call(line int, fn Object, args []Object) Object
	// Import runs ल्याउ: it loads a module for the code that is running now
	// (so "./x.ra" is found next to that code's own file).
	Import(line int, spec string) Object
}

type BuiltinFunction func(c Caller, line int, args ...Object) Object

type Builtin struct {
	Name string
	Fn   BuiltinFunction
}

func (b *Builtin) Type() string    { return BUILTIN }
func (b *Builtin) Inspect() string { return "भित्री काम " + b.Name }

// ─── control-flow signals and errors ────────────────────────────────────────

type ReturnValue struct{ Value Object }

func (r *ReturnValue) Type() string    { return RETURN_VALUE }
func (r *ReturnValue) Inspect() string { return r.Value.Inspect() }

type Break struct{ Line int }

func (b *Break) Type() string    { return BREAK }
func (b *Break) Inspect() string { return "रोक" }

type Next struct{ Line int }

func (n *Next) Type() string    { return NEXT }
func (n *Next) Inspect() string { return "अर्को" }

type Error struct{ Message string }

func (e *Error) Type() string    { return ERROR }
func (e *Error) Inspect() string { return "त्रुटि: " + e.Message }

// ─── helpers ────────────────────────────────────────────────────────────────

// Display is what भन prints: strings without quotes, everything else as
// Inspect shows it.
func Display(o Object) string {
	if s, ok := o.(*String); ok {
		return s.Value
	}
	return o.Inspect()
}

// Truthy follows Ruby: only गलत and खाली are false. ० and "" are true.
func Truthy(o Object) bool {
	switch v := o.(type) {
	case *Boolean:
		return v.Value
	case *Nil:
		return false
	}
	return true
}
