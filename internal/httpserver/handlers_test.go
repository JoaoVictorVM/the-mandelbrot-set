package httpserver

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func validRenderBody(overrides map[string]any) string {
	body := map[string]any{
		"centerX":    -0.5,
		"centerY":    0.0,
		"zoom":       1.0,
		"width":      200,
		"height":     150,
		"iterations": 100,
		"palette":    "classic",
	}
	for key, value := range overrides {
		body[key] = value
	}

	encoded, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}

	return string(encoded)
}

func postRender(router http.Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/render", strings.NewReader(body)))

	return rec
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("corpo de erro invalido (%q): %v", rec.Body.String(), err)
	}

	return body.Error
}

func TestHandleRender_ValidRequestReturnsOctetStream(t *testing.T) {
	rec := postRender(newRouter(New(":0")), validRenderBody(nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (corpo: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/octet-stream" {
		t.Errorf("Content-Type = %q, want application/octet-stream", got)
	}
	if want := 200 * 150 * 4; rec.Body.Len() != want {
		t.Errorf("tamanho do corpo = %d, want %d", rec.Body.Len(), want)
	}
	if got := rec.Header().Get("X-Render-Time-Ms"); got == "" {
		t.Error("X-Render-Time-Ms ausente")
	}
	if got := rec.Header().Get("X-Resolution"); got != "200x150" {
		t.Errorf("X-Resolution = %q, want 200x150", got)
	}
}

func TestHandleRender_InvalidWidthReturns400(t *testing.T) {
	router := newRouter(New(":0"))

	for _, width := range []int{99, 3841} {
		rec := postRender(router, validRenderBody(map[string]any{"width": width}))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("width %d: status = %d, want %d", width, rec.Code, http.StatusBadRequest)
		}
		if message := decodeError(t, rec); !strings.Contains(message, "width") {
			t.Errorf("width %d: mensagem = %q, want citando o campo width", width, message)
		}
	}
}

func TestHandleRender_InvalidHeightReturns400(t *testing.T) {
	router := newRouter(New(":0"))

	for _, height := range []int{99, 2161} {
		rec := postRender(router, validRenderBody(map[string]any{"height": height}))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("height %d: status = %d, want %d", height, rec.Code, http.StatusBadRequest)
		}
		if message := decodeError(t, rec); !strings.Contains(message, "height") {
			t.Errorf("height %d: mensagem = %q, want citando o campo height", height, message)
		}
	}
}

func TestHandleRender_InvalidIterationsReturns400(t *testing.T) {
	router := newRouter(New(":0"))

	for _, iterations := range []int{0, 10001} {
		rec := postRender(router, validRenderBody(map[string]any{"iterations": iterations}))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("iterations %d: status = %d, want %d", iterations, rec.Code, http.StatusBadRequest)
		}
		if message := decodeError(t, rec); !strings.Contains(message, "iterations") {
			t.Errorf("iterations %d: mensagem = %q, want citando o campo iterations", iterations, message)
		}
	}
}

func TestHandleRender_InvalidZoomReturns400(t *testing.T) {
	router := newRouter(New(":0"))

	for _, zoom := range []float64{0.5, 1e13} {
		rec := postRender(router, validRenderBody(map[string]any{"zoom": zoom}))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("zoom %v: status = %d, want %d", zoom, rec.Code, http.StatusBadRequest)
		}
		if message := decodeError(t, rec); !strings.Contains(message, "zoom") {
			t.Errorf("zoom %v: mensagem = %q, want citando o campo zoom", zoom, message)
		}
	}
}

func TestHandleRender_UnknownPaletteReturns400(t *testing.T) {
	rec := postRender(newRouter(New(":0")), validRenderBody(map[string]any{"palette": "rainbow"}))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if message := decodeError(t, rec); !strings.Contains(message, "palette") {
		t.Errorf("mensagem = %q, want citando o campo palette", message)
	}
}

func TestHandleRender_MalformedJSONReturns400(t *testing.T) {
	rec := postRender(newRouter(New(":0")), "{nao e json")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if message := decodeError(t, rec); message != "invalid request body" {
		t.Errorf("mensagem = %q, want \"invalid request body\"", message)
	}
}

func TestHandleRender_NonFiniteValueReturns400(t *testing.T) {
	rec := postRender(newRouter(New(":0")), `{"centerX":-0.5,"centerY":0,"zoom":1,"width":200,"height":150,"iterations":100,"palette":"classic","extra":NaN}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func waitForActiveRender(t *testing.T, server *Server) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		server.mu.Lock()
		active := server.active != nil
		server.mu.Unlock()

		if active {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatal("nenhum render ficou ativo dentro do tempo esperado")
}

func TestHandleRender_SupersededRequestReturns499(t *testing.T) {
	server := New(":0")
	router := newRouter(server)

	slow := validRenderBody(map[string]any{"width": 1200, "height": 1200, "iterations": 10000})

	var (
		wg    sync.WaitGroup
		first *httptest.ResponseRecorder
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		first = postRender(router, slow)
	}()

	waitForActiveRender(t, server)

	second := postRender(router, validRenderBody(nil))
	wg.Wait()

	if first.Code != statusClientClosedRequest {
		t.Errorf("primeira requisicao: status = %d, want %d", first.Code, statusClientClosedRequest)
	}
	if first.Body.Len() != 0 {
		t.Errorf("primeira requisicao: corpo com %d bytes, want vazio", first.Body.Len())
	}
	if second.Code != http.StatusOK {
		t.Errorf("segunda requisicao: status = %d, want %d", second.Code, http.StatusOK)
	}
}

func TestHandleRender_SubsequentRequestSucceedsAfterSupersede(t *testing.T) {
	server := New(":0")
	router := newRouter(server)

	slow := validRenderBody(map[string]any{"width": 1200, "height": 1200, "iterations": 10000})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		postRender(router, slow)
	}()

	waitForActiveRender(t, server)
	postRender(router, validRenderBody(nil))
	wg.Wait()

	rec := postRender(router, validRenderBody(nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if want := 200 * 150 * 4; rec.Body.Len() != want {
		t.Errorf("tamanho do corpo = %d, want %d", rec.Body.Len(), want)
	}

	server.mu.Lock()
	active := server.active
	server.mu.Unlock()

	if active != nil {
		t.Error("slot de render continuou ocupado apos a requisicao terminar")
	}
}

func TestRenderRequest_ValidateRejectsNonFiniteValues(t *testing.T) {
	base := renderRequest{CenterX: -0.5, CenterY: 0, Zoom: 1, Width: 200, Height: 150, Iterations: 100, Palette: "classic"}

	tests := []struct {
		name  string
		build func(renderRequest) renderRequest
		field string
	}{
		{name: "centerX NaN", build: func(r renderRequest) renderRequest { r.CenterX = math.NaN(); return r }, field: "centerX"},
		{name: "centerY infinito", build: func(r renderRequest) renderRequest { r.CenterY = math.Inf(1); return r }, field: "centerY"},
		{name: "zoom NaN", build: func(r renderRequest) renderRequest { r.Zoom = math.NaN(); return r }, field: "zoom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.build(base).validate()

			if err == nil {
				t.Fatal("validate aceitou valor nao finito")
			}
			if !strings.Contains(err.Error(), tt.field) {
				t.Errorf("mensagem = %q, want citando o campo %s", err.Error(), tt.field)
			}
		})
	}
}
