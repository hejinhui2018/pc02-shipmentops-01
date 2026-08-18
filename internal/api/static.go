package api

import (
	"net/http"
	"os"
	"path/filepath"
)

func fileServer(dist string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || len(r.URL.Path) >= 5 && r.URL.Path[:5] == "/api/" {
			http.NotFound(w, r)
			return
		}
		path := filepath.Join(dist, filepath.Clean(r.URL.Path))
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			path = filepath.Join(dist, "index.html")
		}
		http.ServeFile(w, r, path)
	})
}
