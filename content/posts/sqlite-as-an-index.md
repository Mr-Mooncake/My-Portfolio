---
title: "SQLite as an index, not the source of truth"
date: 2026-11-29
tags: [go, sqlite]
summary: "The Markdown files stay in charge. SQLite is rebuilt from them on every start, which makes lists, tags and drafts simple queries."
---

Once posts were parsing, I needed lists: newest first, posts by tag, drafts
hidden. I could have kept everything in memory, but I wanted to practise SQL, so
I added SQLite. The important decision was what role it plays.

## The files stay in charge

The Markdown files are the source of truth. SQLite is only an index built from
them. On every start, the server wipes the tables and reloads every file inside
one transaction. If any file is broken, the whole load rolls back and the server
refuses to start, which is what I want.

Because the database can always be rebuilt, `data/site.db` isn't even committed.

## Three tables

```sql
CREATE TABLE posts (
	slug  TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	date  TEXT NOT NULL, -- YYYY-MM-DD sorts correctly as text
	draft INTEGER NOT NULL DEFAULT 0,
	html  TEXT NOT NULL
	-- ...
);
CREATE TABLE tags (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE);
CREATE TABLE post_tags (
	post_slug TEXT    REFERENCES posts(slug) ON DELETE CASCADE,
	tag_id    INTEGER REFERENCES tags(id)    ON DELETE CASCADE,
	PRIMARY KEY (post_slug, tag_id)
);
```

A post can have many tags and a tag many posts, so they meet in `post_tags`.
When reading posts back, `group_concat` joins each post's tags into one column,
so a single query returns everything a post list needs.

## Drafts with one `?`

Every post query starts with `WHERE (p.draft = 0 OR ?)`. The server passes its
`-dev` flag into that `?`. In dev mode it's true and drafts show up; in
production it's false and they're hidden everywhere: the list, tag pages, and
direct links, which return a 404.

## Pure Go SQLite

I used `modernc.org/sqlite`, a SQLite port written in Go. No C compiler, no
cgo, so the final binary still builds anywhere with a plain `go build`.

## Tests on a throwaway database

Each test opens a fresh database in `t.TempDir()`, loads a small set of fixture
posts, and checks counts, tag lookups, and that a draft stays hidden without
`-dev`. Go deletes the folder afterwards, so tests never touch the real data.
