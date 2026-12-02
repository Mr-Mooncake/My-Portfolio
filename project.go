package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Project is one Markdown file from content/projects, parsed and rendered.
type Project struct {
	Slug    string        // from the filename: my-portfolio.md -> my-portfolio
	Title   string        `yaml:"title"`
	Summary string        `yaml:"summary"`
	Stack   []string      `yaml:"stack"`
	Repo    string        `yaml:"repo"`
	Demo    string        `yaml:"demo"`
	Image   string        `yaml:"image"`
	Weight  int           `yaml:"weight"`
	HTML    template.HTML `yaml:"-"` // the rendered body, may be empty
}

// parseProject reads one .md file from fsys, parses its frontmatter, and
// renders the body. name is a slash-separated path inside fsys.
func parseProject(fsys fs.FS, name string) (*Project, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}

	meta, body, err := splitFrontmatter(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	project := &Project{Slug: strings.TrimSuffix(path.Base(name), ".md")}
	if err := yaml.Unmarshal(meta, project); err != nil {
		return nil, fmt.Errorf("%s: bad frontmatter: %w", name, err)
	}
	if project.Title == "" || project.Summary == "" {
		return nil, fmt.Errorf("%s: title and summary are required", name)
	}

	var buf bytes.Buffer
	if err := markdown.Convert(body, &buf); err != nil {
		return nil, fmt.Errorf("%s: render markdown: %w", name, err)
	}
	project.HTML = template.HTML(buf.String())
	return project, nil
}
