package nativeui

import (
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAtelierGraphiteThemeAndSystemFontsSettleZeroFPS(t *testing.T) {
	// YoloMCL uses Akivili's Graphite monochrome Liquid Glass theme across Light
	// (default), Dark, and Follow-System modes, always preserving system fonts
	// (never OpenSI Mono) and settling to 0 FPS at rest.
	for _, tc := range []struct {
		name, preset, mode string
		wantDark           bool
	}{
		{"default_graphite_light", "", "", false},
		{"explicit_graphite_light", "graphite", "light", false},
		{"explicit_graphite_dark", "graphite", "dark", true},
		{"legacy_firefly_migrates_to_graphite_dark", "spring-missive", "dark", true},
		{"legacy_nebula_migrates_to_graphite_light", "nebula", "light", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tt := acctTester(t, "zh-CN", 1280, 800)
			a.closeDialog()
			a.settings.Theme = tc.preset
			a.settings.Appearance = tc.mode
			tt.Frame()
			tt.Advance(500 * time.Millisecond)

			if tt.FramePending() {
				t.Fatalf("%s: settled UI kept scheduling frames (violates 0 FPS at rest)", tc.name)
			}
			if !a.framePalette.Mono {
				t.Fatalf("%s: expected Graphite monochrome palette (Mono=true)", tc.name)
			}
			if a.framePalette.Dark != tc.wantDark {
				t.Fatalf("%s: Dark=%v, want %v", tc.name, a.framePalette.Dark, tc.wantDark)
			}
			if got := a.uiFontFamilyPref(); strings.Contains(strings.ToLower(got), "opensi") {
				t.Fatalf("OpenSI Mono must not be synced, got UI font %q", got)
			}
			if got := a.codeFontFamilyPref(); strings.Contains(strings.ToLower(got), "opensi") {
				t.Fatalf("OpenSI Mono must not be synced, got code font %q", got)
			}
			img := tt.Image()
			px := img.RGBAAt(4, 4) // outer Graphite studio backdrop corner
			if tc.wantDark {
				if px.R > 45 || px.G > 48 || px.B > 55 {
					t.Fatalf("%s: expected Graphite Dark obsidian backdrop, got RGBA=%+v", tc.name, px)
				}
			} else {
				if px.R < 215 || px.G < 218 || px.B < 222 {
					t.Fatalf("%s: expected Graphite Light silver-quartz backdrop, got RGBA=%+v", tc.name, px)
				}
			}
		})
	}
}

func TestGraphiteSystemAppearanceFollowsDesktopChanges(t *testing.T) {
	a := &App{}
	a.settings.Appearance = "system"
	tt := ui.NewTesterWith(func(c *ui.Context) { a.applyTheme(c) }, 100, 100, ui.TesterOptions{Dark: true})
	if !a.framePalette.Dark {
		t.Fatal("system appearance ignored the dark desktop at startup")
	}
	tt.SetDark(false)
	tt.Frame()
	if a.framePalette.Dark {
		t.Fatal("system appearance retained dark colors after the desktop switched to light")
	}
}

func TestAtelierPureWhiteLiquidGlassAndWallpaperSettleZeroFPS(t *testing.T) {
	a, tt := acctTester(t, "zh-CN", 1280, 800)
	a.closeDialog()

	// Verify Akivili Graphite Liquid Glass & silk glass material parity at 60% default.
	for _, dark := range []bool{false, true} {
		p := resolvePalette("graphite", dark, ui.Preferences{})
		wantPopA := uint8(102)  // 0.40 * 255
		wantCardA := uint8(127) // 0.50 * 255
		if dark {
			wantPopA = 112  // 0.44 * 255
			wantCardA = 112 // 0.44 * 255
		}
		dd := liquidDropdownMaterial(p, false).(liquidGlassMaterial)
		if dd.Glass.Tint.A != wantPopA || dd.Glass.Clarity < 0.51 {
			t.Fatalf("dark=%v liquidDropdownMaterial drifted: tintA=%d clarity=%v", dark, dd.Glass.Tint.A, dd.Glass.Clarity)
		}
		dlg := liquidDialogMaterial(p, false).(liquidGlassMaterial)
		if dlg.Glass.Tint.A != wantPopA || dlg.Glass.Clarity < 0.37 {
			t.Fatalf("dark=%v liquidDialogMaterial drifted: tintA=%d clarity=%v", dark, dlg.Glass.Tint.A, dlg.Glass.Clarity)
		}
		cardMat := settingsGlassCardMaterial(p)
		if cardMat.Tint.A != wantCardA {
			t.Fatalf("dark=%v settingsGlassCardMaterial tintA=%d, want %d", dark, cardMat.Tint.A, wantCardA)
		}
	}

	for _, wp := range []string{"", "preset:alpine-dusk", "preset:prism-waves", "preset:celestial-bloom"} {
		for _, glassPct := range []int{0, 60, 100} {
			a.settings.Wallpaper = wp
			a.setGlassTransparencyPref(glassPct)
			a.setWallpaperBlurPref(25)
			a.setWallpaperTextClarityPref(60)
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatalf("wallpaper=%q glass=%d%% did not settle to 0 FPS", wp, glassPct)
			}
		}
	}
}

func TestAtelierWindowsCaptionGeometryAndRootDialogLiquidGlassOnOpen(t *testing.T) {
	origOS := titlebarPlatform
	t.Cleanup(func() { titlebarPlatform = origOS })
	titlebarPlatform = "windows"

	a, tt := acctTester(t, "zh-CN", 1280, 800)
	a.closeDialog()
	tt.Frame()
	tt.Advance(350 * time.Millisecond)

	// Verify Windows concentric 32x28 caption controls seated inside the 40px topbar.
	for _, label := range []string{a.tr().WinMinimize, a.tr().WinMaximize, a.tr().WinClose} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing Windows caption button %q", label)
		}
		if r.W != 32 || r.H != 28 {
			t.Fatalf("caption button %q size = %.0fx%.0f, want 32x28", label, r.W, r.H)
		}
	}

	// Open 目录设置 (rootDialog) and verify early opening frame (30ms): high-clarity
	// Pure White Liquid Glass renders cleanly from frame 1 with zero translucent fade glitch.
	a.openDialog("root")
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	dlg, ok := tt.Find("活动弹窗")
	if !ok {
		t.Fatal("root dialog missing during opening")
	}
	img := tt.Image()
	px := img.RGBAAt(int(dlg.X+dlg.W*0.5), int(dlg.Y+10))
	if px.R < 225 || px.G < 225 || px.B < 225 {
		t.Fatalf("opening Liquid Glass dialog must be bright frosted white from frame 1, got RGBA=%+v", px)
	}
	tt.Advance(350 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("settled root dialog kept scheduling frames")
	}
}

func TestAtelierAccessibilityModes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		prefs ui.Preferences
	}{
		{"reduce_transparency", ui.Preferences{ReduceTransparency: true}},
		{"high_contrast", ui.Preferences{HighContrast: true}},
		{"reduce_motion", ui.Preferences{ReduceMotion: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tt := acctTester(t, "zh-CN", 1280, 800)
			a.closeDialog()
			a.settings.Wallpaper = "preset:prism-waves"
			tt.SetPreferences(tc.prefs)
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			if tt.FramePending() {
				t.Fatalf("%s left pending frames at rest", tc.name)
			}
		})
	}
}

func BenchmarkAppViewSteadyFrame(b *testing.B) {
	if err := loadAssets(); err != nil {
		b.Fatal(err)
	}
	a := &App{page: "home", instTab: "overview"}
	a.OverrideLanguage(LangZH)
	tt := ui.NewTester(a.View, 1536, 1024)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func TestAtelierUnifiedCornerRadii(t *testing.T) {
	// Verify Akivili's unified 4-tier DIP corner-radius tokens.
	if radiusShell != 14 || radiusDialog != 14 || radiusChrome != 14 || radiusShellInner != 13 {
		t.Fatalf("L0 shell radii drifted: shell=%v dialog=%v chrome=%v inner=%v", radiusShell, radiusDialog, radiusChrome, radiusShellInner)
	}
	if radiusCard != 12 || radiusPanel != 12 {
		t.Fatalf("L1 card/popover radii drifted: card=%v panel=%v", radiusCard, radiusPanel)
	}
	if radiusTrack != 10 || radiusControl != 8 || radiusRow != 8 {
		t.Fatalf("L2 control radii drifted: track=%v control=%v row=%v", radiusTrack, radiusControl, radiusRow)
	}
	if radiusButton != radiusPill || radiusPill != 999 {
		t.Fatalf("button pill radius drifted: button=%v pill=%v", radiusButton, radiusPill)
	}
	if radiusBadge != 6 || radiusChip != 6 || radiusMin != 4 {
		t.Fatalf("L3 badge/floor radii drifted: badge=%v chip=%v min=%v", radiusBadge, radiusChip, radiusMin)
	}

	// iconRadius must stay scale-invariant and strictly on the {4, 6, 8, 12} ladder.
	for _, s := range []float32{0.65, 0.77, 1.0} {
		if got := iconRadius(18*s, s); got != radiusMin {
			t.Fatalf("iconRadius(18*%v) = %v, want %v", s, got, radiusMin)
		}
		if got := iconRadius(26*s, s); got != radiusBadge {
			t.Fatalf("iconRadius(26*%v) = %v, want %v", s, got, radiusBadge)
		}
		if got := iconRadius(40*s, s); got != radiusControl {
			t.Fatalf("iconRadius(40*%v) = %v, want %v", s, got, radiusControl)
		}
		if got := iconRadius(68*s, s); got != radiusCard {
			t.Fatalf("iconRadius(68*%v) = %v, want %v", s, got, radiusCard)
		}
	}

	// Ensure no non-test UI source multiplies corner-radius tokens by uiScale/u.
	scaledRadiusRe := regexp.MustCompile(`(radius[A-Z][A-Za-z0-9]*|nestedRadius\([^)]*\))\s*\*`)
	entries, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range entries {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if m := scaledRadiusRe.FindString(string(data)); m != "" {
			t.Fatalf("%s contains scaled corner radius %q; corner radii must use fixed DIP tokens", name, m)
		}
	}
}

func TestAtelierVisualGallery(t *testing.T) {
	outDir := os.Getenv("MCL_ATELIER_SHOTS")
	if outDir == "" {
		t.Skip("set MCL_ATELIER_SHOTS=<dir> to export visual inspection renders")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	save := func(name string, tt *ui.Tester) {
		t.Helper()
		f, err := os.Create(filepath.Join(outDir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	origOS := titlebarPlatform
	t.Cleanup(func() { titlebarPlatform = origOS })
	titlebarPlatform = "windows"

	// Graphite Light Home
	a, tt := acctTester(t, "zh-CN", 1280, 800)
	a.closeDialog()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	save("graphite_light_home", tt)

	// Graphite Light Home with preset wallpaper at 60% default and 100% crystal glass
	a.settings.Wallpaper = "preset:prism-waves"
	a.setGlassTransparencyPref(60)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	save("graphite_light_home_wallpaper_60", tt)

	a.setGlassTransparencyPref(100)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	save("graphite_light_home_wallpaper_100", tt)

	// Graphite Light Root Dialog over wallpaper (7px frosted scrim + Akivili Liquid Glass)
	a.setGlassTransparencyPref(60)
	a.openDialog("root")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	save("graphite_light_root_dialog_settled", tt)
	a.closeDialog()

	// Graphite Light Account Dropdown over wallpaper (Akivili Liquid Glass menu)
	a.accountMenuOpen = true
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	save("graphite_light_account_dropdown", tt)
	a.accountMenuOpen = false

	// Graphite Dark Home with wallpaper at 60% glass
	a.settings.Appearance = "dark"
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	save("graphite_dark_home_wallpaper_60", tt)

	// Graphite Dark Home (pure theme backdrop, no wallpaper)
	a.settings.Wallpaper = ""
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	save("graphite_dark_home", tt)

	// Graphite Dark Root Dialog
	a.openDialog("root")
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	save("graphite_dark_root_dialog_opening", tt)
	tt.Advance(400 * time.Millisecond)
	save("graphite_dark_root_dialog_settled", tt)

	// Graphite Light Settings (showing Appearance mode previews + Graphite badge + Liquid Glass)
	sa, stt := acctTester(t, "zh-CN", 1280, 800)
	sa.closeDialog()
	sa.settings.Wallpaper = "preset:prism-waves"
	sa.goPage("settings")
	stt.Frame()
	stt.Advance(500 * time.Millisecond)
	stt.Scroll(640, 400, 0, 420)
	stt.Frame()
	stt.Advance(300 * time.Millisecond)
	save("graphite_light_settings", stt)

	// Graphite Dark Settings
	sa.settings.Appearance = "dark"
	stt.Frame()
	stt.Advance(500 * time.Millisecond)
	save("graphite_dark_settings", stt)

	// Graphite Dark Discover
	da, dtt := acctTester(t, "zh-CN", 1280, 800)
	da.closeDialog()
	da.settings.Appearance = "dark"
	da.goPage("discover")
	dtt.Frame()
	dtt.Advance(500 * time.Millisecond)
	save("graphite_dark_discover", dtt)

	// Graphite Light Discover
	da.settings.Appearance = "light"
	dtt.Frame()
	dtt.Advance(500 * time.Millisecond)
	save("graphite_light_discover", dtt)
}
