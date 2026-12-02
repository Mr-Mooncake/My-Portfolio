---
title: "Giving it a look: three colors, CSS rain and two CSS bugs"
date: 2026-12-02
tags: [css, design]
summary: "Turning a plain page into a pink-on-black design, and what a stray brace and a brightness filter taught me about CSS."
---

With the backend working, the site still looked like a default HTML page. This
was the day it got a design.

## Three colors, everywhere

I picked a strict palette and used nothing else, text included:

- `#fe007f` for headings, links, outlines and buttons
- `#0d1216` for the background
- `#e19cbb` for body text

Each is a CSS variable at the top of the stylesheet. Lighter and darker shades
come from the same pink made see-through with `rgba`, so no fourth color sneaks
in. Code blocks use a custom Chroma style built from the same three colors.

## Borrowed components, adapted

The nav buttons, the Code button, the GitHub button and the background all
started as components from [Uiverse.io](https://uiverse.io). Each needed the
same three changes: rename the classes so they couldn't clash, recolor them to
the palette, and turn `<button>`s into `<a>` links where they go to a URL.

## Bug one: a stray brace

After one change, every link on the site turned browser-default purple. The
cause was a single extra `}` a few lines above `a { color: ... }`. CSS doesn't
throw errors. It quietly drops the rule that follows the mistake. Now I check
that every `{` has a matching `}` whenever links suddenly lose their color.

## Bug two: brightness(6) on a not-quite-black background

The background is falling "LED rain": colored streaks behind a dot screen that
uses `backdrop-filter: blur(1em) brightness(6)`. Mine came out grey-blue and
washed out. The original uses pure black behind the rain, and 6 × black is
still black. I had used my background color, `#0d1216`, and 6 × that is a
grey-blue that lit up every dot.

The fix was to keep pure `#000` behind the rain and make the streak color a
little darker than my pink, so after the 6× boost it lands on `#fe007f`.

## Smooth motion

An earlier grid background flickered because it animated `background-position`,
which makes the browser repaint the whole pattern every frame. Moving a layer
with `transform` instead lets the GPU slide an already-drawn image, which is
both smoother and cheaper.
