package nativeui

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSmoothDecorationReusesOnlyMatchingPixels(t *testing.T) {
	var decoration smoothDecoration
	fill, edge := ui.Hex("#263142"), ui.RGBA(201, 211, 225, .7)
	var offset float32
	// Both controls share a background, but only the second uses the retained
	// fill. Their separation is an integer number of pixels at every test DPI.
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.Hex("#EDF1F5")).Draw(func(p *ui.Painter, _ ui.Rect) {
			r := ui.Rect{X: 4.25 + offset, Y: 5.5, W: 75.75, H: 28}
			paintSmoothSurface(p, r, 14, fill, edge, 1)
			r.X += 100
			decoration.paint(p, r, 14, fill, edge, 1)
		})
	}, 200, 42)
	var previous *ui.Bitmap
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			tt.SetScale(scale)
			check := func() {
				t.Helper()
				tt.Frame()
				tt.Frame()
				if decoration.bitmap == nil || decoration.bitmap == previous {
					t.Fatal("changed scale or appearance did not produce a new cached surface")
				}
				previous = decoration.bitmap
				offset += 2 // change placement, not texture dimensions
				tt.Frame()
				if decoration.bitmap != previous {
					t.Fatal("translation rebuilt the button decoration")
				}
				img := tt.Image()
				shift := int(100 * scale)
				for y := 0; y < img.Bounds().Dy(); y++ {
					for x := 0; x < shift; x++ {
						a, b := img.RGBAAt(x, y), img.RGBAAt(x+shift, y)
						for _, pair := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}, {a.A, b.A}} {
							// Compositing via an 8-bit intermediate may round a channel twice.
							if math.Abs(float64(pair[0])-float64(pair[1])) > 2 {
								t.Fatalf("cache changed pixels at (%d,%d): direct=%v retained=%v", x, y, a, b)
							}
						}
					}
				}
			}
			check()
			fill, edge = edge, fill // includes a translucent fill in each run
			check()
		})
	}
}

func TestSmoothDecorationSkipsUnstableClippedAndLargeSurfaces(t *testing.T) {
	var decoration smoothDecoration
	r := ui.Rect{X: 4, Y: 4, W: 64, H: 28}
	fill := ui.Hex("#263142")
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, _ ui.Rect) {
			decoration.paint(p, r, 14, fill, ui.Transparent, 0)
		})
	}, 100, 40)
	tt.Frame()
	tt.Frame()
	warm := decoration.bitmap
	if warm == nil {
		t.Fatal("stable button never reused its pixels")
	}
	for _, tint := range []string{"#354659", "#4c5668", "#5d6979"} {
		fill = ui.Hex(tint)
		tt.Frame()
		if decoration.bitmap != warm {
			t.Fatal("a changing hover color allocated a new bitmap")
		}
	}
	fill = ui.Hex("#263142")
	tt.Frame()
	if decoration.bitmap != warm {
		t.Fatal("returning to the resting color discarded its stable bitmap")
	}
	for _, rect := range []ui.Rect{{X: 200, W: 64, H: 28}, {W: 260, H: 150}} {
		r, decoration = rect, smoothDecoration{}
		tt.Frame()
		tt.Frame()
		if decoration.bitmap != nil {
			t.Fatalf("allocated pixels for a clipped or oversize surface: %+v", rect)
		}
	}
}
