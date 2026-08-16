package palette

import "testing"

var allPalettes = []string{Classic, Fire, Ocean}

func TestColor_InSetIsAlwaysBlack(t *testing.T) {
	const maxIterations = 500

	want := RGBA{R: 0, G: 0, B: 0, A: 255}

	for _, name := range allPalettes {
		t.Run(name, func(t *testing.T) {
			got, err := Color(name, maxIterations, maxIterations)
			if err != nil {
				t.Fatalf("Color(%q, %d, %d) retornou erro: %v", name, maxIterations, maxIterations, err)
			}
			if got != want {
				t.Errorf("Color(%q, %d, %d) = %+v, want %+v", name, maxIterations, maxIterations, got, want)
			}
		})
	}
}

func TestColor_PalettesAreVisiblyDistinct(t *testing.T) {
	const (
		iterations    = 250
		maxIterations = 500
	)

	colors := make(map[string]RGBA, len(allPalettes))

	for _, name := range allPalettes {
		got, err := Color(name, iterations, maxIterations)
		if err != nil {
			t.Fatalf("Color(%q, %d, %d) retornou erro: %v", name, iterations, maxIterations, err)
		}
		colors[name] = got
	}

	for i, first := range allPalettes {
		for _, second := range allPalettes[i+1:] {
			if colors[first] == colors[second] {
				t.Errorf("paletas %q e %q produziram a mesma cor %+v", first, second, colors[first])
			}
		}
	}
}

func TestColor_GradientEndpoints(t *testing.T) {
	const (
		maxIterations = 500
		tolerance     = 5
	)

	for _, name := range allPalettes {
		t.Run(name, func(t *testing.T) {
			stops := palettes[name]

			start, err := Color(name, 0, maxIterations)
			if err != nil {
				t.Fatalf("Color(%q, 0, %d) retornou erro: %v", name, maxIterations, err)
			}
			if start != stops[0].color {
				t.Errorf("Color(%q, 0, %d) = %+v, want %+v", name, maxIterations, start, stops[0].color)
			}

			end, err := Color(name, maxIterations-1, maxIterations)
			if err != nil {
				t.Fatalf("Color(%q, %d, %d) retornou erro: %v", name, maxIterations-1, maxIterations, err)
			}

			last := stops[len(stops)-1].color
			if !withinTolerance(end, last, tolerance) {
				t.Errorf("Color(%q, %d, %d) = %+v, want proximo de %+v", name, maxIterations-1, maxIterations, end, last)
			}
			if end == (RGBA{R: 0, G: 0, B: 0, A: 255}) && last != (RGBA{R: 0, G: 0, B: 0, A: 255}) {
				t.Errorf("Color(%q, %d, %d) aplicou o preto de dentro do conjunto fora dele", name, maxIterations-1, maxIterations)
			}
		})
	}
}

func TestColor_InterpolationIsMonotonicBetweenStops(t *testing.T) {
	const (
		iterations    = 100
		maxIterations = 1000
	)

	got, err := Color(Classic, iterations, maxIterations)
	if err != nil {
		t.Fatalf("Color(%q, %d, %d) retornou erro: %v", Classic, iterations, maxIterations, err)
	}

	from, to := classicStops[0].color, classicStops[1].color

	if got.R < from.R || got.R > to.R {
		t.Errorf("R = %d, want entre %d e %d", got.R, from.R, to.R)
	}
	if got.G < from.G || got.G > to.G {
		t.Errorf("G = %d, want entre %d e %d", got.G, from.G, to.G)
	}
	if got.B < from.B || got.B > to.B {
		t.Errorf("B = %d, want entre %d e %d", got.B, from.B, to.B)
	}
}

func TestColor_UnknownPaletteNameReturnsError(t *testing.T) {
	got, err := Color("not-a-real-palette", 10, 500)

	if err == nil {
		t.Fatal("Color com paleta desconhecida nao retornou erro")
	}
	if got != (RGBA{}) {
		t.Errorf("Color com paleta desconhecida = %+v, want %+v", got, RGBA{})
	}
}

func TestColor_MaxIterationsOfOne(t *testing.T) {
	for _, name := range allPalettes {
		t.Run(name, func(t *testing.T) {
			got, err := Color(name, 0, 1)
			if err != nil {
				t.Fatalf("Color(%q, 0, 1) retornou erro: %v", name, err)
			}

			want := palettes[name][0].color
			if got != want {
				t.Errorf("Color(%q, 0, 1) = %+v, want %+v", name, got, want)
			}
		})
	}
}

func withinTolerance(got, want RGBA, tolerance int) bool {
	return diff(got.R, want.R) <= tolerance &&
		diff(got.G, want.G) <= tolerance &&
		diff(got.B, want.B) <= tolerance &&
		got.A == want.A
}

func diff(a, b uint8) int {
	if a > b {
		return int(a) - int(b)
	}
	return int(b) - int(a)
}
