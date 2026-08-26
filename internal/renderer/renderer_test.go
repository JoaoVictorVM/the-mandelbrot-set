package renderer

import (
	"bytes"
	"context"
	"errors"
	"runtime"
	"testing"
	"time"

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
	// Carga maior que a granularidade do relogio do sistema: com o render padrao
	// o tempo medido pode arredondar para zero no Windows.
	params := defaultParams()
	params.Width = 400
	params.Height = 400
	params.MaxIterations = 1000

	result, err := Render(context.Background(), params)
	if err != nil {
		t.Fatalf("Render retornou erro: %v", err)
	}

	if result.Duration <= 0 {
		t.Errorf("Duration = %v, want maior que zero", result.Duration)
	}
}

func TestRender_AlreadyCancelledContextShortCircuits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := Render(ctx, defaultParams())

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("erro = %v, want context.Canceled", err)
	}
	if !result.Cancelled {
		t.Error("Cancelled = false, want true")
	}
	if result.Pixels != nil {
		t.Errorf("Pixels = %d bytes, want nil", len(result.Pixels))
	}
}

func TestRender_CancelledMidRenderStopsPromptly(t *testing.T) {
	params := defaultParams()
	params.Width = 800
	params.Height = 800
	params.MaxIterations = 5000

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	result, err := Render(ctx, params)
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("erro = %v, want context.Canceled", err)
	}
	if !result.Cancelled {
		t.Error("Cancelled = false, want true")
	}
	if result.Pixels != nil {
		t.Errorf("Pixels = %d bytes, want nil", len(result.Pixels))
	}
	if elapsed > time.Second {
		t.Errorf("render cancelado levou %v, want bem abaixo do render completo", elapsed)
	}
}

func TestRender_SubsequentRenderSucceedsAfterCancellation(t *testing.T) {
	cancelledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := Render(cancelledCtx, defaultParams()); err == nil {
		t.Fatal("render com contexto cancelado nao retornou erro")
	}

	params := defaultParams()

	result, err := Render(context.Background(), params)
	if err != nil {
		t.Fatalf("render seguinte retornou erro: %v", err)
	}
	if result.Cancelled {
		t.Error("Cancelled = true, want false")
	}
	if want := params.Width * params.Height * 4; len(result.Pixels) != want {
		t.Errorf("len(Pixels) = %d, want %d", len(result.Pixels), want)
	}
}

func TestRender_WorkerPanicIsRecoveredAsError(t *testing.T) {
	original := computeRow
	t.Cleanup(func() { computeRow = original })

	computeRow = func(params RenderParams, pixels []byte, y int) {
		if y == 0 {
			panic("falha injetada")
		}
		original(params, pixels, y)
	}

	result, err := Render(context.Background(), defaultParams())

	if err == nil {
		t.Fatal("panic no worker nao virou erro")
	}
	if result.Cancelled {
		t.Error("Cancelled = true, want false")
	}
	if result.Pixels != nil {
		t.Errorf("Pixels = %d bytes, want nil", len(result.Pixels))
	}
}

func TestRender_ConcurrentOutputIsDeterministic(t *testing.T) {
	params := defaultParams()
	params.Workers = runtime.NumCPU()

	first, err := Render(context.Background(), params)
	if err != nil {
		t.Fatalf("primeiro render retornou erro: %v", err)
	}

	for run := 2; run <= 3; run++ {
		result, err := Render(context.Background(), params)
		if err != nil {
			t.Fatalf("render %d retornou erro: %v", run, err)
		}

		if !bytes.Equal(first.Pixels, result.Pixels) {
			t.Errorf("render %d produziu buffer diferente do primeiro", run)
		}
	}
}
