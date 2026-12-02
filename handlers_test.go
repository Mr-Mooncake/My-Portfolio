package main

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testBaseURL = "https://example.test"

// A User-Agent like a real browser's, so visits count as views.
const browserUA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"

// newTestApp builds the whole site on the test posts (hello-world, published,
// and draft-test, a draft), plus a project for hello-world with a screenshot,
// so its post gets a link-preview image.
func newTestApp(t *testing.T) http.Handler {
	t.Helper()
	db := testDB(t)
	dir := t.TempDir()
	project := "---\ntitle: \"Hello project\"\nsummary: \"test\"\nimage: \"/static/img/projects/hello.png\"\n---\n"
	if err := os.WriteFile(filepath.Join(dir, "hello-world.md"), []byte(project), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadProjects(db, os.DirFS(dir), "."); err != nil {
		t.Fatal(err)
	}
	a, err := newApp(db, site, false, testBaseURL+"/") // the trailing slash must be dropped
	if err != nil {
		t.Fatal(err)
	}
	return a.routes()
}

// get makes one request and returns the response and its body.
func get(t *testing.T, h http.Handler, path, userAgent string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("User-Agent", userAgent)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	return res, string(body)
}

func TestRoutes(t *testing.T) {
	h := newTestApp(t)
	tests := []struct {
		path        string
		status      int
		contentType string
		contains    []string
		absent      []string
	}{
		{"/", 200, "text/html", []string{`<meta name="description"`, `href="https://example.test/"`}, nil},
		{"/about", 200, "text/html", []string{`aria-current="page">About`}, nil},
		{"/projects", 200, "text/html", []string{"Hello project"}, nil},
		{"/blog", 200, "text/html", []string{"Hello, world", "min read"}, []string{"draft test"}},
		{"/blog/hello-world", 200, "text/html", []string{
			`<meta property="og:title" content="Hello, world">`,
			`<meta property="og:url" content="https://example.test/blog/hello-world">`,
			`<meta property="og:image" content="https://example.test/static/img/projects/hello.png">`,
			`<meta property="og:type" content="article">`,
			`aria-current="page">Blog`, // posts highlight the Blog button
		}, nil},
		{"/blog/draft-test", 404, "text/html", []string{`<meta name="robots" content="noindex">`}, nil},
		{"/blog/no-such-post", 404, "text/html", nil, nil},
		{"/tags/go", 200, "text/html", []string{"Hello, world"}, nil},
		{"/tags/sqlite", 404, "text/html", nil, nil}, // only the draft has it
		{"/search?q=hello", 200, "text/html", []string{"Hello, world", `content="noindex"`}, nil},
		{"/search?q=draft", 200, "text/html", []string{"No posts match"}, nil},
		{"/search", 200, "text/html", []string{"Type in the search bar"}, nil},
		{"/feed.xml", 200, "application/rss+xml", []string{
			"<link>https://example.test/blog/hello-world</link>",
			`<atom:link href="https://example.test/feed.xml" rel="self"`,
		}, []string{"draft-test"}},
		{"/sitemap.xml", 200, "application/xml", []string{
			"<loc>https://example.test/blog/hello-world</loc>",
			"<loc>https://example.test/tags/go</loc>",
		}, []string{"draft-test", "/tags/sqlite", "/search"}},
		{"/robots.txt", 200, "text/plain", []string{"Sitemap: https://example.test/sitemap.xml", "Disallow: /search"}, nil},
		{"/static/js/search.js", 200, "text/javascript", nil, nil},
		{"/static/css/", 404, "text/html", nil, []string{`<a href="style.css">`}}, // no folder listings
		{"/no-such-page", 404, "text/html", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			res, body := get(t, h, tt.path, browserUA)
			if res.StatusCode != tt.status {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.status)
			}
			if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, tt.contentType) {
				t.Errorf("Content-Type = %q, want %s", ct, tt.contentType)
			}
			if res.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Error("security headers missing")
			}
			for _, s := range tt.contains {
				if !strings.Contains(body, s) {
					t.Errorf("body is missing %s", s)
				}
			}
			for _, s := range tt.absent {
				if strings.Contains(body, s) {
					t.Errorf("body should not contain %s", s)
				}
			}
		})
	}
}

func TestViewCounter(t *testing.T) {
	h := newTestApp(t)
	for _, want := range []string{"1 view<", "2 views", "3 views"} {
		_, body := get(t, h, "/blog/hello-world", browserUA)
		if !strings.Contains(strings.ReplaceAll(body, "\n", "<"), want) {
			t.Errorf("want %q on the page", want)
		}
	}
	// Bots see the count but don't add to it.
	for _, ua := range []string{"", "Googlebot/2.1", "curl/8.5.0", "facebookexternalhit/1.1"} {
		_, body := get(t, h, "/blog/hello-world", ua)
		if !strings.Contains(body, "3 views") {
			t.Errorf("User-Agent %q changed the count", ua)
		}
	}
}

func TestAPISearch(t *testing.T) {
	h := newTestApp(t)
	tests := []struct {
		query     string
		wantTotal int
	}{
		{"hello", 1},
		{"draft", 0}, // drafts stay hidden outside dev mode
		{"", 0},
		{`" OR -`, 0}, // FTS5 syntax is searched as plain text, not an error
	}
	for _, tt := range tests {
		res, body := get(t, h, "/api/search?q="+strings.ReplaceAll(tt.query, " ", "+"), browserUA)
		if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
			t.Fatalf("q=%q: status %d, Content-Type %q", tt.query, res.StatusCode, res.Header.Get("Content-Type"))
		}
		var got struct {
			Total   int            `json:"total"`
			Results []searchResult `json:"results"`
		}
		if err := json.Unmarshal([]byte(body), &got); err != nil {
			t.Fatalf("q=%q: bad JSON: %v\n%s", tt.query, err, body)
		}
		if got.Total != tt.wantTotal || len(got.Results) != tt.wantTotal {
			t.Errorf("q=%q: total %d, %d results, want %d", tt.query, got.Total, len(got.Results), tt.wantTotal)
		}
		if !strings.Contains(body, `"results":[`) {
			t.Errorf("q=%q: results should be a list, even when empty: %s", tt.query, body)
		}
	}

	_, body := get(t, h, "/api/search?q=hello", browserUA)
	if !strings.Contains(body, `"url":"/blog/hello-world"`) {
		t.Errorf("result is missing the post URL: %s", body)
	}
}

// The feed and sitemap must be well-formed XML, not just contain the right text.
func TestFeedAndSitemapParse(t *testing.T) {
	h := newTestApp(t)

	_, body := get(t, h, "/feed.xml", browserUA)
	var feed rss
	if err := xml.Unmarshal([]byte(body), &feed); err != nil {
		t.Fatalf("feed.xml: %v", err)
	}
	if len(feed.Channel.Items) != 1 || feed.Channel.Items[0].Title != "Hello, world" {
		t.Errorf("feed items = %+v, want only Hello, world", feed.Channel.Items)
	}
	if got := feed.Channel.Items[0].PubDate; got != "Mon, 23 Nov 2026 00:00:00 +0000" {
		t.Errorf("pubDate = %q", got)
	}

	_, body = get(t, h, "/sitemap.xml", browserUA)
	var s urlset
	if err := xml.Unmarshal([]byte(body), &s); err != nil {
		t.Fatalf("sitemap.xml: %v", err)
	}
	// 4 fixed pages + 1 post + 2 tags (go, meta)
	if len(s.URLs) != 7 {
		t.Errorf("sitemap has %d URLs, want 7: %+v", len(s.URLs), s.URLs)
	}
}

// Stylesheets and scripts get ?v=<hash> URLs, and those may be cached for a year.
func TestAssetVersioning(t *testing.T) {
	h := newTestApp(t)
	_, body := get(t, h, "/", browserUA)
	i := strings.Index(body, `href="/static/css/style.css?v=`)
	if i < 0 {
		t.Fatal("stylesheet link has no ?v= version")
	}
	url := body[i+len(`href="`):]
	url = url[:strings.Index(url, `"`)]

	res, _ := get(t, h, url, browserUA)
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("%s: status %d, Cache-Control %q", url, res.StatusCode, res.Header.Get("Cache-Control"))
	}
	// Without ?v= the file is cached for a day, then checked again with its ETag.
	res, _ = get(t, h, "/static/css/style.css", browserUA)
	etag := res.Header.Get("ETag")
	if cc := res.Header.Get("Cache-Control"); cc != "public, max-age=86400" || etag == "" {
		t.Fatalf("unversioned file: Cache-Control %q, ETag %q", cc, etag)
	}
	req := httptest.NewRequest("GET", "/static/css/style.css", nil)
	req.Header.Set("If-None-Match", etag)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Errorf("same ETag: status %d, want 304", rec.Code)
	}
	// A missing file is a plain 404, with nothing telling the browser to cache it.
	res, _ = get(t, h, "/static/css/missing.css", browserUA)
	if res.StatusCode != 404 || res.Header.Get("Cache-Control") != "" || res.Header.Get("ETag") != "" {
		t.Errorf("missing file: status %d, Cache-Control %q, ETag %q",
			res.StatusCode, res.Header.Get("Cache-Control"), res.Header.Get("ETag"))
	}
}

func TestIsBot(t *testing.T) {
	tests := []struct {
		ua   string
		want bool
	}{
		{browserUA, false},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1", false},
		{"", true},
		{"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)", true},
		{"Mozilla/5.0 (compatible; Discordbot/2.0; +https://discordapp.com)", true},
		{"curl/8.5.0", true},
	}
	for _, tt := range tests {
		if got := isBot(tt.ua); got != tt.want {
			t.Errorf("isBot(%q) = %v, want %v", tt.ua, got, tt.want)
		}
	}
}

// With a separate views database (Turso in production), counts go there,
// not into the main database that is rebuilt from content/ on every start.
func TestViewCounterSeparateDB(t *testing.T) {
	db := testDB(t)
	viewsDB, err := openDB(t.TempDir() + "/views.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { viewsDB.Close() })
	a, err := newApp(db, site, false, testBaseURL)
	if err != nil {
		t.Fatal(err)
	}
	a.viewsDB = viewsDB
	h := a.routes()
	get(t, h, "/blog/hello-world", browserUA)
	get(t, h, "/blog/hello-world", browserUA)
	if n, err := viewCount(viewsDB, "hello-world"); err != nil || n != 2 {
		t.Errorf("views DB has %d, %v, want 2", n, err)
	}
	if n, err := viewCount(db, "hello-world"); err != nil || n != 0 {
		t.Errorf("main DB has %d, %v, want 0", n, err)
	}
}

func TestOpenViewsDBLocalFallback(t *testing.T) {
	db := testDB(t)
	got, err := openViewsDB(db, "", "")
	if err != nil || got != db {
		t.Fatalf("with no Turso URL, want the local db back, got %v, %v", got, err)
	}
}

// A Turso connection that fails must say so, without the token in the message.
func TestOpenViewsDBHidesToken(t *testing.T) {
	const token = "secret-token-123"
	_, err := openViewsDB(testDB(t), "http://127.0.0.1:1", token) // nothing listens on port 1
	if err == nil {
		t.Fatal("want an error for an unreachable database")
	}
	if strings.Contains(err.Error(), token) {
		t.Errorf("error leaks the token: %v", err)
	}
	t.Log(err)
}
