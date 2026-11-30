// Package stdlib holds the parts of रत्न's standard library that are written
// in रत्न. They are built into the ratna binary (go:embed), so there are no
// extra files to install.
//
//	गणित = "गणित" ल्याउ      →  stdlib/ganit.ra  (+ the Go part in internal/core/lib_ganit.go)
//
// The files have romanized names because go:embed refuses names with
// Devanagari vowel signs ("cannot embed file गणित.ra: invalid name").
// Modules maps the name you write in ल्याउ to the file.
package stdlib

import "embed"

//go:embed *.ra
var Files embed.FS

// Modules maps a library module's name to its file in Files.
var Modules = map[string]string{
	"गणित":   "ganit.ra",
	"नेपाली": "nepali.ra",
	"सूची":   "suchi.ra",
	"पाठ":    "path.ra",
}

// Source returns a library module's रत्न source.
func Source(name string) (string, bool) {
	file, ok := Modules[name]
	if !ok {
		return "", false
	}
	b, err := Files.ReadFile(file)
	if err != nil {
		return "", false
	}
	return string(b), true
}
