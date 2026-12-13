package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed static/*
var staticAssets embed.FS

var allowedStaticFiles = map[string]struct{}{
	"tokens.css": {},
	"dads.css":   {},
	"app.css":    {},
}

func staticHandler() http.Handler {
	sub, err := fs.Sub(staticAssets, "static")
	if err != nil {
		panic("static assets: " + err.Error())
	}
	files := http.StripPrefix("/static/", http.FileServer(http.FS(sub)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(r.URL.Path, "/static/")
		rel = path.Clean(rel)
		if rel == "." || strings.Contains(rel, "/") {
			http.NotFound(w, r)
			return
		}
		if _, ok := allowedStaticFiles[rel]; !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		files.ServeHTTP(w, r)
	})
}