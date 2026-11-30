package core

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"ratna/internal/nepali"
	"ratna/internal/object"
	"slices"
	"strconv"
	"strings"
)

// Builtins maps each builtin's name to it. BuiltinList has the same
// builtins in a fixed order: the bytecode refers to a builtin by its position.
var (
	Builtins    map[string]*object.Builtin
	BuiltinList []*object.Builtin
)

func init() {
	Builtins = map[string]*object.Builtin{}
	add := func(name string, fn object.BuiltinFunction) {
		b := &object.Builtin{Name: name, Fn: fn}
		Builtins[name] = b
		BuiltinList = append(BuiltinList, b)
	}

	// भन — say / print (Ruby: puts).  "नमस्ते" भन
	add("भन", func(c object.Caller, line int, args ...object.Object) object.Object {
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = object.Display(a)
		}
		fmt.Fprintln(Out, strings.Join(parts, " "))
		return NIL
	})

	// सोध — ask (Ruby: gets)
	add("सोध", func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) > 0 {
			fmt.Fprint(Out, object.Display(args[0]))
		}
		text, err := In.ReadString('\n')
		if err != nil && text == "" {
			return NIL
		}
		return &object.String{Value: strings.TrimRight(text, "\r\n")}
	})

	// लम्बाइ — length. For text it counts letters (अक्षर), not code points.
	add("लम्बाइ", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "लम्बाइ", args, 1); err != nil {
			return err
		}
		switch v := args[0].(type) {
		case *object.String:
			return integer(len(nepali.Aksharas(v.Value)))
		case *object.Array:
			return integer(len(v.Elements))
		case *object.Hash:
			return integer(len(v.Order))
		}
		return typeError(line, "लम्बाइ", args[0])
	})

	// थप — add to the end of a list (changes the list)
	add("थप", func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) < 2 {
			return NewError(line, "थप(सूची, मान) लेख्नुस्")
		}
		arr, ok := args[0].(*object.Array)
		if !ok {
			return typeError(line, "थप", args[0])
		}
		arr.Elements = append(arr.Elements, args[1:]...)
		return arr
	})

	// हटाउ — remove and return the last item
	add("हटाउ", func(c object.Caller, line int, args ...object.Object) object.Object {
		arr, err := arrayArg(line, "हटाउ", args)
		if err != nil {
			return err
		}
		if len(arr.Elements) == 0 {
			return NIL
		}
		last := arr.Elements[len(arr.Elements)-1]
		arr.Elements = arr.Elements[:len(arr.Elements)-1]
		return last
	})

	add("पहिलो", func(c object.Caller, line int, args ...object.Object) object.Object {
		return firstOrLast(line, "पहिलो", args, 0)
	})
	add("अन्तिम", func(c object.Caller, line int, args ...object.Object) object.Object {
		return firstOrLast(line, "अन्तिम", args, -1)
	})

	// उल्टो — reverse (text is reversed by letters, so "नमस्ते" stays readable)
	add("उल्टो", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "उल्टो", args, 1); err != nil {
			return err
		}
		switch v := args[0].(type) {
		case *object.Array:
			out := slices.Clone(v.Elements)
			slices.Reverse(out)
			return &object.Array{Elements: out}
		case *object.String:
			letters := nepali.Aksharas(v.Value)
			slices.Reverse(letters)
			return &object.String{Value: strings.Join(letters, "")}
		}
		return typeError(line, "उल्टो", args[0])
	})

	// मिलाउ — sorted copy ("put in order")
	add("मिलाउ", func(c object.Caller, line int, args ...object.Object) object.Object {
		arr, err := arrayArg(line, "मिलाउ", args)
		if err != nil {
			return err
		}
		out := slices.Clone(arr.Elements)
		var bad object.Object
		slices.SortStableFunc(out, func(a, b object.Object) int {
			if af, ok := ToFloat(a); ok {
				if bf, ok := ToFloat(b); ok {
					switch {
					case af < bf:
						return -1
					case af > bf:
						return 1
					}
					return 0
				}
			}
			as, aok := a.(*object.String)
			bs, bok := b.(*object.String)
			if aok && bok {
				return strings.Compare(as.Value, bs.Value)
			}
			bad = b
			return 0
		})
		if bad != nil {
			return NewError(line, "मिलाउ: सबै संख्या वा सबै शब्द हुनुपर्छ")
		}
		return &object.Array{Elements: out}
	})

	// जम्मा — sum (total)
	add("जम्मा", func(c object.Caller, line int, args ...object.Object) object.Object {
		arr, err := arrayArg(line, "जम्मा", args)
		if err != nil {
			return err
		}
		var total object.Object = integer(0)
		for _, e := range arr.Elements {
			if total = Infix(line, "+", total, e); IsError(total) {
				return NewError(line, "जम्मा: सूचीमा संख्या मात्र हुनुपर्छ")
			}
		}
		return total
	})

	// जोड — join into one text
	add("जोड", func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) < 1 || len(args) > 2 {
			return NewError(line, "जोड(सूची) वा जोड(सूची, \", \") लेख्नुस्")
		}
		arr, ok := args[0].(*object.Array)
		if !ok {
			return typeError(line, "जोड", args[0])
		}
		sep := ""
		if len(args) == 2 {
			sep = object.Display(args[1])
		}
		parts := make([]string, len(arr.Elements))
		for i, e := range arr.Elements {
			parts[i] = object.Display(e)
		}
		return &object.String{Value: strings.Join(parts, sep)}
	})

	// बदल — map: a new list with fn applied to each item ("change each")
	add("बदल", func(c object.Caller, line int, args ...object.Object) object.Object {
		arr, fn, err := listAndFunction(line, "बदल", args)
		if err != nil {
			return err
		}
		out := make([]object.Object, 0, len(arr.Elements))
		for _, e := range arr.Elements {
			v := c.Call(line, fn, []object.Object{e})
			if IsError(v) {
				return v
			}
			out = append(out, v)
		}
		return &object.Array{Elements: out}
	})

	// छान — filter: keep items where fn gives a true value
	add("छान", func(c object.Caller, line int, args ...object.Object) object.Object {
		arr, fn, err := listAndFunction(line, "छान", args)
		if err != nil {
			return err
		}
		out := []object.Object{}
		for _, e := range arr.Elements {
			v := c.Call(line, fn, []object.Object{e})
			if IsError(v) {
				return v
			}
			if object.Truthy(v) {
				out = append(out, e)
			}
		}
		return &object.Array{Elements: out}
	})

	// साँचाहरू — keys
	add("साँचाहरू", func(c object.Caller, line int, args ...object.Object) object.Object {
		h, err := hashArg(line, "साँचाहरू", args)
		if err != nil {
			return err
		}
		out := make([]object.Object, len(h.Order))
		for i, k := range h.Order {
			out[i] = h.Pairs[k].Key
		}
		return &object.Array{Elements: out}
	})

	add("मानहरू", func(c object.Caller, line int, args ...object.Object) object.Object {
		h, err := hashArg(line, "मानहरू", args)
		if err != nil {
			return err
		}
		out := make([]object.Object, len(h.Order))
		for i, k := range h.Order {
			out[i] = h.Pairs[k].Value
		}
		return &object.Array{Elements: out}
	})

	// छ? — "is it there?" (Ruby: include?)
	add("छ?", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "छ?", args, 2); err != nil {
			return err
		}
		switch v := args[0].(type) {
		case *object.Array:
			return Bool(slices.ContainsFunc(v.Elements, func(e object.Object) bool { return Equal(e, args[1]) }))
		case *object.Hash:
			_, found := v.Get(args[1])
			return Bool(found)
		case *object.String:
			return Bool(strings.Contains(v.Value, object.Display(args[1])))
		}
		return typeError(line, "छ?", args[0])
	})

	// किसिम — what kind of value: किसिम([]) is "सूची"
	add("किसिम", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "किसिम", args, 1); err != nil {
			return err
		}
		return &object.String{Value: args[0].Type()}
	})

	add("शब्द", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "शब्द", args, 1); err != nil {
			return err
		}
		return &object.String{Value: object.Display(args[0])}
	})

	// संख्या — to integer. Reads "४२" as well as "42".
	add("संख्या", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "संख्या", args, 1); err != nil {
			return err
		}
		switch v := args[0].(type) {
		case *object.Integer:
			return v
		case *object.Float:
			return &object.Integer{Value: int64(v.Value)}
		case *object.String:
			n, err := strconv.ParseInt(asciiDigits(strings.TrimSpace(v.Value)), 10, 64)
			if err != nil {
				return NewError(line, "\"%s\" लाई संख्यामा बदल्न सकिएन", v.Value)
			}
			return &object.Integer{Value: n}
		}
		return typeError(line, "संख्या", args[0])
	})

	add("दशमलव", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "दशमलव", args, 1); err != nil {
			return err
		}
		if f, ok := ToFloat(args[0]); ok {
			return &object.Float{Value: f}
		}
		if s, ok := args[0].(*object.String); ok {
			f, err := strconv.ParseFloat(asciiDigits(strings.TrimSpace(s.Value)), 64)
			if err != nil {
				return NewError(line, "\"%s\" लाई दशमलवमा बदल्न सकिएन", s.Value)
			}
			return &object.Float{Value: f}
		}
		return typeError(line, "दशमलव", args[0])
	})

	// टुक्रा — split text into a list. टुक्रा(text) splits on spaces.
	add("टुक्रा", func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) < 1 || len(args) > 2 {
			return NewError(line, "टुक्रा(शब्द) वा टुक्रा(शब्द, \",\") लेख्नुस्")
		}
		s, ok := args[0].(*object.String)
		if !ok {
			return typeError(line, "टुक्रा", args[0])
		}
		var parts []string
		if len(args) == 1 {
			parts = strings.Fields(s.Value)
		} else {
			parts = strings.Split(s.Value, object.Display(args[1]))
		}
		out := make([]object.Object, len(parts))
		for i, p := range parts {
			out[i] = &object.String{Value: p}
		}
		return &object.Array{Elements: out}
	})

	// गोलाइ — round. गोलाइ(२.७) is ३, गोलाइ(३.१४१५९, २) is ३.१४
	add("गोलाइ", func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) < 1 || len(args) > 2 {
			return NewError(line, "गोलाइ(संख्या) वा गोलाइ(संख्या, दशमलव_स्थान) लेख्नुस्")
		}
		x, ok := ToFloat(args[0])
		if !ok {
			return typeError(line, "गोलाइ", args[0])
		}
		if len(args) == 1 {
			return &object.Integer{Value: int64(math.Round(x))}
		}
		places, ok := args[1].(*object.Integer)
		if !ok || places.Value < 0 || places.Value > 15 {
			return NewError(line, "गोलाइ: दशमलव स्थान ० देखि १५ सम्मको संख्या हुनुपर्छ")
		}
		scale := math.Pow(10, float64(places.Value))
		return &object.Float{Value: math.Round(x*scale) / scale}
	})

	// ठूलो / सानो — the largest / smallest: ठूलो([३, ९, २]) or ठूलो(३, ९, २)
	add("ठूलो", func(c object.Caller, line int, args ...object.Object) object.Object {
		return extreme(line, "ठूलो", args, 1)
	})
	add("सानो", func(c object.Caller, line int, args ...object.Object) object.Object {
		return extreme(line, "सानो", args, -1)
	})

	// फाइल_पढ(बाटो) — read a whole file as text. Gives खाली if it can't.
	// With तर्कहरू and निस्क, this is enough to write रत्न in रत्न
	// (see selfhost/रत्न.ra).
	add("फाइल_पढ", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "फाइल_पढ", args, 1); err != nil {
			return err
		}
		path, ok := args[0].(*object.String)
		if !ok {
			return typeError(line, "फाइल_पढ", args[0])
		}
		data, err := os.ReadFile(path.Value)
		if err != nil {
			return NIL
		}
		return &object.String{Value: string(data)}
	})

	// तर्कहरू() — the words after the program's name on the command line:
	// "ratna कार्यक्रम.ra क ख" gives ["क", "ख"]
	add("तर्कहरू", func(c object.Caller, line int, args ...object.Object) object.Object {
		out := make([]object.Object, len(Args))
		for i, a := range Args {
			out[i] = &object.String{Value: a}
		}
		return &object.Array{Elements: out}
	})

	// निस्क(n) — stop the program now with exit code n (Ruby: exit)
	add("निस्क", func(c object.Caller, line int, args ...object.Object) object.Object {
		code := 0
		if len(args) > 0 {
			n, ok := args[0].(*object.Integer)
			if !ok {
				return typeError(line, "निस्क", args[0])
			}
			code = int(n.Value)
		}
		os.Exit(code)
		return NIL
	})

	// चिट्ठा(n) — a random number from ० to n-1 ("draw a lottery")
	add("चिट्ठा", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "चिट्ठा", args, 1); err != nil {
			return err
		}
		n, ok := args[0].(*object.Integer)
		if !ok || n.Value <= 0 {
			return NewError(line, "चिट्ठा(n) मा n शून्यभन्दा ठूलो संख्या हुनुपर्छ")
		}
		return &object.Integer{Value: rand.Int64N(n.Value)}
	})

	// सर्भर, सुरक्षित (server.go). Keep new builtins at the end: the
	// bytecode refers to a builtin by its position in BuiltinList.
	addServerBuiltins(add)

	// ल्याउ — bring in a module: गणित = "गणित" ल्याउ,  स = "./सहायक.ra" ल्याउ
	// It must stay LAST: the bytecode refers to builtins by position.
	add("ल्याउ", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "ल्याउ", args, 1); err != nil {
			return err
		}
		s, ok := args[0].(*object.String)
		if !ok {
			return typeError(line, "ल्याउ", args[0])
		}
		return c.Import(line, s.Value)
	})
}

// ─── small helpers for builtins ─────────────────────────────────────────────

func integer(n int) *object.Integer { return &object.Integer{Value: int64(n)} }

func want(line int, name string, args []object.Object, n int) *object.Error {
	if len(args) != n {
		return NewError(line, "%s लाई %s वटा मान चाहिन्छ, तर %s वटा दिइयो",
			name, Num(int64(n)), Num(int64(len(args))))
	}
	return nil
}

func typeError(line int, name string, got object.Object) *object.Error {
	return NewError(line, "%s मा %s दिन मिल्दैन", name, got.Type())
}

func arrayArg(line int, name string, args []object.Object) (*object.Array, *object.Error) {
	if err := want(line, name, args, 1); err != nil {
		return nil, err
	}
	arr, ok := args[0].(*object.Array)
	if !ok {
		return nil, typeError(line, name, args[0])
	}
	return arr, nil
}

func hashArg(line int, name string, args []object.Object) (*object.Hash, *object.Error) {
	if err := want(line, name, args, 1); err != nil {
		return nil, err
	}
	h, ok := args[0].(*object.Hash)
	if !ok {
		return nil, typeError(line, name, args[0])
	}
	return h, nil
}

func listAndFunction(line int, name string, args []object.Object) (*object.Array, object.Object, *object.Error) {
	if err := want(line, name, args, 2); err != nil {
		return nil, nil, err
	}
	arr, ok := args[0].(*object.Array)
	if !ok {
		return nil, nil, typeError(line, name, args[0])
	}
	switch args[1].(type) {
	case *object.Function, *object.Closure, *object.Builtin:
		return arr, args[1], nil
	}
	return nil, nil, NewError(line, "%s को दोस्रो मान काम हुनुपर्छ, %s होइन", name, args[1].Type())
}

func firstOrLast(line int, name string, args []object.Object, pos int64) object.Object {
	if err := want(line, name, args, 1); err != nil {
		return err
	}
	switch v := args[0].(type) {
	case *object.Array:
		return ElementAt(v.Elements, pos)
	case *object.String:
		return Index(line, v, &object.Integer{Value: pos})
	}
	return typeError(line, name, args[0])
}

// extreme finds the largest (want = 1) or smallest (want = -1) item.
func extreme(line int, name string, args []object.Object, want int) object.Object {
	items := args
	if len(args) == 1 {
		arr, ok := args[0].(*object.Array)
		if !ok {
			return typeError(line, name, args[0])
		}
		items = arr.Elements
	}
	if len(items) == 0 {
		return NIL
	}
	best := items[0]
	for _, it := range items[1:] {
		cmp := Infix(line, ">", it, best)
		if want < 0 {
			cmp = Infix(line, "<", it, best)
		}
		if IsError(cmp) {
			return NewError(line, "%s: सबै संख्या वा सबै शब्द हुनुपर्छ", name)
		}
		if object.Truthy(cmp) {
			best = it
		}
	}
	return best
}

func asciiDigits(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r >= '०' && r <= '९' {
			r = '0' + (r - '०')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}
