# Tooling: editors, typing Nepali, terminal

| Tool | Folder | Status |
|---|---|---|
| Syntax highlighting, auto-indent, snippets | `editors/ratna-vscode/` | works in VS Code and JetBrains (TextMate bundle) |
| GoLand Live Templates (`bhane` + Tab → `भने`) | `editors/goland/` | installed in GoLand 2026.3 |
| GoLand Nepali typing plugin (`namaste` → `नमस्ते` as you type) | `editors/goland-nepali-typing/` | installed (v0.2.0) |
| English letters → Nepali in the terminal | `internal/repl/` (`:ne`), `main.go` (`-roman`) | built in |

## Syntax highlighting (`editors/ratna-vscode/`)

- A TextMate grammar: `editors/ratna-vscode/syntaxes/ratna.tmLanguage.json`.
- **JetBrains:** Settings → Editor → TextMate Bundles → **+** → the folder.
  **VS Code:** link the folder into `~/.vscode/extensions/`.
- Word edges use `(?<![\p{L}\p{M}\p{N}_])` instead of `\b`, because `\b`
  breaks a Devanagari word at a vowel sign. So `काम` is a keyword but
  `कामहरू` is not.
- When you add a builtin, add its name to the builtins list in the grammar.
  It knows every builtin up to `ल्याउ`.
- Tested with `vscode-textmate` + `vscode-oniguruma` (the engine VS Code
  uses). The test script isn't kept in the repo.

## GoLand Live Templates (`editors/goland/`)

- `Ratna.xml` holds 44 word templates and 7 block templates (`def`, `fn`,
  `if`, `ifelse`, `while`, `each`, `puts`).
- Install: copy it into `~/Library/Application Support/JetBrains/GoLand2026.3/templates/`
  and restart.
- They predate `सर्भर`, `सुरक्षित` and `ल्याउ`, so those have no template yet.
- When the Nepali typing plugin is on, letters convert as you type, so the
  templates only expand in English mode (⌃⌥K).

## GoLand Nepali typing plugin (`editors/goland-nepali-typing/`)

- **Build and install:** `./build.sh test` (81 tests) and `./build.sh install`,
  then restart GoLand.
  - It compiles against GoLand's own JBR and libraries; no Gradle.
  - It installs to `plugins/ratna-nepali-typing/lib/` (folder layout).
- **⌃⌥K** switches Nepali ⇄ English. GoLand already uses ⌃⌥N.
- It works only in `.ra` files.
- **Design:** `NepaliTypedActionHandler` sits **in front of** the completion
  popup's key handler (`order="after lookup, after inline.completion"`).
  Before v0.2.0 the popup typed the plain letter itself ("ko" → "कo").
  After converting a letter, the plugin asks for a new popup, so completion
  still works.
- Backspace inside a word removes the last English letter
  (`NepaliBackspaceHandler`).
- The conversion rules are in `Lipi.java`, the same rules as
  `internal/nepali/roman.go`.

### The typing rules (short)

| Rule | Example |
|---|---|
| Two consonants in a row join | `st` → स्त; type the `a` to keep them apart: `maanaharuu` → मानहरू |
| A vowel after a vowel is a full letter | `pharkaau` → फर्काउ (`au` is औ) |
| Capitals: hard letters and long vowels | `T D N Sh` → ट ड ण ष; `A I U` → ा ी ू; `M` ं, `~` ँ, `H` ः, `^` half letter |
| Digits and `\|` | `5` → ५, `\|` → । |

The full table is in `editors/goland-nepali-typing/README.md`.

## Typing Nepali in the terminal

```
ratna                 # REPL
रत्न> :ne             # English letters → Nepali, converted when you press Enter
रत्न(ne)> "namaste" bhan
  → "नमस्ते" भन
नमस्ते
रत्न(ne)> :en         # back to English
```

`ratna -roman file.ra` runs a whole file written in English letters. It
converts **everything**, including text in strings, so switch back (`:en`)
for English text.

## Terminal setup (Ghostty on this Mac)

JetBrainsMono has no Devanagari letters, so Ghostty picks a fallback font
for each letter, and conjuncts like स्ते can break. In
`~/.config/ghostty/config`:

```
font-family = JetBrainsMono Nerd Font
font-family = Devanagari Sangam MN     # a real Devanagari fallback (installed on macOS)
macos-option-as-alt = left             # was "true": the right Option key can type Nepali letters again
```

Every terminal draws text in a fixed-width grid, so Devanagari will never
look perfect in a terminal. GoLand's editor renders it better.

## The `ratna` command

- `go install ./cmd/ratna` puts it in `~/go/bin`, which `~/.zshrc` adds to PATH
  (line 193).
- The command is `ratna`. You can add `alias ratan=ratna` yourself if you
  like; Claude is not allowed to edit `~/.zshrc`.
