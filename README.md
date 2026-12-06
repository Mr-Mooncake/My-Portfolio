# My-Portfolio
My personal Blog/Portfolio for anyone to view :D

A Go web server with no framework. Posts and projects are Markdown files in this
repo, compiled into one binary, and indexed in SQLite on startup. It runs on
Render's free tier with a custom domain and costs **$6.99 a year** in total.

## Stack

| Layer | What | Why |
|---|---|---|
| Language | Go (version in `go.mod`) | One small binary, low memory, fast start after sleep |
| HTTP server | `net/http` with the Go 1.22+ router | Methods and wildcards are built in, so no framework is needed |
| Templates | `html/template` | Escapes output by default. Each page is `base.html` + its own file |
| Markdown | [goldmark](https://github.com/yuin/goldmark) + GFM | Tables, strikethrough, autolinks |
| Code highlighting | goldmark-highlighting + [Chroma](https://github.com/alecthomas/chroma) | Custom style using only the site's colors |
| Frontmatter | `go.yaml.in/yaml/v3` | Title, date, tags, summary and draft flag on each file |
| Index | SQLite via `modernc.org/sqlite` | Pure Go with no cgo, so the build is static. Rebuilt from `content/` on every start |
| View counts | [Turso](https://turso.tech) (hosted SQLite, free plan) | Render's free tier wipes local files, so counts live outside the app |
| Packaging | `go:embed` (`embed.go`) | Templates, CSS, JS, fonts, images and posts are inside the binary |
| Frontend | Plain CSS, a little vanilla JS for search, self-hosted Ropa Sans font | No build step, no framework, no third-party requests |
| Extras | Search, RSS (`/feed.xml`), sitemap, reading time, table of contents, Open Graph tags | |
| CI | GitHub Actions (`.github/workflows/ci.yml`) | gofmt, vet, tests with `-race`, Docker build |
| Hosting | Render free web service, Docker runtime, Frankfurt region (`render.yaml`) | $0, HTTPS and custom domain included |
| Domain | Bought from a registrar | $6.99 / year |

## How it works

```
content/*.md ─► go:embed ─► on start: parse + render ─► SQLite index (data/site.db)
                                                               │
browser ─► net/http router ─► handler ─► query ─► html/template ─► page
                                   └─► view counts ─► Turso (local SQLite in dev)
```

- The Markdown files are the source of truth. The local SQLite index is wiped
  and rebuilt on every start, which is why it's safe on a host that deletes
  local files.
- Every project in `content/projects/` needs a post with the same file name in
  `content/posts/`, or the server won't start.
- Posts with `draft: true` only show in dev mode.

## Running locally

```bash
make run
```

The site runs at http://localhost:8080. View counts are saved in `data/site.db`.
`make run` uses dev mode: drafts are shown, and templates, CSS and posts are read
from disk, so edits show up on refresh.

`make build` makes `bin/my-portfolio`, with the templates, static files and posts
compiled in (`go:embed`, see `embed.go`), so the binary runs on its own from any
folder. Rebuild it after changing any of them.

`make check` runs `go vet` and the tests, which is what CI runs too.

## Adding a post

Create `content/posts/my-new-post.md`. The file name becomes the URL
(`/blog/my-new-post`). `title` and `date` are required.

```markdown
---
title: "My new post"
date: 2026-12-06
tags: [go, notes]
summary: "One sentence for the blog list."
---

Write the post in Markdown here.
```

Then commit and push to `main`. CI runs, and Render redeploys once it passes.

## Deploying for free (Render + Turso)

Render's free tier wipes local files whenever the app restarts or wakes from
sleep, so view counts are kept in a free [Turso](https://turso.tech) database
instead. Everything else is rebuilt from `content/` on every start.

### 1. Create the Turso database

1. Sign up at https://turso.tech and install the CLI (`curl -sSfL https://get.tur.so/install.sh | bash`), then run `turso auth login`.
2. Create a database: `turso db create my-zi-space`
3. Get its URL: `turso db show my-zi-space --url` (looks like `libsql://my-zi-space-<you>.turso.io`)
4. Create a token: `turso db tokens create my-zi-space`

Keep the token secret: never commit it.

### 2. Deploy on Render

1. Push this repo to GitHub.
2. In the Render dashboard choose **New > Blueprint** and pick the repo. Render reads `render.yaml` and builds the `Dockerfile` on the free plan.
3. When asked, fill in:
   - `SITE_URL`: your site's address, e.g. `https://my-zi-space.onrender.com` (no trailing slash)
   - `TURSO_DATABASE_URL`: the URL from step 1.3
   - `TURSO_AUTH_TOKEN`: the token from step 1.4
4. After the deploy, the log should say `view counts are stored in Turso`.

Every push to `main` runs the checks in `.github/workflows/ci.yml` (gofmt, vet,
tests, Docker build), and Render redeploys once they pass (`autoDeployTrigger:
checksPass`). Free apps sleep after 15 minutes without visitors, so the first
visit after that is slow while Render starts the app.

### 3. Custom domain

In Render, open the service, then **Settings > Custom Domains > Add**. Copy the
DNS records Render shows into your registrar's DNS settings. Render issues the
HTTPS certificate once they match. Then update `SITE_URL` to the new address so
the RSS feed, sitemap and link previews use it.

### Existing view counts

To copy the counts you have locally into Turso, run
`sqlite3 data/site.db .dump page_views` and paste the `INSERT` lines into `turso db shell my-zi-space`.

## Running costs

| Item | Cost |
|---|---|
| Domain | $6.99 / year (renewal can cost more than the first year, so check your registrar) |
| Render web service | $0 (free tier) |
| Turso database | $0 (free plan) |
| HTTPS certificate | $0 (included with Render) |
| GitHub repo and Actions | $0 |
| **Total** | **$6.99 / year ≈ $0.58 / month** |

## Limitations, and why

The site is built to cost nothing to host. These are the trade-offs:

- **Cold starts.** Free Render apps sleep after 15 minutes without visitors.
  The next visit waits while the app starts, which can take up to a minute.
- **No local storage that lasts.** The free tier wipes the disk on every
  restart, so the only thing that's saved is view counts, and they live in
  Turso. There are no comments, contact form, logins or admin page.
- **Publishing is a deploy.** Posts are compiled into the binary. A new post
  means commit, push to `main`, wait for CI, then wait for Render to rebuild.
- **Small instance.** Limited CPU and memory are plenty for a portfolio, but
  not for a big traffic spike.
- **Free-plan limits.** Render and Turso can change their free tiers. Check
  their pricing pages if something stops working.
