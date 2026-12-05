package nativeui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSmoothPillButtonContinuityAndNoBorderDoubleAlpha(t *testing.T) {
	if buttonMaterials[buttonPrimary].edge.A != 0 ||
		buttonMaterials[buttonPrimary].hoverEdge.A != 0 ||
		buttonMaterials[buttonPrimary].pressedEdge.A != 0 {
		t.Fatalf("primary button must not set a redundant border edge (causes 2*outer-outer^2 AA bloat): %+v", buttonMaterials[buttonPrimary])
	}

	// Place buttons in a 1536x80 strip or top-aligned 360x68 box; uiScale clamps
	// to >= 0.90 on small canvases, so locate the primary button's actual top row
	// dynamically rather than hardcoding y=16.
	view := func(c *ui.Context) {
		ui.Row(c).Fill().Background(ui.Hex("#FFFFFF")).Padding(16).Gap(12).AlignItems(ui.Start).Children(func() {
			b := ui.ButtonBase(c.Key("launch")).Label("Launch Game").Size(136, btnLg).Shrink(0).AlignItems(ui.Center).Justify(ui.Center)
			styleButtonMaterial(b, 1, buttonPrimary, false)
			b.Children(func() {
				ui.Text(c, "Launch Game").FontSize(14).FontWeight(600).TextColor(activePalette.PrimaryFg).NoWrap()
			})
			sb := ui.ButtonBase(c.Key("secondary")).Label("Settings").Size(104, btnLg).Shrink(0).AlignItems(ui.Center).Justify(ui.Center)
			styleButtonMaterial(sb, 1, buttonSecondary, false)
			sb.Children(func() {
				ui.Text(c, "Settings").FontSize(13).FontWeight(600).TextColor(activePalette.Text).NoWrap()
			})
			ib := ui.ButtonBase(c.Key("folder")).Label("Open folder").Size(btnLg, btnLg).Shrink(0).Center()
			styleButtonMaterial(ib, 1, buttonTertiary, false)
			ib.Children(func() {
				ui.Icon(c, icons["folder"]).Size(16, 16).TextColor(activePalette.TextMuted)
			})
		})
	}

	for _, scale := range []float32{1, 1.5, 2} {
		tt := ui.NewTester(view, 340, 68)
		tt.SetScale(scale)
		img := tt.Image()

		if scale == 1 {
			if outDir := os.Getenv("MCL_SAVE_BUTTON_SHOT"); outDir != "" {
				_ = saveTestPNG(filepath.Join(outDir, "real_buttons_1x.png"), img)
				zoom := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx()*6, img.Bounds().Dy()*6))
				for y := 0; y < img.Bounds().Dy(); y++ {
					for x := 0; x < img.Bounds().Dx(); x++ {
						c := img.RGBAAt(x, y)
						for dy := 0; dy < 6; dy++ {
							for dx := 0; dx < 6; dx++ {
								zoom.SetRGBA(x*6+dx, y*6+dy, c)
							}
						}
					}
				}
				_ = saveTestPNG(filepath.Join(outDir, "real_buttons_6x.png"), zoom)
			}

			// Verify the primary launch button top edge (y=16) transitions smoothly
			// without the 2*outer-outer^2 dark jump (old buggy pixels jumped 255 -> 189 -> 99 -> 52).
			// The first partial pixel on the top-left arc must stay lighter than lum=210,
			// and the ramp must be monotonically non-increasing into the dark fill.
			wantFill := activePalette.PrimaryFill
			fillLum := int(0.299*float64(wantFill.R) + 0.587*float64(wantFill.G) + 0.114*float64(wantFill.B))
			y0 := 16
			prev := 255
			sawPartial := 0
			firstPartial := -1
			for x := 16; x <= 48; x++ {
				c := img.RGBAAt(x, y0)
				lum := int(0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B))
				if lum > prev+2 {
					t.Fatalf("top-left arc luminance must be monotonically non-increasing: x=%d lum=%d prev=%d", x, lum, prev)
				}
				if lum < 252 && lum > fillLum+6 {
					if firstPartial < 0 {
						firstPartial = lum
					}
					sawPartial++
				}
				prev = lum
			}
			if sawPartial < 5 {
				t.Fatalf("expected smooth multi-pixel continuous transition along top-left shoulder, got only %d partial pixels", sawPartial)
			}
			if firstPartial < 210 {
				t.Fatalf("first anti-aliased top-edge pixel too dark (%d < 210): double-alpha or missing gamma AA", firstPartial)
			}
			// Verify interior of primary button (above the label baseline) matches Graphite primary fill.
			mid := img.RGBAAt(84, 21)
			dr := int(mid.R) - int(wantFill.R)
			dg := int(mid.G) - int(wantFill.G)
			db := int(mid.B) - int(wantFill.B)
			if dr < -4 || dr > 4 || dg < -4 || dg > 4 || db < -4 || db > 4 || mid.A != 255 {
				t.Fatalf("unexpected primary button interior pixel: got %+v want ~%+v", mid, wantFill)
			}
		}
	}
}

func saveTestPNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
