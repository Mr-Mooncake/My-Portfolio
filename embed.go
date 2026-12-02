package main

import "embed"

// site holds every file the server reads at runtime: the page templates, the
// static files (CSS, JS, images, fonts) and the Markdown content. They are
// compiled into the binary, so the binary runs on its own from any folder.
// go:embed leaves out names that start with . or _, like .gitkeep.
//
// In dev mode (-dev) the server reads the same folders from disk instead,
// so edits to templates and CSS show up on refresh without a rebuild.
//
//go:embed templates static content
var site embed.FS
