// SPDX-License-Identifier: GPL-3.0-or-later

// Package page is the thin web page round the Underslop: a canvas, the keys and
// mouse, the pause screen, and the engine built to WebAssembly. Everything is
// inside the program, and the page asks nothing of the outside world.
package page

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web
var files embed.FS

// Handler serves the page and its files.
func Handler() http.Handler {
	web, err := fs.Sub(files, "web")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.HandleFunc("GET /underslop.wasm", func(w http.ResponseWriter, r *http.Request) {
		// Kept packed small. Every browser that runs WebAssembly unpacks it.
		w.Header().Set("Content-Type", "application/wasm")
		w.Header().Set("Content-Encoding", "gzip")
		http.ServeFileFS(w, r, web, "underslop.wasm.gz")
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; img-src 'self' data:")
		mux.ServeHTTP(w, r)
	})
}
