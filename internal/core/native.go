package core

import "ratna/internal/object"

// Native is one name a library module gets from Go: a function or a value
// (like गणित.पाइ). It is defined in the module before the module's own .ra
// file runs, so the .ra code can use it too.
//
// Natives are NOT builtins: the bytecode refers to builtins by a one-byte
// position (at most ~255), and library functions would also fill every
// program's global names. A native is only visible inside its module and,
// through ल्याउ, as a key of the module's शब्दकोश.
type Native struct {
	Name  string
	Value object.Object
}

var natives = map[string][]Native{}

// addNative registers a Go function for a library module. Names that start
// with "_" are helpers for the module's .ra file and are not exported.
func addNative(module, name string, fn object.BuiltinFunction) {
	natives[module] = append(natives[module], Native{name, &object.Builtin{Name: name, Fn: fn}})
}

// RegisterNative adds a Go-backed module from outside the core. Code outside
// this Go module reaches it through api.RegisterNative (package ratna/api),
// for example the रूप UI framework, a separate project. Call it before running.
func RegisterNative(module, name string, fn object.BuiltinFunction) { addNative(module, name, fn) }

// addNativeValue registers a plain value, such as a constant.
func addNativeValue(module, name string, v object.Object) {
	natives[module] = append(natives[module], Native{name, v})
}

// Natives lists a module's Go names, in the order they were registered.
func Natives(module string) []Native { return natives[module] }

// LibraryHelpers are private names every library module's .ra file gets.
// रत्न code has no "raise", so a library function written in रत्न stops
// the program with a Nepali error like this:
//
//	न < ० भने _त्रुटि("क्रमगुणन ऋणात्मक संख्याको हुँदैन") सकियो
func LibraryHelpers() []Native {
	return []Native{{"_त्रुटि", &object.Builtin{Name: "_त्रुटि", Fn: func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) != 1 {
			return want(line, "_त्रुटि", args, 1)
		}
		return NewError(line, "%s", object.Display(args[0]))
	}}}}
}

// NativeModules lists the modules that have Go names.
func NativeModules() []string {
	var out []string
	for m := range natives {
		out = append(out, m)
	}
	return out
}
