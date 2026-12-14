// Package web menanam panel admin (HTML/CSS/JS statis) ke dalam biner server.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed admin
var files embed.FS

// AdminHandler melayani panel di /admin/. CSP ketat: hanya skrip & gaya dari server sendiri.
func AdminHandler() http.Handler {
	sub, _ := fs.Sub(files, "admin")
	fileServer := http.StripPrefix("/admin/", http.FileServer(http.FS(sub)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("Cache-Control", "no-cache")
		fileServer.ServeHTTP(w, r)
	})
}
