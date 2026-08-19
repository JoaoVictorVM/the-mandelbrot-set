package renderer

import (
	"time"

	"mandelbrot/internal/viewport"
)

type RenderParams struct {
	Viewport      viewport.Viewport
	Width         int
	Height        int
	MaxIterations int
	Palette       string
	Workers       int
}

// Pixels e sempre nil quando Cancelled e true ou quando Render retorna erro,
// para que um buffer parcial nunca chegue ao chamador.
type RenderResult struct {
	Pixels    []byte
	Duration  time.Duration
	Cancelled bool
}
