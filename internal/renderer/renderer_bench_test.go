package renderer

import (
	"context"
	"runtime"
	"testing"

	"mandelbrot/internal/palette"
	"mandelbrot/internal/viewport"
)

func benchParams(workers, maxIterations int) RenderParams {
	return RenderParams{
		Viewport:      viewport.Viewport{CenterX: -0.5, CenterY: 0, Zoom: 1},
		Width:         1920,
		Height:        1080,
		MaxIterations: maxIterations,
		Palette:       palette.Classic,
		Workers:       workers,
	}
}

func BenchmarkRender(b *testing.B) {
	cases := []struct {
		name    string
		workers int
		maxIter int
	}{
		{name: "Sequential_500Iter", workers: 1, maxIter: 500},
		{name: "Concurrent_500Iter", workers: runtime.NumCPU(), maxIter: 500},
		{name: "Sequential_2000Iter", workers: 1, maxIter: 2000},
		{name: "Concurrent_2000Iter", workers: runtime.NumCPU(), maxIter: 2000},
	}

	for _, tc := range cases {
		params := benchParams(tc.workers, tc.maxIter)

		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if _, err := Render(context.Background(), params); err != nil {
					b.Fatalf("Render retornou erro: %v", err)
				}
			}
		})
	}
}
