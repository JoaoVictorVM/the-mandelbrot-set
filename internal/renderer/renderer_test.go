package renderer

import (
	"bytes"
	"context"
	"runtime"
	"testing"

	"mandelbrot/internal/palette"
	"mandelbrot/internal/viewport"
)

func defaultParams() RenderParams {
	return RenderParams{
		Viewport:      viewport.Viewport{CenterX: -0.5, CenterY: 0, Zoom: 1},
		Width:         120,
		Height:        80,
		MaxIterations: 200,
		Palette:       palette.Classic,
	}
}

func TestRender_ProducesCorrectBufferSize(t *testing.T) {
	params := defaultParams()

	result, err := Render(context.Background(), params)
	if err != nil {
		t.Fatalf("Render retornou erro: %v", err)
	}

	want := params.Width * params.Height * 4
	if len(result.Pixels) != want {
		t.Errorf("len(Pixels) = %d, want %d", len(result.Pixels), want)
	}
}

func TestRender_InvalidPaletteReturnsError(t *testing.T) {
	params := defaultParams()
	params.Palette = "not-a-real-palette"

	result, err := Render(context.Background(), params)

	if err == nil {
		t.Fatal("Render com paleta invalida nao retornou erro")
	}
	if result.Pixels != nil {
		t.Errorf("Pixels = %d bytes, want nil", len(result.Pixels))
	}
}

func TestRender_KnownPointColor(t *testing.T) {
	params := defaultParams()

	result, err := Render(context.Background(), params)
	if err != nil {
		t.Fatalf("Render retornou erro: %v", err)
	}

	centerX, centerY := params.Width/2, params.Height/2
	offset := (centerY*params.Width + centerX) * 4

	got := [4]byte{result.Pixels[offset], result.Pixels[offset+1], result.Pixels[offset+2], result.Pixels[offset+3]}
	want := [4]byte{0, 0, 0, 255}

	if got != want {
		t.Errorf("pixel central = %v, want %v (ponto pertence ao conjunto)", got, want)
	}
}

func TestRender_ConcurrentMatchesSequentialOutput(t *testing.T) {
	sequentialParams := defaultParams()
	sequentialParams.Workers = 1

	concurrentParams := defaultParams()
	concurrentParams.Workers = runtime.NumCPU()

	sequential, err := Render(context.Background(), sequentialParams)
	if err != nil {
		t.Fatalf("Render sequencial retornou erro: %v", err)
	}

	concurrent, err := Render(context.Background(), concurrentParams)
	if err != nil {
		t.Fatalf("Render concorrente retornou erro: %v", err)
	}

	if !bytes.Equal(sequential.Pixels, concurrent.Pixels) {
		t.Error("buffer concorrente difere do sequencial")
	}
}

func TestRender_DurationIsPositive(t *testing.T) {
	result, err := Render(context.Background(), defaultParams())
	if err != nil {
		t.Fatalf("Render retornou erro: %v", err)
	}

	if result.Duration <= 0 {
		t.Errorf("Duration = %v, want maior que zero", result.Duration)
	}
}
