package view

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
)

type Params struct {
	Root string
	Addr string
}

type Server interface {
	Handler() http.Handler
}

type server struct {
	params Params
	tmpl   *template.Template
	css    []byte
}

var _ Server = (*server)(nil)

func New(p Params) (Server, error) {
	info, err := os.Stat(p.Root)
	if err != nil {
		return nil, fmt.Errorf("view root: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("view root %q is not a directory", p.Root)
	}

	tmpl, err := template.ParseFS(assetFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("view templates: %w", err)
	}

	css, err := assetFS.ReadFile("assets/app.css")
	if err != nil {
		return nil, fmt.Errorf("view css: %w", err)
	}

	return &server{params: p, tmpl: tmpl, css: css}, nil
}

func (s *server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /search", s.search)
	mux.HandleFunc("GET /edit", s.editGet)
	mux.HandleFunc("POST /edit", s.editPost)
	mux.HandleFunc("GET /static/app.css", s.static)

	return mux
}
