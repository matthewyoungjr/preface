package app

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/matthewyoungjr/preface/internal/library"
	"github.com/matthewyoungjr/preface/internal/store"
)

func TestAssets(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(t.Context(), filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	l, err := library.New(t.Context(), s, dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	results, err := l.ImportBooks(t.Context(), []string{"../../testdata/books/small.epub", "../../testdata/books/small.pdf"}, func(library.ImportProgress) {})
	if err != nil {
		t.Fatal(err)
	}
	frontend := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	assets := Assets(l, frontend)

	tests := []struct {
		path string
		want int
		kind string
	}{
		{"/books/" + results[0].BookID + "/cover", http.StatusOK, "image/svg+xml"},
		{"/books/unknown/cover", http.StatusNotFound, ""},
		{"/books/..%2F..%2Flibrary.db/cover", http.StatusNotFound, ""},
		{"/books/" + results[0].BookID + "/images/0001.svg", http.StatusOK, "image/svg+xml"},
		{"/books/" + results[0].BookID + "/images/none.svg", http.StatusNotFound, ""},
		{"/books/" + results[0].BookID + "/images/..%2Foriginal.epub", http.StatusBadRequest, ""},
		{"/books/" + results[1].BookID + "/pages/5?width=100", http.StatusOK, "image/png"},
		{"/books/" + results[1].BookID + "/pages/6?width=100", http.StatusNotFound, ""},
		{"/books/" + results[1].BookID + "/pages/0?width=100", http.StatusNotFound, ""},
		{"/books/" + results[1].BookID + "/pages/1", http.StatusBadRequest, ""},
		{"/books/" + results[1].BookID + "/pages/one?width=100", http.StatusBadRequest, ""},
		{"/books/" + results[0].BookID + "/pages/1?width=100", http.StatusNotFound, ""},
		{"/index.html", http.StatusTeapot, ""},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			assets.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != test.want {
				t.Errorf("got %d, want %d", response.Code, test.want)
			}
			if test.want == http.StatusOK && response.Header().Get("Content-Type") != test.kind {
				t.Errorf("type = %q", response.Header().Get("Content-Type"))
			}
		})
	}
}
