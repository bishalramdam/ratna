package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"ratna/internal/core"
	"ratna/internal/evaluator"
	"ratna/internal/lexer"
	"ratna/internal/object"
	"ratna/internal/parser"
	"strings"
	"testing"
)

// runRatna runs रत्न source with the Go interpreter and returns what it
// printed. args becomes what तर्कहरू() gives back.
func runRatna(t *testing.T, src string, args ...string) string {
	t.Helper()
	p := parser.New(lexer.New(src))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors:\n%s", strings.Join(p.Errors(), "\n"))
	}
	var out bytes.Buffer
	core.Out = &out
	core.Args = args
	defer func() { core.Out = os.Stdout; core.Args = nil }()
	result := evaluator.Eval(program, object.NewEnvironment())
	if e, ok := result.(*object.Error); ok {
		out.WriteString("✗ " + e.Message + "\n")
	}
	return out.String()
}

// TestSelfHost runs every example twice: once with the Go interpreter, and
// once with the रत्न interpreter written in रत्न (selfhost/रत्न.ra), which
// itself runs on the Go interpreter. Both must print exactly the same thing.
func TestSelfHost(t *testing.T) {
	self, err := os.ReadFile("../selfhost/रत्न.ra")
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob("../examples/*.ra")
	for _, path := range files {
		name := filepath.Base(path)
		if name == "अनुमान_खेल.ra" || name == "वेब_सर्भर.ra" { // interactive, or a server that never stops
			continue
		}
		t.Run(name, func(t *testing.T) {
			// Searching for perfect numbers takes ~6s in Go, and minutes one
			// interpreter deeper. Run it with: RATNA_SLOW=1 go test -run SelfHost
			if name == "संख्याका_खेल.ra" && os.Getenv("RATNA_SLOW") == "" {
				t.Skip("slow when self-hosted; set RATNA_SLOW=1 to run")
			}
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want := runRatna(t, string(src))
			got := runRatna(t, string(self), path)
			if got != want {
				t.Errorf("self-hosted output differs\n--- Go ---\n%s\n--- रत्न.ra ---\n%s", want, got)
			}
		})
	}
}

// TestSelfHostErrors checks that error messages match too.
func TestSelfHostErrors(t *testing.T) {
	self, err := os.ReadFile("../selfhost/रत्न.ra")
	if err != nil {
		t.Fatal(err)
	}
	programs := []string{
		"\"नमस्ते\" + ५ भन",
		"उमेर > १८ भने\n  \"ठूलो\" भन",
		"फर्काउ ५",
		"सकियो",
		"काम f(क) क सकियो\nf(१, २)",
		"रोक",
		"{क: १}.ख",
		"१ / ०",
		"\"#{१ २}\" भन",
	}
	dir := t.TempDir()
	for i, src := range programs {
		path := filepath.Join(dir, "x.ra")
		if err := os.WriteFile(path, []byte(src+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// The Go side has no parse-error printing in runRatna, so compare
		// against the error text the parser or evaluator gives directly.
		p := parser.New(lexer.New(src + "\n"))
		program := p.ParseProgram()
		var want string
		if len(p.Errors()) > 0 {
			want = "✗ " + strings.Join(p.Errors(), "\n✗ ") + "\n"
		} else {
			want = runRatna(t, src+"\n")
			_ = program
		}
		if got := runSelfNoExit(t, string(self), path); got != want {
			t.Errorf("program %d: want %q, got %q", i, want, got)
		}
	}
}

// runSelfNoExit runs selfhost/रत्न.ra on a file that is expected to fail.
// The self-hosted interpreter calls निस्क(१) after an error, which would end
// the test process, so निस्क is replaced by a function that does nothing.
func runSelfNoExit(t *testing.T, self, path string) string {
	t.Helper()
	src := strings.Replace(self, "\nमुख्य()\n", "\nकाम निस्क(न) खाली सकियो\nमुख्य()\n", 1)
	return runRatna(t, src, path)
}
