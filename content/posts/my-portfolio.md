---
title: "My-Portfolio: this site"
date: 2026-12-02
tags: [project, go, meta]
summary: "My portfolio and blog: a Go server with no framework, Markdown posts indexed in SQLite, and a pink-on-black design."
---

My-Portfolio is the site you're reading. I built it to learn Go's standard
library properly, without a web framework doing the work for me.

## What it does

- **Projects:** every card comes from a Markdown file in `content/projects/`,
  and every project has a post like this one with the same name. The server
  refuses to start if one is missing, so a card's title link can't break.
- **Blog:** posts are Markdown files with a few lines of YAML on top. They're
  rendered to HTML with syntax highlighting, listed newest first, and grouped
  by tag.
- **Drafts:** a post marked `draft: true` only appears when the server runs
  with `-dev`.

## How it's built

- **Go standard library:** `net/http` with Go 1.22 routing and `html/template`
  for pages.
- **SQLite as an index:** the Markdown files are the source of truth. On every
  start, the server rebuilds the database from them inside one transaction,
  which makes lists, tags and drafts simple queries.
- **Plain CSS:** three colors, a falling LED-rain background, and buttons
  adapted from Uiverse.io. No CSS framework, and no JavaScript.
- **Tests:** table-driven tests for the parsers, and database tests that run
  against a throwaway copy in a temp folder.

## The build, step by step

I wrote up each stage as I went:

1. [Starting from an empty folder](/blog/a-go-server-with-no-framework):
   the server and templates.
2. [Markdown in, HTML out](/blog/markdown-in-html-out): turning files into
   posts.
3. [SQLite as an index](/blog/sqlite-as-an-index): the database, tags and
   drafts.
4. [The one-word bug](/blog/the-one-word-bug): a refactor and the test that
   caught my mistake.
5. [Giving it a look](/blog/giving-it-a-look): the design, and two CSS bugs.
