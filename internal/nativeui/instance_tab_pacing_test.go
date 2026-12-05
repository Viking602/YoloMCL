package nativeui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

// Scan the painted marker, not the last layout: a moving control has to receive
// a click where the user actually sees it, outside its resting hit box.
func TestInstancePanePaintsIntermediateFramesAndHitsMovingControl(t *testing.T) {
	a := &App{page: "home", instTab: "mods"}
	clicked := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.Hex("#ffffff")).Clip().Children(func() {
			a.instanceTabBody(c).Children(func() {
				b := ui.ButtonBase(c.Key("target")).Label("target").Size(3, 24).Margin(24).Background(ui.Hex("#000000"))
				if b.Clicked() {
					clicked = a.instTab
				}
			})
		})
	}, 400, 180)
	marker := func() (x int, r uint8) {
		img := tt.Image()
		for x := 0; x < img.Bounds().Dx(); x++ {
			if v := img.RGBAAt(x, 32).R; v < 215 {
				return x, img.RGBAAt(x+1, 32).R
			}
		}
		t.Fatal("missing painted marker")
		return 0, 0
	}
	restX, restR := marker()
	a.instTab = "shader"
	tt.Frame()
	firstX, firstR := marker()
	tt.Advance(2 * (time.Second / 60)) // click precisely on the second painted refresh
	midX, midR := marker()
	if !(firstX > midX && midX >= restX+3 && firstR > midR && midR > restR) {
		t.Fatalf("no distinct moving/fading intermediate frame: first=%d/%d mid=%d/%d rest=%d/%d", firstX, firstR, midX, midR, restX, restR)
	}
	snapshotUI(t, tt, "instance-tab-live-hit-033ms")
	tt.ClickAt(float32(midX)+1.5, 32)
	if clicked != "shader" {
		t.Fatalf("pointer did not hit the moving control at %d (first %d, rest %d)", midX, firstX, restX)
	}
	tt.Advance(300 * time.Millisecond)
	if x, r := marker(); x != restX || r != restR || tt.FramePending() {
		t.Fatalf("pane did not settle: %d/%d pending=%v", x, r, tt.FramePending())
	}
}

// Full shell, one installed version, 48 warm mods and 48 warm shaders. Both
// tabs retain their normal rows, material, controls and typography. Local
// thumbnails use the normal missing-artwork fallback; there is no service.
func BenchmarkInstanceTabsWarmWindow(b *testing.B) {
	if err := loadAssets(); err != nil {
		b.Fatal(err)
	}
	const id, version = "fixture", "1.21.1"
	a := &App{page: "home", instTab: "mods", addonTab: "mods", instLoaded: id, imageRetry: make(map[string]time.Time)}
	a.OverrideLanguage(LangZH)
	a.snapshot.ActiveRoot = id
	a.snapshot.Instances = []launcher.Instance{{Root: launcher.Root{ID: id, Name: "Fixture", SelectedVersion: version}, Available: true,
		Versions: []launcher.VersionSummary{{ID: version, Minecraft: version, Loader: "fabric"}}}}
	now := time.Now()
	a.imageRetry["version:"+id+":"+version] = now
	for i := range 48 {
		name := fmt.Sprintf("Fixture %02d", i)
		jar, pack := name+".jar", name+".zip"
		a.mods = append(a.mods, launcher.Mod{File: jar, Name: name, Enabled: true})
		a.assetPacks = append(a.assetPacks, launcher.AssetPack{File: pack, Name: name, Kind: "shader"})
		a.imageRetry["addon:"+id+":"+version+":mod:"+jar] = now
		a.imageRetry["addon:"+id+":"+version+":shader:"+pack] = now
	}
	var origin time.Time
	const period = 500 * time.Millisecond
	builds, switches := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if origin.IsZero() {
			origin = c.Now()
		}
		i := int(c.Now().Sub(origin) / period)
		if i > switches {
			switches = i
			a.instTab = [...]string{"mods", "shader"}[i%2]
			a.addonTab = a.instTab
		}
		c.After(origin.Add(time.Duration(i+1) * period).Sub(c.Now()))
		a.View(c)
	}, 1280, 800)
	for _, tab := range []string{"shader", "mods"} {
		tt.Advance(period)
		if a.instTab != tab || !tt.HasText("Fixture 00") {
			b.Fatalf("warm %s list was not rendered", tab)
		}
	}
	bi, si := builds, switches
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Advance(period)
	}
	if switches-si != b.N {
		b.Fatalf("recorded %d switches for %d intervals", switches-si, b.N)
	}
	b.ReportMetric(float64(builds-bi)/float64(switches-si), "views/switch")
}
