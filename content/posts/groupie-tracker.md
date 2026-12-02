---
title: "Groupie Tracker: a music API as a website"
date: 2026-10-20
tags: [project, go]
summary: "A team project that turns a public API of bands and concerts into a gallery with artist pages, filters and a random-artist button."
---

Groupie Tracker takes a public API with data on bands (members, first album,
creation year, and every concert location and date) and turns it into a
website you can browse. It was a team project for three; my part was the
HTML templates and the CSS.

## What it does

- **Gallery:** the home page shows every artist as a card with a picture and
  name.
- **Artist pages:** each band's page shows its members, first album, creation
  year, and every concert location with its dates.
- **Filters:** narrow the gallery by creation year range, first album year
  range, number of members, and concert locations.
- **Random artist:** one button that jumps to a random band's page.

## No JavaScript

The first version filtered in the browser with JavaScript. The final version
replaced that with Go. The filter form is a normal `GET` request, the server
applies the filters and sends back the finished page. Every interaction is a
plain request and response, so the site works with JavaScript turned off and
all the logic lives in one place.

## Keeping the API in check

The server fetches the `artists` and `relation` endpoints and caches them in
memory for 10 minutes, behind a mutex so parallel requests don't fetch at the
same time. If the API goes down, the server keeps serving the last good copy.
If there is no copy yet, the user gets an error page instead of a crash.

## My part: templates and CSS

- Three templates (the gallery, the artist page and the error page), all
  rendered with `html/template` so text from the API is escaped safely.
- The styling for the cards, the artist pages and the filter panel.
- Concert dates in a scrollable box per location, so bands with long tours
  don't stretch the page.

## What I learned

- Working inside someone else's data model and routes, and agreeing on what
  each template receives.
- Server-rendered forms can do most of what people reach for JavaScript for.
- Planning for an outside service failing, not just for it working.
