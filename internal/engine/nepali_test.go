package engine

import (
	"bufio"
	"math/rand"
	"os"
	"ratna/internal/nepali"
	"strconv"
	"strings"
	"testing"
)

// referenceWords reads the published list of number words (1–100) that the
// नेपाली module's table must follow: internal/engine/testdata/nepali_numbers.tsv.
func referenceWords(t *testing.T) map[int]string {
	t.Helper()
	f, err := os.Open("testdata/nepali_numbers.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	words := map[int]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		n, _ := strconv.Atoi(parts[0])
		words[n] = parts[1]
	}
	return words
}

// goWords is an independent Go version of अक्षरमा, written differently
// (a loop over scales from the top), to cross-check the रत्न code.
func goWords(n int64, table map[int]string) string {
	if n == 0 {
		return "शून्य"
	}
	if n < 0 {
		return "ऋण " + goWords(-n, table)
	}
	var parts []string
	if k := n / 100_000_000_000; k > 0 {
		parts = append(parts, goWords(k, table)+" खरब")
		n %= 100_000_000_000
	}
	for _, s := range []struct {
		v    int64
		name string
	}{{1_000_000_000, "अरब"}, {10_000_000, "करोड"}, {100_000, "लाख"}, {1_000, "हजार"}, {100, "सय"}} {
		if k := n / s.v; k > 0 {
			parts = append(parts, table[int(k)]+" "+s.name)
			n %= s.v
		}
	}
	if n > 0 {
		parts = append(parts, table[int(n)])
	}
	return strings.Join(parts, " ")
}

// goCommas groups digits the Nepali way (last three, then twos) and writes
// them with Devanagari digits.
func goCommas(n int64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	s := strconv.FormatInt(n, 10)
	if len(s) > 3 {
		head, tail := s[:len(s)-3], s[len(s)-3:]
		var groups []string
		for len(head) > 2 {
			groups = append([]string{head[len(head)-2:]}, groups...)
			head = head[:len(head)-2]
		}
		groups = append([]string{head}, groups...)
		s = strings.Join(groups, ",") + "," + tail
	}
	return sign + nepali.Digits(s)
}

// runValues runs a program that prints one line per value and returns the lines.
func runValues(t *testing.T, engine, src string) []string {
	t.Helper()
	out := strings.TrimRight(run(t, engine, src), "\n")
	lines := strings.Split(out, "\n")
	if strings.HasPrefix(lines[len(lines)-1], "=> ") {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func TestNepaliWordTableMatchesReference(t *testing.T) {
	ref := referenceWords(t)
	src := "न = \"नेपाली\" ल्याउ\n०..९९ मा हरेक i\n  न.अक्षरमा(i) भन\nसकियो\nन.अक्षरमा(१००) भन"
	got := runValues(t, "vm", src)
	if len(got) != 101 {
		t.Fatalf("got %d lines", len(got))
	}
	if got[0] != "शून्य" {
		t.Errorf("0: got %q", got[0])
	}
	for n := 1; n <= 99; n++ {
		if got[n] != ref[n] {
			t.Errorf("%d: module says %q, the published list says %q", n, got[n], ref[n])
		}
	}
	if got[100] != "एक सय" { // the list writes just "सय"; in a number, "एक सय"
		t.Errorf("100: got %q", got[100])
	}
}

// Thousands of numbers, compared with the independent Go version, on both engines.
func TestNepaliWordsAndCommasMatchGo(t *testing.T) {
	table := referenceWords(t)
	var nums []int64
	for n := int64(0); n <= 1100; n++ {
		nums = append(nums, n)
	}
	for _, p := range []int64{1_000, 100_000, 10_000_000, 1_000_000_000, 100_000_000_000, 10_000_000_000_000} {
		nums = append(nums, p-1, p, p+1, 99*p, 99*p+99, -p)
	}
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 1500; i++ {
		nums = append(nums, r.Int63n(100_000_000_000_000))
	}
	var b strings.Builder
	b.WriteString("न = \"नेपाली\" ल्याउ\nसूची = [")
	for i, n := range nums {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(strconv.FormatInt(n, 10))
	}
	b.WriteString("]\nसूची मा हरेक x\n  न.अक्षरमा(x) भन\n  न.अल्पविराम(x) भन\nसकियो")
	for _, engine := range []string{"vm", "eval"} {
		got := runValues(t, engine, b.String())
		if len(got) != 2*len(nums) {
			t.Fatalf("%s: got %d lines, want %d", engine, len(got), 2*len(nums))
		}
		bad := 0
		for i, n := range nums {
			if w := goWords(n, table); got[2*i] != w {
				bad++
				if bad < 5 {
					t.Errorf("%s अक्षरमा(%d) = %q, want %q", engine, n, got[2*i], w)
				}
			}
			if c := goCommas(n); got[2*i+1] != c {
				bad++
				if bad < 5 {
					t.Errorf("%s अल्पविराम(%d) = %q, want %q", engine, n, got[2*i+1], c)
				}
			}
		}
		if bad > 0 {
			t.Errorf("%s: %d mismatches out of %d", engine, bad, 2*len(nums))
		}
	}
}

// Money, decimals and errors: both engines print the same.
var nepaliPrograms = []string{
	"न = \"नेपाली\" ल्याउ\n[न.रुपैयाँ(१२३४५६७.५), न.रुपैयाँ(५), न.रुपैयाँ(०), न.रुपैयाँ(०.०५), न.रुपैयाँ(९९.९९९), न.रुपैयाँ(-१२३४.५)]",
	"न = \"नेपाली\" ल्याउ\n[न.रकम_अक्षरमा(१२३.५), न.रकम_अक्षरमा(१००), न.रकम_अक्षरमा(०.५०), न.रकम_अक्षरमा(०), न.रकम_अक्षरमा(१२३४५६७.८९)]",
	"न = \"नेपाली\" ल्याउ\n[न.अल्पविराम(१२३४५.७५), न.अल्पविराम(-१२३४५.७५), न.अल्पविराम(०.५), न.अल्पविराम(१२३)]",
	"न = \"नेपाली\" ल्याउ\n[न.रोमन(\"namaste\"), न.रोमन(\"nepaal\"), न.रोमन(\"\")]",
	"न = \"नेपाली\" ल्याउ\nन.अक्षरमा(१.५)",
	"न = \"नेपाली\" ल्याउ\nन.अक्षरमा(\"क\")",
	"न = \"नेपाली\" ल्याउ\nन.रकम_अक्षरमा(-५)",
	"न = \"नेपाली\" ल्याउ\nन.रुपैयाँ(\"सय\")",
	"न = \"नेपाली\" ल्याउ\nन.अल्पविराम([१])",
	"न = \"नेपाली\" ल्याउ\nन.रोमन(५)",
	"न = \"नेपाली\" ल्याउ\nन.साँचाहरू()",
}

func TestNepaliAgrees(t *testing.T) {
	for _, src := range nepaliPrograms {
		same(t, strings.ReplaceAll(src, "\n", "⏎"), src)
	}
}
