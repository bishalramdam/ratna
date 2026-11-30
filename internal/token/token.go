// Package token defines the smallest pieces of a रत्न program.
package token

type Type string

type Token struct {
	Type    Type
	Literal string
	Line    int  // line number in the source, used in error messages
	Spaced  bool // true if a space came right before this token
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"
	NEWLINE = "NEWLINE" // a new line, "।" or ";" ends a statement

	// Identifiers + literals
	IDENT  = "IDENT"
	INT    = "INT"
	FLOAT  = "FLOAT"
	STRING = "STRING"

	// Operators
	ASSIGN       = "="
	PLUS_ASSIGN  = "+="
	MINUS_ASSIGN = "-="
	STAR_ASSIGN  = "*="
	SLASH_ASSIGN = "/="
	PLUS         = "+"
	MINUS        = "-"
	STAR         = "*"
	SLASH        = "/"
	PERCENT      = "%"
	BANG         = "!"
	EQ           = "=="
	NOT_EQ       = "!="
	LT           = "<"
	GT           = ">"
	LT_EQ        = "<="
	GT_EQ        = ">="
	DOTDOT       = ".."

	// Delimiters
	COMMA    = ","
	COLON    = ":"
	DOT      = "."
	LPAREN   = "("
	RPAREN   = ")"
	LBRACKET = "["
	RBRACKET = "]"
	LBRACE   = "{"
	RBRACE   = "}"

	// Keywords: everyday spoken Nepali, not textbook words
	FUNCTION = "काम"
	END      = "सकियो"
	THEN     = "भने"
	ELSE     = "नत्र"
	WHILE    = "हुन्जेल"
	EACH     = "हरेक"
	IN       = "मा"
	RETURN   = "फर्काउ"
	BREAK    = "रोक"
	NEXT     = "अर्को"
	TRUE     = "सही"
	FALSE    = "गलत"
	NIL      = "खाली"
	AND      = "र"
	OR       = "वा"
	NOT      = "होइन"
)

// Nepali puts the verb at the end (subject-object-verb), so most keywords
// come AFTER what they talk about:
//
//	उमेर >= १८ भने … सकियो       (Ruby: if age >= 18 … end)
//	न < ५ हुन्जेल … सकियो        (Ruby: while n < 5 … end)
//	फलहरू मा हरेक फल … सकियो      (Ruby: fruits.each do |fruit| … end)
//	न * २ फर्काउ                (Ruby: return n * 2)
var keywords = map[string]Type{
	"काम":     FUNCTION, // def / fn
	"सकियो":   END,      // end ("it's finished")
	"भने":     THEN,     // if ("… भने")
	"नत्र":    ELSE,     // else ("otherwise")
	"हुन्जेल": WHILE,    // while ("as long as …")
	"हरेक":    EACH,     // each
	"मा":      IN,       // in
	"फर्काउ":  RETURN,   // return
	"रोक":     BREAK,    // break
	"अर्को":   NEXT,     // next / continue
	"सही":     TRUE,     // true
	"गलत":     FALSE,    // false
	"खाली":    NIL,      // nil
	"र":       AND,      // and
	"वा":      OR,       // or
	"होइन":    NOT,      // not
}

// LookupIdent tells keywords apart from user names.
func LookupIdent(ident string) Type {
	if t, ok := keywords[ident]; ok {
		return t
	}
	return IDENT
}
