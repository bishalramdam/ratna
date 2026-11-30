# Plan: modules and a standard library for रत्न

Status: **in progress**. Decisions were made on 2026-11-30, following Ruby's way.

## Decisions

| # | Question | Decision | Ruby equivalent |
|---|---|---|---|
| 1 | How to import | **Namespace**: `गणित = "गणित" ल्याउ`, then `गणित.वर्गमूल(८१)` | `require "json"`, then `JSON.parse` |
| 2 | When a library function fails | **Stop with a Nepali error**, like builtins. Try/catch (`प्रयास … समात … सकियो`) may come later | the default `raise` |
| 3 | Does `selfhost/रत्न.ra` support `ल्याउ`? | **Not now** | — |
| 4 | First modules | **`गणित`** (small, proves the mechanism), then **`नेपाली`** numbers and money, then `सूची`/`पाठ`, then the B.S. calendar once its data is verified | `Math` is core |

## Baseline before any change (Phase 0)

`go test ./internal/vm ./internal/evaluator -bench=Fib20 -count=5`:

- VM: 0.684–0.699 ms
- evaluator: 3.37–3.60 ms
- `bench/loop/loop.ra` on the VM: 0.11 s

Every phase must stay within about 5% of these numbers.

## Phases

Each phase keeps `go test ./...` green and both engines agreeing (`internal/engine/engine_test.go`).

| Phase | Work | Main files |
|---|---|---|
| 0 ✅ | Record the baseline (above) | — |
| 1 ✅ | `ग.f(x)`: if a शब्दकोश's key `f` holds a function, call it with `(x)`; otherwise the old meaning `f(ग, x)`. Example: `examples/शब्दकोशमा_काम.ra` | `core.IsCallable`, `internal/evaluator/evaluator.go`, `internal/vm/vm.go` (`OpMethod`), `selfhost/रत्न.ra` |
| 2 ✅ | Verb-last after `=`: `x = "क" लम्बाइ` means `x = लम्बाइ("क")` | `internal/parser/parser.go`, the selfhost parser |
| 3 ✅ | VM: each module gets its own constants and globals, via `object.Module`; closures carry `Mod`. The VM keeps the running module's slices in fields, swapped only when the module changes, so the speed cost is +2.4% (median VM Fib20 0.704 ms). Test: `TestReplStateAgrees` | `internal/object/module.go`, `internal/object/compiled.go`, `internal/vm/vm.go` |
| 4 ✅ | `ल्याउ` for your own files: cached, cycle error, `_` names private, paths relative to the importing file. 15 agreement tests (`TestModulesAgree`, test modules in `internal/engine/testdata/मोड्युल/`); example `examples/मोड्युल/`. Speed: VM Fib20 median 0.706 ms (+2.6%) | `internal/core/builtins.go`, `internal/engine/module.go`, `evaluator`, `vm`, `main.go` |
| 5 ✅ | File names in errors: "गल्ती.ra लाइन २: …". `core.File` is set by the VM in `useModule` (only on a module switch) and by the evaluator in `apply`/`evalProgram`, after the arity and depth checks, so the caller's mistakes name the caller. Speed: VM +2.6% (0.706 ms); evaluator +5% (3.58 ms; a conditional `defer` in `apply` had made it +10%, so the evaluator saves and restores by hand) | `internal/core/core.go`, `vm`, `evaluator` |
| 6 ✅ | Stdlib infrastructure + the first module, `गणित`. `stdlib/*.ra` is embedded with go:embed, with **romanized file names** (`ganit.ra`) because go:embed rejects Devanagari vowel signs; `stdlib.Modules` maps names to files. Go part: `internal/core/native.go` (`addNative`) + `internal/core/lib_ganit.go`. `_त्रुटि(सन्देश)` lets library रत्न code raise an error. Library code is "transparent" in errors (`core.EnterLibrary`/`InLibrary`): an error points at the caller's line. Tests: `TestLibraryModules`, `TestGanitAgrees` (25 programs). Speed: VM +3% | `stdlib/`, `internal/core/native.go`, `internal/core/lib_ganit.go`, `internal/engine/module.go` |
| 7 ✅ | `नेपाली`: `अक्षरमा`, `रकम_अक्षरमा`, `अल्पविराम`, `रुपैयाँ` (रत्न, `stdlib/nepali.ra`) and `रोमन` (Go). Word table generated from `internal/engine/testdata/nepali_numbers.tsv` (onlinecalculatornepal.com, matched my list on 95/99; checked against Wikipedia's partial table). Spellings confirmed by the user: ५४ चौवन्न, ८० अस्सी, ४९ उनन्चास, १० दश. Tests: table vs reference, ~5,400 comparisons with an independent Go implementation on both engines, a mutation check | `stdlib/nepali.ra`, `internal/core/lib_nepali.go`, `internal/engine/nepali_test.go` |
| 8 ✅ | `सूची` (भेट, कुनै?, सबै?, गन, अनुपम, समूह, जोडी in रत्न; क्रमले, खण्ड in Go) and `पाठ` (Go: काट, खोज, साट, सुरु?, अन्त्य?, गन, अक्षरहरू, ठूलो_अक्षर, सानो_अक्षर, खण्ड; रत्न: बायाँ_भर, दायाँ_भर). First library code that calls user functions back: errors in the callback point at the callback's own line (tested). Tests: `TestSuchiPathAgree` (31 programs). Example `examples/मोड्युल/नतिजा.ra` | `stdlib/suchi.ra`, `stdlib/path.ra`, `internal/core/lib_suchi_path.go` |
| 9+ | The B.S. calendar (verified data only), then P2 (`फाइल`, `समय`, `जेसन`, `वेब`), then P3 (`परीक्षण`, `अनियमित`) | `stdlib/<name>.ra`, `internal/core/lib_<name>.go` |

## Facts the design depends on (checked in the code)

- Verb-last calls are only built at statement level (`finishStatement`), so `x = "क" लम्बाइ` fails to parse today. Phase 2 fixes this.
- `x.f(a)` with parentheses never reads the key `f` today (`evalMethodCall`; `OpMethod`). No example or selfhost code calls a dict function with a dot, so Phase 1 is safe.
- VM globals and constants are VM-wide today. Phase 3 moves them into `object.Module`.
- Builtin indices are one byte (at most about 255). Library functions must not be added as builtins. Only `ल्याउ` is.
- `पाठ` functions must use अक्षर (letter) positions, to match `पाठ[i]`.

## Modules (first ones)

**गणित** (math): `वर्गमूल` sqrt, `घात` pow, `निरपेक्ष` abs, `पाइ` π, `तल`/`माथि` floor/ceil, `ज्या`/`कोज्या` sin/cos, `लघुगणक` log.

**नेपाली**:
- `अक्षरमा(१२३)` → "एक सय तेइस"
- `रकम_अक्षरमा`: an amount in words, as on a cheque
- `अल्पविराम(१२३४५६७)` → "१२,३४,५६७"
- `रुपैयाँ(…)` → "रु. १२,३४,५६७.००"
- `रोमन("namaste")` → "नमस्ते"
- Later: Bikram Sambat dates (`ईस्वीबाट`, `विक्रमबाट`, `आज`).

The calendar data must come from an established open-source table, be cross-checked against a second one, and be tested by converting every day in its range there and back. It must never be typed in by hand.

**Later**: `सूची`, `पाठ`, `फाइल`, `समय`, `जेसन`, `वेब`, `परीक्षण`, `अनियमित`.

## Out of scope for now

- Reloading a changed module in the REPL
- `-roman` for imported files
- Package managers and version pinning
- `from x import y`
- `ल्याउ` in selfhost
- try/catch
