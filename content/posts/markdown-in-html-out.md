---
title: "Markdown in, HTML out"
date: 2026-11-27
tags: [go, markdown]
summary: "How a blog post goes from a .md file with YAML frontmatter to a rendered page, and why the files are the source of truth."
---

I wanted to write posts in plain Markdown files, keep them in Git, and have the
server turn them into pages. No admin panel, no database editing.

## The post format

Every post starts with a block of YAML between two `---` lines:

```yaml
---
title: "Markdown in, HTML out"
date: 2026-11-27
tags: [go, markdown]
summary: "One sentence for the post list."
draft: false
---
```

The slug comes from the filename, so `markdown-in-html-out.md` becomes
`/blog/markdown-in-html-out`. One less field to keep in sync.

## Parsing a post

`parsePost` does four things in order:

1. Read the file.
2. Split it into the YAML part and the Markdown part.
3. Unmarshal the YAML into a `Post` struct, and reject the file if `title` or
   `date` is missing.
4. Render the Markdown body to HTML with [goldmark](https://github.com/yuin/goldmark).

```go
type Post struct {
	Slug    string
	Title   string        `yaml:"title"`
	Date    time.Time     `yaml:"date"`
	Tags    []string      `yaml:"tags"`
	Summary string        `yaml:"summary"`
	Draft   bool          `yaml:"draft"`
	HTML    template.HTML `yaml:"-"`
}
```

The `yaml:"-"` tag tells the YAML parser to leave `HTML` alone, because that
field is filled in after rendering, not read from the file.

## Errors that name the file

Every error is wrapped with the file path, so a typo in one post gives
`content/posts/x.md: title and date are required` instead of a vague failure.
When the server refuses to start, I know exactly which file to open.

## A test before moving on

The first test parses a real post and checks the slug, the date, and that the
HTML contains a heading, bold text and a code block. Small, but it caught a
frontmatter mistake the same day.
