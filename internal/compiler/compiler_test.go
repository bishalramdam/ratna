package compiler

import (
	"ratna/internal/code"
	"ratna/internal/lexer"
	"ratna/internal/object"
	"ratna/internal/parser"
	"strings"
	"testing"
)

func compile(t *testing.T, src string) *Bytecode {
	t.Helper()
	p := parser.New(lexer.New(src))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	return New().Compile(prog)
}

func join(ins ...[]byte) string {
	var all code.Instructions
	for _, i := range ins {
		all = append(all, i...)
	}
	return all.String()
}

func function(t *testing.T, bc *Bytecode, name string) *object.CompiledFunction {
	t.Helper()
	for _, c := range bc.Constants {
		if fn, ok := c.(*object.CompiledFunction); ok && fn.Name == name {
			return fn
		}
	}
	t.Fatalf("no compiled function %q", name)
	return nil
}

func TestExpressions(t *testing.T) {
	bc := compile(t, "१ + २ * ३")
	want := join(
		code.Make(code.OpConstant, 0),
		code.Make(code.OpConstant, 1),
		code.Make(code.OpConstant, 2),
		code.Make(code.OpMul),
		code.Make(code.OpAdd),
		code.Make(code.OpReturnValue),
	)
	if got := bc.Main.Instructions.String(); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}

// "र" keeps its left side when that side is false: no OpNot, no extra OpPop.
func TestAndOr(t *testing.T) {
	bc := compile(t, "सही र गलत")
	want := join(
		code.Make(code.OpTrue),
		code.Make(code.OpJumpFalsyKeep, 5),
		code.Make(code.OpFalse),
		code.Make(code.OpReturnValue),
	)
	if got := bc.Main.Instructions.String(); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}

func TestWhileLoop(t *testing.T) {
	bc := compile(t, "न = ०\nन < ३ हुन्जेल\n  न += १\nसकियो")
	got := bc.Main.Instructions.String()
	for _, want := range []string{"OpJumpNotTruthy", "OpJump 6"} {
		if !strings.Contains(got, want) {
			t.Errorf("while loop: no %q in\n%s", want, got)
		}
	}
}

// A local that a closure changes must live in a Cell.
func TestClosureSharesACell(t *testing.T) {
	bc := compile(t, "काम बनाउ()\n  ग = ०\n  काम() ग += १ सकियो\nसकियो")
	outer := function(t, bc, "बनाउ")
	got := outer.Instructions.String()
	for _, want := range []string{"OpNewCell 0", "OpSetCell 0", "OpLoadCell 0", "OpClosure"} {
		if !strings.Contains(got, want) {
			t.Errorf("बनाउ: no %q in\n%s", want, got)
		}
	}
	inner := function(t, bc, "")
	if s := inner.Instructions.String(); !strings.Contains(s, "OpGetFree 0") || !strings.Contains(s, "OpSetFree 0") {
		t.Errorf("closure should read and write ग through its Cell:\n%s", s)
	}
}

// Inside "काम नाम", setting a name makes a local, even if a global has it.
func TestNamedFunctionIsIsolated(t *testing.T) {
	bc := compile(t, "गन = ०\nकाम f() गन = ५ सकियो")
	f := function(t, bc, "f")
	if s := f.Instructions.String(); !strings.Contains(s, "OpSetLocal 0") || strings.Contains(s, "OpSetGlobal") {
		t.Errorf("f should set a local गन:\n%s", s)
	}
}

// A closure "काम(...)" changes the global instead.
func TestClosureChangesGlobal(t *testing.T) {
	bc := compile(t, "गन = ०\nथप = काम() गन = ५ सकियो")
	f := function(t, bc, "")
	if s := f.Instructions.String(); !strings.Contains(s, "OpSetGlobal 0") {
		t.Errorf("the closure should set the global गन:\n%s", s)
	}
}

// Every instruction byte has a source line, for error messages.
func TestLineTable(t *testing.T) {
	bc := compile(t, "क = १\n\nख = क / ०")
	if len(bc.Main.Lines) != len(bc.Main.Instructions) {
		t.Fatalf("%d lines for %d bytes", len(bc.Main.Lines), len(bc.Main.Instructions))
	}
	if last := bc.Main.Lines[len(bc.Main.Lines)-1]; last != 3 {
		t.Errorf("last instruction is on line %d, want 3", last)
	}
}
