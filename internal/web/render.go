package web

import (
	"html/template"
	"io/fs"
	"net/http"
	"path/filepath"

	webassets "github.com/Nidnepel/aid-accounting-system/web"
)

// PlaceholderPageData is the shared view model for baseline shell screens.
type PlaceholderPageData struct {
	Title                string
	Heading              string
	Message              string
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

// LoginPageData is the shared view model for the login form.
type LoginPageData struct {
	Title                string
	Heading              string
	Error                string
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

// WorkspaceNavItem is a role-aware navigation link in a workspace shell.
type WorkspaceNavItem struct {
	Label string
	Href  string
}

// WorkspacePageData is the shared view model for role-specific landing screens.
type WorkspacePageData struct {
	Title                string
	Heading              string
	Intro                string
	Nav                  []WorkspaceNavItem
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

// Renderer renders shared HTML templates for the server-rendered UI shell.
type Renderer struct {
	templates *template.Template
}

// NewRenderer parses the repository templates directory.
func NewRenderer() (*Renderer, error) {
	templateFS, err := fs.Sub(webassets.Files, "templates")
	if err != nil {
		return nil, err
	}

	return newRendererFromFS(templateFS)
}

func newRendererFromFS(templateFS fs.FS) (*Renderer, error) {
	paths := make([]string, 0)
	funcMap := template.FuncMap{
		"add1": func(value int) int {
			return value + 1
		},
	}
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

	tmpl, err := template.New("root").Funcs(funcMap).ParseFS(templateFS, paths...)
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
