package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// indexSchema holds the tables built from the Markdown files in content/.
// The files are the source of truth, so openDB drops and recreates these
// tables on every start: adding or changing a column here needs no migration.
const indexSchema = `
DROP TABLE IF EXISTS post_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS posts_fts;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS projects;

CREATE TABLE posts (
	slug            TEXT PRIMARY KEY,
	title           TEXT NOT NULL,
	date            TEXT NOT NULL,              -- YYYY-MM-DD, sorts correctly as text
	summary         TEXT NOT NULL DEFAULT '',
	draft           INTEGER NOT NULL DEFAULT 0, -- 0 or 1
	html            TEXT NOT NULL,
	reading_minutes INTEGER NOT NULL DEFAULT 1,
	toc             TEXT NOT NULL DEFAULT ''    -- JSON list of headings, '' when none
);

CREATE TABLE tags (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL UNIQUE
);

CREATE TABLE post_tags (
	post_slug TEXT    NOT NULL REFERENCES posts(slug) ON DELETE CASCADE,
	tag_id    INTEGER NOT NULL REFERENCES tags(id)    ON DELETE CASCADE,
	PRIMARY KEY (post_slug, tag_id)
);

CREATE TABLE projects (
	slug    TEXT PRIMARY KEY,
	title   TEXT NOT NULL,
	summary TEXT NOT NULL,
	stack   TEXT NOT NULL DEFAULT '', -- comma-separated: "go,sqlite"
	repo    TEXT NOT NULL DEFAULT '', -- empty when there is no link
	demo    TEXT NOT NULL DEFAULT '',
	image   TEXT NOT NULL DEFAULT '',
	weight  INTEGER NOT NULL DEFAULT 0, -- lower shows first
	html    TEXT NOT NULL DEFAULT ''
);

-- Full-text search index over the posts. FTS5 is built into modernc.org/sqlite.
-- slug is stored but not searched (UNINDEXED); it links a match back to posts.
CREATE VIRTUAL TABLE posts_fts USING fts5(
	slug UNINDEXED,
	title,
	summary,
	body
);`

// dataSchema holds data that exists only in the database, so it is never
// dropped. Changing a table that already exists here needs a migration
// (ALTER TABLE), because CREATE TABLE IF NOT EXISTS leaves it as it was.
const dataSchema = `
-- One row per post that has been viewed. No foreign key to posts: posts is
-- rebuilt on every start, and a count should survive that.
CREATE TABLE IF NOT EXISTS page_views (
	slug  TEXT PRIMARY KEY,
	views INTEGER NOT NULL DEFAULT 0
);`

// openDB opens (or creates) the SQLite file, rebuilds the index tables and
// makes sure the data tables exist.
func openDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	// busy_timeout: if another process (say a second server, or the sqlite3
	// shell) holds the file, wait up to 5s instead of failing at once.
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	// One connection: SQLite allows one writer at a time, and this keeps the
	// pragmas on the connection we actually use.
	db.SetMaxOpenConns(1)
	for _, s := range []string{indexSchema, dataSchema} {
		if _, err := db.Exec(s); err != nil {
			db.Close()
			return nil, fmt.Errorf("create schema: %w", err)
		}
	}
	return db, nil
}

// loadPosts rebuilds the index from the Markdown files in dir, a folder in
// fsys (the embedded files, or the disk in dev mode and tests).
// The files are the source of truth, so we wipe the tables and refill them.
func loadPosts(db *sql.DB, fsys fs.FS, dir string) (int, error) {
	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return 0, err
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // does nothing if Commit already ran

	if _, err := tx.Exec(`DELETE FROM post_tags; DELETE FROM tags; DELETE FROM posts; DELETE FROM posts_fts;`); err != nil {
		return 0, err
	}

	for _, f := range files {
		p, err := parsePost(fsys, f)
		if err != nil {
			return 0, err
		}
		toc := ""
		if len(p.TOC) > 0 {
			b, err := json.Marshal(p.TOC)
			if err != nil {
				return 0, err
			}
			toc = string(b)
		}
		_, err = tx.Exec(
			`INSERT INTO posts (slug, title, date, summary, draft, html, reading_minutes, toc)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Slug, p.Title, p.Date.Format("2006-01-02"), p.Summary, p.Draft, string(p.HTML),
			p.ReadingMinutes, toc,
		)
		if err != nil {
			return 0, fmt.Errorf("%s: insert post: %w", f, err)
		}
		_, err = tx.Exec(
			`INSERT INTO posts_fts (slug, title, summary, body) VALUES (?, ?, ?, ?)`,
			p.Slug, p.Title, p.Summary, p.Text,
		)
		if err != nil {
			return 0, fmt.Errorf("%s: index post: %w", f, err)
		}
		for _, tag := range p.Tags {
			if _, err := tx.Exec(`INSERT INTO tags (name) VALUES (?) ON CONFLICT(name) DO NOTHING`, tag); err != nil {
				return 0, err
			}
			_, err := tx.Exec(
				`INSERT INTO post_tags (post_slug, tag_id) SELECT ?, id FROM tags WHERE name = ?`,
				p.Slug, tag,
			)
			if err != nil {
				return 0, err
			}
		}
	}
	return len(files), tx.Commit()
}

// Every post query starts with this. It joins the tags back on as one
// comma-separated column, and the first ? decides whether drafts are included.
const selectPosts = `
SELECT p.slug, p.title, p.date, p.summary, p.draft, p.html, p.reading_minutes, p.toc,
       COALESCE(group_concat(t.name, ','), '')
FROM posts p
LEFT JOIN post_tags pt ON pt.post_slug = p.slug
LEFT JOIN tags t       ON t.id = pt.tag_id
WHERE (p.draft = 0 OR ?)`

// queryPosts runs selectPosts plus an extra WHERE clause and returns the posts, newest first.
func queryPosts(db *sql.DB, dev bool, where string, args ...any) ([]Post, error) {
	q := selectPosts + " " + where + " GROUP BY p.slug ORDER BY p.date DESC"
	rows, err := db.Query(q, append([]any{dev}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		var date, tags, html, toc string
		err := rows.Scan(&p.Slug, &p.Title, &date, &p.Summary, &p.Draft, &html, &p.ReadingMinutes, &toc, &tags)
		if err != nil {
			return nil, err
		}
		p.Date, err = time.Parse("2006-01-02", date)
		if err != nil {
			return nil, err
		}
		if tags != "" {
			p.Tags = strings.Split(tags, ",")
		}
		if toc != "" {
			if err := json.Unmarshal([]byte(toc), &p.TOC); err != nil {
				return nil, fmt.Errorf("%s: bad toc: %w", p.Slug, err)
			}
		}
		p.HTML = template.HTML(html)
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

// allPosts is every post (drafts only when dev is true).
func allPosts(db *sql.DB, dev bool) ([]Post, error) {
	return queryPosts(db, dev, "")
}

// postBySlug returns one post, or sql.ErrNoRows if it doesn't exist or is a hidden draft.
func postBySlug(db *sql.DB, dev bool, slug string) (*Post, error) {
	posts, err := queryPosts(db, dev, "AND p.slug = ?", slug)
	if err != nil {
		return nil, err
	}
	if len(posts) == 0 {
		return nil, sql.ErrNoRows
	}
	return &posts[0], nil
}

// postsByTag returns the posts that have the given tag.
func postsByTag(db *sql.DB, dev bool, tag string) ([]Post, error) {
	return queryPosts(db, dev,
		`AND p.slug IN (SELECT pt2.post_slug FROM post_tags pt2
		                JOIN tags t2 ON t2.id = pt2.tag_id
		                WHERE t2.name = ?)`,
		tag)
}

// allTags lists every tag that has at least one visible post, A to Z.
func allTags(db *sql.DB, dev bool) ([]string, error) {
	rows, err := db.Query(`
		SELECT DISTINCT t.name
		FROM tags t
		JOIN post_tags pt ON pt.tag_id = t.id
		JOIN posts p      ON p.slug = pt.post_slug
		WHERE p.draft = 0 OR ?
		ORDER BY t.name`, dev)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// ftsQuery turns what a visitor typed into a safe FTS5 query.
// Each word is wrapped in double quotes, so characters like - or : that mean
// something to FTS5 are searched as plain text, and gets a * so it also
// matches longer words: "pipe" finds "pipeline".
func ftsQuery(input string) string {
	var terms []string
	for _, word := range strings.Fields(input) {
		word = strings.ReplaceAll(word, `"`, `""`) // a quote inside quotes is written twice
		terms = append(terms, `"`+word+`"*`)
	}
	return strings.Join(terms, " ") // words separated by spaces must all match
}

// searchPosts returns the posts that contain every word in input, newest first.
// Empty input returns no posts.
func searchPosts(db *sql.DB, dev bool, input string) ([]Post, error) {
	q := ftsQuery(input)
	if q == "" {
		return nil, nil
	}
	return queryPosts(db, dev,
		`AND p.slug IN (SELECT slug FROM posts_fts WHERE posts_fts MATCH ?)`,
		q)
}

// countView adds one view to a post and returns its new total.
// The upsert inserts the first view and adds 1 to every view after that.
func countView(db *sql.DB, slug string) (int, error) {
	var n int
	err := db.QueryRow(`
		INSERT INTO page_views (slug, views) VALUES (?, 1)
		ON CONFLICT(slug) DO UPDATE SET views = views + 1
		RETURNING views`, slug).Scan(&n)
	return n, err
}

// viewCount returns a post's views without adding one (0 if never viewed).
func viewCount(db *sql.DB, slug string) (int, error) {
	var n int
	err := db.QueryRow(`SELECT views FROM page_views WHERE slug = ?`, slug).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return n, err
}

// loadProjects rebuilds the projects table from the Markdown files in dir,
// the same way loadPosts does for posts.
func loadProjects(db *sql.DB, fsys fs.FS, dir string) (int, error) {
	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return 0, err
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // does nothing if Commit already ran

	if _, err := tx.Exec(`DELETE FROM projects`); err != nil {
		return 0, err
	}

	for _, f := range files {
		p, err := parseProject(fsys, f)
		if err != nil {
			return 0, err
		}
		_, err = tx.Exec(
			`INSERT INTO projects (slug, title, summary, stack, repo, demo, image, weight, html)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Slug, p.Title, p.Summary, strings.Join(p.Stack, ","),
			p.Repo, p.Demo, p.Image, p.Weight, string(p.HTML),
		)
		if err != nil {
			return 0, fmt.Errorf("%s: insert project: %w", f, err)
		}
	}
	return len(files), tx.Commit()
}

// allProjects returns every project, lowest weight first, then by title.
func allProjects(db *sql.DB) ([]Project, error) {
	rows, err := db.Query(`
		SELECT slug, title, summary, stack, repo, demo, image, weight, html
		FROM projects
		ORDER BY weight, title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		var stack, html string
		err := rows.Scan(&p.Slug, &p.Title, &p.Summary, &stack,
			&p.Repo, &p.Demo, &p.Image, &p.Weight, &html)
		if err != nil {
			return nil, err
		}
		if stack != "" {
			p.Stack = strings.Split(stack, ",")
		}
		p.HTML = template.HTML(html)
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

// projectImage returns the screenshot path of the project with this slug,
// or "" if there is no such project or it has no image.
func projectImage(db *sql.DB, slug string) (string, error) {
	var img string
	err := db.QueryRow(`SELECT image FROM projects WHERE slug = ?`, slug).Scan(&img)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return img, err
}

// checkProjectPosts makes sure every project has a blog post with the same slug,
// because each card's title links to /blog/{slug}. In dev mode a draft post
// counts; otherwise the post must be published, or the link would 404.
func checkProjectPosts(db *sql.DB, dev bool) error {
	projects, err := allProjects(db)
	if err != nil {
		return err
	}
	var missing []string
	for _, p := range projects {
		_, err := postBySlug(db, dev, p.Slug)
		if errors.Is(err, sql.ErrNoRows) {
			missing = append(missing, "content/posts/"+p.Slug+".md")
		} else if err != nil {
			return err
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("every project needs a published blog post with the same slug; missing: %s",
			strings.Join(missing, ", "))
	}
	return nil
}
