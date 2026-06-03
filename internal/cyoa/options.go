package cyoa

import (
	"net/http"
	"text/template"
)

type HandlerOpts func(h *handler)

func WithTemplate(t *template.Template) HandlerOpts {
	return func(h *handler) {
		h.t = t
	}
}

func WithPathFn(fn func(r *http.Request) string) HandlerOpts {
	return func(h *handler) {
		h.pathFn = fn
	}
}
