package engine

import (
	"ratna/internal/core"
	"ratna/internal/lexer"
	"ratna/internal/object"
	"ratna/internal/parser"
	"ratna/stdlib"
	"sort"
	"strings"
	"testing"
)

// Every library module parses, loads on both engines, exports the same
// names on both, and never exports a builtin's name (that would hide the
// builtin for anyone who uses the module's names).
func TestLibraryModules(t *testing.T) {
	names := LibraryNames()
	if len(names) == 0 {
		t.Fatal("no library modules")
	}
	for name, file := range stdlib.Modules {
		src, ok := stdlib.Source(name)
		if !ok {
			t.Errorf("%s: file %s is not embedded", name, file)
			continue
		}
		p := parser.New(lexer.New(src))
		p.ParseProgram()
		if len(p.Errors()) > 0 {
			t.Errorf("%s (%s) does not parse: %v", name, file, p.Errors())
		}
	}
	for _, name := range names {
		keys := map[string]string{}
		for _, eng := range []string{"eval", "vm"} {
			e, _ := New(eng)
			l := e.(interface{ loaderForTest() *loader }).loaderForTest()
			got := l.Import(1, nil, name)
			h, ok := got.(*object.Hash)
			if !ok {
				t.Fatalf("%s on %s: %s", name, eng, got.Inspect())
			}
			var ks []string
			for _, k := range h.Order {
				key := h.Pairs[k].Key.(*object.String).Value
				ks = append(ks, key)
				if _, clash := core.Builtins[key]; clash {
					t.Errorf("%s exports %q, which is a builtin's name", name, key)
				}
				if strings.HasPrefix(key, "_") {
					t.Errorf("%s exports private name %q", name, key)
				}
			}
			keys[eng] = strings.Join(ks, ",")
		}
		if keys["eval"] != keys["vm"] {
			t.Errorf("%s: engines export different names:\neval: %s\nvm:   %s", name, keys["eval"], keys["vm"])
		}
	}
	if !sort.StringsAreSorted(names) {
		t.Errorf("LibraryNames not sorted: %v", names)
	}
}

// गणित: every function, with normal use and its errors, on both engines.
var ganitPrograms = []string{
	"ग = \"गणित\" ल्याउ\n[ग.वर्गमूल(८१), ग.वर्गमूल(२), ग.वर्गमूल(०)]",
	"ग = \"गणित\" ल्याउ\nग.वर्गमूल(-१)",
	"ग = \"गणित\" ल्याउ\nग.वर्गमूल(\"x\")",
	"ग = \"गणित\" ल्याउ\nग.वर्गमूल()",
	"ग = \"गणित\" ल्याउ\n[ग.घात(२, १०), ग.घात(२, ०), ग.घात(-३, ३), ग.घात(२, -१), ग.घात(२.०, ३), ग.घात(९, ०.५)]",
	"ग = \"गणित\" ल्याउ\nग.घात(\"क\", २)",
	"ग = \"गणित\" ल्याउ\n[ग.तल(३.७), ग.तल(-३.५), ग.तल(५), ग.माथि(३.२), ग.माथि(-३.५ + ०), ग.माथि(७)]",
	"ग = \"गणित\" ल्याउ\n[ग.ज्या(०), ग.कोज्या(०), ग.ज्या(ग.पाइ / २)]",
	"ग = \"गणित\" ल्याउ\n[ग.लघुगणक(१), ग.लघुगणक(१००, १०), ग.लघुगणक(८, २)]",
	"ग = \"गणित\" ल्याउ\nग.लघुगणक(०)",
	"ग = \"गणित\" ल्याउ\nग.लघुगणक(८, १)",
	"ग = \"गणित\" ल्याउ\nग.लघुगणक(१, २, ३)",
	"ग = \"गणित\" ल्याउ\n[ग.निरपेक्ष(-५), ग.निरपेक्ष(२.५), ग.निरपेक्ष(-२.५), ग.निरपेक्ष(०)]",
	"ग = \"गणित\" ल्याउ\nग.निरपेक्ष(\"क\")",
	"ग = \"गणित\" ल्याउ\n[ग.म_स(४८, १८), ग.म_स(-१२, ८), ग.म_स(७, ०), ग.ल_स(४, ६), ग.ल_स(०, ५)]",
	"ग = \"गणित\" ल्याउ\n[ग.क्रमगुणन(०), ग.क्रमगुणन(१), ग.क्रमगुणन(५), ग.क्रमगुणन(१०)]",
	"ग = \"गणित\" ल्याउ\nग.क्रमगुणन(-१)",
	"ग = \"गणित\" ल्याउ\nग.पाइ",
	"ग = \"गणित\" ल्याउ\nग.पाइ = ३\nफेरि = \"गणित\" ल्याउ\nफेरि.पाइ",
	"ग = \"गणित\" ल्याउ\nवर्गमूल = ग.वर्गमूल\nवर्गमूल(१६)",
	"ज = \"./testdata/मोड्युल/ज्यामिति.ra\" ल्याउ\nज.कर्ण(३, ४)",
	"\"छैन\" ल्याउ",
	// library errors point at the caller's line, also from inside a user module
	"ज = \"./testdata/मोड्युल/ज्यामिति.ra\" ल्याउ\nज.गलत_निरपेक्ष()",
	"ज = \"./testdata/मोड्युल/ज्यामिति.ra\" ल्याउ\nज.कर्ण(\"क\", ४)",
	// after a library error, later errors are normal again
	"ग = \"गणित\" ल्याउ\nग.निरपेक्ष(-१)\nx = १ / ०",
}

func TestGanitAgrees(t *testing.T) {
	for _, src := range ganitPrograms {
		same(t, strings.ReplaceAll(src, "\n", "⏎"), src)
	}
}
