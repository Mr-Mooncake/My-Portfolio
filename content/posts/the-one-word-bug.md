---
title: "The one-word bug: CutPrefix vs CutSuffix"
date: 2026-11-29
tags: [go, testing]
summary: "Refactoring the frontmatter parser, a file with no trailing newline, and why table-driven tests found the mistake in seconds."
---

When I added projects to the site, they needed the same frontmatter parsing as
posts. So I pulled the splitting logic out of `parsePost` into its own function,
`splitFrontmatter`, that takes bytes and returns the YAML and the body.

## The edge case

One of my project files had no body and no newline after the closing `---`.
The original check looked for `\n---\n`, so that file failed with "frontmatter
is not closed". The fix: if the normal split fails, check whether the file simply
*ends* with `\n---`.

I typed it as:

```go
meta, ok = bytes.CutPrefix(rest, []byte("\n---"))
```

It compiled. It looked right. It was wrong. `CutPrefix` asks whether the text
*starts* with `\n---`, which it never does, because the YAML comes first. It
needed to be `CutSuffix`.

## How the test caught it

The new function got a table-driven test: a slice of cases, each with an input
and the expected result, run in a loop with `t.Run`:

```go
tests := []struct {
	name     string
	input    string
	wantMeta string
	wantBody string
	wantErr  bool
}{
	{name: "normal file", input: "---\ntitle: \"Hi\"\n---\nHello\n", ...},
	{name: "empty body, no trailing newline", input: "---\ntitle: \"Hi\"\n---", ...},
	{name: "windows line endings", input: "---\r\ntitle: \"Hi\"\r\n---\r\nHello\r\n", ...},
	// ...
}
```

Five cases passed and one failed, by name:
`TestSplitFrontmatter/empty_body,_no_trailing_newline`. That pointed straight
at the fallback branch, and the fix was one word.

## What I took from it

- Refactor first, then run the old tests to prove nothing changed.
- Name every test case after the situation it covers. The failure message then
  tells you where to look.
- Write the weird inputs down as cases: missing newline, Windows `\r\n` line
  endings, no opening `---`. Those are exactly the ones I would have forgotten.
