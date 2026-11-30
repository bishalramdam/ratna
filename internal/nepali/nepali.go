// Package nepali holds small helpers for Devanagari text.
package nepali

import (
	"strings"
	"unicode"
)

const (
	virama = '्' // ् (हलन्त) joins two consonants into a conjunct
	zwj    = '‍'
	zwnj   = '‌'
)

// Digits turns ASCII digits into Devanagari digits: "2025" → "२०२५".
func Digits(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			r = '०' + (r - '0')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// Aksharas splits text into the letters a reader sees (अक्षर), not into raw
// Unicode code points.
//
//	"नमस्ते" has 6 code points: न म स ् त े
//	but 3 aksharas:            न म स्ते
//
// The rule: a base letter takes every following mark (vowel sign, anusvara,
// halant ...). A halant (or ZWJ) followed by another letter joins that letter
// too, which builds conjuncts like "क्ष" and "स्ते".
func Aksharas(s string) []string {
	rs := []rune(s)
	var out []string
	for i := 0; i < len(rs); {
		j := i + 1
		for j < len(rs) {
			r := rs[j]
			if (r == virama || r == zwj) && j+1 < len(rs) && isDevanagariLetter(rs[j+1]) {
				j += 2
				continue
			}
			if unicode.IsMark(r) || r == zwj || r == zwnj {
				j++
				continue
			}
			break
		}
		out = append(out, string(rs[i:j]))
		i = j
	}
	return out
}

func isDevanagariLetter(r rune) bool {
	return r >= 'ऀ' && r <= 'ॿ' && unicode.IsLetter(r)
}
