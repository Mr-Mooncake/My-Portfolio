---
title: "go-reloaded"
summary: "A Go text-processing tool that fixes punctuation, articles and casing, and converts numbers, driven by inline commands."
stack: [go]
repo: "https://github.com/Mr-Mooncake/go-reloaded"
weight: 4
---

Reads a text file, applies the edit commands written inside it, and writes a
cleaned-up version.

## What it handles

- Inline commands for upper, lower and capitalized words, and hex/binary to decimal
- Punctuation and apostrophe spacing
- Turning "a" into "an" before vowels
- Covered by unit tests
