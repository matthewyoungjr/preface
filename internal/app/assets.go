package app

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/matthewyoungjr/preface/internal/library"
	"github.com/matthewyoungjr/preface/internal/store"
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
	mux.HandleFunc("GET /books/{id}/pages/{number}", func(w http.ResponseWriter, r *http.Request) {
		servePage(l, w, r)
	})
	return mux
}

// servePage sends the image of a printed page. The query "width" is in pixels.
func servePage(l *library.Library, w http.ResponseWriter, r *http.Request) {
	number, numberErr := strconv.Atoi(r.PathValue("number"))
	width, widthErr := strconv.Atoi(r.URL.Query().Get("width"))
	if numberErr != nil || widthErr != nil {
		http.Error(w, "page and width must be numbers", http.StatusBadRequest)
		return
	}
	image, err := l.PageImage(r.Context(), r.PathValue("id"), number, width)
	switch {
	case errors.Is(err, store.ErrNoPage):
		http.NotFound(w, r)
		return
	case err != nil:
		slog.Error("serve page", "error", err)
		http.Error(w, "page not available", http.StatusInternalServerError)
		return
	}
	protectBookFile(w)
	w.Header().Set("Content-Type", "image/png")
	if _, err := w.Write(image); err != nil {
		slog.Debug("send page", "error", err)
	}
}

// protectBookFile adds a policy, because an SVG image is a document of its own.
func protectBookFile(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
