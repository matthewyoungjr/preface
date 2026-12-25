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
			serveBookFile(w, r, path)
		}
	})
	return mux
}

// serveBookFile adds a policy, because an SVG image is a document of its own.
func serveBookFile(w http.ResponseWriter, r *http.Request, path string) {
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, path)
}
