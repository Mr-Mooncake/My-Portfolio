package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.yaml.in/yaml/v3"
)

// Post is one Markdown file from content/posts, parsed and rendered.
type Post struct {
	Slug           string        // from the filename: hello-world.md -> hello-world
	Title          string        `yaml:"title"`
	Date           time.Time     `yaml:"date"`
	Tags           []string      `yaml:"tags"`
	Summary        string        `yaml:"summary"`
	Draft          bool          `yaml:"draft"`
	HTML           template.HTML `yaml:"-"` // the rendered body
	Text           string        `yaml:"-"` // the Markdown body as plain text, for search
	ReadingMinutes int           `yaml:"-"` // estimated, at least 1
	TOC            []Heading     `yaml:"-"` // the post's h2 and h3 headings, in order
}

// Heading is one entry in a post's table of contents.
type Heading struct {
	Level int    `json:"level"` // 2 or 3
	ID    string `json:"id"`    // the id goldmark gave the heading, for #links
	Text  string `json:"text"`
}

// wordsPerMinute is a common average reading speed for screen text.
const wordsPerMinute = 200

// Code blocks use a custom Chroma style with only the site's three colors:
// light pink text on black, bold pink keywords and functions, pink strings,
// and italic comments.
var codeStyle = chroma.MustNewStyle("site-palette", chroma.StyleEntries{
	chroma.Background:    "#e19cbb bg:#0d1216",
	chroma.Keyword:       "bold #fe007f",
	chroma.NameFunction:  "bold #fe007f",
	chroma.LiteralString: "#fe007f",
	chroma.Comment:       "italic",
})

// One shared renderer. GFM adds tables, strikethrough and autolinks.
// Auto heading IDs give every heading an id ("## A heading" -> id="a-heading"),
// which the table of contents links to.
var markdown = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		highlighting.NewHighlighting(highlighting.WithCustomStyle(codeStyle)),
	),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

// parsePost reads one .md file from fsys, splits off the frontmatter, and
// renders the body. name is a slash-separated path inside fsys.
func parsePost(fsys fs.FS, name string) (*Post, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}

	// Shared with projects, so both handle Windows line endings and a
	// missing trailing newline the same way.
	meta, body, err := splitFrontmatter(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	post := &Post{Slug: strings.TrimSuffix(path.Base(name), ".md")}
	if err := yaml.Unmarshal(meta, post); err != nil {
		return nil, fmt.Errorf("%s: bad frontmatter: %w", name, err)
	}
	if post.Title == "" || post.Date.IsZero() {
		return nil, fmt.Errorf("%s: title and date are required", name)
	}

	// Parse and render as two steps (instead of markdown.Convert), so the
	// headings can be read from the parsed tree in between.
	doc := markdown.Parser().Parse(text.NewReader(body))
	post.TOC = headings(doc, body)

	var buf bytes.Buffer
	if err := markdown.Renderer().Render(&buf, body, doc); err != nil {
		return nil, fmt.Errorf("%s: render markdown: %w", name, err)
	}
	post.HTML = template.HTML(buf.String())
	post.Text = string(body)
	post.ReadingMinutes = readingMinutes(post.Text)
	return post, nil
}

// readingMinutes estimates how long the text takes to read, rounded up.
func readingMinutes(s string) int {
	words := len(strings.Fields(s))
	return max(1, (words+wordsPerMinute-1)/wordsPerMinute)
}

// headings lists the h2 and h3 headings in a parsed document, for the table
// of contents. h1 is skipped because the post title is already the page's h1.
func headings(doc ast.Node, source []byte) []Heading {
	var list []Heading
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		if h.Level == 2 || h.Level == 3 {
			id, _ := h.AttributeString("id")
			idBytes, _ := id.([]byte)
			list = append(list, Heading{Level: h.Level, ID: string(idBytes), Text: plainText(h, source)})
		}
		return ast.WalkSkipChildren, nil // headings don't contain other headings
	})
	return list
}

// plainText joins the text inside a node, dropping formatting:
// "Using `go test`" -> "Using go test".
func plainText(n ast.Node, source []byte) string {
	var b strings.Builder
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := c.(type) {
		case *ast.Text:
			b.Write(t.Value(source))
			if t.SoftLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}
