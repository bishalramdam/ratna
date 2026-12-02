// Package api is रत्न's public door for Go programs that embed the language
// or extend it, such as the रूप UI framework (a separate project).
//
// Everything else in ratna lives under internal/ and may change at any
// time. Code outside this module may only use what this package exports,
// so this file is the whole contract between रत्न and its embedders:
//
//   - the value types a Go function receives and returns (aliases, so they
//     are the very same types the engines use);
//   - helpers that make values and Nepali error messages the रत्न way;
//   - RegisterNative, to add a Go-backed module that programs import with
//     "नाम" ल्याउ;
//   - Run, to run a program.
package api

import (
	"fmt"
	"os"

	"ratna/internal/core"
	"ratna/internal/engine"
	"ratna/internal/lexer"
	"ratna/internal/object"
	"ratna/internal/parser"
)

// Values. These are aliases: an api.Hash IS the engines' Hash.
type (
	Object   = object.Object   // any रत्न value
	Caller   = object.Caller   // lets Go code call a रत्न function: c.Call(line, fn, args)
	Function = object.BuiltinFunction
	Hash     = object.Hash    // शब्दकोश
	Array    = object.Array   // सूची
	String   = object.String  // पाठ
	Integer  = object.Integer // पूर्णांक
	Float    = object.Float   // दशमलव
	Boolean  = object.Boolean // सही / गलत
	Error    = object.Error   // a runtime error; returning one stops the program
)

// Nil is रत्न's खाली.
var Nil Object = core.NIL

// NewHash makes an empty शब्दकोश.
func NewHash() *Hash { return object.NewHash() }

// Display is how भन shows a value: numbers in Nepali digits, text as is.
func Display(o Object) string { return object.Display(o) }

// NewError makes a runtime error. The message gets "लाइन N: " in front, and
// inside library code it points at the user's calling line.
func NewError(line int, format string, args ...any) *Error {
	return core.NewError(line, format, args...)
}

// Num writes a whole number in Nepali digits: 42 → "४२".
func Num(n int64) string { return core.Num(n) }

// IsCallable reports whether o can be called: a रत्न function or a builtin.
func IsCallable(o Object) bool { return core.IsCallable(o) }

// RegisterNative adds a Go function to module, so that after
// `म = "module" ल्याउ` a program can call म.name(...). Call it before Run.
// Names starting with "_" stay private to the module.
func RegisterNative(module, name string, fn Function) { core.RegisterNative(module, name, fn) }

// Run parses and runs a program on the bytecode VM. dir is where
// `"./x.ra" ल्याउ` looks for files ("" = the current folder). It returns a
// process exit code: 0, or 1 after printing the error to stderr.
func Run(src, dir string) int {
	p := parser.New(lexer.New(src))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		for _, msg := range p.Errors() {
			fmt.Fprintln(os.Stderr, "✗ "+msg)
		}
		return 1
	}
	eng, err := engine.NewIn(engine.Default, dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "✗ "+err.Error())
		return 1
	}
	if _, e := eng.Run(program); e != nil {
		fmt.Fprintln(os.Stderr, "✗ "+e.Message)
		return 1
	}
	return 0
}
