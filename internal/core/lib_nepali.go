package core

import (
	"ratna/internal/nepali"
	"ratna/internal/object"
)

// नेपाली: the part written in Go. The rest (numbers in words, रुपैयाँ ...)
// is written in रत्न, in stdlib/nepali.ra.
func init() {
	// रोमन — English letters to Nepali, the same rules as "ratna -roman" and
	// the GoLand plugin: रोमन("namaste") is "नमस्ते"
	addNative("नेपाली", "रोमन", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "रोमन", args, 1); err != nil {
			return err
		}
		s, ok := args[0].(*object.String)
		if !ok {
			return typeError(line, "रोमन", args[0])
		}
		return &object.String{Value: nepali.FromRoman(s.Value)}
	})
}
