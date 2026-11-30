package parser

import (
	"ratna/internal/lexer"
	"strings"
	"testing"
)

func parse(t *testing.T, input string) string {
	t.Helper()
	p := New(lexer.New(input))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors for %q:\n%s", input, strings.Join(p.Errors(), "\n"))
	}
	return program.String()
}

func TestOperatorPrecedence(t *testing.T) {
	tests := []struct{ input, want string }{
		{"१ + २ * ३", "(1 + (2 * 3))"},
		{"-क * ख", "((-क) * ख)"},
		{"क + ख + ग", "((क + ख) + ग)"},
		{"क < ख र ग > घ वा सही", "(((क < ख) र (ग > घ)) वा सही)"},
		{"होइन क == ख", "(होइन (क == ख))"},
		{"१..२ + ३", "(1 .. (2 + 3))"},
		{"क.लम्बाइ + १", "(क.लम्बाइ + 1)"},
		{"क[०] * ख(१, २)", "((क[0]) * ख(1, 2))"},
		{"सूची [०]", "(सूची[0])"},
		{"सूची.बदल(वर्ग).जोड", "सूची.बदल(वर्ग).जोड"},
	}
	for _, tt := range tests {
		if got := parse(t, tt.input); got != tt.want {
			t.Errorf("%q: want %q, got %q", tt.input, tt.want, got)
		}
	}
}

// Nepali is subject-object-verb: the deciding word comes LAST.
func TestVerbLastStatements(t *testing.T) {
	tests := []struct{ input, want string }{
		{"क = ५", "क = 5"},
		{"क += १", "क += 1"},
		{"क *= २", "क *= 2"},
		{"मान्छे.नाम = \"राम\"", `(मान्छे["नाम"]) = "राम"`},
		// verb last: "नमस्ते" भन  →  भन("नमस्ते")
		{"\"नमस्ते\" भन", `भन("नमस्ते")`},
		{"\"उमेर:\", क भन", `भन("उमेर:", क)`},
		{"[१, २] भन", "भन([1, 2])"},
		{"सूची हटाउ", "हटाउ(सूची)"},
		// verb last after "=" too: x = "गणित" ल्याउ  →  x = ल्याउ("गणित")
		{"x = \"गणित\" ल्याउ", `x = ल्याउ("गणित")`},
		{"x += [१] जम्मा", "x += जम्मा([1])"},
		{"ग.क = \"x\" उल्टो", `(ग["क"]) = उल्टो("x")`},
		// condition first, then भने
		{"क > ५ भने\n  १\nसकियो", "(क > 5) भने 1 सकियो"},
		{"क भने\n  १\nनत्र ख भने\n  २\nनत्र\n  ३\nसकियो", "क भने 1 नत्र ख भने 2 नत्र 3 सकियो"},
		{"नतिजा = क भने \"हो\" नत्र \"होइन\" सकियो", `नतिजा = क भने "हो" नत्र "होइन" सकियो`},
		{"क र ख भने\n  १\nसकियो", "(क र ख) भने 1 सकियो"},
		{"होइन क भने\n  १\nसकियो", "(होइन क) भने 1 सकियो"},
		{"क भने\n  १\nनत्र \"x\" भन\nसकियो", `क भने 1 नत्र भन("x") सकियो`},
		// loops: the collection / condition comes first
		{"न < ५ हुन्जेल\n  न += १\nसकियो", "(न < 5) हुन्जेल न += 1 सकियो"},
		{"सूची मा हरेक क\n  क भन\nसकियो", "सूची मा हरेक क भन(क) सकियो"},
		{"१..३ मा हरेक क, ख\n  क भन\nसकियो", "(1 .. 3) मा हरेक क, ख भन(क) सकियो"},
		// return: value first
		{"काम दोब्बर(न)\n  न * २ फर्काउ\nसकियो", "काम दोब्बर(न) (न * 2) फर्काउ सकियो"},
		{"काम क()\n  फर्काउ\nसकियो", "काम क() फर्काउ सकियो"},
		{"ब = काम(क) क * २ सकियो", "ब = काम(क) (क * 2) सकियो"},
		{"\"नमस्ते #{नाम.लम्बाइ}!\"", `"नमस्ते #{नाम.लम्बाइ}!"`},
		{"{नाम: \"राम\", \"उमेर\": २५}", `{"नाम": "राम", "उमेर": 25}`},
		{"[१,\n २,\n ३,\n]", "[1, 2, 3]"},
	}
	for _, tt := range tests {
		if got := parse(t, tt.input); got != tt.want {
			t.Errorf("%q:\nwant %q\ngot  %q", tt.input, tt.want, got)
		}
	}
}

func TestErrorsAreNepali(t *testing.T) {
	tests := []struct{ input, want string }{
		{"सही भने\n  १", "'भने' को ब्लक बन्द गर्न 'सकियो' लेख्नुस्"},
		{"सकियो", "यहाँ 'सकियो' किन?"},
		{"भने", "'भने' भन्दा अगाडि शर्त चाहिन्छ"},
		{"क = (१ + २", "')' चाहिएको थियो"},
		{"\"नमस्ते", "शब्द बन्द गर्न"},
		{"काम क()\n  फर्काउ १\nसकियो", "फर्काउने मान 'फर्काउ' भन्दा अगाडि लेख्नुस्"},
		{"क, ख", "अन्त्यमा क्रिया चाहिन्छ"},
		{"x = १, २ भन", "यहाँ मिलेन"}, // only one value before a verb after "="
		{"x = \"क\" लम्बाइ भन", "यहाँ मिलेन"},
	}
	for _, tt := range tests {
		p := New(lexer.New(tt.input))
		p.ParseProgram()
		all := strings.Join(p.Errors(), "\n")
		if !strings.Contains(all, tt.want) {
			t.Errorf("%q: want error containing %q, got %q", tt.input, tt.want, all)
		}
	}
}

func TestIncomplete(t *testing.T) {
	for _, input := range []string{"काम क()\n", "सही भने\n", "[१, २", "क = ", "न < ५ हुन्जेल\n", "सूची मा हरेक क\n"} {
		p := New(lexer.New(input))
		p.ParseProgram()
		if !p.Incomplete() {
			t.Errorf("%q should be incomplete", input)
		}
	}
}
