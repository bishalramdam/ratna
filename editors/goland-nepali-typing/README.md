# Nepali typing for GoLand (रत्न नेपाली टाइपिङ)

Type Nepali in `.ra` files with English letters, the way
[lekhnus.com](https://www.lekhnus.com/) works. The word changes as you type:

```
n → न    na → न    nam → नम    namas → नमस    namast → नमस्त    namaste → नमस्ते
```

- Works only in `.ra` files. Other files are not affected.
- **⌃⌥K** (Edit → Toggle Nepali Typing) switches between Nepali and English.
  The choice is remembered after a restart.
- **Backspace** inside a word removes the last English letter: `namast` (नमस्त)
  becomes `namas` (नमस), not नमस्.
- A space, symbol, or moving the cursor finishes the word.
- Digits become Nepali digits (`5` → `५`), and `|` becomes `।`. रत्न reads both.

## Install

```sh
./build.sh test       # check the letter rules (81 tests)
./build.sh install    # build and copy into GoLand's plugins folder
```

Then restart GoLand. It builds with the Java compiler and libraries that come
with GoLand: no Gradle, nothing to download.

## The rules

| Type | Get | | Type | Get | | Type | Get |
|---|---|---|---|---|---|---|---|
| `k` | क | | `T` | ट | | `p` | प |
| `kh` | ख | | `Th` | ठ | | `ph`, `f` | फ |
| `g` | ग | | `D` | ड | | `b` | ब |
| `gh` | घ | | `Dh` | ढ | | `bh` | भ |
| `NG` | ङ | | `N` | ण | | `m` | म |
| `c`, `ch` | च | | `t` | त | | `y` | य |
| `chh` | छ | | `th` | थ | | `r` | र |
| `j` | ज | | `d` | द | | `l` | ल |
| `jh` | झ | | `dh` | ध | | `w`, `v` | व |
| `NY` | ञ | | `n` | न | | `sh` / `Sh` / `s` | श / ष / स |
| `ksh`, `x` | क्ष | | `gy` | ज्ञ | | `h` | ह |

| Vowel | Alone | After a consonant | | Mark | Get |
|---|---|---|---|---|---|
| `a` | अ | क (nothing added) | | `M` | ं (`saMkhyaa` → संख्या) |
| `aa`, `A` | आ | का | | `~` | ँ (`hu~` → हुँ) |
| `i` | इ | कि | | `H` | ः |
| `ii`, `ee`, `I` | ई | की | | `^` | ् half letter (`garnus^` → गर्नुस्) |
| `u` | उ | कु | | `\|` | । |
| `uu`, `oo`, `U` | ऊ | कू | | | |
| `e` | ए | के | | | |
| `ai` | ऐ | कै | | | |
| `o` | ओ | को | | | |
| `au` | औ | कौ | | | |
| `R` | ऋ | कृ | | | |

Three rules explain everything else:

1. **Two consonants in a row join:** `st` → स्त, `tr` → त्र. To keep them
   apart, type the `a` between them: `maanaharuu` → मानहरू (but
   `maanharuu` → मान्हरू).
2. **A vowel after a vowel is a full letter:** `hoina` → होइन,
   `pharkaau` → फर्काउ. (`pharkau` gives फर्कौ, because `au` is औ.)
3. **Upper case is for the "hard" letters** `T Th D Dh N Sh`, the long vowels
   `A I U`, and `R M H NG NY`. Any other capital reads as small: `Bhaai` → भाइ.

## रत्न words

| Type | Get | | Type | Get | | Type | Get |
|---|---|---|---|---|---|---|---|
| `kaam` | काम | | `sahii` | सही | | `bhan` | भन |
| `sakiyo` | सकियो | | `galat` | गलत | | `lambaai` | लम्बाइ |
| `bhane` | भने | | `khaalii` | खाली | | `joD` | जोड |
| `natra` | नत्र | | `ra` | र | | `chhaan` | छान |
| `hunjel` | हुन्जेल | | `waa` | वा | | `saMkhyaa` | संख्या |
| `harek` | हरेक | | `hoina` | होइन | | `saa~chaaharuu` | साँचाहरू |
| `maa` | मा | | `rok` | रोक | | `chiTThaa` | चिट्ठा |
| `pharkaau` | फर्काउ | | `arko` | अर्को | | `phaail_paDh` | फाइल_पढ |

`chha?` gives `छ?`: the `?` ends the word and is typed as is.
