package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParsePost(t *testing.T) {
	post, err := parsePost("testdata/posts/hello-world.md")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%+v", post)

	if post.Slug != "hello-world" {
		t.Errorf("slug = %q, want hello-world", post.Slug)
	}
	if post.Date.Format("2006-01-02") != "2026-11-23" {
		t.Errorf("date = %v, want 2026-11-23", post.Date)
	}
	for _, want := range []string{"<h2", "<strong>bold</strong>", "<pre"} {
		if !strings.Contains(string(post.HTML), want) {
			t.Errorf("rendered HTML is missing %s", want)
		}
	}
}

func TestParsePostTOCAndReadingTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "long.md")
	body := "---\r\ntitle: \"Long\"\r\ndate: 2026-12-01\r\n---\r\n" + // Windows line endings on purpose
		"# Not in the contents\n\n" +
		"## Getting `go test` running\n\n" + strings.Repeat("word ", 450) + "\n\n" +
		"### A *small* detail\n\n" +
		"## Getting `go test` running\n\n" + // same text twice: ids must differ
		"#### Too deep for the contents\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	post, err := parsePost(path)
	if err != nil {
		t.Fatal(err)
	}

	want := []Heading{
		{2, "getting-go-test-running", "Getting go test running"},
		{3, "a-small-detail", "A small detail"},
		{2, "getting-go-test-running-1", "Getting go test running"},
	}
	if len(post.TOC) != len(want) {
		t.Fatalf("TOC = %+v, want %+v", post.TOC, want)
	}
	for i := range want {
		if post.TOC[i] != want[i] {
			t.Errorf("TOC[%d] = %+v, want %+v", i, post.TOC[i], want[i])
		}
		// Every entry must point at a real id in the HTML.
		if !strings.Contains(string(post.HTML), `id="`+want[i].ID+`"`) {
			t.Errorf("HTML has no element with id %q", want[i].ID)
		}
	}
	// ~470 words at 200 a minute rounds up to 3.
	if post.ReadingMinutes != 3 {
		t.Errorf("reading time = %d min, want 3", post.ReadingMinutes)
	}
}

func TestReadingMinutes(t *testing.T) {
	tests := []struct {
		words, want int
	}{
		{0, 1}, {1, 1}, {200, 1}, {201, 2}, {1000, 5},
	}
	for _, tt := range tests {
		if got := readingMinutes(strings.Repeat("w ", tt.words)); got != tt.want {
			t.Errorf("readingMinutes(%d words) = %d, want %d", tt.words, got, tt.want)
		}
	}
}
