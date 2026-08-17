package viewport

const baseSpan = 3.5

type Viewport struct {
	CenterX float64
	CenterY float64
	Zoom    float64
}

func (v Viewport) Spans(width, height int) (float64, float64) {
	zoom := v.Zoom
	if zoom <= 0 {
		zoom = 1
	}

	realSpan := baseSpan / zoom
	if width <= 0 || height <= 0 {
		return realSpan, realSpan
	}

	return realSpan, realSpan * float64(height) / float64(width)
}

func (v Viewport) PixelToComplex(px, py, width, height int) (float64, float64) {
	realSpan, imagSpan := v.Spans(width, height)
	if width <= 0 || height <= 0 {
		return v.CenterX, v.CenterY
	}

	cReal := v.CenterX + (float64(px)-float64(width)/2)*realSpan/float64(width)
	cImag := v.CenterY + (float64(py)-float64(height)/2)*imagSpan/float64(height)

	return cReal, cImag
}
