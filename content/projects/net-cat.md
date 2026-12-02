---
title: "Net-Cat"
summary: "A group chat server in Go that recreates NetCat: up to 10 people connect with nc, pick a name, and chat with timestamps and history."
stack: [go, tcp, concurrency]
repo: "https://github.com/Mr-Mooncake/net-cat"
image: "/static/img/projects/net-cat.png"
weight: 2
---

A team project that rebuilds NetCat's server-client mode as a TCP group chat,
using only Go's standard library.

## What it does

- Up to 10 clients at once, each in its own goroutine; the 11th is turned away
- Timestamped messages, join and leave notices, and full history for late joiners
- Shared state behind mutexes, and write deadlines so one broken client can't
  block the others

## My part

The client sessions: the welcome screen, the name prompt, the chat loop and
clean exits, plus the broadcast and history replay.
