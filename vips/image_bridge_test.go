package vips

import (
	"image"
	"image/color"
	"testing"
)

func TestBridgeConvolveThresholdAffine(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			im.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 8), G: 40, B: 40, A: 255})
		}
	}
	ref, err := NewImageFromGoImage(im)
	if err != nil {
		t.Fatal(err)
	}
	defer ref.Close()
	if err := ref.Convolve([][]float64{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}}); err != nil {
		t.Fatal(err)
	}
	if err := ref.Threshold(20); err != nil {
		t.Fatal(err)
	}
	if err := ref.Affine([]float64{1, 0, 0, 1}, &Color{R: 0, G: 0, B: 0}); err != nil {
		t.Fatal(err)
	}
	if Concurrency() < 0 {
		t.Fatal(Concurrency())
	}
}
