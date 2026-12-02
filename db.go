package main

import (
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

const schema = `
CREATE TABLE IF NOT EXISTS posts (
	slug    TEXT PRIMARY KEY,
	title   TEXT NOT NULL,
	date    TEXT NOT NULL,             -- YYYY-MM-DD, sorts correctly as text
	summary TEXT NOT NULL DEFAULT '',
	draft   INTEGER NOT NULL DEFAULT 0, -- 0 or 1
	html    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tags (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS post_tags (
	post_slug TEXT    NOT NULL REFERENCES posts(slug) ON DELETE CASCADE,
	tag_id    INTEGER NOT NULL REFERENCES tags(id)    ON DELETE CASCADE,
	PRIMARY KEY (post_slug, tag_id)
);

CREATE TABLE IF NOT EXISTS projects (
	slug    TEXT PRIMARY KEY,
	title   TEXT NOT NULL,
	summary TEXT NOT NULL,
	stack   TEXT NOT NULL DEFAULT '', -- comma-separated: "go,sqlite"
	repo    TEXT NOT NULL DEFAULT '', -- empty when there is no link
	demo    TEXT NOT NULL DEFAULT '',
	image   TEXT NOT NULL DEFAULT '',
	weight  INTEGER NOT NULL DEFAULT 0, -- lower shows first
	html    TEXT NOT NULL DEFAULT ''
);`

// openDB opens (or creates) the SQLite file and makes sure the tables exist.
func openDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	// One connection: SQLite allows one writer at a time, and this keeps the
	// foreign_keys pragma on the connection we actually use.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}
	return db, nil
}

// loadPosts rebuilds the index from the Markdown files in dir.
// The files are the source of truth, so we wipe the tables and refill them.
func loadPosts(db *sql.DB, dir string) (int, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return 0, err
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // does nothing if Commit already ran

	if _, err := tx.Exec(`DELETE FROM post_tags; DELETE FROM tags; DELETE FROM posts;`); err != nil {
		return 0, err
	}

	for _, f := range files {
		p, err := parsePost(f)
		if err != nil {
			return 0, err
		}
		_, err = tx.Exec(
			`INSERT INTO posts (slug, title, date, summary, draft, html) VALUES (?, ?, ?, ?, ?, ?)`,
			p.Slug, p.Title, p.Date.Format("2006-01-02"), p.Summary, p.Draft, string(p.HTML),
		)
		if err != nil {
			return 0, fmt.Errorf("%s: insert post: %w", f, err)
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
SELECT p.slug, p.title, p.date, p.summary, p.draft, p.html,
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
		var date, tags, html string
		if err := rows.Scan(&p.Slug, &p.Title, &date, &p.Summary, &p.Draft, &html, &tags); err != nil {
			return nil, err
		}
		p.Date, err = time.Parse("2006-01-02", date)
		if err != nil {
			return nil, err
		}
		if tags != "" {
			p.Tags = strings.Split(tags, ",")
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

// loadProjects rebuilds the projects table from the Markdown files in dir,
// the same way loadPosts does for posts.
func loadProjects(db *sql.DB, dir string) (int, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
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
		p, err := parseProject(f)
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
