---
title: "Groupie Tracker"
summary: "A Go web app that turns a public music API into a browsable gallery of artists, concerts and dates, with search."
stack: [go, html, css]
repo: "https://github.com/Mr-Mooncake/groupie-tracker-filters"
image: "/static/img/projects/groupie-tracker.png"
weight: 2
---

Fetches artist and concert data from a REST API and presents it as a website,
using only Go's standard library.

## Features

- Artist gallery with a detail page for each band: members, first album, and
  every concert location with its dates
- Search across the data, and a random-artist button
- Server-rendered with `html/template`, no JavaScript needed
- Central error handling, so bad requests or a failing API never crash the server
