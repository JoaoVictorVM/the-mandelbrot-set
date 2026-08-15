package httpserver

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"mandelbrot/web/templates"
)

const staticRelPath = "web/static"

// Sobe diretórios a partir do cwd para que os assets sejam encontrados tanto
// rodando da raiz (`go run ./cmd/server`) quanto de dentro do pacote (`go test ./...`).
func staticDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return staticRelPath
	}

	for {
		candidate := filepath.Join(dir, staticRelPath)
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return staticRelPath
		}
		dir = parent
	}
}

func handlePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := templates.Page().Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func handleRenderStub(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	_, _ = w.Write([]byte(`{"error":"not implemented"}`))
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("<h1>404 - page not found</h1>"))
}
