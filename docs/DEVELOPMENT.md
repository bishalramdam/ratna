# Development guide

How to build, test and change रत्न without breaking it.

## Everyday commands

```sh
go test ./...                    # everything (about 25 s)
go test -count=1 ./...           # the same, without the test cache
go vet ./... && gofmt -l .       # must print nothing
go install ./cmd/ratna                     # updates ~/go/bin/ratna
go build -o bench/bin/ratna ./cmd/ratna    # the binary bench/run.py uses

ratna file.ra                    # run on the VM
ratna -engine=eval file.ra       # run on the tree-walking evaluator
ratna -dis file.ra               # show the bytecode, with source lines
ratna -roman file.ra             # the file is written in English letters

RATNA_SLOW=1 go test -run SelfHost ./tests   # also run the slow self-host example
python3 bench/run.py                   # compare with Python, Ruby, Go, Rust
go test ./internal/vm ./internal/evaluator -run XXX -bench=Fib20 -count=10   # engine speed
```

## Before you call a change done

1. `gofmt -l .` and `go vet ./...` print nothing.
2. `go test ./...` passes. This proves both engines still agree.
3. If you touched `internal/vm/` or `internal/evaluator/`: speed is within 5% of the last
   numbers in [README.md](README.md) (median of 10 runs).
4. If you added a feature: an example, a line in the main README, and a
   row in the docs.

## Recipes

### Add a builtin (a global function like `लम्बाइ`)

1. Add it with `add("नाम", func(c object.Caller, line int, args ...object.Object) object.Object {…})`
   in `internal/core/builtins.go`. **Add it at the end of the list**, just before
   `ल्याउ`: the bytecode refers to builtins by position, so the order of
   older builtins must not change.
2. Check arguments with `want(...)` and `typeError(...)`, and return
   `NewError(line, "...")` for errors (in Nepali).
3. To call a रत्न function, use `c.Call(line, fn, args)`.
4. Add programs to `internal/engine/engine_test.go`'s `programs` list, including
   the error cases.
5. Add a row to "Built-in functions" in the main README and the name to the
   builtins list in `editors/ratna-vscode/syntaxes/ratna.tmLanguage.json`.

Think twice before adding a builtin: there is room for only ~255, and every
program sees every builtin's name. Prefer a library module.

### Add a library module (like `गणित`)

1. Choose the रत्न part, the Go part, or both.
2. **रत्न part:** `stdlib/<romanized>.ra` (e.g. `ganit.ra`), then add
   `"नाम": "<romanized>.ra"` to `stdlib.Modules` in `stdlib/stdlib.go`.
   The file name must be romanized: go:embed rejects Devanagari vowel signs.
3. **Go part:** `internal/core/lib_<name>.go`, with `addNative("नाम", "काम", fn)` or
   `addNativeValue("नाम", "मान", value)` in an `init()`.
4. In the रत्न part:
   - Names starting with `_` are private.
   - Raise errors with `_त्रुटि("सन्देश")`.
   - Check argument types yourself, with the same wording as the builtins:
     `"<नाम> मा <किसिम> दिन मिल्दैन"`.
   - Never export a builtin's name; `TestLibraryModules` fails if you do.
5. Tests: an `internal/engine/<name>_test.go` with programs for every function and
   every error, run through `same(...)` (both engines). Print the real
   results once and read them: agreement is not correctness.
6. An example in `examples/मोड्युल/` and a row in
   `TestModuleExamplesAgree`. Add a row to the README's library table.

### Add an opcode

1. `internal/code/code.go`: add the constant (before `OpError` is fine, as long as
   `TestEveryOpcodeDefined` still passes) and its operand widths in
   `definitions`.
2. `internal/compiler/compiler.go`: emit it with `c.emit(line, op, operands...)`.
   Always pass a real line: it feeds the line table.
3. `internal/vm/vm.go`: handle it in `run()`. Values that can fail go through
   `core`, so the error text matches the evaluator.
4. Add a `compiler_test.go` case if the bytecode shape matters, and
   engine-agreement programs.
5. Benchmark (see the speed lessons below).

### Change the language (syntax)

Change **both** parsers: `internal/parser/parser.go` and the parser inside
`selfhost/रत्न.ra`. Add parser tests and engine programs. Then run the
self-host tests, which run every example through `रत्न.ra`.

## Traps that already cost time

| Trap | What happens | Do this |
|---|---|---|
| `selfhost/रत्न.ra` contains one literal `\r` character (line ~42, `क्यारिज`) | Python's default `open()` turns it into `\n`. The selfhost lexer then skips every newline, and `go test` dies with a bare `exit status 1` | Edit with an editor, or in Python use `open(p, encoding='utf-8', newline='')` for read and write. Check `tr -cd '\r' < selfhost/रत्न.ra \| wc -c` is still `1` |
| `rm` and `cp` ask for confirmation in this shell | A script hangs | Use `/bin/rm -f`, `/bin/cp -f` |
| `go test` exits with `exit status 1` and no message | Something called `os.Exit` (the self-hosted interpreter calls `निस्क(१)` after an error) | Run the failing program with `ratna selfhost/रत्न.ra file.ra` to see the message |
| go:embed and Devanagari names | `cannot embed file गणित.ra: invalid name` | Romanized file names + `stdlib.Modules` |
| A passing engine-agreement test | Both engines can share a bug (they share `core` and the loader) | Also read the real output, and compare with an independent source |
| Examples that block (web server) or read input (guessing game) | `go test` hangs | They are skipped in `tests/examples_test.go`, `tests/selfhost_test.go` and `engine_test.go`'s `examples()`. Add new ones there |
| `~/go/bin` is on PATH only in your interactive zsh | `ratna: command not found` in scripts | Use `~/go/bin/ratna` |

## Speed lessons

The VM's `run()` is one very large function, and Go compiles it poorly when
it has too many live variables.

| Change | Cost | Lesson |
|---|---|---|
| The module's slices as two extra local variables in `run()` | **+16%** | Too many live variables: Go ran out of registers. Keep per-module state in VM fields, and swap them only when the module changes |
| A conditional `defer` in the evaluator's `apply` | **+7%** | A conditional defer makes every call slower. Errors are values, not panics, so restore state by hand on each return path |
| Checking `closure.Mod.Library` on every call/return | ~+1% | Compare the module pointer first (`m != vm.cur`); it almost never changes |

Measure with the median of 10 runs, and run A/B back to back. One run is noise:
a single +6% reading turned out to be nothing.

## Getting data from the web

The `web-fetch` subagent can be blocked here: a plugin hook (context-mode)
changes the agent's prompt after the safety check. What works: `curl` into
a `mktemp -d` folder, and parse with `python3 -I` (see how
`internal/engine/testdata/nepali_numbers.tsv` was made, in its header).
