package services

import (
	"image"
	"image/color"
	"testing"
)

func TestCentreCrop(t *testing.T) {
	img := NewTestImage(800, 600)

	result := centreCrop(convertToRGB(img), 240, 320)

	bounds := result.Bounds()
	if bounds.Dx() != 240 {
		t.Errorf("expected width 240, got %d", bounds.Dx())
	}
	if bounds.Dy() != 320 {
		t.Errorf("expected height 320, got %d", bounds.Dy())
	}
}

type testImage struct {
	width  int
	height int
}

func NewTestImage(w, h int) *testImage {
	return &testImage{width: w, height: h}
}

func (t *testImage) ColorModel() color.Model { return color.RGBAModel }
func (t *testImage) Bounds() image.Rectangle { return image.Rect(0, 0, t.width, t.height) }
func (t *testImage) At(x, y int) color.Color  { return color.RGBA{128, 128, 128, 255} }
