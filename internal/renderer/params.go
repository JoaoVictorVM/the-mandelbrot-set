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

type RenderResult struct {
	Pixels   []byte
	Duration time.Duration
}
