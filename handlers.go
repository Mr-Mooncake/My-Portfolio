package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"
)

// pageData is everything a page template can use. base.html reads the first
// group for the <head> (title, description, link previews) and the nav.
type pageData struct {
	Title       string
	Description string // meta description and link-preview text; siteDescription if empty
	Nav         string // which nav button is highlighted: home, projects, blog or about
	Image       string // absolute URL of the link-preview image, if there is one
	NoIndex     bool   // ask search engines not to list this page
	URL         string // absolute URL of this page, filled in by render

	Posts    []Post    // for /blog, /tags/{tag} and /search
	Post     *Post     // for /blog/{slug}
	Views    int       // for /blog/{slug}
	Tag      string    // for /tags/{tag}
	Projects []Project // for /projects
	Query    string    // for /search
}

// parsePage builds one page's template set: base.html + that page.
// That way every page can define its own "content" block.
func (a *app) parsePage(name string) (*template.Template, error) {
	return template.New("").
		Funcs(template.FuncMap{"asset": a.asset}).
		ParseFS(a.files, "templates/base.html", "templates/"+name+".html")
}

// fileHash returns a short hash of a file in static/, like "1a2b3c4d5e".
// It changes whenever the file's contents change.
func (a *app) fileHash(name string) (string, error) {
	a.hashMu.Lock()
	defer a.hashMu.Unlock()
	if h, ok := a.hashes[name]; ok && !a.dev { // dev mode: re-check every time
		return h, nil
	}
	b, err := fs.ReadFile(a.files, "static/"+name)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	h := hex.EncodeToString(sum[:5])
	a.hashes[name] = h
	return h, nil
}

// asset returns the URL of a file in static/ with a version taken from its
// contents, like /static/css/style.css?v=1a2b3c4d5e. When the file changes,
// so does the URL, and browsers fetch the new file instead of reusing an old
// copy. Use it in templates: {{asset "css/style.css"}}. It also takes the
// "/static/..." paths used in project frontmatter.
//
// A missing file is logged and gets its plain URL: a broken image is better
// than a page that fails. TestContentIsValid checks that project images exist.
func (a *app) asset(name string) (string, error) {
	name = strings.TrimPrefix(name, "/static/")
	h, err := a.fileHash(name)
	if err != nil {
		log.Printf("asset %q: %v", name, err)
		return "/static/" + name, nil
	}
	return "/static/" + name + "?v=" + h, nil
}

// static serves the files in static/ under /static/, with no folder listings.
//
// Files asked for with ?v= (see asset) may be cached for a year, because a
// changed file gets a new URL. Other files (fonts, link-preview images) may
// be cached for a day; after that the browser asks again with the ETag, a
// hash of the file, and gets a short "304 Not Modified" if it hasn't changed.
// Embedded files have no modification time, so the ETag is what makes that work.
func (a *app) static() http.Handler {
	dir, err := fs.Sub(a.files, "static")
	if err != nil {
		panic(err) // only happens for an invalid folder name, and "static" is valid
	}
	files := http.StripPrefix("/static/", http.FileServerFS(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/static/")
		if name == "" || strings.HasSuffix(name, "/") {
			a.notFound(w, r)
			return
		}
		// Only for files that exist: folders and missing files get no cache headers.
		if h, err := a.fileHash(name); err == nil {
			w.Header().Set("ETag", `"`+h+`"`)
			if r.URL.Query().Has("v") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "public, max-age=86400")
			}
		}
		files.ServeHTTP(w, r)
	})
}

// absURL turns a site path like /blog/x into a full URL with the site address.
func (a *app) absURL(path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	return a.baseURL + path
}

func (a *app) page(name, title, nav, description string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.render(w, r, http.StatusOK, name, pageData{Title: title, Nav: nav, Description: description})
	}
}

// GET /blog: every post, newest first.
func (a *app) blogList(w http.ResponseWriter, r *http.Request) {
	posts, err := allPosts(a.db, a.dev)
	if err != nil {
		a.serverError(w, err)
		return
	}
	a.render(w, r, http.StatusOK, "blog", pageData{
		Title:       "Blog",
		Nav:         "blog",
		Description: "Posts by Hussain Tammam about Go, SQLite, CSS, security, and how the projects on this site were built.",
		Posts:       posts,
	})
}

// GET /blog/{slug}: one post, or 404. Each visit adds one to the post's views.
func (a *app) blogPost(w http.ResponseWriter, r *http.Request) {
	post, err := postBySlug(a.db, a.dev, r.PathValue("slug"))
	if errors.Is(err, sql.ErrNoRows) {
		a.notFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, err)
		return
	}
	data := pageData{
		Title:       post.Title,
		Nav:         "blog",
		Description: post.Summary,
		Post:        post,
		Views:       a.views(r, post.Slug),
	}
	// Posts about a project use its screenshot as the link-preview image.
	if img, err := projectImage(a.db, post.Slug); err != nil {
		log.Println("project image:", err) // a missing preview image shouldn't break the page
	} else if img != "" {
		data.Image = a.absURL(img)
	}
	a.render(w, r, http.StatusOK, "post", data)
}

// views counts this visit, unless it looks like a bot, and returns the post's
// total. A failing counter is logged but never breaks the page.
func (a *app) views(r *http.Request, slug string) int {
	var n int
	var err error
	if r.Method == http.MethodHead || isBot(r.UserAgent()) {
		n, err = viewCount(a.viewsDB, slug)
	} else {
		n, err = countView(a.viewsDB, slug)
	}
	if err != nil {
		log.Println("view counter:", err)
	}
	return n
}

// botMarkers are pieces of User-Agent strings sent by crawlers, link-preview
// fetchers and scripts. Their visits aren't counted as views.
var botMarkers = []string{
	"bot", "crawl", "spider", "slurp", "preview", "facebookexternalhit",
	"embedly", "curl", "wget", "python-requests", "go-http-client",
}

func isBot(userAgent string) bool {
	if userAgent == "" {
		return true // browsers always send one
	}
	ua := strings.ToLower(userAgent)
	for _, m := range botMarkers {
		if strings.Contains(ua, m) {
			return true
		}
	}
	return false
}

// GET /tags/{tag}: every post with that tag, or 404 if there are none.
func (a *app) tagPage(w http.ResponseWriter, r *http.Request) {
	tag := r.PathValue("tag")
	posts, err := postsByTag(a.db, a.dev, tag)
	if err != nil {
		a.serverError(w, err)
		return
	}
	if len(posts) == 0 {
		a.notFound(w, r)
		return
	}
	a.render(w, r, http.StatusOK, "tag", pageData{
		Title:       "Tag: " + tag,
		Nav:         "blog",
		Description: "Posts by Hussain Tammam tagged #" + tag + ".",
		Posts:       posts,
		Tag:         tag,
	})
}

// GET /projects: every project as a card, lowest weight first.
func (a *app) projectList(w http.ResponseWriter, r *http.Request) {
	projects, err := allProjects(a.db)
	if err != nil {
		a.serverError(w, err)
		return
	}
	a.render(w, r, http.StatusOK, "projects", pageData{
		Title:       "Projects",
		Nav:         "projects",
		Description: "Things Hussain Tammam has built, each with a write-up, the code and a screenshot.",
		Projects:    projects,
	})
}

// maxQueryRunes caps what a visitor can search for. Nobody types more,
// and it keeps the FTS5 query small.
const maxQueryRunes = 100

// searchInput reads ?q= from the URL, trimmed and capped at maxQueryRunes.
func searchInput(r *http.Request) string {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) > maxQueryRunes {
		q = string([]rune(q)[:maxQueryRunes])
	}
	return q
}

// GET /search?q=...: posts that contain every word of q, newest first.
func (a *app) search(w http.ResponseWriter, r *http.Request) {
	q := searchInput(r)
	posts, err := searchPosts(a.db, a.dev, q)
	if err != nil {
		a.serverError(w, err)
		return
	}
	a.render(w, r, http.StatusOK, "search", pageData{
		Title:   "Search",
		NoIndex: true, // result pages are endless and change; keep them out of search engines
		Posts:   posts,
		Query:   q,
	})
}

// searchResult is one post in the /api/search response.
type searchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Date    string `json:"date"` // ready to show, e.g. "Dec 2, 2026"
	Summary string `json:"summary"`
	Draft   bool   `json:"draft,omitempty"`
}

// maxSuggestions is how many posts the search-as-you-type box shows.
const maxSuggestions = 5

// GET /api/search?q=...: the same search as /search, as JSON for
// static/js/search.js. Total counts every match; results holds the first few.
func (a *app) apiSearch(w http.ResponseWriter, r *http.Request) {
	q := searchInput(r)
	posts, err := searchPosts(a.db, a.dev, q)
	if err != nil {
		a.serverError(w, err)
		return
	}
	resp := struct {
		Query   string         `json:"query"`
		Total   int            `json:"total"`
		Results []searchResult `json:"results"`
	}{Query: q, Total: len(posts), Results: []searchResult{}} // [] not null when empty
	for _, p := range posts[:min(len(posts), maxSuggestions)] {
		resp.Results = append(resp.Results, searchResult{
			Title:   p.Title,
			URL:     "/blog/" + p.Slug,
			Date:    p.Date.Format("Jan 2, 2006"),
			Summary: p.Summary,
			Draft:   p.Draft,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("api search:", err)
	}
}

func (a *app) notFound(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusNotFound, "404", pageData{Title: "Not found", NoIndex: true})
}

// Log the real error, show the visitor a generic one.
func (a *app) serverError(w http.ResponseWriter, err error) {
	log.Println("server error:", err)
	http.Error(w, "something went wrong", http.StatusInternalServerError)
}

// render fills in the shared page fields, then runs the template into a
// buffer first, so a template error doesn't send a half-written page.
// In dev mode the template is read from disk again, so edits show on refresh.
func (a *app) render(w http.ResponseWriter, r *http.Request, status int, name string, data pageData) {
	t, ok := a.pages[name]
	if !ok {
		a.serverError(w, errors.New("no template for page "+name))
		return
	}
	if a.dev {
		var err error
		if t, err = a.parsePage(name); err != nil {
			a.serverError(w, err)
			return
		}
	}
	if data.Description == "" {
		data.Description = siteDescription
	}
	data.URL = a.absURL(r.URL.EscapedPath())

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", data); err != nil {
		a.serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}
