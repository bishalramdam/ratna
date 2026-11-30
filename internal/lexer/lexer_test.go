package lexer

import (
	"ratna/internal/token"
	"testing"
)

func TestNextToken(t *testing.T) {
	input := `नाम = "राम"
उमेर += २५।
उमेर >= 18 भने
  "#{नाम} ठूलो" भन   # टिप्पणी
सकियो
१..३ मा हरेक क
छ? ३.५ != खाली
न < ५ हुन्जेल`

	tests := []struct {
		typ token.Type
		lit string
	}{
		{token.IDENT, "नाम"}, {token.ASSIGN, "="}, {token.STRING, "राम"}, {token.NEWLINE, "\n"},
		{token.IDENT, "उमेर"}, {token.PLUS_ASSIGN, "+="}, {token.INT, "25"}, {token.NEWLINE, "।"}, {token.NEWLINE, "\n"},
		{token.IDENT, "उमेर"}, {token.GT_EQ, ">="}, {token.INT, "18"}, {token.THEN, "भने"}, {token.NEWLINE, "\n"},
		{token.STRING, "#{नाम} ठूलो"}, {token.IDENT, "भन"}, {token.NEWLINE, "\n"},
		{token.END, "सकियो"}, {token.NEWLINE, "\n"},
		{token.INT, "1"}, {token.DOTDOT, ".."}, {token.INT, "3"}, {token.IN, "मा"}, {token.EACH, "हरेक"}, {token.IDENT, "क"}, {token.NEWLINE, "\n"},
		{token.IDENT, "छ?"}, {token.FLOAT, "3.5"}, {token.NOT_EQ, "!="}, {token.NIL, "खाली"}, {token.NEWLINE, "\n"},
		{token.IDENT, "न"}, {token.LT, "<"}, {token.INT, "5"}, {token.WHILE, "हुन्जेल"},
		{token.EOF, ""},
	}

	l := New(input)
	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.typ || tok.Literal != tt.lit {
			t.Fatalf("tests[%d]: want %s %q, got %s %q", i, tt.typ, tt.lit, tok.Type, tok.Literal)
		}
	}
}

// Vowel signs (मात्रा) and halant are Unicode marks, not letters. A lexer
// that only checks unicode.IsLetter would cut "क्षमा" into pieces.
func TestDevanagariIdentifiers(t *testing.T) {
	for _, word := range []string{"क्षमा", "धन्यवाद", "तपाईंको", "स्याउ", "आँप", "शब्द_सूची", "सूची२", "हुन्जेलसम्म"} {
		tok := New(word).NextToken()
		if tok.Type != token.IDENT || tok.Literal != word {
			t.Errorf("want IDENT %q, got %s %q", word, tok.Type, tok.Literal)
		}
	}
}

func TestLineNumbers(t *testing.T) {
	l := New("क\n\nख")
	var last token.Token
	for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
		last = tok
	}
	if last.Literal != "ख" || last.Line != 3 {
		t.Fatalf("want ख on line 3, got %q on line %d", last.Literal, last.Line)
	}
}
