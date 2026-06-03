package cyoa

import (
	"log"
	"net/http"
	"text/template"
)

type handler struct {
	s      Story
	t      *template.Template
	pathFn func(r *http.Request) string
}

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := h.pathFn(r)

	chapter, ok := h.s[path]
	if !ok {
		http.Error(w, "Chapter not found", http.StatusNotFound)
		return
	}

	err := h.t.Execute(w, chapter)
	if err != nil {
		log.Printf("%v", err)
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func NewHandler(s Story, t *template.Template, opt ...HandlerOpts) http.Handler {
	h := handler{
		s:      s,
		t:      t,
		pathFn: DefaultPathFn,
	}

	for _, o := range opt {
		o(&h)
	}

	return h
}
