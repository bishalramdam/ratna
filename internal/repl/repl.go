// Package repl is the interactive रत्न prompt (like Ruby's irb).
package repl

import (
	"bufio"
	"fmt"
	"io"
	"ratna/internal/core"
	"ratna/internal/engine"
	"ratna/internal/lexer"
	"ratna/internal/nepali"
	"ratna/internal/object"
	"ratna/internal/parser"
	"ratna/internal/version"
	"strings"
)

const (
	prompt      = "रत्न> "
	morePrompt  = "....> "
	romanPrompt = "रत्न(ne)> "
	goodbyeWord = "बिदा"
)

var banner = `रत्न ` + version.Nepali() + ` — नेपालीमा प्रोग्राम लेख्ने भाषा
कोड लेखेर Enter थिच्नुस्। निस्कन "बिदा" लेख्नुस् वा Ctrl+D थिच्नुस्।
:ne  अंग्रेजी अक्षरमा नेपाली लेख्ने ("namaste" bhan → "नमस्ते" भन)   :en  बन्द`

// Start runs the prompt. With roman, lines typed in English letters are
// turned into Nepali before they run (":ne" / ":en" switch it).
func Start(in io.Reader, out io.Writer, eng engine.Engine, roman bool) {
	reader := bufio.NewReader(in)
	core.In = reader // so that सोध reads from the same input
	core.Out = out

	fmt.Fprintln(out, banner)
	var pending strings.Builder

	for {
		switch {
		case pending.Len() > 0:
			fmt.Fprint(out, morePrompt)
		case roman:
			fmt.Fprint(out, romanPrompt)
		default:
			fmt.Fprint(out, prompt)
		}

		line, err := reader.ReadString('\n')
		if err != nil && line == "" {
			fmt.Fprintln(out, "\nबिदा! 👋")
			return
		}
		switch strings.TrimSpace(line) {
		case ":ne":
			roman = true
			fmt.Fprintln(out, "अंग्रेजी अक्षर → नेपाली: खुला (:en ले बन्द)")
			continue
		case ":en":
			roman = false
			fmt.Fprintln(out, "अंग्रेजी अक्षर → नेपाली: बन्द")
			continue
		}
		if roman {
			typed := strings.TrimRight(line, "\r\n")
			if converted := nepali.FromRoman(typed); converted != typed {
				fmt.Fprintln(out, "  → "+converted)
				line = converted + "\n"
			}
		}
		if pending.Len() == 0 && strings.TrimSpace(line) == goodbyeWord {
			fmt.Fprintln(out, "बिदा! 👋")
			return
		}
		pending.WriteString(strings.TrimRight(line, "\r\n") + "\n")

		p := parser.New(lexer.New(pending.String()))
		program := p.ParseProgram()

		// A block or bracket is still open: read another line.
		if p.Incomplete() && err == nil {
			continue
		}
		pending.Reset()

		if len(p.Errors()) > 0 {
			for _, msg := range p.Errors() {
				fmt.Fprintln(out, "✗ "+msg)
			}
			continue
		}

		result, e := eng.Run(program)
		if e != nil {
			fmt.Fprintln(out, "✗ "+e.Message)
			continue
		}
		switch r := result.(type) {
		case *object.Nil:
			// nothing to show, like irb hiding nil after puts
		default:
			fmt.Fprintln(out, "=> "+r.Inspect())
		}
	}
}
