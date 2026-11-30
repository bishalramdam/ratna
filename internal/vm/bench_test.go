package vm

import (
	"io"
	"ratna/internal/compiler"
	"ratna/internal/core"
	"ratna/internal/lexer"
	"ratna/internal/parser"
	"testing"
)

// Compare with the evaluator's benchmark of the same program:
//
//	go test ./internal/vm ./internal/evaluator -bench=Fib20 -benchmem
const fibSource = `काम फिब(न)
  न < २ भने
    न फर्काउ
  सकियो
  फिब(न - १) + फिब(न - २)
सकियो
फिब(२०)`

func BenchmarkFib20(b *testing.B) {
	bc := compiler.New().Compile(parser.New(lexer.New(fibSource)).ParseProgram())
	core.Out = io.Discard
	b.ResetTimer()
	for b.Loop() {
		if _, err := New().Run(bc); err != nil {
			b.Fatal(err)
		}
	}
}
