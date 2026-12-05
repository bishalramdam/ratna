# Changelog

All notable changes to रत्न are listed here. Versions follow
[semantic versioning](https://semver.org): while the major number is 0, the
language may still change between minor versions.

## [0.1.0] - 2026-12-05

The first public release.

### Language
- Nepali keywords and verb-last (subject–object–verb) word order, in a Ruby-like style.
- Numbers in Nepali digits, text, lists, dictionaries, ranges (`०..१०`), functions and closures.
- Text interpolation: `"नमस्ते #{नाम}"`.
- Modules with `ल्याउ`: your own `.ra` files (`"./हिसाब.ra" ल्याउ`) and the
  built-in standard library. Names starting with `_` stay private.
- Every error message is in Nepali, and points at the line in your program.

### Engines
- A bytecode compiler and stack VM (the default; 53 opcodes), about as fast as Ruby.
- A tree-walking evaluator (`-engine=eval`). Both engines give the same output for
  every test program.
- `-dis` shows the bytecode; `-roman` runs code typed in English letters.

### Standard library
- 31 built-in functions, including a web server (`सर्भर`).
- Modules: `गणित` (math), `नेपाली` (numbers in Nepali words, rupees),
  `सूची` (lists), `पाठ` (text).

### Tools
- An interactive prompt (REPL), with `:ne` to type Nepali in English letters.
- Syntax highlighting for VS Code and JetBrains IDEs (`editors/`).
- Nepali typing and keyword templates for GoLand (`editors/`).
- रत्न written in रत्न: a self-hosted interpreter in `selfhost/`.
- A public Go API (`api/`) for programs that embed or extend रत्न.
- `ratna -version`.

[0.1.0]: https://github.com/bishalramdam/ratna/releases/tag/v0.1.0
