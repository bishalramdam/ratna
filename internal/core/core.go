// Package core holds the rules of रत्न that do not depend on how a program
// is run: what + means for each kind of value, how [ ] works, when two values
// are equal, the builtin functions, and every runtime error message.
//
// Both engines use it: the tree-walking evaluator (evaluator/) and the
// bytecode VM (compiler/ + vm/). Because the rules live in one place, the two
// engines print the same results and the same Nepali error messages.
package core

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"ratna/internal/nepali"
	"ratna/internal/object"
	"strconv"
	"strings"
)

var (
	NIL   = &object.Nil{}
	TRUE  = &object.Boolean{Value: true}
	FALSE = &object.Boolean{Value: false}

	// Out and In can be replaced (tests, REPL).
	Out io.Writer     = os.Stdout
	In  *bufio.Reader = bufio.NewReader(os.Stdin)

	// Args holds the command-line words after the program file (for तर्कहरू).
	Args []string
)

const (
	MaxCallDepth = 10000
	MaxRangeSize = 10_000_000
)

// ─── errors ─────────────────────────────────────────────────────────────────

// File is the module whose code is running right now ("" for the main
// program). The engines set it when the running code moves into another
// module, so an error inside a module names its file:
//
//	गल्ती.ra लाइन २: शून्यले भाग गर्न मिल्दैन
//
// Errors in the main program look as they always did: "लाइन २: ...".
var File string

// ModuleFile is the name File should have while m's code runs.
func ModuleFile(m *object.Module) string {
	if m == nil {
		return ""
	}
	return m.Name
}

// The standard library is "transparent" in errors: you can't open its
// built-in files, so an error inside library code points at YOUR line that
// called the library. The engines push that line when a call goes from your
// code into a library module, and pop it when that call returns:
//
//	ग.क्रमगुणन(-१)    →  लाइन २: क्रमगुणन ऋणात्मक संख्याको हुँदैन
//
// InLibrary says whether the running code is library code right now. (If the
// library calls one of your functions back, that function's errors point at
// its own lines again.)
var (
	InLibrary    bool
	libraryCalls []libraryCall
)

type libraryCall struct {
	line int
	file string
}

// EnterLibrary records the line (and file) of a call into library code.
func EnterLibrary(line int) { libraryCalls = append(libraryCalls, libraryCall{line, File}) }

// LeaveLibrary forgets the latest call into library code.
func LeaveLibrary() {
	if n := len(libraryCalls); n > 0 {
		libraryCalls = libraryCalls[:n-1]
	}
}

// LibraryDepth and SetLibraryDepth let an engine undo its pushes after an
// error stopped the code half way.
func LibraryDepth() int { return len(libraryCalls) }

func SetLibraryDepth(n int) {
	if n < len(libraryCalls) {
		libraryCalls = libraryCalls[:n]
	}
}

func NewError(line int, format string, args ...any) *object.Error {
	file := File
	if InLibrary && len(libraryCalls) > 0 {
		c := libraryCalls[len(libraryCalls)-1]
		line, file = c.line, c.file
	}
	where := "लाइन " + Num(int64(line)) + ": "
	if file != "" {
		where = file + " " + where
	}
	return &object.Error{Message: where + fmt.Sprintf(format, args...)}
}

func Num(n int64) string { return nepali.Digits(strconv.FormatInt(n, 10)) }

func IsError(o object.Object) bool {
	_, ok := o.(*object.Error)
	return ok
}

func BreakOutsideLoop(line int) *object.Error {
	return NewError(line, "'रोक' लूप (हुन्जेल वा हरेक) भित्र मात्र लेख्न मिल्छ")
}

func NextOutsideLoop(line int) *object.Error {
	return NewError(line, "'अर्को' लूप (हुन्जेल वा हरेक) भित्र मात्र लेख्न मिल्छ")
}

func NameNotFound(line int, name string) *object.Error {
	return NewError(line, "'%s' नाम भेटिएन", name)
}

func ArityError(line int, fnName string, want, got int) *object.Error {
	if fnName == "" {
		fnName = "बेनामी"
	}
	return NewError(line, "काम '%s' लाई %s वटा मान चाहिन्छ, तर %s वटा दिइयो",
		fnName, Num(int64(want)), Num(int64(got)))
}

func TooDeep(line int) *object.Error {
	return NewError(line, "काम धेरै पटक आफैँलाई बोलायो। रोकिने शर्त छुटेको हो कि?")
}

func NotCallable(line int, o object.Object) *object.Error {
	return NewError(line, "%s लाई काम जसरी बोलाउन मिल्दैन", o.Type())
}

// MethodNotFound is the error for x.नाम(...) when no function has that name.
func MethodNotFound(line int, name string, onHash bool) *object.Error {
	if onHash {
		return NewError(line, "शब्दकोशमा '%s' साँचो छैन, र '%s' नामको काम पनि छैन", name, name)
	}
	return NewError(line, "'%s' भन्ने काम भेटिएन", name)
}

// NoImporter is the error when ल्याउ runs somewhere modules can't be loaded.
func NoImporter(line int) *object.Error {
	return NewError(line, "ल्याउ यहाँ चल्दैन")
}

func NotHashable(line int, key object.Object) *object.Error {
	return NewError(line, "%s शब्दकोशको साँचो बन्न सक्दैन", key.Type())
}

// ─── small helpers ──────────────────────────────────────────────────────────

func Bool(b bool) *object.Boolean {
	if b {
		return TRUE
	}
	return FALSE
}

func ToFloat(o object.Object) (float64, bool) {
	switch v := o.(type) {
	case *object.Integer:
		return float64(v.Value), true
	case *object.Float:
		return v.Value, true
	}
	return 0, false
}

func Equal(a, b object.Object) bool {
	if af, ok := ToFloat(a); ok {
		bf, ok := ToFloat(b)
		return ok && af == bf
	}
	switch x := a.(type) {
	case *object.String:
		y, ok := b.(*object.String)
		return ok && x.Value == y.Value
	case *object.Boolean:
		y, ok := b.(*object.Boolean)
		return ok && x.Value == y.Value
	case *object.Nil:
		_, ok := b.(*object.Nil)
		return ok
	case *object.Array:
		y, ok := b.(*object.Array)
		if !ok || len(x.Elements) != len(y.Elements) {
			return false
		}
		for i := range x.Elements {
			if !Equal(x.Elements[i], y.Elements[i]) {
				return false
			}
		}
		return true
	case *object.Hash:
		y, ok := b.(*object.Hash)
		return ok && x.Inspect() == y.Inspect()
	}
	return a == b
}

// IsCallable tells whether o can be called like a function.
func IsCallable(o object.Object) bool {
	switch o.(type) {
	case *object.Function, *object.Closure, *object.Builtin:
		return true
	}
	return false
}

// ─── operators ──────────────────────────────────────────────────────────────

func Prefix(line int, op string, right object.Object) object.Object {
	switch op {
	case "!", "होइन":
		return Bool(!object.Truthy(right))
	case "-":
		switch r := right.(type) {
		case *object.Integer:
			return &object.Integer{Value: -r.Value}
		case *object.Float:
			return &object.Float{Value: -r.Value}
		}
		return NewError(line, "'-' चिन्ह %s मा लगाउन मिल्दैन", right.Type())
	}
	return NewError(line, "'%s' चिन्ह बुझिएन", op)
}

// Infix applies a two-sided operator. "र" and "वा" are not here: they stop
// early, so each engine handles them itself.
func Infix(line int, op string, left, right object.Object) object.Object {
	switch op {
	case "==":
		return Bool(Equal(left, right))
	case "!=":
		return Bool(!Equal(left, right))
	}

	l, lInt := left.(*object.Integer)
	r, rInt := right.(*object.Integer)
	if lInt && rInt {
		return IntegerInfix(line, op, l.Value, r.Value)
	}
	if lf, ok := ToFloat(left); ok {
		if rf, ok := ToFloat(right); ok {
			return floatInfix(line, op, lf, rf)
		}
	}

	switch lv := left.(type) {
	case *object.String:
		switch rv := right.(type) {
		case *object.String:
			return stringInfix(line, op, lv.Value, rv.Value)
		case *object.Integer:
			if op == "*" && rv.Value >= 0 && rv.Value < 1_000_000 {
				return &object.String{Value: strings.Repeat(lv.Value, int(rv.Value))}
			}
		}
	case *object.Array:
		if rv, ok := right.(*object.Array); ok && op == "+" {
			elems := append(append([]object.Object{}, lv.Elements...), rv.Elements...)
			return &object.Array{Elements: elems}
		}
	}

	err := NewError(line, "%s %s %s गर्न मिल्दैन", left.Type(), op, right.Type())
	if op == "+" && (left.Type() == object.STRING || right.Type() == object.STRING) {
		err.Message += `। सुझाव: "... #{मान}" वा शब्द(मान) लेख्नुस्`
	}
	return err
}

func IntegerInfix(line int, op string, a, b int64) object.Object {
	switch op {
	case "+":
		return &object.Integer{Value: a + b}
	case "-":
		return &object.Integer{Value: a - b}
	case "*":
		return &object.Integer{Value: a * b}
	case "/":
		if b == 0 {
			return NewError(line, "शून्यले भाग गर्न मिल्दैन")
		}
		return &object.Integer{Value: a / b}
	case "%":
		if b == 0 {
			return NewError(line, "शून्यले भाग गर्न मिल्दैन")
		}
		return &object.Integer{Value: a % b}
	case "<":
		return Bool(a < b)
	case ">":
		return Bool(a > b)
	case "<=":
		return Bool(a <= b)
	case ">=":
		return Bool(a >= b)
	case "..":
		if b-a+1 > MaxRangeSize {
			return NewError(line, "दायरा धेरै ठूलो छ")
		}
		elems := []object.Object{}
		for i := a; i <= b; i++ {
			elems = append(elems, &object.Integer{Value: i})
		}
		return &object.Array{Elements: elems}
	}
	return NewError(line, "संख्या %s संख्या गर्न मिल्दैन", op)
}

func floatInfix(line int, op string, a, b float64) object.Object {
	switch op {
	case "+":
		return &object.Float{Value: a + b}
	case "-":
		return &object.Float{Value: a - b}
	case "*":
		return &object.Float{Value: a * b}
	case "/":
		if b == 0 {
			return NewError(line, "शून्यले भाग गर्न मिल्दैन")
		}
		return &object.Float{Value: a / b}
	case "%":
		if b == 0 {
			return NewError(line, "शून्यले भाग गर्न मिल्दैन")
		}
		return &object.Float{Value: math.Mod(a, b)}
	case "<":
		return Bool(a < b)
	case ">":
		return Bool(a > b)
	case "<=":
		return Bool(a <= b)
	case ">=":
		return Bool(a >= b)
	}
	return NewError(line, "दशमलव %s दशमलव गर्न मिल्दैन", op)
}

func stringInfix(line int, op string, a, b string) object.Object {
	switch op {
	case "+":
		return &object.String{Value: a + b}
	case "<":
		return Bool(a < b)
	case ">":
		return Bool(a > b)
	case "<=":
		return Bool(a <= b)
	case ">=":
		return Bool(a >= b)
	}
	return NewError(line, "शब्द %s शब्द गर्न मिल्दैन", op)
}

// ─── [ ] ────────────────────────────────────────────────────────────────────

func Index(line int, left, index object.Object) object.Object {
	switch l := left.(type) {
	case *object.Array:
		i, ok := index.(*object.Integer)
		if !ok {
			return NewError(line, "सूचीको स्थान संख्या हुनुपर्छ, %s होइन", index.Type())
		}
		return ElementAt(l.Elements, i.Value)
	case *object.String:
		i, ok := index.(*object.Integer)
		if !ok {
			return NewError(line, "शब्दको स्थान संख्या हुनुपर्छ, %s होइन", index.Type())
		}
		letters := nepali.Aksharas(l.Value)
		pos := int(i.Value)
		if pos < 0 {
			pos += len(letters)
		}
		if pos < 0 || pos >= len(letters) {
			return NIL
		}
		return &object.String{Value: letters[pos]}
	case *object.Hash:
		if _, ok := object.KeyOf(index); !ok {
			return NotHashable(line, index)
		}
		if v, found := l.Get(index); found {
			return v
		}
		return NIL
	}
	return NewError(line, "%s मा [ ] प्रयोग गर्न मिल्दैन", left.Type())
}

// ElementAt supports negative positions like Ruby: सूची[-१] is the last one.
func ElementAt(elems []object.Object, i int64) object.Object {
	pos := int(i)
	if pos < 0 {
		pos += len(elems)
	}
	if pos < 0 || pos >= len(elems) {
		return NIL
	}
	return elems[pos]
}

// SetIndex does container[index] = val. It returns nil when it worked.
func SetIndex(line int, container, index, val object.Object) *object.Error {
	switch c := container.(type) {
	case *object.Array:
		i, ok := index.(*object.Integer)
		if !ok {
			return NewError(line, "सूचीको स्थान संख्या हुनुपर्छ, %s होइन", index.Type())
		}
		pos := int(i.Value)
		if pos < 0 {
			pos += len(c.Elements)
		}
		if pos < 0 || pos >= len(c.Elements) {
			return NewError(line, "सूचीमा स्थान %s छैन (लम्बाइ %s)", Num(i.Value), Num(int64(len(c.Elements))))
		}
		c.Elements[pos] = val
		return nil
	case *object.Hash:
		if !c.Set(index, val) {
			return NotHashable(line, index)
		}
		return nil
	}
	return NewError(line, "%s मा [ ] ले मान राख्न मिल्दैन", container.Type())
}

// ─── हरेक ────────────────────────────────────────────────────────────────────

// Pair is one step of a "हरेक" loop: (item, position) for a सूची or शब्द,
// (key, value) for a शब्दकोश.
type Pair struct{ First, Second object.Object }

// Items lists what "हरेक" walks over. The list is made up front, so changing
// the collection inside the loop does not change the loop.
func Items(line int, iterable object.Object) ([]Pair, *object.Error) {
	var items []Pair
	switch v := iterable.(type) {
	case *object.Array:
		items = make([]Pair, len(v.Elements))
		for i, e := range v.Elements {
			items[i] = Pair{e, &object.Integer{Value: int64(i)}}
		}
	case *object.Hash:
		for _, k := range v.Order {
			p := v.Pairs[k]
			items = append(items, Pair{p.Key, p.Value})
		}
	case *object.String:
		for i, a := range nepali.Aksharas(v.Value) {
			items = append(items, Pair{&object.String{Value: a}, &object.Integer{Value: int64(i)}})
		}
	default:
		return nil, NewError(line, "%s मा 'हरेक' चलाउन मिल्दैन (सूची, शब्दकोश वा शब्द चाहिन्छ)", iterable.Type())
	}
	return items, nil
}

// MakeHash builds a शब्दकोश from key, value, key, value ...
func MakeHash(line int, kv []object.Object) object.Object {
	h := object.NewHash()
	for i := 0; i+1 < len(kv); i += 2 {
		if !h.Set(kv[i], kv[i+1]) {
			return NotHashable(line, kv[i])
		}
	}
	return h
}
