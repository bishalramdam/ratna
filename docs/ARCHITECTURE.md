# Architecture

How a रत्न program goes from text to result. Read the main
[README](../README.md) first for the language itself.

## 1. The pipeline

```
                                         ┌─► evaluator (walks the AST)              ┐
source ─► lexer ─► tokens ─► parser ─► AST                                          ├─► core ─► result
          (runes)            (Pratt)     └─► compiler ─► bytecode ─► vm (stack)     ┘  (rules,
                                                                                         builtins,
                                                                                         errors)
```

There are two engines. `engine.New("vm")` is the default; `engine.New("eval")`
is the first interpreter, kept for comparison and as a reference. Both use
package `core` for what values do, so they cannot drift apart.

## 2. Packages

Arrows point from a package to the packages it imports.

```
cmd/ratna (main) ─► engine ─► compiler ─► code
          │  └──► vm ───────► core ─► object ─► code
          │  └──► evaluator ─► core
          │  └──► stdlib (embedded .ra files)
          └─► parser ─► lexer ─► token
                └─► ast
repl ─► engine
core ─► nepali (letters, digits, FromRoman)
```

| Package | Job |
|---|---|
| `token`, `lexer` | Text → tokens. Reads runes (not bytes). Accepts Devanagari vowel signs and halant inside names, `०–९` digits, `।` as end of statement. |
| `ast`, `parser` | Tokens → syntax tree. Pratt parser with verb-last (SOV) statements. Errors in Nepali. |
| `object` | Runtime values: `Integer`, `Float`, `String`, `Boolean`, `Nil`, `Array`, ordered `Hash`, `Function` (evaluator), `CompiledFunction`/`Closure`/`Cell` (VM), `Builtin`, `Error`, `Module`, `Environment`. |
| `core` | The language rules shared by both engines: operators, `[ ]`, equality, `हरेक` items, all builtins, all error messages, library-module Go code. |
| `evaluator` | Tree-walking interpreter. |
| `code` | Bytecode format: 53 opcodes, `Make`, `ReadOperands`, a disassembler. |
| `compiler` | AST → bytecode, with a scope pre-pass and a line table. |
| `vm` | Runs bytecode on a stack machine. |
| `engine` | Picks an engine; loads modules (`ल्याउ`). |
| `stdlib` | The रत्न-written parts of library modules, embedded with `go:embed`. |
| `nepali` | Devanagari helpers: split into letters (अक्षर), digits, English letters → Nepali. |
| `repl` | The interactive prompt. |

## 3. Front end: lexer and parser

**Letters, not bytes.** The lexer reads runes. A name may contain vowel
signs (मात्रा) and halant (्), which Go's `unicode.IsLetter` does not count
as letters, so the lexer also accepts `unicode.IsMark`. Digits `०–९` are
turned into ASCII in the token so `strconv` can parse them.

**Verb last.** Nepali puts the verb at the end, so most statements are
decided by their last word (`parser.finishStatement`):

| Written | Means |
|---|---|
| `"नमस्ते" भन` | call `भन("नमस्ते")` |
| `x = "क" लम्बाइ` | `x = लम्बाइ("क")` (verb-last on the right side of `=`) |
| `न < ५ हुन्जेल … सकियो` | while loop |
| `सूची मा हरेक x … सकियो` | for-each |
| `न * २ फर्काउ` | return |

**`भने` is an infix operator** with the lowest precedence. When the Pratt
loop meets it, everything parsed so far is the condition. That is how
`उमेर >= १८ र नागरिक भने` reads the whole condition first.

## 4. `core`: the shared rules

Everything that decides *what a value does* lives here, so the two engines
can only differ in *how* they walk the program:

- `Infix`, `Prefix`, `Equal`, `Index`, `SetIndex`, `Items` (what `हरेक`
  walks over), `MakeHash`.
- `Builtins` (by name) and `BuiltinList` (by position: the bytecode stores
  a builtin's position in **one byte**, so there is room for ~255).
- Every runtime error message, built by `NewError(line, format, …)`.

**Builtins call back through `object.Caller`.** `बदल` and `छान` call a
रत्न function; `ल्याउ` loads a module. A builtin gets a `Caller` with two
methods, `Call` and `Import`. The evaluator and the VM each implement it.
This keeps `core` free of any engine code (no import cycle).

## 5. The tree-walking evaluator

`evaluator.Eval` walks the AST. Variables live in `object.Environment`:

- Each call gets a new environment whose outer environment is the one the
  function was made in (a closure).
- `काम नाम(...)` is **isolated** (like Ruby's `def`): `x = …` inside it
  makes a local, even if an outer `x` exists. Reading still looks outward.
- `काम(...)` is **not** isolated (like a Ruby block): `x = …` changes an
  outer `x` if one is visible.
- Each environment knows its module (`env.Module()`), for `ल्याउ` and for
  file names in errors.

Control flow (`फर्काउ`, `रोक`, `अर्को`) travels as special values
(`ReturnValue`, `Break`, `Next`) that loops and calls unwrap. Errors are
`*object.Error` values too: there are no Go panics.

## 6. The compiler

`compiler.Compile` turns a program into a `Bytecode`: a main
`CompiledFunction`, a constant pool, and the global names.

### 6.1 Scope analysis (`internal/compiler/scope.go`)

The evaluator decides scope at run time. Bytecode needs every name settled
first: a local slot, an outer variable, a global, or a builtin. So before
compiling a function, an analyzer walks it and applies the evaluator's
rules statically:

1. Parameters and `काम नाम` statements are locals.
2. In `काम नाम`, every assigned name is a local.
3. In `काम(...)`, an assigned name is the outer variable if an outer
   function (up to the nearest `काम नाम`, or the globals) has it;
   otherwise a new local.
4. Reading looks outward through every function, then globals, then builtins.

A local that an inner function reads or writes is marked **captured**.

### 6.2 Cells: closures that change outer variables

The book's closures copy values, which breaks
`गन = ०; थप = काम() गन += १ सकियो`. Here a captured local lives in a
**Cell** (a shared box):

- `OpNewCell` / `OpBoxLocal` create the cell when the function starts.
- `OpLoadCell` / `OpLoadFree` hand the cell to a new closure (`OpClosure`).
- `OpGetCell` / `OpSetCell` / `OpGetFree` / `OpSetFree` read and write
  through it, so the outer function and the closure see the same value.

### 6.3 Statements have values

रत्न returns the last statement's value (like Ruby), and `भने` is an
expression. The compiler compiles each statement either "leave a value"
(the last one in a block) or "leave nothing".

### 6.4 Opcodes beyond the book

| Need | Opcodes |
|---|---|
| Loops | `OpJump`, `OpJumpNotTruthy`, `OpIterStart`, `OpIterNext`; `रोक` jumps are patched at the loop end |
| `र` / `वा` keep one side | `OpJumpFalsyKeep`, `OpJumpTruthyKeep` |
| `x.नाम(…)` | `OpMethod` (stack: function, receiver, args); the function is loaded "softly" with `OpGetSoft` |
| A local read before it is set still means the global/builtin | `OpGetLocalOr` |
| A global that may be a builtin | `OpGetGlobalOr` |
| `रोक`/`अर्को` outside a loop | `OpError` |
| `#{…}` text | `OpInterp` |

### 6.5 The line table

Every byte of bytecode records its source line
(`CompiledFunction.Lines`). Errors use it to say `लाइन ५`. `ratna -dis`
prints it next to each instruction.

## 7. The VM

`vm.Run` executes a `Bytecode`. Key parts of `internal/vm/vm.go`:

- **Stack and frames.** Arguments and locals sit on one stack. A frame
  stores the closure, the instruction pointer, and the base pointer. The
  stack grows when needed; there are at most `core.MaxCallDepth` (10,000)
  frames.
- **The run loop** keeps the current function's instructions and `ip` in
  local variables, and writes them back to the frame only on calls and
  returns.
- **Fast paths.** Integer `+ - * / % < > <= >=` run directly; everything
  else goes to `core.Infix`, so results and errors match the evaluator.
- **Builtins call back** through `VM.Call`, which starts a nested run of the
  same VM and unwinds cleanly if it fails (so a web server keeps serving).
- **Modules.** Each `Closure` has a `Mod` (its module's globals and
  constants). The VM keeps the running module's slices in fields
  (`vm.consts`, `vm.globals`, `vm.cur`) and swaps them only when the
  module changes. Keeping them as extra local variables in the run loop
  cost 16% speed (see [DEVELOPMENT.md](DEVELOPMENT.md#speed-lessons)).

## 8. Modules (`ल्याउ`)

```
ल्याउ (builtin in core) ─► Caller.Import ─► internal/engine/module.go: loader
   resolve path (relative to the importing file's folder)
   → cache? (each module runs once per engine)
   → cycle? (error: मुख्य → क.ra → ख.ra → क.ra)
   → read + parse
   → run in a NEW Module (its own globals)
   → exports: top-level names not starting with "_" → शब्दकोश (a copy per ल्याउ)
```

- **`object.Module`** holds `Name`, `Dir`, `Importer`, `Library`, and for the
  VM its `Constants`, `Globals`, `GlobalNames`.
- **`engine.NewIn(name, dir)`** makes an engine whose main program finds
  `./x.ra` in `dir` (`main.go` passes the script's folder; the REPL uses
  the current folder).
- **Export names** come from the AST (`exportNames`), in source order, so
  both engines build the same शब्दकोश with the same key order.
- **`x.f(a)` on a शब्दकोश** calls the function stored in key `f`. That is
  what makes `गणित.वर्गमूल(८१)` work. On anything else, `x.f(a)` still
  means `f(x, a)`.

## 9. The standard library

```
"गणित" ल्याउ  (a name, not a path)
   ├─ Go part:    internal/core/lib_ganit.go     registered with addNative (NOT a builtin)
   └─ रत्न part:  stdlib/ganit.ra       embedded with go:embed
```

- The Go part is defined in the module's scope first, then the `.ra` file
  runs and can use it. Exports list Go names first, then रत्न names.
- File names are romanized (`ganit.ra`) because `go:embed` rejects names
  with Devanagari vowel signs. `stdlib.Modules` maps `"गणित"` to the file.
- Library रत्न code raises errors with the private helper `_त्रुटि(सन्देश)`
  (`core.LibraryHelpers`).
- A library module may not `ल्याउ` a `./` file (it has no folder).

| Module | Go part | रत्न part |
|---|---|---|
| `गणित` | पाइ, वर्गमूल, घात, तल, माथि, ज्या, कोज्या, लघुगणक | निरपेक्ष, म_स, ल_स, क्रमगुणन |
| `नेपाली` | रोमन | अक्षरमा, रकम_अक्षरमा, अल्पविराम, रुपैयाँ |
| `सूची` | क्रमले, खण्ड | भेट, कुनै?, सबै?, गन, अनुपम, समूह, जोडी |
| `पाठ` | काट, खोज, साट, सुरु?, अन्त्य?, गन, अक्षरहरू, ठूलो_अक्षर, सानो_अक्षर, खण्ड | बायाँ_भर, दायाँ_भर |

## 10. How an error chooses its line and file

Every runtime error goes through `core.NewError`, which reads two pieces of
state that the engines keep up to date:

| State | Set by | Effect |
|---|---|---|
| `core.File` | VM `useModule` (on a module switch); evaluator `apply`/`evalProgram` | Errors in your own modules read `हिसाब.ra लाइन ३: …`. The main program has no file name, so its messages look as they always did. |
| `core.InLibrary` + a stack of call lines | VM `callClosure`/`OpReturnValue`; evaluator `apply` | Library code is **transparent**: an error inside it points at *your* line that called the library (you can't open the embedded files). If the library calls your function back, errors there point at your function's own line. |

The engines switch the file **after** the argument-count and call-depth
checks, so "too many values" is reported at the caller's line.

## 11. रत्न written in रत्न

`selfhost/रत्न.ra` (~2,000 lines) is a full interpreter written in रत्न:
lexer, Pratt parser, evaluator, builtins. It runs on either engine, gives
the same output and errors as Go on every example, and can run itself.
It represents dictionaries, functions and signals as host dictionaries with
a `प्र` ("kind") key. It does not support `ल्याउ` (a recorded decision).

## 12. The test strategy

| Test | Checks |
|---|---|
| `internal/engine/engine_test.go` | ~150 programs, all examples, the benchmarks, the self-hosted interpreter, REPL sessions, modules: **both engines must print exactly the same** |
| `internal/engine/stdlib_test.go` | every library module parses, loads on both engines, exports the same names, never hides a builtin or exports a `_` name |
| `internal/engine/nepali_test.go` | the number-word table against a published list (`internal/engine/testdata/nepali_numbers.tsv`), and ~5,400 comparisons against an independent Go version |
| `internal/engine/suchi_path_test.go`, `internal/engine/server_test.go` | list/text modules; the web server on both engines |
| `code`, `compiler` tests | bytecode encoding; what the compiler emits (cells, isolation, line table) |
| `tests/selfhost_test.go`, `tests/examples_test.go` | the self-hosted interpreter matches Go on every example |
| `internal/nepali/roman_test.go` | English letters → Nepali; same cases as the GoLand plugin |
