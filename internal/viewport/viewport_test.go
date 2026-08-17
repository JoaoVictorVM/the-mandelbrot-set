package viewport

import (
	"math"
	"testing"
)

const tolerance = 1e-9

func TestPixelToComplex_CenterPixelMapsToCenter(t *testing.T) {
	v := Viewport{CenterX: -0.5, CenterY: 0.25, Zoom: 1}

	gotReal, gotImag := v.PixelToComplex(400, 300, 800, 600)

	if math.Abs(gotReal-v.CenterX) > tolerance {
		t.Errorf("parte real = %v, want %v", gotReal, v.CenterX)
	}
	if math.Abs(gotImag-v.CenterY) > tolerance {
		t.Errorf("parte imaginaria = %v, want %v", gotImag, v.CenterY)
	}
}

func TestPixelToComplex_ZoomNarrowsSpan(t *testing.T) {
	const (
		width  = 800
		height = 600
	)

	base := Viewport{CenterX: -0.5, CenterY: 0, Zoom: 1}
	zoomed := Viewport{CenterX: -0.5, CenterY: 0, Zoom: 2}

	baseLeft, _ := base.PixelToComplex(100, 300, width, height)
	baseRight, _ := base.PixelToComplex(700, 300, width, height)
	zoomedLeft, _ := zoomed.PixelToComplex(100, 300, width, height)
	zoomedRight, _ := zoomed.PixelToComplex(700, 300, width, height)

	baseDistance := baseRight - baseLeft
	zoomedDistance := zoomedRight - zoomedLeft

	if math.Abs(zoomedDistance-baseDistance/2) > tolerance {
		t.Errorf("distancia com zoom 2 = %v, want %v (metade de %v)", zoomedDistance, baseDistance/2, baseDistance)
	}
}

func TestPixelToComplex_AspectRatioPreservesSquareness(t *testing.T) {
	const (
		width  = 1920
		height = 1080
	)

	v := Viewport{CenterX: -0.5, CenterY: 0, Zoom: 1}

	realSpan, imagSpan := v.Spans(width, height)

	gotRatio := realSpan / imagSpan
	wantRatio := float64(width) / float64(height)

	if math.Abs(gotRatio-wantRatio) > tolerance {
		t.Errorf("razao dos spans = %v, want %v", gotRatio, wantRatio)
	}
}

func TestPixelToComplex_DegenerateInputsDoNotDivideByZero(t *testing.T) {
	zeroZoom := Viewport{CenterX: -0.5, CenterY: 0, Zoom: 0}

	realSpan, imagSpan := zeroZoom.Spans(800, 600)
	if realSpan != baseSpan {
		t.Errorf("span real com zoom 0 = %v, want %v", realSpan, baseSpan)
	}
	if imagSpan <= 0 {
		t.Errorf("span imaginario com zoom 0 = %v, want maior que zero", imagSpan)
	}

	v := Viewport{CenterX: -0.5, CenterY: 0.1, Zoom: 1}

	if realSpan, imagSpan := v.Spans(0, 0); realSpan != imagSpan {
		t.Errorf("spans com dimensoes zeradas = (%v, %v), want iguais", realSpan, imagSpan)
	}

	gotReal, gotImag := v.PixelToComplex(10, 10, 0, 0)
	if gotReal != v.CenterX || gotImag != v.CenterY {
		t.Errorf("PixelToComplex com dimensoes zeradas = (%v, %v), want (%v, %v)", gotReal, gotImag, v.CenterX, v.CenterY)
	}
}

func TestPixelToComplex_CornersRespectSpan(t *testing.T) {
	const (
		width  = 800
		height = 600
		zoom   = 2.0
	)

	v := Viewport{CenterX: -0.5, CenterY: 0.1, Zoom: zoom}
	realSpan, imagSpan := v.Spans(width, height)

	tests := []struct {
		name     string
		px, py   int
		wantReal float64
		wantImag float64
	}{
		{name: "superior esquerdo", px: 0, py: 0, wantReal: v.CenterX - realSpan/2, wantImag: v.CenterY - imagSpan/2},
		{name: "superior direito", px: width, py: 0, wantReal: v.CenterX + realSpan/2, wantImag: v.CenterY - imagSpan/2},
		{name: "inferior esquerdo", px: 0, py: height, wantReal: v.CenterX - realSpan/2, wantImag: v.CenterY + imagSpan/2},
		{name: "inferior direito", px: width, py: height, wantReal: v.CenterX + realSpan/2, wantImag: v.CenterY + imagSpan/2},
	}

	if math.Abs(realSpan-baseSpan/zoom) > tolerance {
		t.Fatalf("span real = %v, want %v", realSpan, baseSpan/zoom)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotReal, gotImag := v.PixelToComplex(tt.px, tt.py, width, height)

			if math.Abs(gotReal-tt.wantReal) > tolerance {
				t.Errorf("parte real = %v, want %v", gotReal, tt.wantReal)
			}
			if math.Abs(gotImag-tt.wantImag) > tolerance {
				t.Errorf("parte imaginaria = %v, want %v", gotImag, tt.wantImag)
			}
		})
	}
}
