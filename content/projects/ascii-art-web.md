---
title: "ASCII-Art-Web"
summary: "A browser front end for an ASCII art generator: type text, pick a font, get the art. Built in Go and shipped in Docker."
stack: [go, html, css, docker]
repo: "https://github.com/Mr-Mooncake/ascii-art-web"
image: "/static/img/projects/ascii-art-web.png"
weight: 3
---

A team project (three of us) that wraps a command-line ASCII art generator in a
web interface.

## How it works

- A Go HTTP server handles the form, validates input and renders the result
- Each character maps to an 8-line block from a banner file (standard, shadow or
  thinkertoy), and the blocks are stitched together line by line
- Standard library only, packaged with a Dockerfile
