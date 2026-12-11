package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static/*
var staticAssets embed.FS

func staticHandler() http.Handler {
	sub, _ := fs.Sub(staticAssets, "static")
	return http.StripPrefix("/static/", http.FileServer(http.FS(sub)))
}