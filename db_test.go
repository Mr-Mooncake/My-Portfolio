package main

import (
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testDB opens a fresh database in a temp folder and loads the real posts into it.
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := openDB(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	n, err := loadPosts(db, os.DirFS("."), "testdata/posts")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("loaded %d posts, want 2", n)
	}
	return db
}

func TestLoadPostsTwice(t *testing.T) {
	db := testDB(t)
	// A second load must not fail on duplicate slugs or tags.
	if _, err := loadPosts(db, os.DirFS("."), "testdata/posts"); err != nil {
		t.Fatal("second load:", err)
	}
}

func TestDraftsHidden(t *testing.T) {
	db := testDB(t)

	public, err := allPosts(db, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(public) != 1 || public[0].Slug != "hello-world" {
		t.Errorf("public posts = %v, want only hello-world", public)
	}

	dev, err := allPosts(db, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(dev) != 2 {
		t.Errorf("dev mode shows %d posts, want 2", len(dev))
	}

	if _, err := postBySlug(db, false, "draft-test"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("draft visible without dev mode, err = %v", err)
	}
}

func TestPostsByTag(t *testing.T) {
	db := testDB(t)

	posts, err := postsByTag(db, true, "meta")
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Errorf("tag meta has %d posts, want 2", len(posts))
	}

	posts, err = postsByTag(db, true, "go")
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 || len(posts[0].Tags) != 2 {
		t.Errorf("tag go = %+v, want hello-world with 2 tags", posts)
	}
}

func TestLoadProjects(t *testing.T) {
	db, err := openDB(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	n, err := loadProjects(db, os.DirFS("."), "testdata/projects")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("loaded %d projects, want 2", n)
	}
	// Loading twice must not fail on duplicate slugs.
	if _, err := loadProjects(db, os.DirFS("."), "testdata/projects"); err != nil {
		t.Fatal("second load:", err)
	}

	projects, err := allProjects(db)
	if err != nil {
		t.Fatal(err)
	}
	// Lowest weight first: full-test (1) before minimal-test (99).
	if len(projects) != 2 || projects[0].Slug != "full-test" || projects[1].Slug != "minimal-test" {
		t.Fatalf("projects = %+v, want full-test then minimal-test", projects)
	}
	// The stack round-trips through the comma-separated column.
	if s := projects[0].Stack; len(s) != 4 || s[1] != "sqlite" {
		t.Errorf("full-test stack = %v, want [go sqlite html css]", s)
	}
	// A project with no stack must come back as nil, not [""].
	if projects[1].Stack != nil {
		t.Errorf("minimal-test stack = %q, want nil", projects[1].Stack)
	}

	img, err := projectImage(db, "full-test")
	if err != nil || img != "/static/img/projects/full-test.png" {
		t.Errorf("projectImage(full-test) = %q, %v", img, err)
	}
	if img, err := projectImage(db, "no-such-project"); err != nil || img != "" {
		t.Errorf("projectImage(no-such-project) = %q, %v, want empty", img, err)
	}
}

// The real content must load: every post and project parses, and every
// project has a published post. This is what the server checks on startup,
// so a broken file fails here (and in CI) before it fails in production.
func TestContentIsValid(t *testing.T) {
	db, err := openDB(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := loadPosts(db, site, "content/posts"); err != nil {
		t.Fatal(err)
	}
	if _, err := loadProjects(db, site, "content/projects"); err != nil {
		t.Fatal(err)
	}
	if err := checkProjectPosts(db, false); err != nil {
		t.Fatal(err)
	}
	// Every project image that points into static/ must be in the binary.
	projects, err := allProjects(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range projects {
		if name, ok := strings.CutPrefix(p.Image, "/static/"); ok {
			if _, err := fs.Stat(site, "static/"+name); err != nil {
				t.Errorf("project %s: image %s: %v", p.Slug, p.Image, err)
			}
		}
	}
}

// Opening an older database must work: the index tables are rebuilt with the
// current columns, and view counts are kept.
func TestOpenDBUpgradesOldSchema(t *testing.T) {
	path := t.TempDir() + "/old.db"
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`
		CREATE TABLE posts (slug TEXT PRIMARY KEY, title TEXT NOT NULL, date TEXT NOT NULL,
		                    summary TEXT NOT NULL DEFAULT '', draft INTEGER NOT NULL DEFAULT 0, html TEXT NOT NULL);
		CREATE TABLE page_views (slug TEXT PRIMARY KEY, views INTEGER NOT NULL DEFAULT 0);
		INSERT INTO page_views VALUES ('hello-world', 41);`)
	old.Close()
	if err != nil {
		t.Fatal(err)
	}

	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := loadPosts(db, os.DirFS("."), "testdata/posts"); err != nil {
		t.Fatal("load into upgraded database:", err)
	}
	if n, err := countView(db, "hello-world"); err != nil || n != 42 {
		t.Errorf("views after upgrade = %d, %v, want 42 (41 kept + 1)", n, err)
	}
}

func TestViewCounts(t *testing.T) {
	db := testDB(t)
	if n, err := viewCount(db, "hello-world"); err != nil || n != 0 {
		t.Fatalf("before any views: %d, %v, want 0", n, err)
	}
	for want := 1; want <= 3; want++ {
		if n, err := countView(db, "hello-world"); err != nil || n != want {
			t.Fatalf("countView = %d, %v, want %d", n, err, want)
		}
	}
	// Reloading the posts (as on every start) must keep the counts.
	if _, err := loadPosts(db, os.DirFS("."), "testdata/posts"); err != nil {
		t.Fatal(err)
	}
	if n, err := viewCount(db, "hello-world"); err != nil || n != 3 {
		t.Errorf("after reload: %d, %v, want 3", n, err)
	}
}

func TestAllTags(t *testing.T) {
	db := testDB(t)
	// draft-test is the only post tagged sqlite, so sqlite only shows in dev mode.
	tests := []struct {
		dev  bool
		want string
	}{
		{false, "go,meta"},
		{true, "go,meta,sqlite"},
	}
	for _, tt := range tests {
		tags, err := allTags(db, tt.dev)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(tags, ","); got != tt.want {
			t.Errorf("allTags(dev=%v) = %s, want %s", tt.dev, got, tt.want)
		}
	}
}

// Every project needs a blog post with the same slug, published unless in dev mode.
func TestCheckProjectPosts(t *testing.T) {
	db := testDB(t) // posts: hello-world (published) and draft-test (draft)

	dir := t.TempDir()
	write := func(slug string) {
		t.Helper()
		body := "---\ntitle: \"" + slug + "\"\nsummary: \"test\"\n---\n"
		if err := os.WriteFile(filepath.Join(dir, slug+".md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// A project whose post is published passes in both modes.
	write("hello-world")
	if _, err := loadProjects(db, os.DirFS(dir), "."); err != nil {
		t.Fatal(err)
	}
	if err := checkProjectPosts(db, false); err != nil {
		t.Errorf("published post: unexpected error: %v", err)
	}

	// A project whose post is a draft only passes in dev mode.
	write("draft-test")
	if _, err := loadProjects(db, os.DirFS(dir), "."); err != nil {
		t.Fatal(err)
	}
	if err := checkProjectPosts(db, false); err == nil || !strings.Contains(err.Error(), "draft-test") {
		t.Errorf("draft post outside dev: want an error naming draft-test, got %v", err)
	}
	if err := checkProjectPosts(db, true); err != nil {
		t.Errorf("draft post in dev: unexpected error: %v", err)
	}

	// A project with no post at all fails.
	write("no-post")
	if _, err := loadProjects(db, os.DirFS(dir), "."); err != nil {
		t.Fatal(err)
	}
	if err := checkProjectPosts(db, true); err == nil || !strings.Contains(err.Error(), "content/posts/no-post.md") {
		t.Errorf("missing post: want an error naming content/posts/no-post.md, got %v", err)
	}
}

func TestSearchPosts(t *testing.T) {
	db := testDB(t)
	tests := []struct {
		name  string
		input string
		dev   bool
		want  []string // slugs, newest first
	}{
		{"word in title", "hello", false, []string{"hello-world"}},
		{"any case", "HELLO", false, []string{"hello-world"}},
		{"start of a word", "pipe", false, []string{"hello-world"}},
		{"word in body", "println", false, []string{"hello-world"}},
		{"every word must match", "hello pipeline", false, []string{"hello-world"}},
		{"draft hidden", "draft", false, nil},
		{"draft shown in dev", "draft", true, []string{"draft-test"}},
		{"dev shows both", "test", true, []string{"draft-test", "hello-world"}},
		{"no match", "kubernetes", false, nil},
		{"empty", "   ", false, nil},
		{"FTS5 symbols are plain text", `go" OR -x:`, false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			posts, err := searchPosts(db, tt.dev, tt.input)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, p := range posts {
				got = append(got, p.Slug)
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("searchPosts(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
