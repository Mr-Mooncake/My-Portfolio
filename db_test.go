package main

import (
	"database/sql"
	"errors"
	"path/filepath"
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
	n, err := loadPosts(db, "content/posts")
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
	if _, err := loadPosts(db, "content/posts"); err != nil {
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

	n, err := loadProjects(db, "content/projects")
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob("content/projects/*.md")
	if n != len(files) {
		t.Fatalf("loaded %d projects, want %d (one per file)", n, len(files))
	}
	// Loading twice must not fail on duplicate slugs.
	if _, err := loadProjects(db, "content/projects"); err != nil {
		t.Fatal("second load:", err)
	}

	projects, err := allProjects(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != n {
		t.Fatalf("got %d projects, want %d", len(projects), n)
	}

	// Lowest weight first, and ties sorted by title.
	for i := 1; i < len(projects); i++ {
		a, b := projects[i-1], projects[i]
		if a.Weight > b.Weight || (a.Weight == b.Weight && a.Title > b.Title) {
			t.Errorf("%s (weight %d) is listed before %s (weight %d)", a.Slug, a.Weight, b.Slug, b.Weight)
		}
	}

	// minimal-test has weight 99, so it comes last, and its empty stack stays nil.
	last := projects[len(projects)-1]
	if last.Slug != "minimal-test" {
		t.Errorf("last project = %s, want minimal-test", last.Slug)
	}
	if last.Stack != nil {
		t.Errorf("minimal-test stack = %v, want nil", last.Stack)
	}

	// The stack round-trips through the comma-separated column.
	for _, p := range projects {
		if p.Slug == "my-zi-space" {
			if len(p.Stack) != 4 || p.Stack[1] != "sqlite" {
				t.Errorf("my-zi-space stack = %v, want [go sqlite html css]", p.Stack)
			}
		}
	}
}
