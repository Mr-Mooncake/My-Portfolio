package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseProjectFull(t *testing.T) {
	p, err := parseProject("testdata/projects/full-test.md")
	if err != nil {
		t.Fatal(err)
	}

	if p.Slug != "full-test" {
		t.Errorf("slug = %q, want full-test", p.Slug)
	}
	if len(p.Stack) != 4 || p.Stack[0] != "go" {
		t.Errorf("stack = %v, want [go sqlite html css]", p.Stack)
	}
	if p.Weight != 1 {
		t.Errorf("weight = %d, want 1", p.Weight)
	}
	if p.Repo != "https://github.com/example/full-test" {
		t.Errorf("repo = %q", p.Repo)
	}
	if p.Demo != "" {
		t.Errorf("demo = %q, want empty", p.Demo)
	}
	if !strings.Contains(string(p.HTML), "<h2") {
		t.Error("rendered HTML is missing the <h2> heading")
	}
}

func TestParseProjectMinimal(t *testing.T) {
	p, err := parseProject("testdata/projects/minimal-test.md")
	if err != nil {
		t.Fatal(err)
	}

	// Every optional field except weight should be at its zero value.
	if len(p.Stack) != 0 || p.Repo != "" || p.Demo != "" || p.Image != "" || p.Weight != 99 {
		t.Errorf("optional fields should be empty, got %+v", p)
	}
	if p.HTML != "" {
		t.Errorf("HTML = %q, want empty", p.HTML)
	}
}

func TestParseProjectMissingSummary(t *testing.T) {
	// Write a bad file into a temp folder so the real content stays clean.
	path := filepath.Join(t.TempDir(), "bad.md")
	if err := os.WriteFile(path, []byte("---\ntitle: \"No summary\"\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := parseProject(path)
	if err == nil {
		t.Fatal("expected an error for a missing summary, got nil")
	}
	if !strings.Contains(err.Error(), "summary") {
		t.Errorf("error should mention summary, got: %v", err)
	}
}
