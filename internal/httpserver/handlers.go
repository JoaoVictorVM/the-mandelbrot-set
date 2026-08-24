package httpserver

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"mandelbrot/internal/palette"
	"mandelbrot/internal/renderer"
	"mandelbrot/internal/viewport"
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

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("<h1>404 - page not found</h1>"))
}

// Convencao do nginx para "cliente fechou a requisicao"; ausente em net/http.
const statusClientClosedRequest = 499

const (
	minWidth      = 100
	maxWidth      = 3840
	minHeight     = 100
	maxHeight     = 2160
	minIterations = 1
	maxIterations = 10000
	minZoom       = 1
	maxZoom       = 1e12
)

type renderRequest struct {
	CenterX    float64 `json:"centerX"`
	CenterY    float64 `json:"centerY"`
	Zoom       float64 `json:"zoom"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	Iterations int     `json:"iterations"`
	Palette    string  `json:"palette"`
}

func (req renderRequest) validate() error {
	if !isFinite(req.CenterX) {
		return fmt.Errorf("centerX must be a finite number")
	}
	if !isFinite(req.CenterY) {
		return fmt.Errorf("centerY must be a finite number")
	}
	if !isFinite(req.Zoom) {
		return fmt.Errorf("zoom must be a finite number")
	}
	if req.Zoom < minZoom || req.Zoom > maxZoom {
		return fmt.Errorf("zoom must be between %g and %g", float64(minZoom), float64(maxZoom))
	}
	if req.Width < minWidth || req.Width > maxWidth {
		return fmt.Errorf("width must be between %d and %d", minWidth, maxWidth)
	}
	if req.Height < minHeight || req.Height > maxHeight {
		return fmt.Errorf("height must be between %d and %d", minHeight, maxHeight)
	}
	if req.Iterations < minIterations || req.Iterations > maxIterations {
		return fmt.Errorf("iterations must be between %d and %d", minIterations, maxIterations)
	}
	if req.Palette != palette.Classic && req.Palette != palette.Fire && req.Palette != palette.Ocean {
		return fmt.Errorf("palette must be one of %s, %s or %s", palette.Classic, palette.Fire, palette.Ocean)
	}

	return nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	var req renderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := req.validate(); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, release := s.supersedeActiveRender(r.Context())
	defer release()

	result, err := renderer.Render(ctx, renderer.RenderParams{
		Viewport:      viewport.Viewport{CenterX: req.CenterX, CenterY: req.CenterY, Zoom: req.Zoom},
		Width:         req.Width,
		Height:        req.Height,
		MaxIterations: req.Iterations,
		Palette:       req.Palette,
	})

	if result.Cancelled {
		w.WriteHeader(statusClientClosedRequest)
		return
	}

	if err != nil {
		log.Printf("render falhou (centro %v,%v zoom %v %dx%d): %v", req.CenterX, req.CenterY, req.Zoom, req.Width, req.Height, err)
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Render-Time-Ms", strconv.FormatInt(result.Duration.Milliseconds(), 10))
	w.Header().Set("X-Resolution", fmt.Sprintf("%dx%d", req.Width, req.Height))
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(result.Pixels); err != nil {
		log.Printf("escrita do buffer falhou: %v", err)
	}
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
