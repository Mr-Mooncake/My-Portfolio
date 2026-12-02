package main

import (
	"bytes"
	"database/sql"
	"errors"
	"flag"
	"html/template"
	"log"
	"net/http"
)

type app struct {
	db    *sql.DB
	dev   bool // dev mode shows drafts
	pages map[string]*template.Template
}

type pageData struct {
	Title    string
	Posts    []Post    // for /blog and /tags/{tag}
	Post     *Post     // for /blog/{slug}
	Tag      string    // for /tags/{tag}
	Projects []Project // for /projects
}

func main() {
	dev := flag.Bool("dev", false, "show draft posts")
	flag.Parse()

	db, err := openDB("data/site.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	n, err := loadPosts(db, "content/posts")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("loaded %d posts (dev mode: %v)", n, *dev)

	n, err = loadProjects(db, "content/projects")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("loaded %d projects", n)
	if err := checkProjectPosts(db, *dev); err != nil {
		log.Fatal(err)
	}

	a := &app{
		db:    db,
		dev:   *dev,
		pages: loadPages("home", "about", "404", "blog", "post", "tag", "projects"),
	}

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /{$}", a.page("home", "Home"))
	mux.HandleFunc("GET /about", a.page("about", "About"))
	mux.HandleFunc("GET /blog", a.blogList)
	mux.HandleFunc("GET /blog/{slug}", a.blogPost)
	mux.HandleFunc("GET /tags/{tag}", a.tagPage)
	mux.HandleFunc("GET /projects", a.projectList)
	mux.HandleFunc("/", a.notFound) // anything that didn't match above

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// Each page gets its own template set: base.html + that page.
// That way every page can define its own "content" block.
func loadPages(names ...string) map[string]*template.Template {
	pages := make(map[string]*template.Template)
	for _, name := range names {
		pages[name] = template.Must(template.ParseFiles(
			"templates/base.html",
			"templates/"+name+".html",
		))
	}
	return pages
}

func (a *app) page(name, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.render(w, http.StatusOK, name, pageData{Title: title})
	}
}

// GET /blog: every post, newest first.
func (a *app) blogList(w http.ResponseWriter, r *http.Request) {
	posts, err := allPosts(a.db, a.dev)
	if err != nil {
		a.serverError(w, err)
		return
	}
	a.render(w, http.StatusOK, "blog", pageData{Title: "Blog", Posts: posts})
}

// GET /blog/{slug}: one post, or 404.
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
	a.render(w, http.StatusOK, "post", pageData{Title: post.Title, Post: post})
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
	a.render(w, http.StatusOK, "tag", pageData{Title: "Tag: " + tag, Posts: posts, Tag: tag})
}

// GET /projects: every project as a card, lowest weight first.
func (a *app) projectList(w http.ResponseWriter, r *http.Request) {
	projects, err := allProjects(a.db)
	if err != nil {
		a.serverError(w, err)
		return
	}
	a.render(w, http.StatusOK, "projects", pageData{Title: "Projects", Projects: projects})
}

func (a *app) notFound(w http.ResponseWriter, r *http.Request) {
	a.render(w, http.StatusNotFound, "404", pageData{Title: "Not found"})
}

// Log the real error, show the visitor a generic one.
func (a *app) serverError(w http.ResponseWriter, err error) {
	log.Println("server error:", err)
	http.Error(w, "something went wrong", http.StatusInternalServerError)
}

// Render into a buffer first, so a template error doesn't send a half-written page.
func (a *app) render(w http.ResponseWriter, status int, name string, data pageData) {
	t, ok := a.pages[name]
	if !ok {
		http.Error(w, "page not found: "+name, http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}
