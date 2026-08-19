package renderer

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"mandelbrot/internal/mandelbrot"
	"mandelbrot/internal/palette"
)

const bytesPerPixel = 4

// Indirecao para que os testes possam injetar uma falha e exercitar o recover dos workers.
var computeRow = renderRow

func Render(ctx context.Context, params RenderParams) (RenderResult, error) {
	if err := ctx.Err(); err != nil {
		return RenderResult{Cancelled: true}, err
	}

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

	stopCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	panicCh := make(chan error, 1)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if recovered := recover(); recovered != nil {
					select {
					case panicCh <- fmt.Errorf("renderer: panic no worker: %v", recovered):
					default:
					}
					cancel()
				}
			}()

			for y := range rows {
				select {
				case <-stopCtx.Done():
					return
				default:
				}

				computeRow(params, pixels, y)
			}
		}()
	}
	wg.Wait()

	duration := time.Since(start)

	select {
	case err := <-panicCh:
		return RenderResult{Duration: duration}, err
	default:
	}

	if err := ctx.Err(); err != nil {
		return RenderResult{Duration: duration, Cancelled: true}, err
	}

	return RenderResult{Pixels: pixels, Duration: duration}, nil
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
