# Decisions

Why रत्न is built the way it is. Newest last. Each entry: the decision,
the reason, and what it rules out.

## Language

**Verb last (SOV), everyday Nepali words.** `"नमस्ते" भन`, `न * २ फर्काउ`,
`उमेर > १८ भने … सकियो`. Code reads like a spoken Nepali sentence. This is
रत्न's main difference from the other Nepali programming languages, which
translate English keywords but keep English word order (see the
competitor review in the conversation of 2026-11-30, summarized in
[KNOWN_ISSUES.md](KNOWN_ISSUES.md#positioning)).

**Ruby as the model.** Implicit return, `काम नाम` isolated like `def`,
`काम(...)` closures like blocks, `x.f(a)` as `f(x, a)`, `#{…}`
interpolation, only `गलत` and `खाली` are false.

**Text positions count letters (अक्षर), not code points.**
`"नमस्ते".लम्बाइ` is ३. `पाठ[i]`, `उल्टो`, `हरेक`, `पाठ.खोज`, `पाठ.खण्ड`
all agree on this.

**Verb last also after `=`** (2026-11-30): `x = "गणित" ल्याउ`. Before this
it was a parse error, so no valid program changed meaning. Only one value
before the verb (`x = क, ख जोड` is still an error).

## Engines

**Two engines, one set of rules** (2026-11-30). Before writing the VM, all
value rules and messages moved into `internal/core/`. Both engines use it, and
`internal/engine/engine_test.go` makes them print identical output. The evaluator
stays as a reference and as the teaching version.

**The VM is the default.** It passes every test the evaluator passes and is
2.3–4.6× faster.

**Closures share variables through Cells,** not copies (unlike the book),
because रत्न closures can change outer variables.

**Static scope analysis follows the evaluator's dynamic rules.** Where they
cannot match exactly, the difference is written down in
[KNOWN_ISSUES.md](KNOWN_ISSUES.md).

## Modules and standard library

Made by the user on 2026-11-30, following Ruby's way:

| # | Decision | Ruby | Not chosen |
|---|---|---|---|
| 1 | Import into a name: `गणित = "गणित" ल्याउ`, then `गणित.वर्गमूल(८१)` | `require "json"`, `JSON.parse` | dumping all names into the program (clashes) |
| 2 | A failing library function stops the program with a Nepali error | `raise` | returning `खाली` (silent mistakes); try/catch (may come later) |
| 3 | `selfhost/रत्न.ra` does not support `ल्याउ` (for now) | — | about 150–250 more lines of रत्न |
| 4 | Order: `गणित`, `नेपाली`, `सूची`/`पाठ`, then the B.S. calendar | `Math` is core | calendar first (its data needs verifying) |

Other module decisions:

- **A module runs once; every `ल्याउ` gets a copy** of the शब्दकोश, so one
  importer can't change another's view. The module's functions share state.
- **`_` names are private.**
- **`./x.ra` is found next to the importing file,** not where `ratna` was
  started.
- **`x.f(a)` on a शब्दकोश calls the function in key `f`.** Needed for
  namespaces. Lists keep the old meaning (`x.थप(२)` is `थप(x, २)`).
- **Library functions are not builtins.** Builtin positions are one byte
  (~255 max), and builtins are visible everywhere. Library Go code is
  registered with `addNative` and lives only in its module.
- **Library code is transparent in errors:** errors point at the user's
  line, because the library's files are inside the binary and can't be
  opened. Errors in the user's own modules name the file.
- **Romanized file names in `stdlib/`,** because go:embed refuses
  Devanagari vowel signs.

## Nepali number words

**The word table follows a published list,** not memory:
`internal/engine/testdata/nepali_numbers.tsv`, from onlinecalculatornepal.com,
checked against Wikipedia's partial table. The user confirmed the variant
spellings on 2026-11-30: **४९ उनन्चास, ५४ चौवन्न, ८० अस्सी, १० दश**, and
० शून्य.

**Money:** `रकम_अक्षरमा` writes "… रुपैयाँ … पैसा मात्र", as on a cheque.
`रुपैयाँ` writes `रु. १२,३४,५६७.५०` (last three digits, then twos).

## Tools

**Typing Nepali:** English letters → Devanagari, like lekhnus.com, with one
set of rules used in three places: the GoLand plugin (Java), the REPL `:ne`
and the `-roman` flag (Go, `nepali.FromRoman`). The Go tests are generated
from the plugin's tests, so they can't drift apart.

**One editor grammar for VS Code and JetBrains** (a TextMate bundle).

**Not now:** the AI bytecode optimizer (OpenRouter + DeepSeek V4 Flash) was
proposed on 2026-11-30 and put on hold by the user to focus on the
standard library. If it comes back: AI output must never run unverified.
