package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Give each route a non-overlapping patch: any older page the renderer still
// composites is visible in its own patch, even if it is no longer hit-testable.
func TestRapidNavigationDrawsOnlyLastTwoPages(t *testing.T) {
	pages := []string{"home", "discover", "wardrobe", "tasks", "settings"}
	a := &App{page: pages[0], pageDir: 1}
	selected, clicked := 0, ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c.Key("page-slot")).Fill().Clip().Background(ui.Hex("#ffffff")).Children(func() {
			a.pageBody(c).Children(func() {
				b := ui.ButtonBase(c.Key("control")).Label(a.page).Absolute().Left(float32(32+selected*104)).Top(52).Size(64, 48).Background(ui.Hex("#101010"))
				// Even when a transition surface is reused, unrelated pages do not
				// share local input or editing state from a previous occupant.
				owner := ui.Local(b, "owner", func() string { return a.page })
				if *owner != a.page {
					t.Fatalf("%s inherited local state from %s", a.page, *owner)
				}
				if b.Clicked() {
					clicked = a.page
				}
			})
		})
	}, 900, 540)
	tt.Advance(350 * time.Millisecond)
	// The resting bounds include the production page body's padding.
	rest := addonFilterBounds(t, tt, pages[0])
	x, y := int(rest.X+rest.W/2), int(rest.Y+rest.H/2)
	for i := 1; i < len(pages); i++ {
		selected, a.page = i, pages[i]
		tt.Frame()
		tt.Advance(48 * time.Millisecond)
		img := tt.Image()
		for j := 0; j <= i; j++ {
			visible := img.RGBAAt(x+104*j, y).R < 251
			if want := j >= i-1; visible != want {
				t.Fatalf("during %s → %s: %s visible=%t, want %t (red=%d)", pages[i-1], pages[i], pages[j], visible, want, img.RGBAAt(x+104*j, y).R)
			}
		}
		if i == 2 {
			snapshotUI(t, tt, "rapid-navigation-048ms")
		}
		clickUI(t, tt, a.page)
		if clicked != a.page {
			t.Fatalf("click during transition reached %q, want %q", clicked, a.page)
		}
	}
	tt.Advance(350 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("settled navigation is still requesting frames")
	}
}

// A → B → A reuses the fading A, rather than starting fully transparent
// again. Read the middle of each non-overlapping patch, clear of its edges.
func TestNavigationReversalContinuesTheVisibleBlend(t *testing.T) {
	a := &App{page: "home", pageDir: 1}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.Hex("#ffffff")).Children(func() {
			a.pageBody(c).Children(func() {
				x := float32(20)
				if a.page != "home" {
					x = 140
				}
				ui.Box(c).Absolute().Left(x).Top(30).Size(64, 40).Background(ui.Hex("#101010"))
			})
		})
	}, 500, 280)
	sample := func() (int, int) { return int(tt.Image().RGBAAt(50, 50).R), int(tt.Image().RGBAAt(170, 50).R) }
	tt.Advance(300 * time.Millisecond)
	a.page = "discover"
	tt.Frame()
	tt.Advance(4 * (time.Second / 60)) // reverse at the last sampled frame's exact timestamp
	home, discover := sample()
	if home <= 16 || home >= 255 || discover <= 16 || discover >= 255 {
		t.Fatalf("missing intermediate blend before reversal: %d %d", home, discover)
	}
	a.page, a.pageDir = "home", -1
	tt.Frame()
	h, d := sample()
	if h < home-2 || h > home+2 || d < discover-2 || d > discover+2 {
		t.Fatalf("reversal jumped: home/discover %d/%d -> %d/%d", home, discover, h, d)
	}
	tt.Advance(65 * time.Millisecond)
	if h, d = sample(); h >= home || d <= discover {
		t.Fatalf("blend did not reverse towards home: %d/%d -> %d/%d", home, discover, h, d)
	}
	tt.Advance(300 * time.Millisecond)
	if h, d = sample(); h != 16 || d != 255 || tt.FramePending() {
		t.Fatalf("reversed blend failed to settle: %d/%d", h, d)
	}
}

// Find lists bounds collected on the last View build. Sample the painted
// marker instead, since its pose also moves on frames that only repaint.
func paintedMarkerBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	img := tt.Image()
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	left, top, right, bottom := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.RGBAAt(x, y).R < 128 {
				left, top = min(left, x), min(top, y)
				right, bottom = max(right, x), max(bottom, y)
			}
		}
	}
	if right < left {
		t.Fatal("marker not visible")
	}
	return ui.Rect{X: float32(left), Y: float32(top), W: float32(right - left + 1), H: float32(bottom - top + 1)}
}

func TestTaskPageMotionPaintsWithoutRebuildingTheShell(t *testing.T) {
	a := &App{page: "home"}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Box(c).Fill().Clip().Background(ui.Hex("#ffffff")).Children(func() {
			a.pageBody(c).Children(func() { ui.Box(c).Label("marker").Size(64, 48).Background(ui.Hex("#222222")) })
		})
	}, 900, 540)
	tt.Advance(350 * time.Millisecond)
	rest := paintedMarkerBounds(t, tt).Y
	for _, task := range []string{"logs", "java", ""} {
		a.dialog, a.dialogOpen = task, task != ""
		tt.Frame()
		// Frame settles input at a frozen clock (and can run repeated builds at
		// that same instant); count only builds as the animation actually moves.
		before := builds
		tt.Advance(24 * time.Millisecond)
		first := paintedMarkerBounds(t, tt).Y
		tt.Advance(48 * time.Millisecond)
		mid := paintedMarkerBounds(t, tt).Y
		tt.Advance(250 * time.Millisecond)
		if end := paintedMarkerBounds(t, tt).Y; end != rest || first == mid || mid == end || tt.FramePending() {
			t.Fatalf("%q: task pose snapped or failed to settle: %g -> %g -> %g; builds %d", task, first, mid, end, builds-before)
		}
		if accessible := addonFilterBounds(t, tt, "marker").Y; accessible != rest {
			t.Fatalf("%q: accessibility bounds stayed at %g after the marker settled at %g", task, accessible, rest)
		}
		// Arm the destination once and publish its final accessibility bounds
		// once; neither should rebuild the shell on every refresh.
		n := builds - before
		if n > 2 {
			t.Fatalf("%q: animation rebuilt the shell %d times", task, n)
		}
		t.Logf("%q: %d shell builds while the clock advanced", task, n)
	}
}

// Time the actual software window opening and closing an installer with a
// fixed 1500-version manifest. Request route events, not artificial frames.
func BenchmarkNavigationInstallTask(b *testing.B) {
	if err := loadAssets(); err != nil {
		b.Fatal(err)
	}
	a := &App{page: "home", minecraftVersions: installFilterManifest()}
	a.OverrideLanguage(LangZH)
	const period = 500 * time.Millisecond
	var origin time.Time
	builds, switches := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if origin.IsZero() {
			origin = c.Now()
		}
		if step := int(c.Now().Sub(origin) / period); step > switches {
			switches = step
			if step%2 == 1 {
				a.openDialog("install")
				a.form.Minecraft = a.minecraftVersions[1258].ID
				a.dialogInitial = a.form
			} else {
				a.closeDialog()
			}
		}
		c.After(origin.Add(time.Duration(switches+1) * period).Sub(c.Now()))
		a.View(c)
	}, 1280, 800)
	tt.Advance(period + period/2)
	if !a.dialogOpen || !tt.HasText("Minecraft "+a.form.Minecraft) {
		b.Fatal("warm installer was not rendered")
	}
	tt.Advance(period)
	if a.dialogOpen || a.page != "home" {
		b.Fatal("did not return to the opener")
	}
	before, start := builds, switches
	b.ReportAllocs()
	for b.Loop() {
		tt.Advance(period)
	}
	if switches-start != b.N {
		b.Fatalf("missed route event: %d for %d iterations", switches-start, b.N)
	}
	b.ReportMetric(float64(builds-before)/float64(b.N), "views/switch")
}
