# रत्न उदाहरणहरू (Examples)

Run any example from the `ratna` folder:

```sh
go run ./cmd/ratna examples/फिबोनाची.ra
```

From inside `examples/`, point `go run` at the parent folder first:

```sh
go run .. फिबोनाची.ra
```

`go test .` runs every example (except the interactive game and the web
server) and checks part of its output, so the examples always work with the
current language.

## Suggested reading order

The list goes from simplest to most advanced. Each example adds one new idea.

| # | File | Famous problem | New idea it shows |
|---|---|---|---|
| 1 | `नमस्ते.ra` | Hello, World | `"…" भन`, variables, `"#{…}"` |
| 2 | `पहाडा.ra` | Multiplication tables | `काम`, `१..१० मा हरेक क` |
| 3 | `फिजबज.ra` | FizzBuzz | `… भने / नत्र … भने / नत्र`, `%` |
| 4 | `फ्याक्टोरियल.ra` | Factorial | recursion vs. loop, `१ फर्काउ`, `*=` |
| 5 | `फिबोनाची.ra` | Fibonacci | recursion with two calls |
| 6 | `म_स_ल_स.ra` | GCD and LCM (Euclid) | `… हुन्जेल`, lists of lists |
| 7 | `रुढ_संख्या.ra` | Sieve of Eratosthenes | list changes `सूची[क] = …`, nested loops |
| 8 | `संख्याका_खेल.ra` | Digit sum, reverse, Armstrong and perfect numbers | functions as values: `छान(आर्मस्ट्रङ?)` |
| 9 | `कोलाट्ज.ra` | Collatz conjecture | `/=`, `ठूलो`, `जोड(" → ")` |
| 10 | `पालिन्ड्रोम.ra` | Palindromes | Nepali letters (अक्षर), `उल्टो` |
| 11 | `शब्द.ra` | Counting Nepali letters | why `"नमस्ते"` has ३ letters |
| 12 | `हनोईको_धरहरा.ra` | Tower of Hanoi | recursion that returns a count |
| 13 | `बाइनरी_सर्च.ra` | Binary search | `"…" फर्काउ` from inside a loop |
| 14 | `सर्टिङ.ra` | Bubble sort and quicksort | swapping, `होइन साटियो भने`, `रोक` |
| 15 | `ढाँचा.ra` | Star pyramid, diamond, Pascal's triangle | text `*` number, building rows |
| 16 | `पसल.ra` | Fruit shop | शब्दकोश, `बदल`, `छान`, method chains |
| 17 | `शब्द_गणना.ra` | Word count | `टुक्रा`, `गिन्ती[श] = (गिन्ती[श] वा ०) + १` |
| 18 | `ब्याज.ra` | Simple and compound interest | decimals, `गोलाइ` |
| 19 | `मार्कसिट.ra` | NEB-style grade sheet | `… भने "पास" नत्र "फेल" सकियो` as a value |
| 20 | `गन्ती.ra` | Counter (closure) | closures, `सही हुन्जेल`, `रोक`, `अर्को` |
| 21 | `अनुमान_खेल.ra` | Number-guessing game | `सोध` (input), `चिट्ठा` (random) |
| 22 | `वेब_सर्भर.ra` | Web server with HTML pages | `सर्भर`, routes by `बाटो`, `सुरक्षित` (safe HTML), a ४०४ page |
| 23 | `शब्दकोशमा_काम.ra` | Functions stored in a शब्दकोश | `हिसाब.दोब्बर(४)` calls the function in a key |
| 24 | `मोड्युल/मुख्य.ra` | A program in two files | `ल्याउ` brings in `मोड्युल/हिसाब.ra`; `_` names are private |

## Things to try

- `पहाडा.ra`: print the tables from २ to २० instead of three.
- `रुढ_संख्या.ra`: change `सीमा` to १००० and count the primes. (The answer should be १६८.)
- `ढाँचा.ra`: draw a hollow square with `"*"` and `" "`.
- `मार्कसिट.ra`: add yourself as a fourth student, and print the class topper.
- `मोड्युल/`: add a function `छुट(रकम, प्रतिशत)` to `हिसाब.ra` and call it from `मुख्य.ra`.
- `वेब_सर्भर.ra`: run it, open http://localhost:8080 in a browser, and add a new page at `/बारेमा` (about me).
- Write a new one: **leap year** (लिप वर्ष). A year is a leap year if it divides by ४, except
  years that divide by १०० unless they also divide by ४००.
