package web

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/chamois-dev/chamois/internal/middleware"
)

type Renderer struct {
	pages    map[string]*template.Template
	partials map[string]*template.Template
}

type PageData struct {
	IsAuthenticated bool
	Data            any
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

	funcMap := template.FuncMap{
		"dict": func(values ...any) map[string]any {
			result := make(map[string]any)
			for i := 0; i < len(values); i += 2 {
				result[values[i].(string)] = values[i+1]
			}
			return result
		},
	}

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
				Funcs(funcMap).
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

// RenderPage renders a page in `templates/pages/`.
func (r *Renderer) RenderPage(w io.Writer, req *http.Request, name string, data any) error {
	tmpl, ok := r.pages[name]
	if !ok {
		return fmt.Errorf("template %q not found", name)
	}

	info, ok := middleware.CtxAuthInfo(req.Context())
	pageData := PageData{
		IsAuthenticated: ok && info.Authenticated,
		Data:            data,
	}

	return safeRender(w, tmpl, "base", pageData)
}

// RenderErrorPartial renders a page with a status code and an error message.
func (r *Renderer) RenderErrorPartial(w http.ResponseWriter, status int, msg string) {
	view := struct{ Err string }{Err: msg}
	w.WriteHeader(status)
	if err := r.RenderPartial(w, "error", "error", view); err != nil {
		slog.Error("failed to render error page", "msg", msg, "err", err)
	}
}

// RenderPartial renders a partial in `templates/partials/`.
func (r *Renderer) RenderPartial(w io.Writer, name, define string, data any) error {
	tmpl, ok := r.partials[name]
	if !ok {
		return fmt.Errorf("partial %q not found", name)
	}

	return safeRender(w, tmpl, define, data)
}

// safeRender renders a template to a buffer, then write to `w`.
func safeRender(
	w io.Writer,
	tmpl *template.Template,
	name string,
	data any,
) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		return fmt.Errorf("execute %s: %w", name, err)
	}

	_, err := buf.WriteTo(w)
	return err
}
