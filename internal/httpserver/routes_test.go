package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlePage_ReturnsOK(t *testing.T) {
	rec := httptest.NewRecorder()
	newRouter(New(":0")).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	if rec.Body.Len() == 0 {
		t.Error("body is empty")
	}
}

func TestStaticAssets_NoNotFound(t *testing.T) {
	router := newRouter(New(":0"))

	for _, path := range []string{"/static/css/style.css", "/static/js/app.js"} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, rec.Code, http.StatusOK)
		}
	}
}

func TestUnknownRoute_ReturnsNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	newRouter(New(":0")).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
