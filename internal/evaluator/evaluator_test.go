package evaluator

import (
	"bytes"
	"ratna/internal/core"
	"ratna/internal/lexer"
	"ratna/internal/object"
	"ratna/internal/parser"
	"strings"
	"testing"
)

// run executes a program and returns (what it printed, its last value).
func run(t *testing.T, input string) (string, object.Object) {
	t.Helper()
	p := parser.New(lexer.New(input))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors for %q:\n%s", input, strings.Join(p.Errors(), "\n"))
	}
	var buf bytes.Buffer
	core.Out = &buf
	result := Eval(program, object.NewEnvironment())
	return buf.String(), result
}

func TestValues(t *testing.T) {
	tests := []struct{ input, want string }{
		{"१ + २ * ३", "७"},
		{"10 - 4", "६"},
		{"७ / २", "३"},
		{"७ / २.०", "३.५"},
		{"२.० * ३", "६.०"},
		{"-५ + १०", "५"},
		{"\"नमस्ते\" + \" \" + \"संसार\"", `"नमस्ते संसार"`},
		{"\"हा\" * ३", `"हाहाहा"`},
		{"१ < २ र २ < ३", "सही"},
		{"खाली वा \"पूर्वनिर्धारित\"", `"पूर्वनिर्धारित"`},
		{"होइन ०", "गलत"}, // like Ruby, ० is true
		{"[१, २] == [१, २]", "सही"},
		{"१ == १.०", "सही"},
		{"१..४", "[१, २, ३, ४]"},
		{"[३, १, २].मिलाउ", "[१, २, ३]"},
		{"[१, २, ३].जम्मा", "६"},
		{"[१, २, ३, ४].छान(काम(न) न % २ == ० सकियो)", "[२, ४]"},
		{"[१, २, ३].बदल(काम(न) न * न सकियो).जोड(\"-\")", `"१-४-९"`},
		{"\"नमस्ते\".लम्बाइ", "३"},
		{"\"नमस्ते\".उल्टो", `"स्तेमन"`},
		{"\"नमस्ते\"[-१]", `"स्ते"`},
		{"[१, २, ३][-१]", "३"},
		{"[१][५]", "खाली"},
		{"संख्या(\"४२\") + 1", "४३"},
		{"किसिम([])", `"सूची"`},
		{"किसिम(सही)", `"सही-गलत"`},
		{"[१, २].छ?(२)", "सही"},
		{"५ > ३ भने \"ठूलो\" नत्र \"सानो\" सकियो", `"ठूलो"`},
		{"गलत भने १ सकियो", "खाली"},
		{"क = {नाम: \"राम\"}\nक.नाम", `"राम"`},
		{"क = {नाम: \"राम\"}\nक[\"उमेर\"] = २०\nक", `{"नाम": "राम", "उमेर": २०}`},
		{"क = [१, २]\nक.थप(३)\nक", "[१, २, ३]"},
		{"क = [१, २, ३]\nक हटाउ\nक", "[१, २]"},
		{"क = १\nक += ४\nक -= २\nक", "३"},
		{"क = ६\nक *= ७\nक /= २\nक", "२१"},
		{"\"क ख  ग\".टुक्रा", `["क", "ख", "ग"]`},
		{"\"१,२,३\".टुक्रा(\",\")", `["१", "२", "३"]`},
		{"गोलाइ(२.५)", "३"},
		{"गोलाइ(३.१४१५९, २)", "३.१४"},
		{"[३, ९, २].ठूलो", "९"},
		{"सानो(३, ९, २)", "२"},
		{"[].ठूलो", "खाली"},
		{"नाम = \"सीता\"\n\"नमस्ते #{नाम}! #{१ + १}\"", `"नमस्ते सीता! २"`},
	}
	for _, tt := range tests {
		_, got := run(t, tt.input)
		if got.Inspect() != tt.want {
			t.Errorf("%q: want %s, got %s", tt.input, tt.want, got.Inspect())
		}
	}
}

func TestFunctions(t *testing.T) {
	tests := []struct{ input, want string }{
		// implicit return: the last value comes back
		{"काम वर्ग(x)\n  x * x\nसकियो\nवर्ग(९)", "८१"},
		// early return, value first: "-न फर्काउ"
		{"काम निरपेक्ष(न)\n  न < ० भने\n    -न फर्काउ\n  सकियो\n  न\nसकियो\nनिरपेक्ष(-७)", "७"},
		// recursion with an inline if
		{"काम फ(न)\n  न < २ भने न नत्र फ(न-१) + फ(न-२) सकियो\nसकियो\nफ(१५)", "६१०"},
		// closures can change outer variables (like Ruby blocks)
		{"काम बनाउ()\n  ग = ०\n  काम()\n    ग += १\n  सकियो\nसकियो\nथप्ने = बनाउ()\nथप्ने()\nथप्ने()\nथप्ने()", "३"},
		// named functions keep their own variables (like Ruby def)
		{"क = १\nकाम बदल्ने()\n  क = ९९\nसकियो\nबदल्ने()\nक", "१"},
		// methods are just functions: x.f(a) is f(x, a)
		{"काम दोब्बर(न)\n  न * २\nसकियो\n२१.दोब्बर", "४२"},
	}
	for _, tt := range tests {
		_, got := run(t, tt.input)
		if got.Inspect() != tt.want {
			t.Errorf("%q: want %s, got %s", tt.input, tt.want, got.Inspect())
		}
	}
}

func TestLoopsAndOutput(t *testing.T) {
	tests := []struct{ input, want string }{
		{"\"नमस्ते\", १२ भन", "नमस्ते १२\n"},
		{"१..३ मा हरेक क\n  क भन\nसकियो", "१\n२\n३\n"},
		{"{स्याउ: १०} मा हरेक नाम, मूल्य\n  नाम, मूल्य भन\nसकियो", "स्याउ १०\n"},
		{"\"कखग\" मा हरेक अ, i\n  i, अ भन\nसकियो", "० क\n१ ख\n२ ग\n"},
		{"न = ०\nन < ५ हुन्जेल\n  न += १\n  न == २ भने\n    अर्को\n  सकियो\n  न == ४ भने\n    रोक\n  सकियो\n  न भन\nसकियो", "१\n३\n"},
		{"अंक = ९\nअंक % ३ == ० भने\n  \"फिज\" भन\nनत्र\n  अंक भन\nसकियो", "फिज\n"},
	}
	for _, tt := range tests {
		out, _ := run(t, tt.input)
		if out != tt.want {
			t.Errorf("%q:\nwant %q\ngot  %q", tt.input, tt.want, out)
		}
	}
}

func TestErrors(t *testing.T) {
	tests := []struct{ input, want string }{
		{"x भन", "लाइन १: 'x' नाम भेटिएन"},
		{"१ / ०", "शून्यले भाग गर्न मिल्दैन"},
		{"\"उमेर \" + २५", "शब्द + संख्या गर्न मिल्दैन"},
		{"काम क(a)\n a\nसकियो\nक()", "लाइन ४: काम 'क' लाई १ वटा मान चाहिन्छ, तर ० वटा दिइयो"},
		{"रोक", "'रोक' लूप"},
		{"काम अनन्त(न)\n  अनन्त(न)\nसकियो\nअनन्त(१)", "धेरै पटक आफैँलाई बोलायो"},
		{"५ मा हरेक क\nसकियो", "संख्या मा 'हरेक' चलाउन मिल्दैन"},
	}
	for _, tt := range tests {
		_, got := run(t, tt.input)
		e, ok := got.(*object.Error)
		if !ok {
			t.Errorf("%q: want an error, got %s", tt.input, got.Inspect())
			continue
		}
		if !strings.Contains(e.Message, tt.want) {
			t.Errorf("%q: want error containing %q, got %q", tt.input, tt.want, e.Message)
		}
	}
}
