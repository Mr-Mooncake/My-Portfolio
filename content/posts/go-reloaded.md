---
title: "go-reloaded: a text fixer driven by inline commands"
date: 2026-09-01
tags: [project, go]
summary: "A Go tool that reads a text file, follows the edit commands written inside it, and fixes punctuation, articles and casing."
---

go-reloaded is a command-line text editor with no interface: the instructions
live inside the text itself. You run it with an input and an output file:

```bash
go run . sample.txt result.txt
```

## The commands

Commands sit in brackets right after the word they change:

- `(up)`, `(low)` and `(cap)` change the case of the word before them, and
  `(up, 3)` applies to the three words before it.
- `(hex)` and `(bin)` turn the number before them into decimal, so
  `1E (hex)` becomes `30`.

On top of the commands, it always cleans up the text:

- Punctuation sticks to the word before it: `hello ,world` becomes
  `hello, world`, and groups like `...` and `!?` stay together.
- Single quotes wrap their words tightly: `' hello '` becomes `'hello'`.
- `a` becomes `an` before a vowel or an `h`.

## How it's built

`Process` runs the text through a fixed pipeline, one small step per file:

```go
text, err := normalizeCommands(text)
words, err := convertNumbers(strings.Fields(text))
words, err = convertCase(words)
text = fixPunctuation(strings.Join(words, " "))
text, err = fixApostrophes(text)
text = fixArticles(text)
```

The order matters. Numbers are converted before casing, and punctuation is
fixed before articles, so each step sees the text in the shape it expects.

Bad commands are reported instead of guessed at. `(UP)` in capitals, or
`(up, 1, 2)` with too many arguments, returns an error that quotes the exact
command.

## What I learned

- Breaking one messy job into small functions that each do one thing, and
  testing each one on its own.
- Regular expressions for finding the commands, and where plain string
  functions are clearer.
- Edge cases are most of the work. `(up, 10)` with only three words before it
  returns a clear error instead of quietly changing the wrong words.
