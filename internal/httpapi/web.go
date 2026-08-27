package httpapi

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web/*
var files embed.FS

func webHandler() http.Handler { f, _ := fs.Sub(files, "web"); return http.FileServer(http.FS(f)) }
