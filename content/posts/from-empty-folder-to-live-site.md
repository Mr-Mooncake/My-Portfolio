---
title: "From an empty folder to a live site for $6.99 a year"
date: 2026-12-06
tags: [go, meta, deploy]
summary: "The whole stack behind this site, step by step, from go mod init to a custom domain on Render's free tier, plus what it costs and what it can't do."
---

This site costs me **$6.99 a year**. That's the domain. Hosting, the database,
HTTPS, CI and deploys are all free. This post covers the whole path from an
empty folder to a live site, in the order I did it, so you can build your own.
Where a step has its own post, I link to it.

## The stack at a glance

| Part | Tool |
|---|---|
| Language | Go |
| Web server | `net/http` from the standard library, no framework |
| Pages | `html/template` |
| Posts | Markdown files with YAML frontmatter, rendered by goldmark |
| Code highlighting | Chroma, with a custom style |
| Index | SQLite through `modernc.org/sqlite` (pure Go) |
| View counts | Turso, a hosted SQLite database (free plan) |
| Packaging | `go:embed`, so everything ships inside one binary |
| Frontend | Plain CSS, a little vanilla JavaScript, a self-hosted font |
| CI | GitHub Actions |
| Hosting | Render, free tier, Docker |
| Domain | $6.99 a year from a registrar |

There's no web framework, no frontend build step and no database server to pay
for. Each of those is something that would cost money or time to run.

## Step 1: Install Go and start a module

Install Go from [go.dev](https://go.dev/dl/), then:

```sh
mkdir my-site && cd my-site
go mod init my-site
```

`go.mod` records the Go version and your dependencies. CI reads the version from
it too, so it's only set in one place.

## Step 2: A server with no framework

Since Go 1.22, the built-in router handles methods and path wildcards, which is
most of what a framework used to give you:

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /{$}", a.page("home", "Home", "home", siteDescription))
mux.HandleFunc("GET /blog/{slug}", a.blogPost)
mux.HandleFunc("GET /feed.xml", a.feed)
mux.HandleFunc("/", a.notFound)
```

`r.PathValue("slug")` gives you the wildcard inside the handler. Read the port
from the environment, because hosts like Render tell your app which port to use:

```go
addr := flag.String("addr", ":"+cmp.Or(os.Getenv("PORT"), "8080"), "address to listen on")
```

Also give the `http.Server` timeouts, so a slow client can't hold a connection
open forever. More in [Starting from an empty folder](/blog/a-go-server-with-no-framework).

## Step 3: Templates

Make `templates/base.html` with the layout (head, nav, footer) and a slot for
the page's `content` block. Then make one file per page that defines `content`,
and parse each page **together with base only**. If you parse every page
together, they all define `content` and the last one wins.

Render into a buffer before writing the response. Then a template error
becomes a clean 500 instead of half a page.

## Step 4: Posts as Markdown files

Every post is a `.md` file in `content/posts/` with a YAML block on top:

```markdown
---
title: "My first post"
date: 2026-12-06
tags: [go]
summary: "One sentence for the list page."
---

The post itself, in Markdown.
```

The server cuts off the frontmatter, decodes it with `yaml.Unmarshal`, and turns
the body into HTML with goldmark:

```sh
go get github.com/yuin/goldmark go.yaml.in/yaml/v3
```

The GFM extension adds tables, and goldmark-highlighting with Chroma colors
code blocks. The file name becomes the URL, so `my-first-post.md` is served at
`/blog/my-first-post`. Details in [Markdown in, HTML out](/blog/markdown-in-html-out).

## Step 5: SQLite as an index

For "newest first", "posts tagged go", search and hidden drafts, every post is
loaded into SQLite when the server starts:

```sh
go get modernc.org/sqlite
```

Two decisions matter here:

1. **The Markdown files stay the source of truth.** On every start the tables
   are wiped and refilled in one transaction. The database file is in
   `.gitignore` because it can always be rebuilt.
2. **Use the pure-Go driver.** `modernc.org/sqlite` needs no C compiler, so
   the build is a single static binary.

The first decision is what makes free hosting possible, as you'll see in step 9.
Schema and queries are in [SQLite as an index](/blog/sqlite-as-an-index).

## Step 6: Put everything in the binary

One line in `embed.go` compiles the templates, static files and posts into the
binary:

```go
//go:embed templates static content
var site embed.FS
```

The binary now runs on its own from any folder. In dev mode (`go run . -dev`)
the server reads the same folders from disk instead, so CSS and template edits
show up on refresh.

## Step 7: Make it look like yours

Plain CSS, a three-color palette, and the Ropa Sans font served from the site
itself instead of Google. There's no Tailwind and no bundler. The only
JavaScript is a small search-as-you-type script, and the search form still works
without it. The design story is in [Giving it a look](/blog/giving-it-a-look).

I also added an RSS feed, a sitemap, reading time, a table of contents and
Open Graph tags, so links shared on social media show a proper preview.

## Step 8: Tests and CI

Parsers and handlers have table-driven tests, with sample files in `testdata/`.
They've already caught a real bug, described in [The one-word bug](/blog/the-one-word-bug).

A GitHub Actions workflow runs on every push:

1. `gofmt` check
2. `go vet ./...`
3. `go test -race ./...`
4. `docker build`, so a broken Dockerfile fails in CI and not on deploy

Render only deploys a commit after all four pass.

## Step 9: The free-hosting problem, and Turso

Render's free tier **wipes the app's local files** every time it restarts or
wakes from sleep. For most of this site that's fine, because the SQLite index is
rebuilt from the embedded posts on every start anyway.

View counts are different. They're the one thing the site writes and needs to
keep. So they go to [Turso](https://turso.tech), a hosted SQLite database with
a free plan:

```sh
turso db create my-zi-space
turso db show my-zi-space --url   # libsql://...
turso db tokens create my-zi-space
```

The app reads `TURSO_DATABASE_URL` and `TURSO_AUTH_TOKEN` from the environment.
If they aren't set, as on my laptop, view counts stay in the local SQLite file.
Never commit the token.

## Step 10: Docker and Render

The `Dockerfile` has two stages. The first builds the binary with
`CGO_ENABLED=0`. The second copies only that binary into a small Alpine image
and runs it as a non-root user.

A `render.yaml` file (a Render "Blueprint") describes the service in code:

```yaml
services:
  - type: web
    name: my-portfolio
    runtime: docker
    plan: free
    region: frankfurt
    autoDeployTrigger: checksPass
    envVars:
      - key: SITE_URL
        sync: false
      - key: TURSO_DATABASE_URL
        sync: false
      - key: TURSO_AUTH_TOKEN
        sync: false
```

`sync: false` means Render asks for the value when you create the service, so
secrets never sit in the repo. I chose Frankfurt to be close to the Turso database.

To deploy:

1. Push the repo to GitHub.
2. In Render, choose **New > Blueprint** and pick the repo.
3. Fill in the three values when asked.
4. Check the deploy log for `view counts are stored in Turso`.

From then on, **publishing is `git push`**. CI runs, and Render rebuilds once it
passes.

## Step 11: Point your domain at it

1. Buy a domain from any registrar. Mine was **$6.99 for the year**.
2. In Render, open the service and go to **Settings > Custom Domains > Add**.
3. Render shows the DNS records it needs. Add them in your registrar's DNS
   settings: usually a `CNAME` for `www` and an `A` record for the bare domain.
4. Wait for DNS to update. This can take minutes or a few hours. Render issues
   the HTTPS certificate automatically once the records match.
5. Change `SITE_URL` to the new address, so the RSS feed, sitemap and link
   previews use it.

That's it. The site is live on your own domain.

## What it costs

| Item | Per year |
|---|---|
| Domain | $6.99 |
| Render web service (free tier) | $0 |
| Turso database (free plan) | $0 |
| HTTPS certificate | $0 |
| GitHub repo and Actions | $0 |
| **Total** | **$6.99** (about $0.58 a month) |

One thing to watch: registrars often charge more to renew than for the first
year, so check the renewal price before you buy.

## What it can't do, and why

Every limitation below is the price of a $0 hosting bill. For a personal
portfolio, I think that's a good trade.

- **It sleeps.** Render's free tier stops the app after 15 minutes without
  visitors. The first visit after that waits while it starts again, which can
  take up to a minute. A small Go binary starts quickly once the machine is up,
  which helps.
- **It can barely save anything.** The local disk is wiped on every restart.
  View counts survive because they live in Turso, but there are no comments,
  contact form, logins or admin page. Each of those would need more storage and
  more security work.
- **Publishing is a deploy.** Posts are compiled into the binary, so a new post
  means commit, push, wait for CI, and wait for Render to rebuild. Git is my
  CMS, my backup and my edit history, all for free.
- **It's a small machine.** The free tier has limited CPU and memory. That's
  fine for a portfolio, but it wouldn't handle a big traffic spike.
- **Free plans can change.** If Render or Turso change their free tiers, I'd
  need to move or start paying.

## Why this design is cheap

Each choice in the stack removes a running cost:

- **No paid database.** Content is rebuilt into a local SQLite file at startup.
  The only data that has to last, view counts, fits easily in Turso's free plan.
- **No frontend build.** No Node, no bundler, no build minutes spent on CSS.
- **One small binary.** Go's memory use fits easily in a free instance.
- **Pure Go dependencies.** A static binary in a tiny Alpine image.
- **Content in Git.** No CMS subscription and no separate backup plan.

When the site needs more, the upgrade is small: a paid Render instance removes
the sleep, and the code stays the same.

## Your turn

You can do all of this in a weekend or two. Start with Step 1, keep each step
small, and run the site after every one. The full source is on
[GitHub](https://github.com/Mr-Mooncake/My-Portfolio) if you get stuck.
