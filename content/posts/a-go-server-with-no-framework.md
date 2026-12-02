---
title: "Starting from an empty folder: a Go server with no framework"
date: 2026-11-23
tags: [go, meta]
summary: "Day one of building this site: Go's standard library, the new 1.22 router, and one template set per page."
---

This site started as an empty folder and a rule: no web framework. Go's standard
library already has an HTTP server and a template engine, so I wanted to see how
far those two go on their own.

## Routing with Go 1.22

Go 1.22 added methods and wildcards to the built-in router, which used to be the
main reason people reached for a third-party one. Routes now read like this:

```go
mux.HandleFunc("GET /{$}", a.page("home", "Home"))
mux.HandleFunc("GET /about", a.page("about", "About"))
mux.HandleFunc("/", a.notFound) // anything that didn't match above
```

`{$}` means "exactly `/`", so the home page doesn't swallow every other path.
Anything left over falls through to a custom 404 page.

## One template set per page

`html/template` has a gotcha: if every page defines a block called `content` and
you parse them all together, the last one wins. The fix is to give each page its
own set, made of the shared layout plus that one page:

```go
pages[name] = template.Must(template.ParseFiles(
	"templates/base.html",
	"templates/"+name+".html",
))
```

## Render to a buffer first

If a template fails halfway through, writing straight to the response sends half
a page with a `200 OK`. Rendering into a `bytes.Buffer` first means an error can
still become a clean `500`, and only a finished page is ever sent.

## What day one ended with

A server on `:8080`, a shared layout with a header and footer, Home, About and a
404 page, static files under `/static/`, and a Makefile with `run`, `build` and
`test`. Not much to look at, but every later feature plugged into this skeleton.
