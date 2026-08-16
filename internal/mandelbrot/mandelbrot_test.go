package mandelbrot

import "testing"

func TestIterate_OriginNeverEscapes(t *testing.T) {
	const maxIterations = 1000

	if got := Iterate(0, 0, maxIterations); got != maxIterations {
		t.Errorf("Iterate(0, 0, %d) = %d, want %d", maxIterations, got, maxIterations)
	}
}

func TestIterate_KnownEscapingPointEscapesEarly(t *testing.T) {
	const maxIterations = 1000

	got := Iterate(2, 0, maxIterations)

	if got < 1 || got >= 5 {
		t.Errorf("Iterate(2, 0, %d) = %d, want an escape within the first few iterations", maxIterations, got)
	}
}

func TestIterate_MaxIterationsAffectsBoundaryPoint(t *testing.T) {
	const (
		cReal            = -0.75
		cImag            = 0.01
		trueEscape       = 315
		belowEscapeLimit = 100
		aboveEscapeLimit = 1000
	)

	if got := Iterate(cReal, cImag, belowEscapeLimit); got != belowEscapeLimit {
		t.Errorf("Iterate(%v, %v, %d) = %d, want %d (capped at the limit)", cReal, cImag, belowEscapeLimit, got, belowEscapeLimit)
	}

	got := Iterate(cReal, cImag, aboveEscapeLimit)

	if got != trueEscape {
		t.Errorf("Iterate(%v, %v, %d) = %d, want %d", cReal, cImag, aboveEscapeLimit, got, trueEscape)
	}
	if got >= aboveEscapeLimit {
		t.Errorf("Iterate(%v, %v, %d) = %d, want a value below the limit", cReal, cImag, aboveEscapeLimit, got)
	}
}

func TestIterate_TableDrivenKnownPoints(t *testing.T) {
	const maxIterations = 500

	tests := []struct {
		name  string
		cReal float64
		cImag float64
		want  int
	}{
		{name: "origem pertence ao conjunto", cReal: 0, cImag: 0, want: maxIterations},
		{name: "bulbo de periodo 2 pertence ao conjunto", cReal: -1, cImag: 0, want: maxIterations},
		{name: "ponta esquerda pertence ao conjunto", cReal: -2, cImag: 0, want: maxIterations},
		{name: "ponto interno complexo pertence ao conjunto", cReal: -0.5, cImag: 0.5, want: maxIterations},
		{name: "c igual a 1 escapa rapido", cReal: 1, cImag: 0, want: 3},
		{name: "c igual a 2 escapa rapido", cReal: 2, cImag: 0, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Iterate(tt.cReal, tt.cImag, maxIterations); got != tt.want {
				t.Errorf("Iterate(%v, %v, %d) = %d, want %d", tt.cReal, tt.cImag, maxIterations, got, tt.want)
			}
		})
	}
}
