package cyoa

import (
	"net/http"
	"strings"
)

func DefaultPathFn(r *http.Request) string {
	path := strings.TrimSpace(r.URL.Path)

	if path == "" || path == "/" {
		return "intro"
	}

	return strings.TrimPrefix(path, "/story/")
}
