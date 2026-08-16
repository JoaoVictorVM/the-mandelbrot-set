package mandelbrot

const escapeRadiusSquared = 4.0

func Iterate(cReal, cImag float64, maxIterations int) int {
	var zReal, zImag float64

	for i := 1; i <= maxIterations; i++ {
		zReal, zImag = zReal*zReal-zImag*zImag+cReal, 2*zReal*zImag+cImag

		if zReal*zReal+zImag*zImag > escapeRadiusSquared {
			return i
		}
	}

	return maxIterations
}
