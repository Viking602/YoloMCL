package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Joining the retained draw list with a far-future deadline counts paint-only
// frames as well as view builds, without driving any ticks during the sample.
func countLoadingPaints(c *ui.Context, n *int) {
	ui.Box(c.Key("paint-probe")).Absolute().Size(1, 1).Draw(func(p *ui.Painter, _ ui.Rect) {
		*n++
		p.After(24 * time.Hour)
	})
}

func TestLoadingPaintVisibility(t *testing.T) {
	old := activePalette.ReduceMotion
	activePalette.ReduceMotion = false
	t.Cleanup(func() { activePalette.ReduceMotion = old })
	for _, kind := range []string{"spinner", "skeleton"} {
		t.Run(kind, func(t *testing.T) {
			paints, top, busy := 0, float32(3), true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Clip().Children(func() {
					countLoadingPaints(c, &paints)
					if !busy {
						return
					}
					ui.Box(c.Key("indicator")).Absolute().Top(top).Size(24, 24).Children(func() {
						if kind == "spinner" {
							statusSpinner(c, 24)
						} else {
							skeleton(c, "sheen").Size(24, 16)
						}
					})
				})
			}, 400, 80)
			const sweep = 1800 * time.Millisecond
			check := func(name string, minPaints, maxPaints int) {
				t.Helper()
				n := paints
				tt.Advance(sweep)
				if got := paints - n; got < minPaints || got > maxPaints {
					t.Fatalf("%s: got %d paints in one sweep, want %d..%d", name, got, minPaints, maxPaints)
				}
			}
			// A 24-DIP bar shows only a fraction of the traveling sheen. A
			// native-rate clock running for the entire cycle would paint 108 times.
			if kind == "skeleton" {
				check("narrow bar", 12, 50)
			} else {
				check("visible loader", 53, 56)
			}
			top = 81 // leave it mounted just outside the viewport
			tt.Frame()
			check("clipped", 0, 0)
			top = 3
			tt.Frame()
			tt.SetWindowHidden(true)
			check("occluded", 0, 0)
			tt.SetWindowHidden(false)
			check("shown again", 12, 56)
			busy = false
			tt.Frame()
			check("unmounted", 0, 0)
			busy = true
			activePalette.ReduceMotion = true
			tt.Frame()
			check("app-reduced motion", 0, 0)
			activePalette.ReduceMotion = false
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			check("system-reduced motion", 0, 0)
		})
	}
}

// Each iteration advances the same visible 900ms loader through one second on
// an otherwise settled launcher. The unit is simulated time, not desktop FPS.
func BenchmarkLoadingSpinnerOnHome(b *testing.B) {
	if err := loadAssets(); err != nil {
		b.Fatal(err)
	}
	a := &App{page: "home", instTab: "overview"}
	a.OverrideLanguage(LangZH)
	builds, paints := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		a.View(c)
		ui.Box(c.Key("bench-status")).Absolute().Left(320).Top(70).Size(24, 24).Children(func() { statusSpinner(c, 24) })
		countLoadingPaints(c, &paints)
	}, 1280, 800)
	tt.Advance(500 * time.Millisecond)
	builds, paints = 0, 0
	b.ReportAllocs()
	for b.Loop() {
		tt.Advance(time.Second)
	}
	b.ReportMetric(float64(builds)/float64(b.N), "view-builds/sim-s")
	b.ReportMetric(float64(paints)/float64(b.N), "paints/sim-s")
}
