package nepali

import "strings"

// FromRoman turns Nepali typed with English letters into Devanagari, the way
// lekhnus.com works: "namaste" → "नमस्ते", `"namaste" bhan` → `"नमस्ते" भन`.
//
// These are the same rules as the GoLand plugin
// (editors/goland-nepali-typing/src/ratna/lekh/Lipi.java); the tests in
// roman_test.go are the plugin's tests.
//
//   - Read left to right, always taking the longest piece that means
//     something (up to 3 letters: "chh" before "ch" before "c").
//   - Two consonants in a row join with a halant: "st" → स्त.
//   - A vowel after a consonant becomes its sign: "ki" → कि; "a" adds nothing.
//   - A vowel with no consonant before it is a full letter: "hoina" → होइन.
//   - "^" makes a half letter at the end: "garnus^" → गर्नुस्.
//   - Digits become ०-९ and "|" becomes "।". Everything else stays as it is.
func FromRoman(s string) string {
	var out strings.Builder
	afterConsonant := false
	for i := 0; i < len(s); {
		piece, kind := "", byte(0)
		for n := min(3, len(s)-i); n >= 1 && kind == 0; n-- {
			chunk := s[i : i+n]
			for _, t := range []string{chunk, lowerFirst(chunk)} {
				if _, ok := consonants[t]; ok {
					piece, kind = t, 'c'
				} else if _, ok := vowels[t]; ok {
					piece, kind = t, 'v'
				} else if _, ok := marks[t]; ok {
					piece, kind = t, 'm'
				}
				if kind != 0 {
					i += n
					break
				}
			}
		}
		switch kind {
		case 'c':
			if afterConsonant {
				out.WriteString(halant) // स + त → स्त
			}
			out.WriteString(consonants[piece])
			afterConsonant = true
		case 'v':
			if afterConsonant {
				out.WriteString(vowels[piece][1])
			} else {
				out.WriteString(vowels[piece][0])
			}
			afterConsonant = false
		case 'm':
			out.WriteString(marks[piece])
			afterConsonant = false
		default:
			ch := s[i]
			i++
			switch {
			case ch == '^':
				if afterConsonant {
					out.WriteString(halant)
				}
			case ch >= '0' && ch <= '9':
				out.WriteRune('०' + rune(ch-'0'))
			case ch == '|':
				out.WriteString("।")
			case ch >= 0x80: // already Devanagari (or other Unicode): copy the whole rune
				j := i
				for j < len(s) && s[j] >= 0x80 && s[j] < 0xC0 {
					j++
				}
				out.WriteString(s[i-1 : j])
				i = j
			default:
				out.WriteByte(ch)
			}
			afterConsonant = false
		}
	}
	return out.String()
}

const halant = "्"

func lowerFirst(s string) string {
	if s[0] >= 'A' && s[0] <= 'Z' {
		return string(s[0]+'a'-'A') + s[1:]
	}
	return s
}

var consonants = map[string]string{
	"ksh": "क्ष", "x": "क्ष", "gy": "ज्ञ",
	"k": "क", "kh": "ख", "g": "ग", "gh": "घ", "NG": "ङ",
	"c": "च", "ch": "च", "chh": "छ", "j": "ज", "jh": "झ", "NY": "ञ",
	"T": "ट", "Th": "ठ", "D": "ड", "Dh": "ढ", "N": "ण",
	"t": "त", "th": "थ", "d": "द", "dh": "ध", "n": "न",
	"p": "प", "ph": "फ", "f": "फ", "b": "ब", "bh": "भ", "m": "म",
	"y": "य", "r": "र", "l": "ल", "w": "व", "v": "व",
	"sh": "श", "Sh": "ष", "s": "स", "h": "ह",
	"q": "क", "z": "ज",
}

// {full letter, sign after a consonant}
var vowels = map[string][2]string{
	"a": {"अ", ""}, "aa": {"आ", "ा"}, "A": {"आ", "ा"},
	"i": {"इ", "ि"}, "ii": {"ई", "ी"}, "ee": {"ई", "ी"}, "I": {"ई", "ी"},
	"u": {"उ", "ु"}, "uu": {"ऊ", "ू"}, "oo": {"ऊ", "ू"}, "U": {"ऊ", "ू"},
	"e": {"ए", "े"}, "ai": {"ऐ", "ै"},
	"o": {"ओ", "ो"}, "au": {"औ", "ौ"},
	"R": {"ऋ", "ृ"},
}

var marks = map[string]string{
	"M": "ं", // अनुस्वार:   saMkhyaa → संख्या
	"~": "ँ", // चन्द्रबिन्दु: hu~ → हुँ
	"H": "ः", // विसर्ग
}
