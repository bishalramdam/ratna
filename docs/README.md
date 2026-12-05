# रत्न developer docs

These docs are for people who work **on** रत्न: how it is built, why, and
how to change it safely. To learn the language itself, read the main
[README](../README.md).

Last updated: 2026-11-30.

## Where to read

| Question | Read |
|---|---|
| How does a program run, from text to result? | [ARCHITECTURE.md](ARCHITECTURE.md) |
| How do I build, test, add a builtin, add an opcode, add a library module? | [DEVELOPMENT.md](DEVELOPMENT.md) |
| Why is it built this way? | [DECISIONS.md](DECISIONS.md) |
| What is not right yet? | [KNOWN_ISSUES.md](KNOWN_ISSUES.md) |
| How do I type Nepali, get syntax colours, set up the terminal? | [TOOLING.md](TOOLING.md) |
| What is next for the standard library? | [STDLIB_PLAN.md](STDLIB_PLAN.md) |

## Folder layout

```
ratna/
├── cmd/ratna/      the ratna command (main.go: flags, runs a file or the REPL)
├── internal/       the language implementation (14 Go packages, see ARCHITECTURE.md;
│                   internal/version holds the release number)
├── stdlib/         library modules written in रत्न (embedded into the binary)
├── tests/          whole-program tests: every example, the self-hosted interpreter
├── examples/       example programs; examples/मोड्युल/ uses ल्याउ
├── selfhost/       रत्न written in रत्न
├── api/            the public Go API for programs that embed or extend रत्न
├── editors/        VS Code/JetBrains grammar, GoLand templates and typing plugin
├── bench/          benchmarks against Python, Ruby, Go, Rust
├── scripts/        release.sh: builds the release archives into dist/
├── docs/           these docs
├── CHANGELOG.md    what each release contains
└── LICENSE         MIT
```

`internal/` means other Go modules can't import these packages: रत्न is a
program, not a Go library.

## What exists today

| Part | Where | Status |
|---|---|---|
| Lexer, Pratt parser (SOV word order, Nepali errors) | `internal/lexer/`, `internal/parser/`, `internal/ast/`, `internal/token/` | done |
| Tree-walking evaluator (from *Writing An Interpreter In Go*) | `internal/evaluator/` | done; `-engine=eval` |
| Bytecode compiler + stack VM (from *Writing A Compiler In Go*) | `internal/code/`, `internal/compiler/`, `internal/vm/` | done; **the default** |
| Shared rules: operators, builtins, every error message | `internal/core/` | done |
| Engine choice, module loader (`ल्याउ`) | `internal/engine/` | done |
| Standard library: `गणित`, `नेपाली`, `सूची`, `पाठ` | `stdlib/` (रत्न), `internal/core/lib_*.go` (Go) | 4 modules done |
| रत्न written in रत्न (self-hosting) | `selfhost/रत्न.ra` | done; no `ल्याउ` |
| Web server builtin (`सर्भर`) | `internal/core/server.go` | done |
| REPL with English-letter typing (`:ne`) | `internal/repl/` | done |
| Syntax highlighting (VS Code, JetBrains) | `editors/ratna-vscode/` | done |
| Nepali typing in GoLand (Lekhnus-style) | `editors/goland-nepali-typing/` | done |
| Benchmarks against Python, Ruby, Go, Rust | `bench/` | done |
| Public Go API for embedders (used by the रूप UI framework, a separate project in `../rup`) | `api/` | first version |

Numbers, as of today:

- 53 opcodes (Monkey has 30), 31 builtins, 4 library modules.
- About 6,400 lines of Go, 1,700 lines of Go tests, 300 lines of रत्न in `stdlib/`.
- 28 example programs in `examples/`.
- Speed (median of 10, `go test ./internal/vm ./internal/evaluator -bench=Fib20`): VM 0.709 ms,
  evaluator 3.56 ms. On `bench/`, the VM runs about as fast as Ruby.

## The one rule that protects everything

**Both engines must give the same output and the same Nepali error
messages.** `internal/engine/engine_test.go` (and the other `internal/engine/*_test.go`
files) run several hundred programs on both engines and compare them byte
for byte. Run `go test ./...` before you trust any change.

## History, in one table

All of this was built between 2026-11-25 and 2026-11-30.

| Step | What was added |
|---|---|
| 1 | रत्न in रत्न: `selfhost/रत्न.ra`, plus builtins `फाइल_पढ`, `तर्कहरू`, `निस्क` |
| 2 | Syntax highlighting, GoLand Live Templates, the GoLand Nepali typing plugin |
| 3 | Bytecode compiler + VM. Shared rules moved into `internal/core/` first, so both engines stay identical |
| 4 | REPL `:ne` and `-roman` flag (English letters → Nepali), web server example |
| 5 | Standard library, phase by phase ([STDLIB_PLAN.md](STDLIB_PLAN.md)): dictionary method calls, verb-last after `=`, per-module globals, `ल्याउ`, file names in errors, embedded library, `गणित`, `नेपाली`, `सूची`, `पाठ` |
