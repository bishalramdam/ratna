package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"ratna/internal/core"
	"ratna/internal/lexer"
	"ratna/internal/parser"
	"strings"
	"testing"
)

// run parses src and runs it on one engine. It returns everything printed,
// plus "✗ message" if the program stopped with an error.
func run(t *testing.T, name, src string, args ...string) string {
	t.Helper()
	p := parser.New(lexer.New(src))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors:\n%s", strings.Join(p.Errors(), "\n"))
	}
	eng, err := New(name)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	core.Out = &out
	core.Args = args
	defer func() { core.Out = os.Stdout; core.Args = nil }()
	result, e := eng.Run(program)
	if e != nil {
		out.WriteString("✗ " + e.Message + "\n")
	} else if result != nil {
		out.WriteString("=> " + result.Inspect() + "\n")
	}
	return out.String()
}

// same runs src on both engines and fails if anything differs.
func same(t *testing.T, label, src string, args ...string) {
	t.Helper()
	want := run(t, "eval", src, args...)
	got := run(t, "vm", src, args...)
	if got != want {
		t.Errorf("%s: the engines differ\n--- eval ---\n%s--- vm ---\n%s", label, want, got)
	}
}

// Small programs that each test one rule. Every one must behave the same
// on the bytecode VM as on the tree-walking evaluator.
var programs = []string{
	// values and operators
	`१ + २ * ३`, `10 - 4`, `७ / २`, `७ / २.०`, `-५ + १०`, `७ % ३`, `७.५ % २`,
	`"नमस्ते" + " " + "संसार"`, `"हा" * ३`, `१ < २ र २ < ३`, `खाली वा "पूर्वनिर्धारित"`,
	`होइन ०`, `!सही`, `[१, २] == [१, २]`, `१ == १.०`, `"क" < "ख"`, `१..४`, `[१] + [२]`,
	`{क: १} == {क: १}`, `सही र ५`, `गलत र ५`, `गलत वा खाली`,
	`"#{१ + २} र #{"भित्र"}"`, `१.0 / ३`, `1.0 / 0`,
	// builtins and methods
	`[३, १, २].मिलाउ`, `[१, २, ३].जम्मा`, `[१, २, ३, ४].छान(काम(न) न % २ == ० सकियो)`,
	`[१, २, ३].बदल(काम(न) न * न सकियो).जोड("-")`, `"नमस्ते".लम्बाइ`, `"नमस्ते".उल्टो`,
	`"नमस्ते"[-१]`, `[१, २, ३][-१]`, `[१][५]`, `संख्या("४२") + 1`, `किसिम([])`,
	`[१, २].छ?(२)`, `ठूलो(३, ९, २)`, `सानो([४, १])`, `गोलाइ(३.१४१५९, २)`, `"a b".टुक्रा`,
	`{क: १}.साँचाहरू`, `[१,२].बदल(शब्द)`, `भन`, `भन भन`, `काम(x) x सकियो`,
	// if as a value, assignment as a value
	`५ > ३ भने "ठूलो" नत्र "सानो" सकियो`, `गलत भने १ सकियो`,
	"x = ५ > ३ भने १ नत्र गलत भने २ नत्र ३ सकियो\nx",
	"x = ५", "क = {नाम: \"राम\"}\nक.नाम", "क = {नाम: \"राम\"}\nक[\"उमेर\"] = २०\nक",
	"क = {नाम: \"राम\"}\nक.उमेर = ३०\nक.उमेर += १\nक", "क = [१, २]\nक.थप(३)\nक",
	"क = [१, २, ३]\nक हटाउ\nक", "x = [१,२,३]\nx[-१] = ९\nx[०] *= १०\nx",
	"न = १\nन += ४\nन -= १\nन *= ३\nन /= २\nन",
	// loops
	"गन = ०\n[१,२,३,४,५] मा हरेक x\n  x == २ भने अर्को सकियो\n  x == ४ भने रोक सकियो\n  गन += x\nसकियो\nगन",
	"न = ०\nन < ५ हुन्जेल\n  न += १\n  न == ३ भने रोक सकियो\nसकियो\nन",
	"{क: १, ख: २} मा हरेक साँचो, मान\n  \"#{साँचो}=#{मान}\" भन\nसकियो",
	"\"नमस्ते\" मा हरेक अ, i\n  \"#{i}#{अ}\" भन\nसकियो",
	"[[१,२],[३]] मा हरेक भित्र\n  भित्र मा हरेक x\n    x == २ भने रोक सकियो\n    x भन\n  सकियो\nसकियो",
	"x = [१, २]\nx मा हरेक v\n  थप(x, v)\nसकियो\nx",
	"न = ०\nन < ३ हुन्जेल\n  न += १\nसकियो",
	// functions, recursion, closures
	"काम फिब(न)\n  न < २ भने न फर्काउ सकियो\n  फिब(न - १) + फिब(न - २)\nसकियो\nफिब(१५)",
	"काम जोड्ने(क, ख) क + ख सकियो\nजोड्ने(२, ३)",
	"काम f() फर्काउ सकियो\nf()",
	"गन = ०\nथपिने = काम() गन += १०० सकियो\nथपिने()\nगन",
	"गन = ०\nकाम बाहिर() गन = ५ सकियो\nबाहिर()\nगन",
	"काम बनाउ()\n  ग = ०\n  काम()\n    ग += १\n    ग\n  सकियो\nसकियो\nc = बनाउ()\nc()\nc()\nd = बनाउ()\nd()",
	"काम बाहिरी(क)\n  काम(ख)\n    काम(ग) क + ख + ग सकियो\n  सकियो\nसकियो\nबाहिरी(१)(२)(३)",
	"काम f(x)\n  काम g() x सकियो\n  x = x + १\n  g()\nसकियो\nf(१०)",
	"काम f()\n  काम भित्री(न) न == ० भने ० नत्र भित्री(न - १) + १ सकियो सकियो\n  भित्री(५)\nसकियो\nf()",
	"काम f()\n  क = १\n  [१,२,३].बदल(काम(x) क = क + x सकियो)\n  क\nसकियो\nf()",
	"काम f()\n  [१,२,३] मा हरेक x\n    x == २ भने x * १० फर्काउ सकियो\n  सकियो\n  ०\nसकियो\nf()",
	"अ = काम(x) x सकियो\nब = अ\nअ == ब",
	"काम f() सकियो\nf()",
	"काम(x) x * २ सकियो(२१)",
	"जोड = ५\nजोड",
	"x = १\nफर्काउ\nx = २",
	"x = ५\nx फर्काउ",
	"काम f(n)\n  n == ० भने \"सकियो\" फर्काउ सकियो\n  f(n - १)\nसकियो\nf(३००)",
	// errors
	"१ / ०", `"क" + १`, `-"क"`, `[१]["x"]`, `५[०]`, `{[१]: २}`, `छैन`, `छैन()`, `५()`,
	`[१].छैन`, `{क: १}.ख`, "काम f(x) x सकियो\nf()", "रोक", "अर्को", "काम f() रोक सकियो\nf()",
	"x = [१]\nx[५] = २", "१..२००००००००", `संख्या("abc")`, `१.५..३`,
	"काम f() f() सकियो\nf()", "५ मा हरेक x\n  x भन\nसकियो",
	"काम f()\n  y भन\n  y = १\nसकियो\nf()",
	// a function stored in a शब्दकोश: x.f(a) calls it (Phase 1 of docs/STDLIB_PLAN.md)
	"ग = {दोब्बर: काम(न) न * २ सकियो}\nग.दोब्बर(४)",
	"ग = {f: काम() ७ सकियो}\nग.f()",
	"ग = {f: ५}\nकाम f(x) \"पुरानो\" सकियो\nग.f()",
	"ग = {f: काम(न) न सकियो}\nग.f",
	"ग = {f: लम्बाइ}\nग.f([१,२])",
	"ग = {f: काम(न) न सकियो}\nग.f(१, २)",
	"{}.नभएको(१)",
	"ग = {भित्र: {दोब्बर: काम(न) न * २ सकियो}}\nग.भित्र.दोब्बर(५)",
	"ग = {थप: काम(न) न + १०० सकियो}\nग.थप(१)",
	"x = [१]\nx.थप(२)\nx",
	// verb last after "=" (Phase 2): x = "क" लम्बाइ means x = लम्बाइ("क")
	"x = \"नमस्ते\" लम्बाइ\nx",
	"x = [३, १, २] मिलाउ\nx",
	"x = ५\nx += [१, २] जम्मा\nx",
	"ग = {}\nग.क = \"abc\" उल्टो\nग",
	"x = १ छैन_भन्ने",
	// a local that shadows a global or builtin: before it is set, the name still means the outer one
	"y = ५\nकाम f()\n  y भन\n  y = १\n  y भन\nसकियो\nf()\ny",
	"काम g()\n  भन(\"x\")\n  भन = ३\n  भन\nसकियो\ng()",
	"काम h(n)\n  n > ० भने गन = n सकियो\n  गन\nसकियो\nh(०)",
}

func TestEnginesAgree(t *testing.T) {
	for i, src := range programs {
		same(t, "program "+string(rune('0'+i%10))+": "+strings.ReplaceAll(src, "\n", "⏎"), src)
	}
}

func examples(t *testing.T) []string {
	files, err := filepath.Glob("../../examples/*.ra")
	if err != nil || len(files) == 0 {
		t.Fatal("no examples")
	}
	var out []string
	for _, f := range files {
		if b := filepath.Base(f); b != "अनुमान_खेल.ra" && b != "वेब_सर्भर.ra" { // reads the keyboard / never stops
			out = append(out, f)
		}
	}
	return out
}

func TestExamplesAgree(t *testing.T) {
	for _, f := range examples(t) {
		src, _ := os.ReadFile(f)
		same(t, filepath.Base(f), string(src))
	}
}

func TestBenchmarksAgree(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	for _, b := range []string{"fib", "loop", "list"} {
		src, _ := os.ReadFile("../../bench/" + b + "/" + b + ".ra")
		same(t, b, string(src))
	}
}

// TestSelfHostOnVM runs selfhost/रत्न.ra (a रत्न interpreter written in
// रत्न, about 2,000 lines) on both engines, running a few examples. This
// uses closures, dictionaries of functions and deep recursion heavily.
func TestSelfHostOnVM(t *testing.T) {
	self, err := os.ReadFile("../../selfhost/रत्न.ra")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"नमस्ते.ra", "फिबोनाची.ra", "सर्टिङ.ra", "शब्द_गणना.ra", "पसल.ra", "हनोईको_धरहरा.ra"} {
		same(t, "रत्न.ra "+f, string(self), "../../examples/"+f)
	}
}

// runLines runs several programs one after another on ONE engine, like
// lines typed into the REPL, and returns everything printed.
func runLines(t *testing.T, name string, lines ...string) string {
	t.Helper()
	eng, err := New(name)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	core.Out = &out
	defer func() { core.Out = os.Stdout }()
	for _, src := range lines {
		p := parser.New(lexer.New(src))
		program := p.ParseProgram()
		if len(p.Errors()) > 0 {
			t.Fatalf("parse errors in %q: %v", src, p.Errors())
		}
		if result, e := eng.Run(program); e != nil {
			out.WriteString("✗ " + e.Message + "\n")
		} else if result != nil {
			out.WriteString("=> " + result.Inspect() + "\n")
		}
	}
	return out.String()
}

// Globals live in a module (object.Module). In the REPL the main module's
// globals grow line by line, and a function made on an earlier line must
// still read and write them.
func TestReplStateAgrees(t *testing.T) {
	sessions := [][]string{
		{"ग = १\nकाम f() ग सकियो", "ग = २\nf()"},
		{"काम h() पछि_आउने सकियो", "h()", "पछि_आउने = ९\nh()"},
		{"गन = ०\nथप१ = काम() गन += १ सकियो", "थप१()\nथप१()", "नयाँ = ५\nथप१()\nगन + नयाँ"},
		{"काम बनाउ()\n  भित्र = १०\n  काम() भित्र += १ सकियो\nसकियो\nc = बनाउ()", "c()", "c()"},
		{"x = [१, २]", "x.थप(३)\nx", "क = {f: काम(न) न * x.लम्बाइ सकियो}", "क.f(२)"},
		{"१ / ०", "y = ३\ny"},
		// after an error inside a module, the next line's errors name no file
		{"ग = \"./testdata/मोड्युल/त्रुटि_काम.ra\" ल्याउ\nग.भाग(१)", "१ / ०", "ग.गलत_प्रयोग()", "छैन"},
	}
	for _, lines := range sessions {
		want := runLines(t, "eval", lines...)
		got := runLines(t, "vm", lines...)
		if got != want {
			t.Errorf("REPL session %q: engines differ\n--- eval ---\n%s--- vm ---\n%s", lines, want, got)
		}
	}
}

// ल्याउ (Phase 4 of docs/STDLIB_PLAN.md). Paths are relative to engine/,
// where "go test" runs. Every program must print the same on both engines.
var modulePrograms = []string{
	// 1. call a module function; it reads ITS global आधार (१०), not main's (९९)
	"स = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nआधार = ९९\nस.जोड्ने(१)",
	// 2. "_" names stay private, but the module's own functions can use them
	"स = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nस.साँचाहरू() भन\nस.छ?(\"_निजी\") भन\nस.गोप्य_पढ()",
	// 3. a second ल्याउ doesn't run the module again ("लोड भयो" prints once)
	"अ = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nब = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nअ == ब",
	// 4. module state lives on between calls
	"ग = \"./testdata/मोड्युल/गन्ती.ra\" ल्याउ\nग.थप्ने()\nग.थप्ने()",
	// 5. each ल्याउ gets its own copy: changing one doesn't change the next
	"अ = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nअ.आधार = ५\nब = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nब.आधार",
	// 6. a cycle
	"\"./testdata/मोड्युल/क.ra\" ल्याउ",
	// 7. a missing file, and a library that doesn't exist (yet)
	"\"./testdata/नभएको.ra\" ल्याउ",
	"\"नभएको_पुस्तकालय\" ल्याउ",
	// 8. a parse error inside a module
	"\"./testdata/मोड्युल/बिग्रेको.ra\" ल्याउ",
	// 9. a runtime error in a module's top-level code
	"\"./testdata/मोड्युल/गल्ती.ra\" ल्याउ",
	// 10. a module function calls back a main-program function through बदल
	"स = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nस.लागू_गर([१, २], काम(x) x * २ सकियो)",
	// 11. a module's own थप hides the builtin only inside that module
	"छ = \"./testdata/मोड्युल/छायाँ.ra\" ल्याउ\nछ.प्रयोग() भन\nx = [१]\nथप(x, २)\nx",
	// 12. ल्याउ needs text
	"५ ल्याउ",
	// 13. "../" from a module in a subfolder is found from that module's folder
	"ग = \"./testdata/मोड्युल/भित्र/ग.ra\" ल्याउ\nग.ग_काम()",
	// a module can be loaded from inside a function, and the result used later
	"काम ले() \"./testdata/मोड्युल/गन्ती.ra\" ल्याउ सकियो\nले().थप्ने()\nले().थप्ने()",
	// Phase 5: errors inside a module name its file; the caller's mistakes don't
	"ग = \"./testdata/मोड्युल/त्रुटि_काम.ra\" ल्याउ\nग.भाग(५)",
	"ग = \"./testdata/मोड्युल/त्रुटि_काम.ra\" ल्याउ\nग.गहिरो(१)",
	"ग = \"./testdata/मोड्युल/त्रुटि_काम.ra\" ल्याउ\nग.गलत_प्रयोग()",
	"स = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nस.जोड्ने(१, २)",
	"स = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nस.लागू_गर([१], काम(x) x / ० सकियो)",
	"स = \"./testdata/मोड्युल/सहायक.ra\" ल्याउ\nस.जोड्ने(१)\nx = १ / ०",
}

func TestModulesAgree(t *testing.T) {
	for _, src := range modulePrograms {
		same(t, strings.ReplaceAll(src, "\n", "⏎"), src)
	}
}

// The module examples run the same on both engines, from the folder they live in.
func TestModuleExamplesAgree(t *testing.T) {
	examples := map[string]string{ // file → a line its output must contain
		"मुख्य.ra":       "११३",
		"गणित_उदाहरण.ra": "कर्ण: ५.०",
		"बिल.ra":         "मात्र",
		"नतिजा.ra":       "प्रथम: गीता",
	}
	for file, want := range examples {
		src, err := os.ReadFile("../../examples/मोड्युल/" + file)
		if err != nil {
			t.Fatal(err)
		}
		outs := map[string]string{}
		for _, name := range []string{"eval", "vm"} {
			p := parser.New(lexer.New(string(src)))
			program := p.ParseProgram()
			eng, _ := NewIn(name, "../../examples/मोड्युल")
			var out bytes.Buffer
			core.Out = &out
			if _, e := eng.Run(program); e != nil {
				out.WriteString("✗ " + e.Message)
			}
			core.Out = os.Stdout
			outs[name] = out.String()
		}
		if outs["vm"] != outs["eval"] {
			t.Errorf("%s: engines differ\n--- eval ---\n%s--- vm ---\n%s", file, outs["eval"], outs["vm"])
		}
		if !strings.Contains(outs["vm"], want) || strings.Contains(outs["vm"], "✗") {
			t.Errorf("%s: unexpected output:\n%s", file, outs["vm"])
		}
	}
}
