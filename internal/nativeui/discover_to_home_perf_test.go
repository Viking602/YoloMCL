package nativeui

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

func makePerfBitmap(w, h int, seed byte) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := y*img.Stride + x*4
			img.Pix[off+0] = byte((x*3 + y + int(seed)*17) & 0xff)
			img.Pix[off+1] = byte((x + y*5 + int(seed)*31) & 0xff)
			img.Pix[off+2] = byte((x*2 + y*2 + int(seed)*53) & 0xff)
			img.Pix[off+3] = 255
		}
	}
	return ui.NewBitmap(img)
}

func buildDiscoverHomeTransitionApp(t *testing.T) *App {
	t.Helper()
	if err := loadAssets(); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	versions := make([]launcher.VersionSummary, 8)
	for i := range versions {
		loader := "Fabric"
		if i%2 == 1 {
			loader = "NeoForge"
		}
		versions[i] = launcher.VersionSummary{
			ID:            fmt.Sprintf("1.21.%d-%s-%d", i%4, loader, i+1),
			Minecraft:     fmt.Sprintf("1.21.%d", i%4),
			Loader:        loader,
			LoaderVersion: "0.16.9",
		}
	}
	inst := launcher.Instance{
		Root: launcher.Root{
			ID:              "root-1",
			Name:            "Default Minecraft",
			Path:            `C:\Games\Minecraft\.minecraft`,
			SelectedVersion: versions[0].ID,
		},
		Available: true,
		Versions:  versions,
	}
	shot := &launcher.InstanceScreenshot{
		File:     "2026-12-05_14.30.00.png",
		Modified: now.Add(-2 * time.Hour),
		Size:     2_400_000,
	}
	world := &launcher.World{
		Dir:        "New World",
		Name:       "Alpine Valley SMP",
		Mode:       "survival",
		LastPlayed: now.Add(-35 * time.Minute),
		Size:       184_000_000,
		Backups:    3,
		HasIcon:    true,
	}
	st := launcher.InstanceStatus{
		Dir:           `C:\Games\Minecraft\.minecraft\versions\1.21.0-Fabric`,
		Mods:          84,
		EnabledMods:   81,
		ResourcePacks: 5,
		Shaders:       4,
		Saves:         6,
		Screenshots:   19,
		Total:         1_280_000_000,
		RecentWorld:   world,
		LatestShot:    shot,
		Sizes: map[string]int64{
			"mods":          420_000_000,
			"saves":         560_000_000,
			"resourcepacks": 180_000_000,
			"shaderpacks":   120_000_000,
		},
	}

	projects := make([]launcher.Project, 18)
	images := map[string]ui.ImageSource{}
	for i := range projects {
		iconURL := fmt.Sprintf("https://cdn.modrinth.com/data/proj%d/icon.png", i)
		projects[i] = launcher.Project{
			Source:      "modrinth",
			ID:          fmt.Sprintf("proj-%02d", i),
			Type:        "mod",
			Title:       fmt.Sprintf("Optimization Mod %d", i+1),
			Author:      fmt.Sprintf("Author%d", i+1),
			Description: "Rendering pipeline and chunk optimization mod for Minecraft 1.21.",
			Icon:        iconURL,
			Downloads:   int64(500_000 + i*50_000),
			Updated:     now.Add(-time.Duration(i+1) * 12 * time.Hour).Format(time.RFC3339),
			Categories:  []string{"optimization", "utility"},
		}
		images[iconURL] = makePerfBitmap(96, 96, byte(i+1))
	}
	images["world:"+inst.ID+":"+inst.SelectedVersion+":"+world.Dir] = makePerfBitmap(72, 72, 99)
	images[overviewShotKey(inst, *shot)] = makePerfBitmap(320, 180, 123)

	a := &App{
		page:     "discover",
		provider: "modrinth",
		instTab:  "overview",
		snapshot: launcher.Snapshot{
			ActiveRoot: inst.ID,
			Instances:  []launcher.Instance{inst},
		},
		instStatusKey: inst.ID + "|" + inst.SelectedVersion,
		instStatus:    st,
		memoryInfo:    launcher.MemoryInfo{TotalMB: 32768, RecommendedMB: 6144},
		statusCache: map[string]launcher.InstanceStatus{
			inst.ID + "|" + inst.SelectedVersion: st,
		},
		searchResult: launcher.SearchResult{
			Projects: projects,
			Total:    480,
			Limit:    18,
		},
		images:       images,
		imagePending: map[string]bool{},
		imageRetry:   map[string]time.Time{},
		ctx:          t.Context(),
	}
	a.OverrideLanguage(LangZH)
	a.discoverMotion.hasQuery = true
	a.discoverMotion.query = a.discoverQuery(0)
	return a
}

// Guards the Discover -> Instances leftward switch optimizations and visual continuity:
//  1. overviewViewportSize caches exact committed bounds across page visits so
//     returning to Instances never re-layouts overview mid-transition.
//  2. inst-hero keeps live Liquid Glass continuously across the 220ms page
//     crossfade (both default chrome and custom wallpaper, Light and Dark) so
//     there is zero second-render clear / brightness flash when settling.
//  3. Settled Instances page runs at strict 0 FPS at rest.
func TestDiscoverToHomeTransitionCachesLayerAndSettles(t *testing.T) {
	for _, size := range [][2]int{{1536, 1024}, {1280, 800}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			a := buildDiscoverHomeTransitionApp(t)
			tt := ui.NewTester(a.View, size[0], size[1])
			tt.Advance(400 * time.Millisecond)

			// Visit Home once to populate overviewViewportSize, then return to Discover.
			a.goPage("home")
			tt.Frame()
			tt.Advance(500 * time.Millisecond)
			if a.overviewViewportSize.w <= 0 || a.overviewViewportSize.h <= 0 {
				t.Fatalf("overviewViewportSize was not recorded: %+v", a.overviewViewportSize)
			}
			savedVP := a.overviewViewportSize

			a.goPage("discover")
			tt.Frame()
			tt.Advance(500 * time.Millisecond)

			// Switch leftward Discover -> Home.
			a.goPage("home")
			tt.Frame()
			tt.Advance(70 * time.Millisecond)
			if a.overviewViewportSize != savedVP {
				t.Fatalf("overview viewport drifted on return: got %+v, want %+v", a.overviewViewportSize, savedVP)
			}

			// Settle completely past both page transition (220ms) and elastic pill (~380ms).
			tt.Advance(450 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("settled Instances page kept requesting frames")
			}
			before := a.frameSerial.Load()
			tt.Advance(time.Second)
			if got := a.frameSerial.Load(); got != before {
				t.Fatalf("settled Instances page scheduled %d extra frames at rest", got-before)
			}
		})
	}
}

func maxChannelDiff(a, b [3]uint8) int {
	m := 0
	for i := 0; i < 3; i++ {
		d := int(a[i]) - int(b[i])
		if d < 0 {
			d = -d
		}
		if d > m {
			m = d
		}
	}
	return m
}

// Guards against any second-render clear/flash on inst-hero when settling after
// Discover -> Instances, including over custom wallpapers in both Light and Dark modes.
func TestHeroLiquidGlassNoSecondRenderFlashOnPageSwitch(t *testing.T) {
	cases := []struct {
		name       string
		appearance string
		wallpaper  string
	}{
		{"light-default", "light", ""},
		{"dark-default", "dark", ""},
		{"light-wallpaper", "light", wallpaperPresetRef("alpine-dusk")},
		{"dark-wallpaper", "dark", wallpaperPresetRef("alpine-dusk")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := buildDiscoverHomeTransitionApp(t)
			a.settings.Appearance = tc.appearance
			a.settings.Wallpaper = tc.wallpaper
			tt := ui.NewTester(a.View, 1536, 1024)
			tt.Advance(400 * time.Millisecond)

			a.goPage("home")
			tt.Frame()
			tt.Advance(450 * time.Millisecond)
			heroRect := addonFilterBounds(t, tt, "主版本卡")
			settledImg := tt.Image()
			cx, cy := int(heroRect.X+heroRect.W*0.55), int(heroRect.Y+heroRect.H*0.50)
			ex, ey := int(heroRect.X+14), int(heroRect.Y+6)
			sampleRGB := func(img *image.RGBA, x, y int) [3]uint8 {
				px := img.RGBAAt(x, y)
				return [3]uint8{px.R, px.G, px.B}
			}
			settledCenter := sampleRGB(settledImg, cx, cy)
			settledEdge := sampleRGB(settledImg, ex, ey)

			a.goPage("discover")
			tt.Frame()
			tt.Advance(450 * time.Millisecond)

			a.goPage("home")
			tt.Frame()
			tt.Advance(210 * time.Millisecond)
			preImg := tt.Image()
			preCenter := sampleRGB(preImg, cx, cy)
			preEdge := sampleRGB(preImg, ex, ey)

			tt.Advance(20 * time.Millisecond) // t = 230ms (right past 220ms motionDurEnter)
			postImg := tt.Image()
			postCenter := sampleRGB(postImg, cx, cy)
			postEdge := sampleRGB(postImg, ex, ey)

			tt.Advance(150 * time.Millisecond) // t = 380ms (fully settled)
			endImg := tt.Image()
			endCenter := sampleRGB(endImg, cx, cy)
			endEdge := sampleRGB(endImg, ex, ey)

			if d := maxChannelDiff(preCenter, postCenter); d > 3 {
				t.Fatalf("inst-hero center flashed across 220ms settle: pre=%v post=%v (delta=%d)", preCenter, postCenter, d)
			}
			if d := maxChannelDiff(preEdge, postEdge); d > 3 {
				t.Fatalf("inst-hero edge flashed across 220ms settle: pre=%v post=%v (delta=%d)", preEdge, postEdge, d)
			}
			if d := maxChannelDiff(postCenter, endCenter); d > 2 {
				t.Fatalf("inst-hero center changed after 230ms: post=%v end=%v (delta=%d)", postCenter, endCenter, d)
			}
			if d := maxChannelDiff(postEdge, endEdge); d > 2 {
				t.Fatalf("inst-hero edge changed after 230ms: post=%v end=%v (delta=%d)", postEdge, endEdge, d)
			}
			if d := maxChannelDiff(endCenter, settledCenter); d > 1 || maxChannelDiff(endEdge, settledEdge) > 1 {
				t.Fatalf("inst-hero settled color drifted: end=(%v,%v) want=(%v,%v)", endCenter, endEdge, settledCenter, settledEdge)
			}
		})
	}
}

// Guards that caching atelier-cmd-topbar-bg still invalidates immediately when
// switching between Graphite Light and Dark modes.
func TestCachedTopbarUpdatesOnThemeSwitch(t *testing.T) {
	a := buildDiscoverHomeTransitionApp(t)
	a.page = "home"
	a.settings.Appearance = "light"
	tt := ui.NewTester(a.View, 1280, 800)
	tt.Advance(400 * time.Millisecond)
	lightPx := tt.Image().RGBAAt(640, 24)

	a.settings.Appearance = "dark"
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	darkPx := tt.Image().RGBAAt(640, 24)

	if lightPx.R <= 180 || darkPx.R >= 80 {
		t.Fatalf("cached topbar did not reflect Light -> Dark switch: light=%+v dark=%+v", lightPx, darkPx)
	}
}
