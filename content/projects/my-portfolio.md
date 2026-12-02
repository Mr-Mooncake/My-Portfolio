---
title: "My-Portfolio"                         # required, quoted
summary: "My portfolio and blog: a Go server with Markdown posts indexed in SQLite."  # required, one sentence
stack: [go, sqlite, html, css]                # optional, lowercase
repo: "https://github.com/Mr-Mooncake/My-Portfolio"  # optional, full URL
demo: ""                                      # optional, leave empty until it's deployed
image: "/static/img/projects/my-portfolio.png" # optional, path the browser uses
weight: 1                                     # optional, lower shows first, defaults to 0
---

I built this site to learn Go's standard library without a framework.

## What it does

- Renders Markdown posts with syntax highlighting
- Indexes posts and tags in SQLite on startup
- Hides drafts unless the server runs with `-dev`

## What I learned

Go 1.22 routing, `html/template`, SQL joins, and writing tests with `t.TempDir()`.