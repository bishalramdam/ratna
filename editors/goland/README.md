# Typing रत्न in GoLand (or PyCharm, WebStorm)

There are two kinds of Nepali in a `.ra` file, and each has its own fix:

| What | Example | Fix |
|---|---|---|
| Keywords and builtins (44 fixed words) | `भने`, `सकियो`, `भन`, `लम्बाइ` | Live Templates: type `bhane`, press Tab |
| Your own names and text | `उमेर`, `"नमस्ते"` | a macOS Nepali keyboard, plus word completion |

## 1. Live Templates (keywords without switching keyboards)

> With the Nepali typing plugin (`editors/goland-nepali-typing`) switched on,
> letters turn into Nepali as you type, so these templates won't expand.
> They're for English mode (⌃⌥K), or for when the plugin isn't installed.

Install: copy `Ratna.xml` into the IDE's `templates` folder, then restart the IDE.

```sh
cp editors/goland/Ratna.xml ~/Library/Application\ Support/JetBrains/GoLand2026.3/templates/
```

Then type the abbreviation and press **Tab**:

| Type | Get | | Type | Get | | Type | Get |
|---|---|---|---|---|---|---|---|
| `kaam` | काम | | `sahi` | सही | | `bhan` | भन |
| `sakiyo` | सकियो | | `galat` | गलत | | `lambai` | लम्बाइ |
| `bhane` | भने | | `khali` | खाली | | `thap` | थप |
| `natra` | नत्र | | `ra` | र | | `jod` | जोड |
| `hunjel` | हुन्जेल | | `wa` | वा | | `badal` | बदल |
| `harek` | हरेक | | `hoina` | होइन | | `chhan` | छान |
| `maa` | मा | | `rok` | रोक | | `chha` | छ? |
| `pharkau` | फर्काउ | | `arko` | अर्को | | `sankhya` | संख्या |

The rest follow the same idea: `sodh`, `hatau`, `pahilo`, `antim`, `ulto`,
`milau`, `jamma`, `sanchaharu`, `manharu`, `kisim`, `shabda`, `dashamlab`,
`tukra`, `golai`, `thulo`, `sano`, `chittha`, `file_padh`, `tarkaharu`, `niska`.

Whole blocks (Tab moves between the blanks):

| Type | Get |
|---|---|
| `def` | `काम नाम(…)` … `सकियो` |
| `fn` | `काम(x) … सकियो` |
| `if` | `… भने` … `सकियो` |
| `ifelse` | `… भने` … `नत्र` … `सकियो` |
| `while` | `… हुन्जेल` … `सकियो` |
| `each` | `… मा हरेक x` … `सकियो` |
| `puts` | `"…" भन` |

Press **⌘J** to see the whole list while typing.
If Tab does nothing in a `.ra` file, open Settings → Editor → Live Templates →
**Ratna**, and under "Applicable in" tick **Other** (or **Everywhere**).

## 2. A Nepali keyboard (for names and text)

macOS has these built in. Add one in System Settings → Keyboard →
Text Input → Edit… → **+** → Nepali:

- **Nepali**: the traditional layout, if you already type Nepali.
- **Devanagari – QWERTY**: keys follow English sounds (k → क, m → म).
  This is the easiest to learn from an English keyboard.
- **Nepali – IS16350**: the newer government standard layout.

Switch between English and Nepali with **Fn/🌐** or **⌃Space**.

## 3. Type each name only once

GoLand can finish words that already appear in the file. Type the first
letter or two of a name, for example `उ`, then press **⌥/** (Cyclic Expand Word).
GoLand cycles through `उमेर`, `उल्टो`, … from the open file. So you type a
Nepali name in full once, and complete it after that.
