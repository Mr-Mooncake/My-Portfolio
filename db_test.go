package main

import (
	"database/sql"
	"errors"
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
