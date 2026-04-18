package web

import (
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// PlaceholderPageData is the shared view model for baseline shell screens.
type PlaceholderPageData struct {
	Title   string
	Heading string
	Message string
}

// Renderer renders shared HTML templates for the server-rendered UI shell.
type Renderer struct {
	templates *template.Template
}

// NewRenderer parses the repository templates directory.
func NewRenderer() (*Renderer, error) {
	return newRendererFromFS(os.DirFS("web/templates"))
}

func newRendererFromFS(templateFS fs.FS) (*Renderer, error) {
	paths := make([]string, 0)
	if err := fs.WalkDir(templateFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".html" {
			paths = append(paths, path)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	tmpl, err := template.ParseFS(templateFS, paths...)
	if err != nil {
		return nil, err
	}

	return &Renderer{templates: tmpl}, nil
}

// Render writes a named template with the provided HTTP status.
func (r *Renderer) Render(w http.ResponseWriter, statusCode int, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	return r.templates.ExecuteTemplate(w, name, data)
}
