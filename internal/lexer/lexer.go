// Package lexer turns रत्न source text into tokens.
//
// The big difference from the book's lexer: it works on runes (Unicode code
// points), not bytes. Devanagari letters are 3 bytes each in UTF-8, and a
// word like "नाम" is made of a letter plus a vowel sign (मात्रा).
package lexer

import (
	"ratna/internal/token"
	"strings"
	"unicode"
)

const (
	zwnj = '‌' // zero-width non-joiner, used when typing some Nepali words
	zwj  = '‍' // zero-width joiner
)

type Lexer struct {
	input []rune
	pos   int
	line  int
}

func New(input string) *Lexer { return NewAt(input, 1) }

// NewAt starts counting lines at the given line. The parser uses it for the
// code inside "#{...}", so errors there point at the right line.
func NewAt(input string, line int) *Lexer {
	return &Lexer{input: []rune(input), line: line}
}

func (l *Lexer) ch() rune { return l.at(0) }

func (l *Lexer) at(off int) rune {
	i := l.pos + off
	if i >= len(l.input) {
		return 0
	}
	return l.input[i]
}

func (l *Lexer) NextToken() token.Token {
	before := l.pos
	t := l.nextToken()
	t.Spaced = l.pos > before && before < len(l.input) && isSpace(l.input[before])
	return t
}

func isSpace(r rune) bool { return r == ' ' || r == '\t' }

func (l *Lexer) nextToken() token.Token {
	l.skipSpaceAndComments()

	if l.pos >= len(l.input) {
		return token.Token{Type: token.EOF, Literal: "", Line: l.line}
	}

	ch := l.ch()
	line := l.line
	tok := func(t token.Type, lit string) token.Token {
		l.pos += len([]rune(lit))
		return token.Token{Type: t, Literal: lit, Line: line}
	}

	switch ch {
	case '\n':
		l.line++
		return tok(token.NEWLINE, "\n")
	case '।', ';': // the Nepali full stop (पूर्णविराम) also ends a statement
		return tok(token.NEWLINE, string(ch))
	case '=':
		if l.at(1) == '=' {
			return tok(token.EQ, "==")
		}
		return tok(token.ASSIGN, "=")
	case '!':
		if l.at(1) == '=' {
			return tok(token.NOT_EQ, "!=")
		}
		return tok(token.BANG, "!")
	case '<':
		if l.at(1) == '=' {
			return tok(token.LT_EQ, "<=")
		}
		return tok(token.LT, "<")
	case '>':
		if l.at(1) == '=' {
			return tok(token.GT_EQ, ">=")
		}
		return tok(token.GT, ">")
	case '+':
		if l.at(1) == '=' {
			return tok(token.PLUS_ASSIGN, "+=")
		}
		return tok(token.PLUS, "+")
	case '-':
		if l.at(1) == '=' {
			return tok(token.MINUS_ASSIGN, "-=")
		}
		return tok(token.MINUS, "-")
	case '.':
		if l.at(1) == '.' {
			return tok(token.DOTDOT, "..")
		}
		return tok(token.DOT, ".")
	case '*':
		if l.at(1) == '=' {
			return tok(token.STAR_ASSIGN, "*=")
		}
		return tok(token.STAR, "*")
	case '/':
		if l.at(1) == '=' {
			return tok(token.SLASH_ASSIGN, "/=")
		}
		return tok(token.SLASH, "/")
	case '%':
		return tok(token.PERCENT, "%")
	case ',':
		return tok(token.COMMA, ",")
	case ':':
		return tok(token.COLON, ":")
	case '(':
		return tok(token.LPAREN, "(")
	case ')':
		return tok(token.RPAREN, ")")
	case '[':
		return tok(token.LBRACKET, "[")
	case ']':
		return tok(token.RBRACKET, "]")
	case '{':
		return tok(token.LBRACE, "{")
	case '}':
		return tok(token.RBRACE, "}")
	case '"', '\'':
		return l.readString(ch)
	}

	if isDigit(ch) {
		return l.readNumber()
	}
	if isIdentStart(ch) {
		return l.readIdentifier()
	}
	return tok(token.ILLEGAL, string(ch))
}

// skipSpaceAndComments skips spaces, tabs and "# ..." comments, but not
// newlines: in रत्न a newline ends a statement, like in Ruby.
func (l *Lexer) skipSpaceAndComments() {
	for l.pos < len(l.input) {
		switch ch := l.ch(); {
		case ch == ' ' || ch == '\t' || ch == '\r' || ch == '\uFEFF':
			l.pos++
		case ch == '#':
			for l.pos < len(l.input) && l.ch() != '\n' {
				l.pos++
			}
		default:
			return
		}
	}
}

func (l *Lexer) readIdentifier() token.Token {
	line := l.line
	start := l.pos
	for l.pos < len(l.input) && isIdentPart(l.ch()) {
		l.pos++
	}
	// Ruby-style question names, e.g. "छ?" ("is it there?")
	if l.ch() == '?' {
		l.pos++
	}
	word := string(l.input[start:l.pos])
	return token.Token{Type: token.LookupIdent(word), Literal: word, Line: line}
}

// readNumber reads ASCII (0-9) and Devanagari (०-९) digits. The literal is
// stored with ASCII digits so the parser can use strconv.
func (l *Lexer) readNumber() token.Token {
	line := l.line
	var sb strings.Builder
	typ := token.Type(token.INT)
	for isDigit(l.ch()) {
		sb.WriteRune(asciiDigit(l.ch()))
		l.pos++
	}
	// "1.5" is a float, but "1..5" is a range: look two runes ahead.
	if l.ch() == '.' && isDigit(l.at(1)) {
		typ = token.FLOAT
		sb.WriteRune('.')
		l.pos++
		for isDigit(l.ch()) {
			sb.WriteRune(asciiDigit(l.ch()))
			l.pos++
		}
	}
	return token.Token{Type: typ, Literal: sb.String(), Line: line}
}

// readString returns the raw text between the quotes. Escapes and "#{...}"
// interpolation are handled later by the parser. Here we only need to find
// the closing quote, which means skipping over "\"" and over whole "#{...}"
// parts (they may contain quotes of their own).
func (l *Lexer) readString(quote rune) token.Token {
	line := l.line
	l.pos++ // opening quote
	start := l.pos
	for {
		if l.pos >= len(l.input) {
			return token.Token{Type: token.ILLEGAL, Literal: "unterminated", Line: line}
		}
		ch := l.ch()
		switch {
		case ch == quote:
			raw := string(l.input[start:l.pos])
			l.pos++ // closing quote
			return token.Token{Type: token.STRING, Literal: raw, Line: line}
		case ch == '\\':
			l.pos += 2
		case ch == '#' && l.at(1) == '{':
			l.pos += 2
			l.skipInterpolation()
		default:
			if ch == '\n' {
				l.line++
			}
			l.pos++
		}
	}
}

func (l *Lexer) skipInterpolation() {
	depth := 1
	for l.pos < len(l.input) && depth > 0 {
		switch ch := l.ch(); ch {
		case '{':
			depth++
			l.pos++
		case '}':
			depth--
			l.pos++
		case '"', '\'':
			l.pos++
			for l.pos < len(l.input) && l.ch() != ch {
				if l.ch() == '\\' {
					l.pos++
				}
				l.pos++
			}
			l.pos++
		default:
			l.pos++
		}
	}
}

// ─── character classes ──────────────────────────────────────────────────────

func isDigit(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= '०' && r <= '९')
}

func asciiDigit(r rune) rune {
	if r >= '०' && r <= '९' {
		return '0' + (r - '०')
	}
	return r
}

// A name starts with a letter (a Devanagari consonant or vowel counts) ...
func isIdentStart(r rune) bool {
	return unicode.IsLetter(r) || r == '_'
}

// ... and continues with letters, vowel signs and halant (these are Unicode
// "marks", which unicode.IsLetter does NOT include), digits and joiners.
func isIdentPart(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) ||
		r == '_' || r == zwj || r == zwnj
}
