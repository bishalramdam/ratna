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

// TestExamples runs every program in examples/ and checks that it parses,
// runs without an error, and prints something. It also checks one known
// line of output for some of them, so a wrong answer is caught too.
func TestExamples(t *testing.T) {
	mustContain := map[string]string{
		"नमस्ते.ra":       "नमस्ते, संसार!",
		"फिबोनाची.ra":     "फिबोनाची(१०) = ५५",
		"फिजबज.ra":        "फिजबज",
		"फ्याक्टोरियल.ra": "५! = १२०",
		"रुढ_संख्या.ra":   "(२५ वटा)",
		"म_स_ल_स.ra":      "४८ र १८०: म.स. = १२, ल.स. = ७२०",
		"हनोईको_धरहरा.ra": "जम्मा ७ चालमा",
		"सर्टिङ.ra":       "[५, ११, १२, २२, २५, ३४, ६४, ९०]",
		"बाइनरी_सर्च.ra":  "५००: भेटिएन",
		"पालिन्ड्रोम.ra":  "✓ जहाज पालिन्ड्रोम हो",
		"संख्याका_खेल.ra": "[६, २८, ४९६, ८१२८]",
		"कोलाट्ज.ra":      "१११ चालमा",
		"शब्द_गणना.ra":    "सबैभन्दा धेरै (३ पटक): म",
		"ब्याज.ra":        "वर्ष ५: रु. १५०३६५.६७",
		"मार्कसिट.ra":     "गणित: ३३ (NG)",
		"शब्द.ra":         "नमस्ते: ३ अक्षर",
		"गन्ती.ra":        "तेस्रो पटक: ३",
		"पसल.ra":          "महँगो फलफूल: स्याउ, आँप",
	}

	files, _ := filepath.Glob("../examples/*.ra")
	if len(files) == 0 {
		t.Fatal("no examples found")
	}
	for _, path := range files {
		name := filepath.Base(path)
		if name == "अनुमान_खेल.ra" || name == "वेब_सर्भर.ra" { // interactive, or a server that never stops
			continue
		}
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			p := parser.New(lexer.New(string(src)))
			program := p.ParseProgram()
			if len(p.Errors()) > 0 {
				t.Fatalf("parse errors:\n%s", strings.Join(p.Errors(), "\n"))
			}
			var out bytes.Buffer
			core.Out = &out
			if e, ok := evaluator.Eval(program, object.NewEnvironment()).(*object.Error); ok {
				t.Fatalf("runtime error: %s", e.Message)
			}
			if out.Len() == 0 {
				t.Fatal("printed nothing")
			}
			if want, ok := mustContain[name]; ok && !strings.Contains(out.String(), want) {
				t.Errorf("output should contain %q, got:\n%s", want, out.String())
			}
		})
	}
}
