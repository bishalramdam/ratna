// रत्न (Ratna) — a small, Ruby-inspired programming language in Nepali.
//
//	go run ./cmd/ratna                              start the interactive prompt
//	go run ./cmd/ratna examples/नमस्ते.ra           run a file (bytecode VM)
//	go run ./cmd/ratna -engine=eval examples/नमस्ते.ra   run it on the tree-walking evaluator
//	go run ./cmd/ratna -dis examples/नमस्ते.ra       show the bytecode
//	go run ./cmd/ratna -roman hello.ra              code typed in English letters: "namaste" bhan
//	go run ./cmd/ratna -version                     print the version
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"ratna/internal/compiler"
	"ratna/internal/core"
	"ratna/internal/engine"
	"ratna/internal/lexer"
	"ratna/internal/nepali"
	"ratna/internal/parser"
	"ratna/internal/repl"
	"ratna/internal/version"
)

func main() {
	name := flag.String("engine", engine.Default, "vm (bytecode) वा eval (AST)")
	dis := flag.Bool("dis", false, "bytecode देखाउने, चलाउँदैन (show the bytecode instead of running)")
	roman := flag.Bool("roman", false, "अंग्रेजी अक्षरमा लेखेको कोड: \"namaste\" bhan → \"नमस्ते\" भन")
	showVersion := flag.Bool("version", false, "संस्करण देखाउने (print the version)")
	flag.Parse()
	if *showVersion {
		fmt.Printf("रत्न %s (v%s)\n", version.Nepali(), version.Version)
		return
	}
	dir := "" // the REPL finds ल्याउ "./x.ra" files in the current folder
	if flag.NArg() > 0 {
		dir = filepath.Dir(flag.Arg(0)) // a file finds them next to itself
	}
	eng, err := engine.NewIn(*name, dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "✗ "+err.Error())
		os.Exit(2)
	}
	if flag.NArg() < 1 {
		repl.Start(os.Stdin, os.Stdout, eng, *roman)
		return
	}

	path := flag.Arg(0)
	core.Args = flag.Args()[1:]
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ फाइल खोल्न सकिएन: %s\n", path)
		os.Exit(1)
	}

	text := string(src)
	if *roman {
		text = nepali.FromRoman(text)
	}
	p := parser.New(lexer.New(text))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		for _, msg := range p.Errors() {
			fmt.Fprintln(os.Stderr, "✗ "+msg)
		}
		os.Exit(1)
	}

	if *dis {
		fmt.Print(compiler.Disassemble(compiler.New().Compile(program)))
		return
	}

	if _, e := eng.Run(program); e != nil {
		fmt.Fprintln(os.Stderr, "✗ "+e.Message)
		os.Exit(1)
	}
}
