package evaluator

import (
	"io"
	"ratna/internal/core"
	"ratna/internal/lexer"
	"ratna/internal/object"
	"ratna/internal/parser"
	"testing"
)

// Run with:
//
//	go test ./internal/evaluator -bench=. -benchmem
//	go test ./internal/evaluator -bench=Fib -cpuprofile=cpu.out && go tool pprof -top cpu.out
const fibSource = `काम फिब(न)
  न < २ भने
    न फर्काउ
  सकियो
  फिब(न - १) + फिब(न - २)
सकियो
फिब(२०)`

func BenchmarkFib20(b *testing.B) {
	program := parser.New(lexer.New(fibSource)).ParseProgram()
	core.Out = io.Discard
	b.ResetTimer()
	for b.Loop() {
		Eval(program, object.NewEnvironment())
	}
}
