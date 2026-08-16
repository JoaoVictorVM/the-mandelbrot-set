package mandelbrot

import "testing"

var benchResult int

func BenchmarkIterate(b *testing.B) {
	const maxIterations = 1000

	var result int
	for i := 0; i < b.N; i++ {
		result = Iterate(-0.75, 0.01, maxIterations)
	}

	benchResult = result
}
