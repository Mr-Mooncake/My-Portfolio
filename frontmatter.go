package main

import (
	"bytes"
	"errors"
)

func splitFrontmatter(raw []byte) (meta, body []byte, err error) {

	raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))

	rest, ok := bytes.CutPrefix(raw, []byte("---\n"))
	if !ok {
		return nil, nil, errors.New("missing frontmatter (file must start with ---)")
	}

	meta, body, ok = bytes.Cut(rest, []byte("\n---\n"))
	if ok {
		return meta, body, nil
	}

	meta, ok = bytes.CutSuffix(rest, []byte("\n---"))
	if ok {
		return meta, nil, nil
	}

	return nil, nil, errors.New("frontmatter is not closed with ---")
}
