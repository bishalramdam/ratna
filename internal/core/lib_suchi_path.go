package core

import (
	"ratna/internal/nepali"
	"ratna/internal/object"
	"sort"
	"strings"
)

// The Go parts of two library modules:
//
//	सूची (lists): क्रमले, खण्ड         (the rest is in stdlib/suchi.ra)
//	पाठ  (text):  काट, खोज, साट, ...   (the rest is in stdlib/path.ra)
//
// Text positions count letters (अक्षर), like पाठ[i] does: in "नमस्ते" the
// letters are न, म, स्ते.
func init() {
	// ── सूची ──

	// क्रमले(सूची, काम) — a sorted copy, ordered by काम(item). Stable: items
	// with the same key keep their order. (Ruby: sort_by)
	addNative("सूची", "क्रमले", func(c object.Caller, line int, args ...object.Object) object.Object {
		arr, fn, err := listAndFunction(line, "क्रमले", args)
		if err != nil {
			return err
		}
		keys := make([]object.Object, len(arr.Elements))
		allNumbers, allText := true, true
		for i, e := range arr.Elements {
			k := c.Call(line, fn, []object.Object{e})
			if IsError(k) {
				return k
			}
			keys[i] = k
			_, num := ToFloat(k)
			_, text := k.(*object.String)
			allNumbers, allText = allNumbers && num, allText && text
		}
		if len(keys) > 1 && !allNumbers && !allText {
			return NewError(line, "क्रमले: कामले सबै संख्या वा सबै शब्द दिनुपर्छ")
		}
		order := make([]int, len(keys))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool {
			ka, kb := keys[order[a]], keys[order[b]]
			if allNumbers {
				fa, _ := ToFloat(ka)
				fb, _ := ToFloat(kb)
				return fa < fb
			}
			return ka.(*object.String).Value < kb.(*object.String).Value
		})
		out := make([]object.Object, len(order))
		for i, j := range order {
			out[i] = arr.Elements[j]
		}
		return &object.Array{Elements: out}
	})

	// खण्ड(सूची, सुरु) / खण्ड(सूची, सुरु, अन्त्य) — the items from सुरु up to
	// (not including) अन्त्य. Negative positions count from the end, like
	// सूची[-१]. (Ruby: list[a...b])
	addNative("सूची", "खण्ड", func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) < 2 || len(args) > 3 {
			return NewError(line, "खण्ड(सूची, सुरु) वा खण्ड(सूची, सुरु, अन्त्य) लेख्नुस्")
		}
		arr, ok := args[0].(*object.Array)
		if !ok {
			return typeError(line, "खण्ड", args[0])
		}
		from, to, err := sliceBounds(line, len(arr.Elements), args[1:])
		if err != nil {
			return err
		}
		return &object.Array{Elements: append([]object.Object{}, arr.Elements[from:to]...)}
	})

	// ── पाठ ──

	text := func(line int, name string, o object.Object) (string, *object.Error) {
		s, ok := o.(*object.String)
		if !ok {
			return "", typeError(line, name, o)
		}
		return s.Value, nil
	}
	// twoTexts is the shape (पाठ, भाग) → result.
	twoTexts := func(name string, f func(line int, s, part string) object.Object) {
		addNative("पाठ", name, func(c object.Caller, line int, args ...object.Object) object.Object {
			if err := want(line, name, args, 2); err != nil {
				return err
			}
			s, err := text(line, name, args[0])
			if err != nil {
				return err
			}
			part, err := text(line, name, args[1])
			if err != nil {
				return err
			}
			return f(line, s, part)
		})
	}
	oneText := func(name string, f func(s string) object.Object) {
		addNative("पाठ", name, func(c object.Caller, line int, args ...object.Object) object.Object {
			if err := want(line, name, args, 1); err != nil {
				return err
			}
			s, err := text(line, name, args[0])
			if err != nil {
				return err
			}
			return f(s)
		})
	}

	// काट — remove spaces and new lines at both ends (Ruby: strip)
	oneText("काट", func(s string) object.Object { return &object.String{Value: strings.TrimSpace(s)} })

	// खोज(पाठ, भाग) — the letter position where भाग starts, or खाली
	// (Ruby: index). खोज("नमस्ते", "स्ते") is २.
	twoTexts("खोज", func(line int, s, part string) object.Object {
		pos := 0
		for i, letter := range nepali.Aksharas(s) {
			if strings.HasPrefix(s[pos:], part) {
				return &object.Integer{Value: int64(i)}
			}
			pos += len(letter)
		}
		if part == "" {
			return &object.Integer{Value: int64(len(nepali.Aksharas(s)))}
		}
		return NIL
	})

	// साट(पाठ, पुरानो, नयाँ) — replace every पुरानो with नयाँ (Ruby: gsub)
	addNative("पाठ", "साट", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "साट", args, 3); err != nil {
			return err
		}
		var parts [3]string
		for i := range parts {
			s, err := text(line, "साट", args[i])
			if err != nil {
				return err
			}
			parts[i] = s
		}
		if parts[1] == "" {
			return NewError(line, "साट: खोज्ने शब्द खाली हुन मिल्दैन")
		}
		return &object.String{Value: strings.ReplaceAll(parts[0], parts[1], parts[2])}
	})

	// सुरु? / अन्त्य? — does the text start / end with भाग? (Ruby: start_with?)
	twoTexts("सुरु?", func(line int, s, part string) object.Object { return Bool(strings.HasPrefix(s, part)) })
	twoTexts("अन्त्य?", func(line int, s, part string) object.Object { return Bool(strings.HasSuffix(s, part)) })

	// गन(पाठ, भाग) — how many times भाग appears, not overlapping (Ruby: scan.count)
	twoTexts("गन", func(line int, s, part string) object.Object {
		if part == "" {
			return NewError(line, "गन: खोज्ने शब्द खाली हुन मिल्दैन")
		}
		return &object.Integer{Value: int64(strings.Count(s, part))}
	})

	// अक्षरहरू — the letters: अक्षरहरू("नमस्ते") is ["न", "म", "स्ते"] (Ruby: chars)
	oneText("अक्षरहरू", func(s string) object.Object {
		letters := nepali.Aksharas(s)
		out := make([]object.Object, len(letters))
		for i, l := range letters {
			out[i] = &object.String{Value: l}
		}
		return &object.Array{Elements: out}
	})

	// ठूलो_अक्षर / सानो_अक्षर — English letters to upper / lower case
	oneText("ठूलो_अक्षर", func(s string) object.Object { return &object.String{Value: strings.ToUpper(s)} })
	oneText("सानो_अक्षर", func(s string) object.Object { return &object.String{Value: strings.ToLower(s)} })

	// खण्ड(पाठ, सुरु) / खण्ड(पाठ, सुरु, अन्त्य) — part of the text, by letters
	addNative("पाठ", "खण्ड", func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) < 2 || len(args) > 3 {
			return NewError(line, "खण्ड(पाठ, सुरु) वा खण्ड(पाठ, सुरु, अन्त्य) लेख्नुस्")
		}
		s, err := text(line, "खण्ड", args[0])
		if err != nil {
			return err
		}
		letters := nepali.Aksharas(s)
		from, to, err := sliceBounds(line, len(letters), args[1:])
		if err != nil {
			return err
		}
		return &object.String{Value: strings.Join(letters[from:to], "")}
	})
}

// sliceBounds turns (सुरु[, अन्त्य]) into a safe range of [0, n]. Negative
// positions count from the end; positions past either end are clamped.
func sliceBounds(line int, n int, args []object.Object) (int, int, *object.Error) {
	pos := []int{0, n}
	for i, a := range args {
		v, ok := a.(*object.Integer)
		if !ok {
			return 0, 0, NewError(line, "खण्डको स्थान संख्या हुनुपर्छ, %s होइन", a.Type())
		}
		p := int(v.Value)
		if p < 0 {
			p += n
		}
		pos[i] = min(max(p, 0), n)
	}
	if pos[1] < pos[0] {
		pos[1] = pos[0]
	}
	return pos[0], pos[1], nil
}
