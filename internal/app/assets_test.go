package app

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"bookreader/internal/library"
	"bookreader/internal/store"
)

func TestAssets(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(t.Context(), filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	l, err := library.New(s, dir)
	if err != nil {
		t.Fatal(err)
	}
	results, err := l.ImportBooks(t.Context(), []string{"../../testdata/books/small.epub"}, func(library.ImportProgress) {})
	if err != nil {
		t.Fatal(err)
	}
	frontend := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	assets := Assets(l, frontend)

	tests := []struct {
		path string
		want int
	}{
		{"/books/" + results[0].BookID + "/cover", http.StatusOK},
		{"/books/unknown/cover", http.StatusNotFound},
		{"/books/..%2F..%2Flibrary.db/cover", http.StatusNotFound},
		{"/books/" + results[0].BookID + "/images/0001.svg", http.StatusOK},
		{"/books/" + results[0].BookID + "/images/none.svg", http.StatusNotFound},
		{"/books/" + results[0].BookID + "/images/..%2Foriginal.epub", http.StatusBadRequest},
		{"/index.html", http.StatusTeapot},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			assets.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != test.want {
				t.Errorf("got %d, want %d", response.Code, test.want)
			}
			if test.want == http.StatusOK && response.Header().Get("Content-Type") != "image/svg+xml" {
				t.Errorf("type = %q", response.Header().Get("Content-Type"))
			}
		})
	}
}
