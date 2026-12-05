# रत्न (Ratna)

[![Release](https://img.shields.io/github/v/release/bishalramdam/ratna)](https://github.com/bishalramdam/ratna/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A small programming language you write in **everyday spoken Nepali**. It takes
its style from Ruby, and its word order from Nepali grammar: **subject, then
object, then verb**. The verb or keyword comes at the end, just like in speech.
*Ratna* means "gem", a small nod to Ruby.

```ruby
काम फिबोनाची(न)
  न < २ भने
    न फर्काउ
  सकियो
  फिबोनाची(न - १) + फिबोनाची(न - २)
सकियो

०..१० मा हरेक क
  "फिबोनाची(#{क}) = #{फिबोनाची(क)}" भन
सकियो
```

Read it aloud: *"न दुईभन्दा सानो छ भने न फर्काउ… शून्यदेखि दशसम्म मा हरेक क, … भन"*.

## Install

**Download a ready-made program** (no Go needed) from the
[latest release](https://github.com/bishalramdam/ratna/releases/latest):

| System | File |
|---|---|
| macOS, Apple silicon (M1 and newer) | `ratna-vX.Y.Z-darwin-arm64.tar.gz` |
| macOS, Intel | `ratna-vX.Y.Z-darwin-amd64.tar.gz` |
| Linux | `ratna-vX.Y.Z-linux-amd64.tar.gz` (or `-arm64`) |
| Windows | `ratna-vX.Y.Z-windows-amd64.zip` (or `-arm64`) |

Unpack it and put `ratna` (or `ratna.exe`) in a folder on your `PATH`. On
macOS, the first run may be blocked because the program isn't signed. Allow it
with `xattr -d com.apple.quarantine ratna`.

```sh
tar -xzf ratna-v0.1.0-darwin-arm64.tar.gz
sudo mv ratna-v0.1.0-darwin-arm64/ratna /usr/local/bin/
ratna -version            # रत्न ०.१.० (v0.1.0)
```

**Or build it from source** with [Go](https://go.dev/dl/) 1.24 or newer:

```sh
git clone https://github.com/bishalramdam/ratna.git
cd ratna
go install ./cmd/ratna    # puts ratna in ~/go/bin
```

Your terminal needs a font with Devanagari letters to show रत्न code and output
correctly.

## Run it

```sh
ratna                                  # interactive prompt (REPL)
ratna examples/नमस्ते.ra               # run a file
```

From a clone of the source, without installing:

```sh
go run ./cmd/ratna                                # interactive prompt (REPL)
go run ./cmd/ratna examples/फिबोनाची.ra             # run a file (bytecode VM, the default)
go run ./cmd/ratna -engine=eval examples/फिबोनाची.ra # run it on the tree-walking evaluator
go run ./cmd/ratna -dis examples/फिबोनाची.ra        # show the bytecode, don't run
go test ./...                           # run the tests

go install ./cmd/ratna && ratna examples/नमस्ते.ra   # install once, then use "ratna" anywhere
```

Ratna files end in **`.ra`**. In the REPL, a block can span several lines. The
prompt changes to `....>` until you close it with `सकियो`. Type `बिदा` or press
Ctrl+D to leave.

## Developer docs

To work **on** रत्न (how it's built, how to change it, why), start at
[`docs/README.md`](docs/README.md): architecture, a development guide with
recipes and traps, the decision log, known issues, and tooling.

## Editor support

`editors/ratna-vscode/` adds syntax highlighting, auto-indent, `#` comment
toggling and snippets for `.ra` files. It works in VS Code and in JetBrains
IDEs (GoLand, PyCharm, WebStorm). See
[`editors/ratna-vscode/README.md`](editors/ratna-vscode/README.md) to install.

To type the Nepali keywords without switching keyboards (`bhane` + Tab → `भने`),
see [`editors/goland/README.md`](editors/goland/README.md).

To type Nepali in GoLand with English letters, like lekhnus.com
(`namaste` → `नमस्ते` as you type), see
[`editors/goland-nepali-typing/README.md`](editors/goland-nepali-typing/README.md).

## Nepali word order (SOV)

English and Ruby put the verb first. Nepali puts it last. Ratna follows Nepali:

| You say | Ratna | Ruby |
|---|---|---|
| "नमस्ते भन" | `"नमस्ते" भन` | `puts "नमस्ते"` |
| "उमेर १८ भन्दा बढी छ **भने**…" | `उमेर >= १८ भने … सकियो` | `if age >= 18 … end` |
| "५ भन्दा सानो **हुन्जेल**…" | `न < ५ हुन्जेल … सकियो` | `while n < 5 … end` |
| "फलहरू **मा हरेक** फल…" | `फलहरू मा हरेक फल … सकियो` | `fruits.each do \|fruit\| … end` |
| "न गुणा २ **फर्काउ**" | `न * २ फर्काउ` | `return n * 2` |

## Keywords

| रत्न | Ruby | Meaning |
|---|---|---|
| `काम नाम(क, ख) … सकियो` | `def name(a, b) … end` | define a function |
| `काम(क) … सकियो` | `->(a) { … }` | a function value (closure) |
| `… फर्काउ` | `return …` | return early. A bare `फर्काउ` returns `खाली` |
| `… भने` | `if …` | the condition comes first |
| `नत्र … भने` / `नत्र` | `elsif` / `else` | |
| `… हुन्जेल` | `while …` | "as long as …" |
| `सूची मा हरेक x` | `list.each do \|x\|` | |
| `शब्दकोश मा हरेक साँचो, मान` | `hash.each do \|k, v\|` | key and value |
| `रोक` / `अर्को` | `break` / `next` | |
| `सही` / `गलत` / `खाली` | `true` / `false` / `nil` | |
| `र` / `वा` / `होइन` | `and` / `or` / `not` | |
| `सकियो` | `end` | closes every block ("it's done") |

Besides `=`, you can write `+=`, `-=`, `*=` and `/=`. A line ends a statement.
`।` (पूर्णविराम) and `;` also work. Comments start with `#`.

## Values

```ruby
उमेर = २५                     # संख्या: ० – ९ or 0 – 9 both work
भाउ = १२.५                    # दशमलव
नाम = "सीता"                  # शब्द
"नमस्ते #{नाम}!" भन            # #{…} puts a value inside text
"नाम:", नाम, "उमेर:", उमेर भन   # several values, then the verb
फल = ["स्याउ", "केरा"]         # सूची
मान्छे = {नाम: "राम", उमेर: ३०}  # शब्दकोश
मान्छे.नाम भन                  # a hash key reads with a dot
नतिजा = उमेर >= १८ भने "ठूलो" नत्र "सानो" सकियो   # "भने" also gives back a value
```

Like Ruby, only `गलत` and `खाली` count as false. `०` and `""` count as true.

## Built-in functions

A function can be called three ways: `भन(x)`, verb last `x भन`, or with a dot
`x.भन`. The dot lets you chain: `x.f(a)` is the same as `f(x, a)`.

```ruby
[३, १, २].मिलाउ.जोड(", ") भन    # १, २, ३
```

| Function | Does |
|---|---|
| `भन` | print (`puts`) |
| `सोध(प्रश्न)` | read a line of input (`gets`) |
| `लम्बाइ` | length. Text counts letters (अक्षर), so `"नमस्ते".लम्बाइ` is ३ |
| `थप(सूची, x)` / `हटाउ` | push / pop |
| `पहिलो` / `अन्तिम` | first / last |
| `उल्टो` | reverse (text reverses by letters) |
| `मिलाउ` | sorted copy |
| `जम्मा` | sum (total) |
| `जोड(सूची, बीचमा)` | join into text |
| `बदल(सूची, काम)` | map ("change each") |
| `छान(सूची, काम)` | filter ("pick") |
| `साँचाहरू` / `मानहरू` | keys / values of a शब्दकोश |
| `छ?(x, मान)` | include? ("is it there?") |
| `टुक्रा(शब्द, बीचमा)` | split text (on spaces if no separator) |
| `ठूलो` / `सानो` | max / min of a list, or of several values |
| `गोलाइ(x)` / `गोलाइ(x, २)` | round to a whole number / to 2 decimal places |
| `किसिम` | what kind of value, e.g. `"सूची"` |
| `शब्द` / `संख्या` / `दशमलव` | convert |
| `चिट्ठा(n)` | random number from ० to n-1 |
| `फाइल_पढ(बाटो)` | read a whole file as text (`खाली` if it can't) |
| `तर्कहरू()` | command-line words after the program file |
| `निस्क(n)` | stop the program with exit code n |
| `सर्भर(पोर्ट, काम)` | start a web server. It calls `काम` for each request (see below) |
| `सुरक्षित(पाठ)` | escape text for HTML: `<` becomes `&lt;`. Use it on anything a user typed |
| `ल्याउ(फाइल)` | bring in another `.ra` file as a module (see "Modules" below) |

### A web server

`सर्भर(८०८०, काम)` starts a server on port 8080. It keeps running until you
press Ctrl+C. For each request it calls your function with one शब्दकोश:

| Key | Holds |
|---|---|
| `विधि` | the method, e.g. `"GET"` |
| `बाटो` | the path, e.g. `"/नमस्ते"` |
| `प्रश्न` | the query and form values, e.g. `?नाम=राम` gives `{नाम: "राम"}` |
| `शरीर` | the request body as text |

Return text to send an HTML page. Return a शब्दकोश to choose more:
`स्थिति` (status, default २००), `शरीर` (the body) and `किसिम` (content type,
default HTML). If your function hits an error, the browser gets a 500 page
and the server keeps running.

```ruby
काम जवाफ(अनुरोध)
  अनुरोध.बाटो == "/" भने "<h1>नमस्ते!</h1>" फर्काउ सकियो
  {स्थिति: ४०४, शरीर: "<h1>पेज भेटिएन</h1>"}
सकियो
सर्भर(८०८०, जवाफ)
```

The server handles one request at a time. See `examples/वेब_सर्भर.ra` for a
full app.

## Modules: `ल्याउ`

Split a program into files. `ल्याउ` ("bring") runs a file once and gives
back its top-level names as a शब्दकोश:

```ruby
# हिसाब.ra
_भ्याट_दर = १३                       # "_" at the start: private
काम भ्याटसहित(रकम) रकम + रकम * _भ्याट_दर / १०० सकियो
```

```ruby
# मुख्य.ra
हिसाब = "./हिसाब.ra" ल्याउ
हिसाब.भ्याटसहित(१००) भन              # ११३
```

- `"./x.ra"` is found next to the file that calls `ल्याउ`, not in the folder
  you started `ratna` from. In the REPL it is the current folder.
- A module runs only once. Every `ल्याउ` gets its own copy of the
  शब्दकोश, but the module's functions share one state.
- A module can't see the importer's variables, and the other way round: it
  is like Ruby's `require` with a namespace.
- Two modules that bring in each other give an error that shows the loop:
  `मुख्य → क.ra → ख.ra → क.ra`.
- An error inside a module names its file: `हिसाब.ra लाइन ३: शून्यले भाग गर्न मिल्दैन`.
  Errors in your own file still say just `लाइन ३: …`. If you call a module
  function the wrong way (too many values), the error points at your line.
- `x.f(a)` on a शब्दकोश calls the function stored in key `f`. On anything
  else it still means `f(x, a)`.
- Try it: `ratna examples/मोड्युल/मुख्य.ra`.

### The standard library

A name without `./` is a module built into ratna, so there's nothing to install:

```ruby
गणित = "गणित" ल्याउ
गणित.वर्गमूल(८१) भन        # ९.०
```

| Module | Has |
|---|---|
| `गणित` (math) | `वर्गमूल` sqrt, `घात` power (whole numbers stay whole: `घात(२, १०)` is १०२४), `पाइ` π, `तल`/`माथि` floor/ceil, `ज्या`/`कोज्या` sin/cos, `लघुगणक` log (`लघुगणक(१००, १०)` is २.०), `निरपेक्ष` abs, `म_स`/`ल_स` gcd/lcm, `क्रमगुणन` factorial |
| `नेपाली` | `अक्षरमा(१२३)` → "एक सय तेइस" (up to खरब and beyond) · `रकम_अक्षरमा(१२३.५)` → "एक सय तेइस रुपैयाँ पचास पैसा मात्र" (as on a cheque) · `अल्पविराम(१२३४५६७)` → "१२,३४,५६७" · `रुपैयाँ(१२३४५६७.५)` → "रु. १२,३४,५६७.५०" · `रोमन("namaste")` → "नमस्ते" |
| `सूची` (lists) | `भेट(सूची, काम)` find · `कुनै?`/`सबै?` any/all · `गन(सूची, काम)` count · `अनुपम` unique · `समूह(सूची, काम)` group-by → शब्दकोश · `जोडी(क, ख)` zip · `क्रमले(सूची, काम)` sort-by (stable) · `खण्ड(सूची, सुरु, अन्त्य)` sub-list (negative = from the end) |
| `पाठ` (text) | positions count letters (अक्षर): `खोज(पाठ, भाग)` index · `खण्ड(पाठ, सुरु, अन्त्य)` substring · `साट(पाठ, पुरानो, नयाँ)` replace · `सुरु?`/`अन्त्य?` · `गन(पाठ, भाग)` · `काट` trim · `अक्षरहरू` letters · `ठूलो_अक्षर`/`सानो_अक्षर` (English case) · `बायाँ_भर`/`दायाँ_भर(पाठ, चौडाइ)` pad |

An error inside the standard library points at **your** line that called
it: `लाइन २: क्रमगुणन ऋणात्मक संख्याको हुँदैन`. Try
`ratna examples/मोड्युल/गणित_उदाहरण.ra` and `ratna examples/मोड्युल/बिल.ra`
(a shop bill with लाख commas and the total in words), and
`ratna examples/मोड्युल/नतिजा.ra` (a class result sheet using सूची and पाठ).

When library code calls one of your functions back (`सूची.भेट(सूची, काम)`),
an error inside your function points at your function's own line.

The number words (१–९९) follow a published list, saved in
`internal/engine/testdata/nepali_numbers.tsv` with its source. The tests check the
module against it, and against a second implementation in Go on thousands
of numbers. More modules are planned in
`docs/STDLIB_PLAN.md`.

How it is built: a library module's रत्न part is in `stdlib/` (built into
the binary with `go:embed`), and its Go part is in `internal/core/lib_*.go`. Go
functions for a module are registered with `addNative`, not as builtins:
the bytecode refers to a builtin by a one-byte position, so there is room
for only about 255 builtins.

## Errors are in Nepali too

```
✗ लाइन ३: शब्द + संख्या गर्न मिल्दैन। सुझाव: "... #{मान}" वा शब्द(मान) लेख्नुस्
✗ लाइन ५: 'भने' को ब्लक बन्द गर्न 'सकियो' लेख्नुस्
✗ लाइन ७: फर्काउने मान 'फर्काउ' भन्दा अगाडि लेख्नुस्, जस्तै: न * २ फर्काउ
```

## Examples

`examples/` has 22 programs: hello world, multiplication tables (पहाडा),
FizzBuzz, factorial, Fibonacci, GCD/LCM, prime numbers (रुढ संख्या), Armstrong
numbers, Collatz, palindromes, Tower of Hanoi, binary search, bubble sort and
quicksort, Pascal's triangle, word count, interest, a grade sheet, a
guessing game, and a small web server (`वेब_सर्भर.ra`) that serves HTML pages. [`examples/README.md`](examples/README.md) lists them in a
suggested reading order.

## How it is built

Two books, two engines. *Writing An Interpreter In Go* gives the front half
and the tree-walking evaluator. *Writing A Compiler In Go* gives the bytecode
compiler and the virtual machine (VM):

```
                                       ┌─► evaluator  (walks the AST)          ┐
source ─► lexer ─► tokens ─► parser ─► AST                                      ├─► core ─► result
          (runes)            (Pratt)   └─► compiler ─► bytecode ─► vm (stack)  ┘  (rules + builtins)
```

`-engine=vm` (the default) or `-engine=eval` picks one. Both use package
`core` for what values do (`+`, `==`, `[ ]`, the builtins, every error
message), so they give the same results and the same Nepali errors.
`internal/engine/engine_test.go` checks this: about 120 small programs, every example,
the benchmarks, and the self-hosted interpreter must print the same thing on
both engines.

| Folder | Book chapter | What is different from Monkey |
|---|---|---|
| `cmd/ratna/` | — | the `ratna` command: flags, runs a file or the REPL |
| `internal/token/` | I·1 | Nepali keywords, `NEWLINE` token |
| `internal/lexer/` | I·1 | reads **runes**, not bytes. Accepts vowel signs and halant inside names, `०-९` digits, `।` |
| `internal/ast/` | I·2 | nodes for loops, assignment, method calls, interpolation |
| `internal/parser/` | I·2 | the same Pratt loop. SOV word order (see below). Errors in Nepali |
| `internal/object/` | I·3, II·7–9 | Nepali type names, ordered hashes, numbers printed with `०-९`. Closures hold **Cells** |
| `internal/core/` | — | the shared rules: operators, indexing, builtins, error messages |
| `internal/evaluator/` | I·3–4 | implicit return, loops, closures |
| `internal/code/` | II·2 | the bytecode: 53 opcodes (Monkey has 30) |
| `internal/compiler/` | II·2–9 | a scope pre-pass, a line table, loops, `x.नाम` calls |
| `internal/vm/` | II·2–9 | the stack machine. Builtins can call back into it (`बदल`, `छान`) |
| `internal/engine/` | II·10 | picks an engine; compares them in tests |
| `internal/nepali/` | — | splits text into letters (अक्षर) |

(I = the interpreter book, II = the compiler book.)

### What the VM adds to the compiler book

| रत्न has | The book's Monkey | How the VM does it |
|---|---|---|
| `हुन्जेल`, `मा हरेक`, `रोक`, `अर्को` | no loops | jumps; `OpIterStart` / `OpIterNext` for `हरेक`; `रोक` jumps are patched at the loop's end |
| a closure that **changes** an outer variable: `गन += १` inside `काम()` | closures copy values | the shared variable lives in a **Cell** (`OpNewCell`, `OpGetFree`, `OpSetFree`), so both sides see the change |
| `काम नाम` is isolated (Ruby `def`), `काम()` is not (Ruby block) | one kind of function | `internal/compiler/scope.go` decides before compiling which function owns each name |
| a local that shadows a global still means the global until it is set | — | `OpGetLocalOr` falls back to the global or builtin |
| `लाइन ५: …` in every error | no line numbers | a **line table**: the source line of every bytecode byte |
| `x.नाम(क)` = `नाम(x, क)`; `शब्दकोश.नाम` reads a key | no methods | `OpMethod` tries the key first, then calls the function |
| `बदल`, `छान` call your function | builtins never call back | the VM implements `object.Caller`: a builtin starts a nested run |
| every statement has a value (`भने` returns one) | expression statements only | each statement is compiled as "leave a value" or "leave nothing" |

See the bytecode of any program with `-dis`:

```
$ ratna -dis दोब्बर.ra          # काम दोब्बर(न) न * २ सकियो …
-- constant 1 --
== काम दोब्बर(न) ==
0000 OpGetLocal 0                    लाइन २
0002 OpConstant 0                    लाइन २
0005 OpMul                           लाइन २
0006 OpReturnValue                   लाइन २
```

### How the parser handles verb-last order

- **`भने` is an infix operator** in the Pratt table, with the lowest
  precedence. When the parser meets it, everything parsed so far is the
  condition: its left side. That's how `उमेर >= १८ र नागरिक भने` reads the whole
  condition first.
- **The other keywords come after an expression.** The parser first reads an
  expression, then looks at the next word to decide what the statement is: `=`
  means assignment, `हुन्जेल` a loop, `मा हरेक` a for-each, `फर्काउ` a return,
  and any other name is a verb, which becomes a call (`"नमस्ते" भन` → `भन("नमस्ते")`).
  See `finishStatement` in `internal/parser/parser.go`.

### Unicode notes

- A Devanagari word mixes **letters** (क, अ) with **marks** (ा ि ् ं). Go's
  `unicode.IsLetter` returns false for marks, so names must also allow
  `unicode.IsMark`. Otherwise `क्षमा` would split apart.
- `"नमस्ते"` is 6 code points (न म स ् त े) but 3 letters (न म स्ते).
  `nepali.Aksharas` groups a letter with its marks, and joins consonants
  linked by halant. `लम्बाइ`, `उल्टो`, indexing and `हरेक` over text all use it.
- Not handled yet: Unicode normalization. For example, `क़` can be typed as one
  code point or as `क` + `़`, and the two forms count as different names.

## रत्न in रत्न (self-hosting)

`selfhost/रत्न.ra` is a second रत्न interpreter, written in रत्न itself. It
runs on the Go interpreter and gives exactly the same output and error messages.

```sh
ratna selfhost/रत्न.ra                        # REPL
ratna selfhost/रत्न.ra examples/फिबोनाची.ra     # run a file
ratna selfhost/रत्न.ra selfhost/रत्न.ra examples/नमस्ते.ra   # it can run itself
go test -run SelfHost ./tests                       # compare it with Go on every example
```

```
ratna (Go) ─runs─► selfhost/रत्न.ra ─runs─► your program.ra
                   lexer ─► Pratt parser ─► tree-walking evaluator
```

- **Lexer.** `टुक्रा(स्रोत, "")` splits text into code points. Character
  classes are range checks like `"क" <= च र च <= "ह"`. This works because
  UTF-8 strings compare in code-point order.
- **Values.** Numbers, text, `सही`/`गलत`/`खाली` and lists are the host's own
  values. A शब्दकोश, a काम, a builtin, and the signals (return, break, next,
  error) are wrapped in a host शब्दकोश with a `प्र` (kind) key.
- **Never compare two wrapped values with `==` in the host.** A function's
  environment contains the function, so the host would try to print a cycle
  forever. The interpreter has its own `बराबर?` instead.
- **Builtins** check types first, then call the host's builtin. Without the
  check, a host error would stop the whole interpreter.
- **Recursion limit.** The host stops at 10,000 nested calls. The रत्न
  interpreter counts how deep `मूल्य` (eval) is, and stops at 3,000. This gives
  a clean error that names your line, before the host limit.
- **Speed.** Each layer of interpretation costs about 150–200×. `fib(24)`
  takes 0.03 s on the Go interpreter and 5.2 s on `रत्न.ra`. That's why
  `go test` skips `संख्याका_खेल.ra` (6 s in Go) unless `RATNA_SLOW=1` is set.

## Benchmarks

`bench/` has the same three programs written in रत्न, Python, Ruby, Go and Rust:

| Program | Tests |
|---|---|
| `fib` | `fib(30)`, about 1.6 million function calls |
| `loop` | a `हुन्जेल` loop with 3 million steps of arithmetic |
| `list` | build 200,000 items, then `बदल`, `छान`, `जम्मा` |

Median of 5 runs on an Apple M-series Mac (`python3 bench/run.py`):

| | रत्न eval | **रत्न VM** | Python | Ruby | Go | Rust |
|---|---|---|---|---|---|---|
| fib | 409 ms | **90 ms** | 59 ms | 88 ms | 9 ms | 6 ms |
| loop | 290 ms | **127 ms** | 189 ms | 110 ms | 5 ms | 4 ms |
| list | 55 ms | **22 ms** | 30 ms | 52 ms | 10 ms | 7 ms |

The VM is 2.3–4.6× faster than the evaluator. It runs about as fast as
Ruby, and faster than Python on `loop` and `list`.

```sh
python3 bench/run.py        # builds everything, checks all answers match, times each
python3 bench/run.py -n 10  # more runs for steadier numbers

go test ./internal/vm ./internal/evaluator -bench=Fib20 -benchmem               # the two engines side by side
go test ./internal/vm -bench=Fib -cpuprofile=cpu.out && go tool pprof -top vm.test cpu.out
```

## Versions

Releases follow [semantic versioning](https://semver.org). While the version
starts with 0, the language may still change between releases.
[`CHANGELOG.md`](CHANGELOG.md) lists what each release contains, and
`ratna -version` shows which one you have.

To make a release: update `Version` in `internal/version/version.go` and
`CHANGELOG.md`, commit, then tag and build the archives:

```sh
git tag -a v0.2.0 -m "रत्न v0.2.0" && git push origin v0.2.0
scripts/release.sh 0.2.0     # writes dist/*.tar.gz, *.zip and checksums.txt
gh release create v0.2.0 dist/* --title "रत्न v0.2.0" --notes-file <notes>
```

## License

[MIT](LICENSE) © 2026 Bishal Ramdam
