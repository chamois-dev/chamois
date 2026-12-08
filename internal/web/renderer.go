package web

import (
	"fmt"
	"html/template"
	"io/fs"
	"path/filepath"
	"strings"
)

type Renderer struct {
	pages    map[string]*template.Template
	partials map[string]*template.Template
}

func NewRenderer() (*Renderer, error) {
	fsys, err := fs.Sub(templatesFS, "templates")
	if err != nil {
		return nil, err
	}

	layouts, err := fs.Glob(fsys, "layouts/*.html")
	if err != nil {
		return nil, err
	}

	partials, err := fs.Glob(fsys, "partials/*.html")
	if err != nil {
		return nil, err
	}

	pages, err := fs.Glob(fsys, "pages/*.html")
	if err != nil {
		return nil, err
	}

	renderer := &Renderer{}

	newTmpls := func(
		parts []string,
		src ...[]string,
	) (map[string]*template.Template, error) {
		result := make(map[string]*template.Template)

		length := 1
		for _, s := range src {
			length += len(s)
		}

		for _, part := range parts {
			files := make([]string, 0, length)

			for _, s := range src {
				files = append(files, s...)
			}

			files = append(files, part)

			tmpl, err := template.New(filepath.Base(part)).
				Option("missingkey=error").
				ParseFS(fsys, files...)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", part, err)
			}

			name := strings.TrimSuffix(
				filepath.Base(part),
				filepath.Ext(part),
			)
			result[name] = tmpl
		}

		return result, nil
	}

	renderer.pages, err = newTmpls(pages, layouts, partials)
	if err != nil {
		return nil, err
	}

	renderer.partials, err = newTmpls(partials, layouts)
	if err != nil {
		return nil, err
	}

	return renderer, nil
}
