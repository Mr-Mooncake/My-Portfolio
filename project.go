package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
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

// parseProject reads one .md file, parses its frontmatter, and renders the body.
func parseProject(path string) (*Project, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	meta, body, err := splitFrontmatter(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	project := &Project{Slug: strings.TrimSuffix(filepath.Base(path), ".md")}
	if err := yaml.Unmarshal(meta, project); err != nil {
		return nil, fmt.Errorf("%s: bad frontmatter: %w", path, err)
	}
	if project.Title == "" || project.Summary == "" {
		return nil, fmt.Errorf("%s: title and summary are required", path)
	}

	var buf bytes.Buffer
	if err := markdown.Convert(body, &buf); err != nil {
		return nil, fmt.Errorf("%s: render markdown: %w", path, err)
	}
	project.HTML = template.HTML(buf.String())
	return project, nil
}
