package app

import (
	"errors"
	"log/slog"
	"net/http"

	"bookreader/internal/library"
	"bookreader/internal/store"
)

// Assets serves book files by book id, and the frontend for every other address.
func Assets(l *library.Library, frontend http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", frontend)
	mux.HandleFunc("GET /books/{id}/cover", func(w http.ResponseWriter, r *http.Request) {
		path, err := l.CoverFile(r.Context(), r.PathValue("id"))
		switch {
		case errors.Is(err, store.ErrNoBook) || err == nil && path == "":
			http.NotFound(w, r)
		case err != nil:
			slog.Error("serve cover", "error", err)
			http.Error(w, "cover not available", http.StatusInternalServerError)
		default:
			protectBookFile(w)
			http.ServeFile(w, r, path)
		}
	})
	images := l.Images()
	mux.HandleFunc("GET /books/{id}/images/{name}", func(w http.ResponseWriter, r *http.Request) {
		protectBookFile(w)
		// The file system refuses a path with "..", so the parts are not checked here.
		http.ServeFileFS(w, r, images, r.PathValue("id")+"/images/"+r.PathValue("name"))
	})
	return mux
}

// protectBookFile adds a policy, because an SVG image is a document of its own.
func protectBookFile(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
