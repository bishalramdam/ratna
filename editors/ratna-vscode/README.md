# रत्न (Ratna) editor support

Syntax highlighting, auto-indent, comment toggling and snippets for `.ra`
files. It is a TextMate grammar, so the same folder works in VS Code and in
JetBrains IDEs (GoLand, PyCharm, WebStorm …).

## Install

**JetBrains (GoLand, PyCharm, WebStorm):**
Settings → Editor → TextMate Bundles → **+** → choose this folder
(`editors/ratna-vscode`) → OK. Open any `.ra` file.

**VS Code / Cursor:** copy or link this folder into the extensions folder,
then restart the editor:

```sh
ln -s "$PWD/editors/ratna-vscode" ~/.vscode/extensions/ratna-lang.ratna-0.1.0
```

## What gets colored

| Part | Example | TextMate scope |
|---|---|---|
| Block keywords | `भने` `नत्र` `हुन्जेल` `मा हरेक` `सकियो` | `keyword.control.*` |
| Flow | `फर्काउ` `रोक` `अर्को` | `keyword.control.flow` |
| Function definition | `काम फिबोनाची(न)` | `storage.type.function`, `entity.name.function`, `variable.parameter` |
| Loop variables | `सूची मा हरेक क, i` | `variable.parameter.loop` |
| Constants | `सही` `गलत` `खाली` | `constant.language` |
| Word operators | `र` `वा` `होइन` | `keyword.operator.logical` |
| Builtins | `भन` `लम्बाइ` `छ?` … | `support.function.builtin` |
| Calls | `f(x)`, `x.जोड(", ")` | `entity.name.function.*` |
| Dictionary keys | `{नाम: "राम"}`, `मान्छे.नाम` | `variable.other.property` |
| Text and interpolation | `"नमस्ते #{नाम}"`, `\"` | `string.*`, `meta.interpolation`, `constant.character.escape` |
| Numbers | `१२.५`, `42` | `constant.numeric` |
| Comments | `# …` | `comment.line` |

## Snippets

Type the Nepali word or the English one, then Tab: `काम`/`def`, `भने`/`if`,
`नत्र`/`ifelse`, `हुन्जेल`/`while`, `हरेक`/`each`, `भन`/`puts`.

## A note on Devanagari

Regex `\b` (word boundary) treats a vowel sign such as `ा` as the end of a
word. So the grammar never uses `\b`. It uses explicit look-arounds,
`(?<![\p{L}\p{M}\p{N}_])` and `(?![\p{L}\p{M}\p{N}_?])`. That way `काम` lights
up as a keyword, but `कामहरू` and `च२` stay plain names.
