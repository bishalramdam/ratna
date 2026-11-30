# Known issues, limits and open work

Everything we know is not right yet, so nobody is surprised later.

## Where the two engines can still differ

The VM decides scope before running; the evaluator decides while running.
These rare cases differ. None appears in the examples or tests.

| Case | Evaluator | VM |
|---|---|---|
| `रोक`/`अर्को` used **inside a larger expression** (not as its own statement), e.g. `f(१, (x भने रोक सकियो))` | works | can leave extra values on the stack |
| `a[i] += f()`, where `f` changes `a` or `i`, or both sides fail | evaluates `f()` first | evaluates `a[i]` first; only matters for side effects or which error is reported |
| A `{…}` literal with two bad keys or values | reports the first one it reaches | evaluates all, then reports; the error may differ |
| A `काम(...)` closure sets a name that an outer function creates **later** | makes a new local (the outer name doesn't exist yet) | uses the outer variable |
| A local read before it is set, when an **outer function** (not a global) has the same name | reads the outer function's variable | reports `'x' नाम भेटिएन` (`OpGetLocalOr` only falls back to globals and builtins) |

## Limits

- **No try/catch.** A failing builtin or library function stops the
  program. (Decision 2 in [DECISIONS.md](DECISIONS.md); `प्रयास … समात …
  सकियो` may come later.)
- **`ल्याउ` gaps:** a changed module is not reloaded in the REPL; `-roman`
  applies only to the main file; library modules can't `ल्याउ` a `./` file;
  `selfhost/रत्न.ra` has no `ल्याउ`.
- **Column padding** (`पाठ.बायाँ_भर`, `दायाँ_भर`) counts letters, but
  terminals draw Devanagari letters at different widths, so columns line up
  only roughly.
- **Unicode normalization** is not handled: `क़` typed as one code point or
  as `क` + `़` are different names.
- **Self-hosted interpreter:**
  - It's about 170× slower than Go.
  - Its recursion goes less deep, because it runs on top of Go's 10,000-call limit.
  - Its errors go to stdout, not stderr.
- **Speed:** the evaluator is 4.5% slower than before modules (accepted: not
  the default engine). The VM is +3%.

## Memory (GC)

रत्न has no garbage collector of its own; Go's collector frees unreachable
values. Two known costs:

- `OpPop` only moves the stack pointer, so a popped value stays reachable
  until its slot is reused.
- Every integer result is a new heap object (`&object.Integer`). A cache of
  small integers would cut most VM garbage.

## Not built yet

| Item | Notes |
|---|---|
| Bikram Sambat calendar (`नेपाली.ईस्वीबाट`, `विक्रमबाट`, `आज`) | Month-length data must come from an established source, be cross-checked with a second one, and be tested by converting every day there and back |
| `फाइल`, `समय`, `जेसन`, `वेब` modules | P2 in [STDLIB_PLAN.md](STDLIB_PLAN.md); `वेब` would take `सर्भर`/`सुरक्षित` (the old builtins stay) |
| `परीक्षण` (assertions), `अनियमित` (random) | P3 |
| A browser playground (Go → WebAssembly) | The biggest adoption step: try रत्न with no install |
| Saved bytecode (`.rac` files, like `.pyc`) | Skip compiling on every run |
| AI bytecode optimizer | On hold (see [DECISIONS.md](DECISIONS.md)) |
| `git` | The project is not a git repository. The only backup is `../ratna_backup_before_vm_20261130_1228`, from before the VM |

## Positioning

From the review of other languages on 2026-11-30:

- **The field is crowded.** There are 10+ Nepali programming languages
  (NepaliCode, NepLang, Sakshyar, Sathi, Bhanai, …) and others in Hindi
  (Kalaam, Bhailang) and Tamil (Ezhil). Most translate English keywords
  and keep English word order.
- **रत्न's hook is grammar, not just vocabulary:** the verb comes last, as in
  spoken Nepali. No Nepali project we found does this. The Japanese
  language Nadeshiko proves the idea works.
- **Second hook:** Nepal-specific helpers, such as numbers in words like a
  cheque, लाख/करोड commas, and soon the B.S. calendar.
- **What wins learners** (Hedy's lesson) is zero-install access plus
  lessons, more than language features.
