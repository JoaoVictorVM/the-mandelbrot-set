package palette

import "math"

type colorStop struct {
	position float64
	color    RGBA
}

var (
	classicStops = []colorStop{
		{position: 0.00, color: RGBA{R: 0, G: 0, B: 20, A: 255}},
		{position: 0.35, color: RGBA{R: 30, G: 80, B: 160, A: 255}},
		{position: 0.70, color: RGBA{R: 180, G: 200, B: 230, A: 255}},
		{position: 1.00, color: RGBA{R: 255, G: 255, B: 255, A: 255}},
	}

	fireStops = []colorStop{
		{position: 0.00, color: RGBA{R: 0, G: 0, B: 0, A: 255}},
		{position: 0.33, color: RGBA{R: 180, G: 0, B: 0, A: 255}},
		{position: 0.66, color: RGBA{R: 255, G: 120, B: 0, A: 255}},
		{position: 1.00, color: RGBA{R: 255, G: 255, B: 0, A: 255}},
	}

	oceanStops = []colorStop{
		{position: 0.00, color: RGBA{R: 0, G: 10, B: 50, A: 255}},
		{position: 0.50, color: RGBA{R: 0, G: 180, B: 220, A: 255}},
		{position: 1.00, color: RGBA{R: 255, G: 255, B: 255, A: 255}},
	}

	palettes = map[string][]colorStop{
		Classic: classicStops,
		Fire:    fireStops,
		Ocean:   oceanStops,
	}
)

func interpolate(stops []colorStop, t float64) RGBA {
	t = math.Min(math.Max(t, 0), 1)

	for i := 1; i < len(stops); i++ {
		if t > stops[i].position {
			continue
		}

		from, to := stops[i-1], stops[i]
		span := to.position - from.position
		if span <= 0 {
			return to.color
		}

		return blend(from.color, to.color, (t-from.position)/span)
	}

	return stops[len(stops)-1].color
}

func blend(from, to RGBA, ratio float64) RGBA {
	return RGBA{
		R: blendComponent(from.R, to.R, ratio),
		G: blendComponent(from.G, to.G, ratio),
		B: blendComponent(from.B, to.B, ratio),
		A: 255,
	}
}

func blendComponent(from, to uint8, ratio float64) uint8 {
	return uint8(math.Round(float64(from) + (float64(to)-float64(from))*ratio))
}
