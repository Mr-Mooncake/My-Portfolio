package main

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"flag"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	siteName        = "Hussain Tammam"
	siteDescription = "Hussain Tammam: cybersecurity graduate and Go developer. " +
		"Projects, and a blog about building fast, simple, secure web apps."
)

type app struct {
	db      *sql.DB
	viewsDB *sql.DB // where view counts live: Turso in production, else the same as db
	files   fs.FS   // templates/ and static/: embedded, or the disk in dev mode
	dev     bool    // dev mode shows drafts and reloads templates on every request
	baseURL string  // e.g. https://example.com, no trailing slash; used for absolute links
	pages   map[string]*template.Template

	hashMu sync.Mutex
	hashes map[string]string // static file -> short hash of its contents, "css/style.css" -> "1a2b3c4d5e"
}

func main() {
	dev := flag.Bool("dev", false, "show draft posts and reload templates on every request")
	// Hosts like Fly.io and Railway tell the app which port to use in $PORT.
	addr := flag.String("addr", ":"+cmp.Or(os.Getenv("PORT"), "8080"), "address to listen on")
	baseURL := flag.String("base-url", cmp.Or(os.Getenv("SITE_URL"), "http://localhost:8080"),
		"public address of the site, used in the RSS feed, sitemap and link previews")
	flag.Parse()

	// templates/, static/ and content/: the copies compiled into the binary
	// (embed.go), or in dev mode the folders on disk.
	var files fs.FS = site
	if *dev {
		files = os.DirFS(".")
	}

	db, err := openDB("data/site.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	n, err := loadPosts(db, files, "content/posts")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("loaded %d posts (dev mode: %v)", n, *dev)

	n, err = loadProjects(db, files, "content/projects")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("loaded %d projects", n)
	if err := checkProjectPosts(db, *dev); err != nil {
		log.Fatal(err)
	}

	a, err := newApp(db, files, *dev, *baseURL)
	if err != nil {
		log.Fatal(err)
	}

	// On a host that wipes local files (Render's free tier), set these so
	// view counts are kept in Turso instead of data/site.db.
	a.viewsDB, err = openViewsDB(db, os.Getenv("TURSO_DATABASE_URL"), os.Getenv("TURSO_AUTH_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}
	if a.viewsDB != db {
		defer a.viewsDB.Close()
		log.Println("view counts are stored in Turso")
	}

	// Timeouts stop slow or stuck clients from holding connections open forever.
	srv := &http.Server{
		Addr:              *addr,
		Handler:           a.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		log.Printf("listening on %s (site URL %s)", *addr, a.baseURL)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	// Wait for Ctrl+C, or SIGTERM from a host restarting the app, then let
	// requests that are still running finish before closing the database.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Println("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("shutdown:", err)
	}
}

// pageNames are the templates in templates/, one per page.
var pageNames = []string{"home", "about", "404", "blog", "post", "tag", "projects", "search"}

func newApp(db *sql.DB, files fs.FS, dev bool, baseURL string) (*app, error) {
	a := &app{
		db:      db,
		viewsDB: db,
		files:   files,
		dev:     dev,
		baseURL: strings.TrimSuffix(baseURL, "/"),
		pages:   make(map[string]*template.Template),
		hashes:  make(map[string]string),
	}
	for _, name := range pageNames {
		t, err := a.parsePage(name)
		if err != nil {
			return nil, err
		}
		a.pages[name] = t
	}
	return a, nil
}

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", a.static())
	mux.HandleFunc("GET /{$}", a.page("home", "Home", "home", siteDescription))
	mux.HandleFunc("GET /about", a.page("about", "About", "about",
		"About Hussain Tammam: cybersecurity graduate from Bahrain, networking and infrastructure, now learning full stack development."))
	mux.HandleFunc("GET /blog", a.blogList)
	mux.HandleFunc("GET /blog/{slug}", a.blogPost)
	mux.HandleFunc("GET /tags/{tag}", a.tagPage)
	mux.HandleFunc("GET /projects", a.projectList)
	mux.HandleFunc("GET /search", a.search)
	mux.HandleFunc("GET /api/search", a.apiSearch)
	mux.HandleFunc("GET /feed.xml", a.feed)
	mux.HandleFunc("GET /sitemap.xml", a.sitemap)
	mux.HandleFunc("GET /robots.txt", a.robots)
	mux.HandleFunc("/", a.notFound) // anything that didn't match above
	return securityHeaders(mux)
}

// securityHeaders adds headers that tell browsers to be stricter with the site.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")                  // trust our Content-Type, don't guess
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin") // other sites see only the domain
		h.Set("X-Frame-Options", "DENY")                            // no one can put the site in an iframe
		next.ServeHTTP(w, r)
	})
}
