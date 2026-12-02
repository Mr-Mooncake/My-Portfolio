---
title: "ASCII-Art-Web: big letters in the browser"
date: 2026-09-21
tags: [project, go, docker]
summary: "A team project that puts a web front end on an ASCII art generator: type text, pick a font, and get the art back. Shipped in Docker."
---

ASCII-Art-Web started as a terminal program that prints text as large ASCII
art. With two teammates, I turned it into a website: type some text, pick a
font, press the button, and the art appears on the page.

## How the art is made

Each font is a text file called a banner. There are three: `standard`, `shadow`
and `thinkertoy`. In a banner, every printable character is drawn as a block
8 lines tall. To render a word, the program looks up each letter's block and
joins them side by side, one line at a time:

```text
 _              _   _
| |            | | | |
| |__     ___  | | | |   ___
|  _ \   / _ \ | | | |  / _ \
| | | | |  __/ | | | | | (_) |
|_| |_|  \___| |_| |_|  \___/
```

Newlines in the input start a new row of art.

## The web part

- A Go server built on `net/http` serves the form and handles `POST /ascii-art`.
- `html/template` puts the result back into the page, escaping anything the
  user typed so it can't inject HTML.
- Bad input gets the right status code and an error page: `400` for characters
  the banners don't have, `404` for unknown pages, and `500` if a banner or
  template file is missing or damaged.
- Only the standard library, no outside packages.

## Shipping it in Docker

The Dockerfile uses a multi-stage build. The first stage compiles the Go
binary; the second copies just the binary, banners, templates and CSS into a
small Alpine image. The final image doesn't carry the Go toolchain or the
source code, which keeps it small.

## What I learned

- Splitting a project three ways with Git and keeping it working.
- Handling errors as HTTP status codes instead of crashing.
- Multi-stage Docker builds, image labels, and checking what actually ends up
  inside a container.
