package nativeui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

var uiScaleOverride float32

// Native coordinates scale uniformly from the 1536×1024 reference canvas so
// font, icon, and control baselines stay aligned across DPIs and small windows.
func uiScale(c *ui.Context) float32 {
	if uiScaleOverride > 0 {
		return uiScaleOverride
	}
	w, h := c.Size()
	return max(.65, min(1, w/1536, (h-42)/982)) * uiDensity
}

func (a *App) View(c *ui.Context) {
	a.frameSerial.Add(1)
	a.drainEvents()
	a.reconcileSeedMap()
	a.refreshSystemLanguage()
	_, p := a.applyTheme(c)
	s := uiScale(c)

	a.prepareLauncherUpdateDialog()
	if a.launcherUpdateRequired() {
		a.launcherUpdateGate(c)
		return
	}
	if a.dialog != "" && !a.dialogOpen {
		a.closeDialog()
	}

	// workbench-backdrop covers 100% of the window opaquely right behind the shell;
	// clearing c.Root()'s default theme background eliminates a hidden full-window
	// solid Fill pass on every frame (idle, scrolling, and themeWave).
	c.Root().Background(ui.Transparent)

	winW, winH := c.Size()
	rootCol := ui.Column(c).Lang(a.lang()).Fill().TextColor(p.Text)
	draggingFiles := rootCol.FileDragOver()
	if dropped := rootCol.DroppedFiles(); len(dropped) > 0 {
		a.handleDroppedFiles(dropped)
	}
	rootCol.Children(func() {
		a.renderWorkbenchBackdrop(c, p, winW, winH)
		shellWrap := ui.Column(c.Key("atelier-shell-root")).Fill().MinWidth(0).MinHeight(0)
		if a.themeWave.active && !a.dialogOpen && a.confirmation == nil && !a.quickAppearanceOpen {
			// During the 380ms circular theme reveal wave, cache the static foreground shell
			// into a single GPU bitmap so every wave frame composites in 2 draw calls
			// (backdrop wave shader + foreground shell). Released automatically at rest.
			shellWrap.Clip().Cache()
		}
		shellWrap.Children(func() {
			a.windowBar(c)
			ui.Row(c).Grow(1).MinHeight(0).FillWidth().Gap(0).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).MinHeight(0).FillHeight().Children(func() {
					ui.Box(c.Key("page-slot")).Label("页面视口").Fill().Clip().Children(func() {
						a.pageBody(c).Children(func() {
							if a.taskPage(c) {
								return
							}
							if a.page == "settings" {
								atelierStageIsland(c, "content-panel", "", func() { a.preferences(c) })
								return
							}
							if a.page == "home" {
								a.instancePageWithDraft(func() { a.instanceView(c) })
								return
							}
							if a.page == "discover" {
								a.discoverView(c)
								return
							}
							atelierStageIsland(c, "content-panel", "", func() {
								scrollArea(c, "page-scroll-"+a.page).Grow(1).MinHeight(0).Padding(pageTop*s, pageGutter*s, a.scrollEndPad(s)).Children(func() {
									ui.Column(c).FillWidth().MaxWidth(1160 * s).AlignSelf(ui.Center).Gap(pageHeaderGap * s).Children(func() {
										switch a.page {
										case "mods":
											a.modPage(c)
										case "wardrobe":
											a.wardrobe(c)
										case "tasks":
											a.tasks(c)
										}
									})
								})
							})
						})
					})
				})
			})
			if draggingFiles {
				t := a.tr()
				popover(ui.Box(c).Absolute().Left(18*s).Right(18*s).Top(56*s).Bottom(18*s), radiusDialog, s).Border(2, p.Accent).BorderStyle(ui.BorderDashed).Center().Children(func() {
					ui.Column(c).AlignItems(ui.Center).Gap(16 * s).Padding(36 * s).Children(func() {
						ui.Box(c).Size(64*s, 64*s).Radius(radiusCard).Background(p.Surface).Border(1, p.BorderStrong).Center().Children(func() {
							ui.Icon(c, icons["download"]).Size(28*s, 28*s).TextColor(p.Text)
						})
						ui.Text(c, t.DropOverlayTitle).FontSize(typeTitle1 * s).Bold().TextColor(p.Text)
						label(c, t.DropOverlayDesc).FontSize(typeBody * s)
					})
				})
			}
		})
	})
	a.dialogView(c, rootCol)
	a.confirmationView(c)
	ui.Overlay(c, func() {
		a.toast(c)
	})
}

// windowBar is Akivili's Zone 1 floating frameless top command bar (H=40, R=14,
// 10px perimeter margins, zero-split silk glass with cached GPU background):
// brand + elastic top nav on the left; status, quick appearance/theme controls,
// language, settings, account, and concentric Windows caption controls on the right.
func (a *App) windowBar(c *ui.Context) {
	p := activePalette
	t := a.tr()
	s := uiScale(c)
	tb := a.titlebar(c)
	bar := c.TitleBar()
	chrome := resolveAtelierChrome(p)

	const (
		sideMargin float32 = 10
		innerH     float32 = 40
	)
	padTop := float32(10)
	if bar.Left > 0 && bar.Height > 0 {
		// Center the 40px floating bar cleanly onto the macOS traffic-light axis (bar.Height / 2).
		padTop = max(float32(2), (bar.Height-innerH)/2)
	}
	innerLeftPad := float32(14)
	if tb.Left > 0 {
		innerLeftPad = max(innerLeftPad, tb.Left+12-sideMargin)
	}
	showWinControls := tb.CustomControls
	innerRightPad := float32(12)
	if showWinControls {
		// Exact 6px right inset aligns 28px-tall Radius(8) caption controls concentrically
		// inside the 40px-tall Radius(14) floating Liquid Glass topbar capsule.
		innerRightPad = 6
	} else if tb.Right > 0 {
		innerRightPad = max(innerRightPad, tb.Right+8-sideMargin)
	}

	barShadow := ui.RGBA(18, 24, 34, 0.08)
	if p.Dark {
		barShadow = ui.RGBA(0, 0, 0, 0.32)
	}

	ui.Box(c.Key("atelier-cmd-topbar-wrap")).FillWidth().Padding(padTop, sideMargin, 0, sideMargin).
		Shrink(0).DragWindow().Children(func() {
		ui.Box(c.Key("atelier-cmd-topbar-host")).FillWidth().Height(innerH).DragWindow().Children(func() {
			ui.Box(c.Key("atelier-cmd-topbar-bg")).Absolute().Fill().ZIndex(-1).IgnoreInput(true).
				Radius(radiusShell).
				Material(wallpaperShellGlassMaterial(p, chrome.TopbarBg, 0.74, 0.76, false)).
				Border(shellBorderInset, chrome.TopbarBorder).Shadow(0, 2, 10, 0, barShadow).Cache()

			ui.Row(c.Key("window-title")).Label("主导航").Absolute().Top(1).Bottom(1).Left(1).Right(1).
				Padding(0, innerRightPad, 0, innerLeftPad).Gap(10 * s).AlignItems(ui.Center).DragWindow().Children(func() {
				tooltip(c, ui.Row(c.Key("sidebar-brand")).Label(t.BrandAria), t.AppTitle).AlignItems(ui.Center).Gap(8 * s).Shrink(0).Children(func() {
					brandMark(c, 21*s)
					ui.Text(c, "YoloMCL").FontSize(14 * s).FontWeight(700).LetterSpacing(-0.2).TextColor(p.Text).NoWrap()
				})
				ui.Box(c).Width(1).Height(13).Background(p.BorderStrong).Margin(0, 1).Shrink(0)
				a.navBar(c, p)
				ui.Spacer(c).Grow(1)
				a.jobPill(c)

				// Quick Graphite Light <-> Dark mode toggle with outward circular GPU reveal wave.
				modeTip := a.L("appearance.dark")
				modeIcon := icons["moon"]
				if p.Dark {
					modeTip = a.L("appearance.light")
					modeIcon = icons["sun"]
				}
				modeBtn := tooltip(c, ui.ButtonBase(c.Key("title-appearance-toggle")).Label(a.L("appearance.mode")), modeTip).
					Size(28, 28).Shrink(0).Radius(radiusButton).Center().Cursor(ui.CursorPointer)
				modeBg, modeFg := ui.Transparent, p.TextMuted
				if modeBtn.Hovered() {
					modeBg = settingsGlassHoverBg(p)
					modeFg = p.Text
				}
				applySmoothSurface(modeBtn, radiusButton, modeBtn.AnimateColor("bg", modeBg, fastAnim), ui.Transparent, 0)
				if modeBtn.Children(func() {
					ui.Icon(c, modeIcon).Size(14, 14).TextColor(modeFg)
				}).Clicked() {
					a.toggleAppearanceFrom(c, p, modeBtn.Bounds())
				}

				langBtn := tooltip(c, ui.ButtonBase(c.Key("lang-toggle")).Label(t.LangToggleLabel), t.LangToggleTooltip).
					Height(28).PaddingX(8 * s).Gap(5 * s).Radius(radiusButton).Font(uiSansFamily()).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				langBg, langFg := ui.Transparent, p.TextMuted
				if langBtn.Hovered() {
					langBg = settingsGlassHoverBg(p)
					langFg = p.Text
				}
				applySmoothSurface(langBtn, radiusButton, langBtn.AnimateColor("bg", langBg, fastAnim), ui.Transparent, 0)
				if langBtn.Children(func() {
					ui.Icon(c, icons["globe"]).Size(13.5, 13.5).TextColor(langFg)
					ui.Text(c, t.LangToggleLabel).FontSize(typeFootnote * s).FontWeight(600).TextColor(langFg).NoWrap()
				}).Clicked() {
					a.toggleLanguage()
				}

				if iconOnlyButtonActive(c, "title-settings", "settings", t.NavSettings, 28, a.page == "settings", false) {
					a.quickAppearanceOpen = false
					if a.page == "settings" {
						prev := a.prevPage
						if prev == "" || prev == "settings" {
							prev = "home"
						}
						a.goPage(prev)
					} else {
						a.goPage("settings")
					}
				}
				a.accountEntry(c)
				if showWinControls {
					a.renderWindowsCaptionControls(c, p, "win-caption", !a.hasModalCoveringTopbar())
				}
			})
		})
	})
}

func (a *App) setThemePreset(id string) {
	norm := normalizeThemePreset(id)
	if normalizeThemePreset(a.settings.Theme) == norm {
		return
	}
	a.settings.Theme = norm
	a.saveSettingsDraft("")
}

// brandMark is the YoloMCL grass block app icon; the hand-tuned 32 px
// bitmap is used when it is drawn small so it stays crisp.
func brandMark(c *ui.Context, size float32) {
	bmp := brandLogos[64]
	if size <= 32 && brandLogos[32] != nil {
		bmp = brandLogos[32]
	} else if size > 64 && brandLogos[128] != nil {
		bmp = brandLogos[128]
	}
	if bmp == nil {
		appleSoftIconBox(c, size, "cube", accent, accentIndigo, panel)
		return
	}
	ui.Image(c, bmp).Size(size, size).Fit(ui.Contain).Label("YoloMCL").Shrink(0)
}

// navTones gives each destination its own squircle accent pair.
var navTones = map[string][2]ui.Color{
	"home":     {ui.Hex("#24B3A2"), ui.Hex("#3B91CC")},
	"mods":     {ui.Hex("#ff9f0a"), ui.Hex("#ff6b3d")},
	"discover": {ui.Hex("#30b0c7"), ui.Hex("#24B3A2")},
	"wardrobe": {ui.Hex("#ff375f"), ui.Hex("#8B5CF6")},
	"tasks":    {ui.Hex("#16A34A"), ui.Hex("#24B3A2")},
	"settings": {ui.Hex("#8e8e93"), ui.Hex("#5b5b66")},
}

// A separate back control keeps navigation distinct from the settings title.
func (a *App) settingsBack(c *ui.Context) {
	s := uiScale(c)
	t := a.tr()
	p := activePalette
	prev := a.prevPage
	if prev == "" || prev == "settings" {
		prev = "home"
	}
	name := map[string]string{"home": t.NavHome, "mods": t.NavMods, "discover": t.NavDiscover, "wardrobe": t.NavWardrobe, "tasks": t.NavTasks}[prev]
	b := tooltip(c, ui.ButtonBase(c.Key("settings-back")).Label(t.BackLabel), fmt.Sprintf(a.L("shell.back_to"), name)).Size(34*s, 34*s).Shrink(0).Radius(radiusButton).Center()
	styleButtonMaterial(b, s, buttonGhost, false)
	if b.Children(func() {
		ui.Icon(c, icons["chevron-left"]).Size(15*s, 15*s).TextColor(p.TextMuted)
	}).Clicked() {
		a.goPage(prev)
	}
}

// toastReserve is the room reserved for a floating page notice
// (toast height plus its gap).
const toastReserve float32 = 64

// End padding lets the last row clear the floating controls and notices at
// scroll end. It does not shorten the viewport or block content moving below.
func (a *App) scrollEndPad(s float32) float32 {
	pad := space6 * s
	if a.message != "" || a.noticeShown != "" {
		pad += toastReserve * s
	}
	return pad
}

// atelierSidebarIsland renders the Zone 2 floating pure white optical Liquid Glass
// sidebar island (Radius 14 outer cached GPU bitmap + 1px crystalline rim + Radius 13 inner clip).
func atelierSidebarIsland(c *ui.Context, key string, width float32, body func(col ui.Element)) {
	p := activePalette
	chrome := resolveAtelierChrome(p)
	host := ui.Box(c.Key(key + "-host")).Width(width).FillHeight().MinHeight(0).Shrink(0)
	host.Children(func() {
		ui.Box(c.Key(key+"-bg")).Absolute().Fill().ZIndex(-1).IgnoreInput(true).
			Radius(radiusShell).
			Material(wallpaperShellGlassMaterial(p, chrome.SidebarBg, 0.72, 0.76, false)).
			Border(shellBorderInset, chrome.SidebarBorder).
			Shadow(0, 4, 18, 0, chrome.SidebarShadow)
		inner := ui.Column(c.Key(key)).Absolute().
			Top(shellBorderInset).Bottom(shellBorderInset).
			Left(shellBorderInset).Right(shellBorderInset).
			MinWidth(0).MinHeight(0).Radius(radiusShellInner).Clip()
		body(inner)
	})
}

// atelierStageIsland renders the Zone 3 floating pure white optical Liquid Glass
// main stage island (Radius 14 outer cached GPU bitmap + specular bevel + Radius 13 inner clip).
func atelierStageIsland(c *ui.Context, key, ariaLabel string, body func()) ui.Element {
	p := activePalette
	chrome := resolveAtelierChrome(p)
	host := ui.Box(c.Key(key + "-host")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).FillHeight()
	host.Children(func() {
		ui.Box(c.Key(key+"-bg")).Absolute().Fill().ZIndex(-1).IgnoreInput(true).
			Radius(radiusShell).
			Border(shellBorderInset, chrome.IslandBorder).
			Shadow(0, 4, 18, 0, chrome.IslandShadow).
			Draw(func(pt *ui.Painter, r ui.Rect) {
				inner := ui.Rect{
					X: r.X + shellBorderInset,
					Y: r.Y + shellBorderInset,
					W: max(0, r.W-2*shellBorderInset),
					H: max(0, r.H-2*shellBorderInset),
				}
				drawAtelierIslandBgWithBypass(pt, inner, p, radiusShellInner, false)
			})
		inner := ui.Column(c.Key(key)).Absolute().
			Top(shellBorderInset).Bottom(shellBorderInset).
			Left(shellBorderInset).Right(shellBorderInset).
			MinWidth(0).MinHeight(0).Radius(radiusShellInner).Clip()
		if ariaLabel != "" {
			inner.Label(ariaLabel)
		}
		inner.Children(body)
	})
	return host
}

// contentPanel styles an inset content surface using pure white Liquid Glass island tokens.
func contentPanel(e ui.Element, s float32) ui.Element {
	p := activePalette
	chrome := resolveAtelierChrome(p)
	return e.Radius(radiusShell).Border(shellBorderInset, chrome.IslandBorder).Clip().
		Shadow(0, 4, 16, 0, chrome.IslandShadow).
		Draw(func(pt *ui.Painter, r ui.Rect) {
			inner := ui.Rect{
				X: r.X + shellBorderInset,
				Y: r.Y + shellBorderInset,
				W: max(0, r.W-2*shellBorderInset),
				H: max(0, r.H-2*shellBorderInset),
			}
			drawAtelierIslandBgWithBypass(pt, inner, p, radiusShellInner, false)
		})
}

// fullContentPanel styles a full-width floating stage surface.
func fullContentPanel(e ui.Element, s float32) ui.Element {
	return contentPanel(e, s)
}
