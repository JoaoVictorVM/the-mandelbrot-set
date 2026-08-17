package renderer

import (
	"context"
	"runtime"
	"sync"
	"time"

	"mandelbrot/internal/mandelbrot"
	"mandelbrot/internal/palette"
)

const bytesPerPixel = 4

func Render(ctx context.Context, params RenderParams) (RenderResult, error) {
	if _, err := palette.Color(params.Palette, 0, 1); err != nil {
		return RenderResult{}, err
	}

	workers := params.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}

	start := time.Now()
	pixels := make([]byte, params.Width*params.Height*bytesPerPixel)

	rows := make(chan int, params.Height)
	for y := 0; y < params.Height; y++ {
		rows <- y
	}
	close(rows)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				renderRow(params, pixels, y)
			}
		}()
	}
	wg.Wait()

	return RenderResult{Pixels: pixels, Duration: time.Since(start)}, nil
}

func renderRow(params RenderParams, pixels []byte, y int) {
	offset := y * params.Width * bytesPerPixel

	for x := 0; x < params.Width; x++ {
		cReal, cImag := params.Viewport.PixelToComplex(x, y, params.Width, params.Height)
		iterations := mandelbrot.Iterate(cReal, cImag, params.MaxIterations)

		// O nome da paleta ja foi validado antes dos workers subirem, entao o erro aqui e impossivel.
		color, _ := palette.Color(params.Palette, iterations, params.MaxIterations)

		pixels[offset] = color.R
		pixels[offset+1] = color.G
		pixels[offset+2] = color.B
		pixels[offset+3] = color.A

		offset += bytesPerPixel
	}
}
