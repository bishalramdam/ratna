package core

import (
	"math"
	"ratna/internal/object"
)

// गणित (math): the parts written in Go. The rest of the module is written
// in रत्न, in stdlib/गणित.ra.
//
//	गणित = "गणित" ल्याउ
//	गणित.वर्गमूल(८१) भन      # ९.०
func init() {
	const m = "गणित"

	// number checks a value is a संख्या or दशमलव and gives it as a float.
	number := func(line int, name string, o object.Object) (float64, *object.Error) {
		f, ok := ToFloat(o)
		if !ok {
			return 0, typeError(line, name, o)
		}
		return f, nil
	}
	// oneNumber is the common shape: one number in, one number out.
	oneNumber := func(name string, f func(line int, x float64) object.Object) {
		addNative(m, name, func(c object.Caller, line int, args ...object.Object) object.Object {
			if err := want(line, name, args, 1); err != nil {
				return err
			}
			x, err := number(line, name, args[0])
			if err != nil {
				return err
			}
			return f(line, x)
		})
	}

	addNativeValue(m, "पाइ", &object.Float{Value: math.Pi})

	// वर्गमूल — square root (Ruby: Math.sqrt)
	oneNumber("वर्गमूल", func(line int, x float64) object.Object {
		if x < 0 {
			return NewError(line, "ऋणात्मक संख्याको वर्गमूल हुँदैन")
		}
		return &object.Float{Value: math.Sqrt(x)}
	})

	// घात(x, n) — x to the power n. Whole numbers stay whole: घात(२, १०) is १०२४.
	addNative(m, "घात", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "घात", args, 2); err != nil {
			return err
		}
		b, bInt := args[0].(*object.Integer)
		e, eInt := args[1].(*object.Integer)
		if bInt && eInt && e.Value >= 0 {
			result, base := int64(1), b.Value
			for n := e.Value; n > 0; n >>= 1 { // multiply by squaring
				if n&1 == 1 {
					result *= base
				}
				base *= base
			}
			return &object.Integer{Value: result}
		}
		x, err := number(line, "घात", args[0])
		if err != nil {
			return err
		}
		y, err := number(line, "घात", args[1])
		if err != nil {
			return err
		}
		return &object.Float{Value: math.Pow(x, y)}
	})

	// तल / माथि — round down / up to a whole number (Ruby: floor / ceil)
	oneNumber("तल", func(line int, x float64) object.Object {
		return &object.Integer{Value: int64(math.Floor(x))}
	})
	oneNumber("माथि", func(line int, x float64) object.Object {
		return &object.Integer{Value: int64(math.Ceil(x))}
	})

	// ज्या / कोज्या — sine / cosine, of an angle in radians
	oneNumber("ज्या", func(line int, x float64) object.Object { return &object.Float{Value: math.Sin(x)} })
	oneNumber("कोज्या", func(line int, x float64) object.Object { return &object.Float{Value: math.Cos(x)} })

	// लघुगणक(x) — natural log; लघुगणक(x, आधार) — log in that base
	addNative(m, "लघुगणक", func(c object.Caller, line int, args ...object.Object) object.Object {
		if len(args) < 1 || len(args) > 2 {
			return NewError(line, "लघुगणक(संख्या) वा लघुगणक(संख्या, आधार) लेख्नुस्")
		}
		x, err := number(line, "लघुगणक", args[0])
		if err != nil {
			return err
		}
		if x <= 0 {
			return NewError(line, "लघुगणक शून्यभन्दा ठूलो संख्याको मात्र हुन्छ")
		}
		if len(args) == 1 {
			return &object.Float{Value: math.Log(x)}
		}
		base, err := number(line, "लघुगणक", args[1])
		if err != nil {
			return err
		}
		if base <= 0 || base == 1 {
			return NewError(line, "लघुगणकको आधार शून्यभन्दा ठूलो र १ बाहेकको हुनुपर्छ")
		}
		return &object.Float{Value: math.Log(x) / math.Log(base)}
	})
}
