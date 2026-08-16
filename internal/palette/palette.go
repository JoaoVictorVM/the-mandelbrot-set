package palette

import "fmt"

type RGBA struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

const (
	Classic = "classic"
	Fire    = "fire"
	Ocean   = "ocean"
)

var inSetColor = RGBA{R: 0, G: 0, B: 0, A: 255}

func Color(name string, iterations, maxIterations int) (RGBA, error) {
	stops, ok := palettes[name]
	if !ok {
		return RGBA{}, fmt.Errorf("palette: paleta desconhecida %q", name)
	}

	if iterations >= maxIterations {
		return inSetColor, nil
	}

	return interpolate(stops, float64(iterations)/float64(maxIterations)), nil
}
