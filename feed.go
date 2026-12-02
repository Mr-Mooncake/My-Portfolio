package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"
)

// The feed, sitemap and robots.txt are read by programs, not people, so they
// always leave drafts out, even in dev mode, and always use absolute URLs.

// maxFeedItems is how many of the newest posts the RSS feed lists.
const maxFeedItems = 20

// RSS 2.0, the format feed readers expect. The struct tags give the XML
// element names; "attr" makes a field an attribute instead of an element.
type rss struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Atom    string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	Self          atomLink  `xml:"atom:link"` // the feed's own address, which validators ask for
	Items         []rssItem `xml:"item"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	GUID        string   `xml:"guid"` // a unique, permanent ID; the post URL
	PubDate     string   `xml:"pubDate"`
	Description string   `xml:"description,omitempty"`
	Categories  []string `xml:"category"`
}

// GET /feed.xml: the newest posts as an RSS feed.
func (a *app) feed(w http.ResponseWriter, r *http.Request) {
	posts, err := allPosts(a.db, false)
	if err != nil {
		a.serverError(w, err)
		return
	}
	posts = posts[:min(len(posts), maxFeedItems)]

	ch := rssChannel{
		Title:       siteName + " · Blog",
		Link:        a.absURL("/blog"),
		Description: "Posts by " + siteName + " about Go, SQLite, CSS, security, and the projects on this site.",
		Language:    "en",
		Self:        atomLink{Href: a.absURL("/feed.xml"), Rel: "self", Type: "application/rss+xml"},
	}
	if len(posts) > 0 {
		ch.LastBuildDate = posts[0].Date.Format(time.RFC1123Z) // newest first
	}
	for _, p := range posts {
		link := a.postURL(p.Slug)
		ch.Items = append(ch.Items, rssItem{
			Title:       p.Title,
			Link:        link,
			GUID:        link,
			PubDate:     p.Date.Format(time.RFC1123Z),
			Description: p.Summary,
			Categories:  p.Tags,
		})
	}
	a.writeXML(w, "application/rss+xml; charset=utf-8",
		rss{Version: "2.0", Atom: "http://www.w3.org/2005/Atom", Channel: ch})
}

// The sitemap format search engines read: one <url> per page.
type urlset struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"` // YYYY-MM-DD
}

// GET /sitemap.xml: every public page, so search engines can find them all.
func (a *app) sitemap(w http.ResponseWriter, r *http.Request) {
	posts, err := allPosts(a.db, false)
	if err != nil {
		a.serverError(w, err)
		return
	}
	tags, err := allTags(a.db, false)
	if err != nil {
		a.serverError(w, err)
		return
	}

	newest := ""
	if len(posts) > 0 {
		newest = posts[0].Date.Format(time.DateOnly)
	}
	s := urlset{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, path := range []string{"/", "/about", "/projects"} {
		s.URLs = append(s.URLs, sitemapURL{Loc: a.absURL(path)})
	}
	s.URLs = append(s.URLs, sitemapURL{Loc: a.absURL("/blog"), LastMod: newest})
	for _, p := range posts {
		s.URLs = append(s.URLs, sitemapURL{Loc: a.postURL(p.Slug), LastMod: p.Date.Format(time.DateOnly)})
	}
	for _, t := range tags {
		s.URLs = append(s.URLs, sitemapURL{Loc: a.absURL("/tags/" + url.PathEscape(t))})
	}
	a.writeXML(w, "application/xml; charset=utf-8", s)
}

// GET /robots.txt: what crawlers may visit, and where the sitemap is.
func (a *app) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nDisallow: /search\nDisallow: /api/\n\nSitemap: %s\n", a.absURL("/sitemap.xml"))
}

func (a *app) postURL(slug string) string {
	return a.absURL("/blog/" + url.PathEscape(slug))
}

// writeXML encodes v as an indented XML document. It encodes into memory
// first, so an error never leaves a half-written file.
func (a *app) writeXML(w http.ResponseWriter, contentType string, v any) {
	out, err := xml.MarshalIndent(v, "", "  ")
	if err != nil {
		a.serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	if _, err := w.Write(append([]byte(xml.Header), out...)); err != nil {
		log.Println("write xml:", err)
	}
}
