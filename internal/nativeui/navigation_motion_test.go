package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

// The fixture uses the production page slot and a solid control so its position,
// luminance, and response to a click can be sampled without disk or network work.
func TestPageArrivalInterruptsAndSettles(t *testing.T) {
	a := &App{page: "home", project: &launcher.Project{Type: "modpack"}}
	frames := 0
	var clicked string
	tt := ui.NewTester(func(c *ui.Context) {
		frames++
		ui.Box(c.Key("page-slot")).Fill().Background(ui.Hex("#ffffff")).Clip().Children(func() {
			a.pageBody(c).Children(func() {
				target := a.page
				if a.dialogOpen {
					target = a.dialog
				}
				if ui.ButtonBase(c).Label(target).Size(48, 32).Margin(32).Background(ui.Hex("#000000")).Clicked() {
					clicked = target
				}
			})
		})
	}, 900, 540)
	rest := paintedMarkerBounds(t, tt)
	// These can replace one another without changing a.page at all.
	for _, target := range []string{"install", "java", "logs", "project"} {
		a.dialogOpen, a.dialog = true, target
		tt.Frame()
		first := paintedMarkerBounds(t, tt)
		tt.Advance(65 * time.Millisecond)
		mid := paintedMarkerBounds(t, tt)
		if first.Y <= mid.Y || mid.Y <= rest.Y || first.W != rest.W || mid.H != rest.H {
			t.Fatalf("%s has no visible, native-size intermediate frame: first=%+v mid=%+v rest=%+v", target, first, mid, rest)
		}
		// The upper edge has moved into an area outside its initial hit box.
		tt.ClickAt(mid.X+mid.W/2, mid.Y+1)
		if clicked != target {
			t.Fatalf("input during arrival did not reach %s", target)
		}
	}
	a.dialogOpen, a.dialog, a.dialogShown = false, "", "project"
	tt.Frame()
	tt.Advance(65 * time.Millisecond)
	if mid := paintedMarkerBounds(t, tt); mid.Y >= rest.Y {
		t.Fatalf("return from task page snapped: %+v vs %+v", mid, rest)
	}
	clickUI(t, tt, "home")
	if clicked != "home" {
		t.Fatal("input during the return was captured by the old task")
	}
	a.dialogShown, a.page, a.pageDir = "", "tasks", 1
	tt.Frame()
	tt.Advance(65 * time.Millisecond)
	if mid := addonFilterBounds(t, tt, "tasks"); mid.X <= rest.X {
		t.Fatalf("top-level page did not slide into place: %+v", mid)
	}
	tt.Advance(350 * time.Millisecond)
	a.query = "changed data on the same page"
	tt.Frame()
	if got := addonFilterBounds(t, tt, "tasks"); got != rest || tt.FramePending() {
		t.Fatalf("same destination replayed its entrance: %+v", got)
	}
	before := frames
	tt.Advance(time.Second)
	if frames != before {
		t.Fatalf("settled route scheduled %d extra view builds", frames-before)
	}
}

func TestPageArrivalReducedMotionStaysInPlace(t *testing.T) {
	for _, pref := range []string{"system", "application"} {
		t.Run(pref, func(t *testing.T) {
			a := &App{page: "home", pageDir: 1}
			a.settings.ReduceMotion = pref == "application"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c.Key("page-slot")).Fill().Background(ui.Hex("#ffffff")).Children(func() {
					a.pageBody(c).Children(func() { ui.Box(c).Label("marker").Size(48, 32).Margin(32).Background(ui.Hex("#000000")) })
				})
			}, 900, 540)
			tt.SetPreferences(ui.Preferences{ReduceMotion: pref == "system"})
			rest := addonFilterBounds(t, tt, "marker")
			x, y := int(rest.X+rest.W/2), int(rest.Y+rest.H/2)
			for _, dest := range []string{"settings", "logs", "return"} {
				switch dest {
				case "settings":
					a.page = dest
				case "logs":
					a.dialog, a.dialogOpen = dest, true
				case "return":
					a.dialog, a.dialogOpen = "", false
				}
				tt.Frame()
				first := tt.Image().RGBAAt(x, y).R
				tt.Advance(45 * time.Millisecond)
				mid := tt.Image().RGBAAt(x, y).R
				if r := addonFilterBounds(t, tt, "marker"); r != rest {
					t.Fatalf("%s: reduced motion moved the page: %+v -> %+v", dest, rest, r)
				}
				tt.Advance(300 * time.Millisecond)
				last := tt.Image().RGBAAt(x, y).R
				if !(first > mid && mid > last) || tt.FramePending() {
					t.Fatalf("%s: expected a short, stationary fade: %d -> %d -> %d", dest, first, mid, last)
				}
			}
		})
	}
}

// Drive the real shell, not only the transition primitive. The version manifest
// is fixed and no service is attached: no settings, Java scans or network calls.
func TestInstallTaskMovesInsideStationaryShell(t *testing.T) {
	if err := loadAssets(); err != nil {
		t.Fatal(err)
	}
	a := &App{page: "home", minecraftVersions: []launcher.MinecraftVersion{{ID: "1.21.1", Type: "release"}, {ID: "1.20.4", Type: "release"}}}
	a.OverrideLanguage(LangZH)
	tt := ui.NewTester(a.View, 1280, 800)
	tt.Advance(350 * time.Millisecond)
	bar := addonFilterBounds(t, tt, "主导航")
	a.openDialog("install")
	a.form.Minecraft = "1.21.1"
	a.dialogInitial = a.form
	tt.Frame()
	label := a.tr().InstallQueryAria
	first := addonFilterBounds(t, tt, label)
	tt.Advance(65 * time.Millisecond)
	mid := addonFilterBounds(t, tt, label)
	snapshotUI(t, tt, "install-task-065ms")
	tt.Advance(350 * time.Millisecond)
	end := addonFilterBounds(t, tt, label)
	snapshotUI(t, tt, "install-task-settled")
	if a.page != "home" || first.Y <= mid.Y || mid.Y <= end.Y || mid.W != end.W || addonFilterBounds(t, tt, "主导航") != bar {
		t.Fatalf("installer should arrive in place of home, without moving the navigation: %+v -> %+v -> %+v", first, mid, end)
	}
	clickUI(t, tt, "按钮文字 close-dialog")
	tt.Advance(65 * time.Millisecond)
	if a.dialogOpen || a.page != "home" {
		t.Fatal("closing an unedited installer did not return to its opener")
	}
	clickUI(t, tt, a.L("navbar.tasks"))
	if a.page != "tasks" {
		t.Fatal("the returning page blocked the title bar navigation")
	}
}

func TestAccountFormReplacementArrivesAndConfirmationExitIsInert(t *testing.T) {
	a, tt, behind := accountMenuTester(t, LangEN, 900)
	a.openDialog("account")
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	a.openDialog("accountAdd")
	tt.Frame()
	tt.Advance(65 * time.Millisecond)
	mid := addonFilterBounds(t, tt, "活动弹窗")
	snapshotUI(t, tt, "account-form-switch-065ms")
	tt.Advance(350 * time.Millisecond)
	end := addonFilterBounds(t, tt, "活动弹窗")
	if mid.Y <= end.Y || mid.W != end.W || mid.H != end.H {
		t.Fatalf("replacing an open drawer with a form snapped: %+v -> %+v", mid, end)
	}
	clickUI(t, tt, a.tr().AccTabOffline)
	tt.Advance(65 * time.Millisecond)
	formMid := addonFilterBounds(t, tt, a.tr().AccOfflineDesc)
	tt.Advance(350 * time.Millisecond)
	if formEnd := addonFilterBounds(t, tt, a.tr().AccOfflineDesc); formMid.X <= formEnd.X || tt.HasText(a.tr().AccMSDesc) {
		t.Fatalf("switching login method did not reveal only the selected form: %+v -> %+v", formMid, formEnd)
	}
	a.closeDialog()
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	clickUI(t, tt, "菜单后的内容")
	if !tt.Focused("菜单后的内容") {
		t.Fatal("underlying control did not acquire focus")
	}
	confirmed := 0
	a.confirmAction("test", "Confirm test action", "Details", "Run test action", func() { confirmed++ })
	tt.Frame()
	tt.Advance(65 * time.Millisecond)
	mid = addonFilterBounds(t, tt, "Confirm test action")
	tt.Advance(350 * time.Millisecond)
	end = addonFilterBounds(t, tt, "Confirm test action")
	if mid.Y <= end.Y || !tt.Focused("Confirm test action") {
		t.Fatalf("confirmation failed to enter or acquire focus: %+v -> %+v", mid, end)
	}
	button := addonFilterBounds(t, tt, "按钮文字 confirmation-accept")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(55 * time.Millisecond)
	if !tt.Focused("菜单后的内容") {
		t.Fatal("dismissing a confirmation did not restore focus to its opener")
	}
	// Click where the visually exiting action is. Only the underlying page
	// may receive input now, and the confirmed operation must never run.
	tt.ClickAt(button.X+button.W/2, button.Y+button.H/2)
	if a.confirmation != nil || confirmed != 0 || *behind != 2 {
		t.Fatalf("leaving confirmation captured input: confirmed=%d underlying=%d", confirmed, *behind)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("closed confirmation kept scheduling frames")
	}
	a.confirmAction("test", "Confirm test action", "Details", "Run test action", func() { confirmed++ })
	tt.Frame()
	tt.Advance(65 * time.Millisecond)
	clickUI(t, tt, "按钮文字 confirmation-accept")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.confirmation != nil || confirmed != 1 {
		t.Fatalf("confirmation accepted during arrival ran %d times", confirmed)
	}
}

func TestGameSettingsCategoryArrivesWithoutRestartingOnSearch(t *testing.T) {
	if err := loadAssets(); err != nil {
		t.Fatal(err)
	}
	a := &App{languageOverride: LangEN, keyBindings: &keyBindingsState{tab: "keys", scope: "all"}}
	g := a.keyBindings
	g.setView(launcher.KeyBindingsView{})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme)
		ui.Column(c).Fill().Padding(32).Gap(16).Children(func() { a.keyBindingsDialog(c) })
	}, 900, 540)
	clickUI(t, tt, a.L("game_options.tab.video"))
	tt.Advance(65 * time.Millisecond)
	mid := addonFilterBounds(t, tt, a.L("keybindings.search"))
	tt.Advance(350 * time.Millisecond)
	end := addonFilterBounds(t, tt, a.L("keybindings.search"))
	if g.tab != "video" || mid.Y <= end.Y || mid.W != end.W {
		t.Fatalf("category content did not move with selection: %+v -> %+v", mid, end)
	}
	g.query = "render"
	tt.Frame()
	if got := addonFilterBounds(t, tt, a.L("keybindings.search")); got != end {
		t.Fatal("typing in the same category restarted the entrance")
	}
}
