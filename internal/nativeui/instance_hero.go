package nativeui

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

// instIcon draws a version's own icon (modpack icon on disk) or its loader
// logo, on a crisp white tile with a quiet hairline border.
func (a *App) instIcon(c *ui.Context, r launcher.Instance, v *launcher.VersionSummary, size float32) {
	ui.Box(c).Size(size, size).Radius(iconRadius(size, uiScale(c))).Background(panel).Border(1, line).Center().Shrink(0).Clip().Children(func() {
		if v != nil {
			if img := a.versionIcon(r.ID, v.ID, r.Pack != nil); img != nil {
				ui.Image(c, img).Size(size, size).Fit(ui.Contain)
				return
			}
			if loaderLogo(c, v.Loader, size*.70) {
				return
			}
		}
		name := "gamepad"
		if v != nil {
			name = loaderIconName(v.Loader)
		}
		ui.Icon(c, icons[name]).Size(size*.48, size*.48).TextColor(inkSecondary)
	})
}

// heroChip is one hero meta chip; every chip shares height, radius, border
// and type. Strong chips use Lobe's soft info tint.
func heroChip(c *ui.Context, icon, text string, strong bool) ui.Element {
	s := uiScale(c)
	p := activePalette
	bg, fg, edge := p.Surface, p.TextMuted, p.BorderSubtle
	if strong {
		bg, fg, edge = p.InfoSurface, p.Info, p.InfoBorder
	}
	// Optional metadata gives way to the complete loader build and history.
	chip := tooltip(c, ui.Row(c).Shrink(1).MinWidth(0).Height(24*s).PaddingX(8*s).Gap(4*s).AlignItems(ui.Center), text)
	applySmoothSurface(chip, radiusPill, bg, edge, 1)
	return chip.Children(func() {
		if icon != "" && icons[icon] != nil {
			ui.Icon(c, icons[icon]).Size(12*s, 12*s).TextColor(fg).Shrink(0)
		}
		ui.Text(c, text).FontSize(typeFootnote * s).FontWeight(550).TextColor(fg).SingleLine().Shrink(1).MinWidth(0)
	})
}

func (a *App) instanceHero(c *ui.Context, r launcher.Instance) {
	s := uiScale(c)
	w, _ := c.Size()
	historyBesideTitle := w >= 1200
	t := a.tr()
	p := activePalette
	v := a.gameVersion()
	ui.Box(c).FillWidth().Padding(20*s, 24*s, 0, 24*s).Shrink(0).Children(func() {
		// MinHeight(115) matches Akivili's composer-card dock threshold: keeps glass.Glass blur
		// >= 4.025px at 1x scale so MyGo uses down=2 (~7.7x fewer GPU/CPU blur texture taps)
		// while preserving 100% live curved Liquid Glass lens refraction.
		hero := ui.Row(c.Key("inst-hero")).Label("主版本卡").FillWidth().MinHeight(115).
			Padding(22*s, 24*s).Gap(20*s).AlignItems(ui.Center).Radius(radiusCard).Clip().
			Border(max(float32(1), s), floatingDockGlassBorder(p)).
			Shadow(0, 8*s, 26*s, 0, floatingDockGlassShadow(p))
		dockTint := floatingDockGlassTint(p, false)
		if a.themeWave.active {
			hero.Material(translucentDockMaterial(p, dockTint, p.PanelOpaque))
		} else {
			hero.Material(liquidDockMaterial(p, dockTint, p.PanelOpaque, 0.46, false))
		}
		hero.Draw(func(pt *ui.Painter, rect ui.Rect) {
			paintFloatingDockTopCatchlight(pt, rect, p, 1)
		})
		hero.Children(func() {
			ui.Box(c.Key("hero-icon-slot")).Label("版本图标").Size(68*s, 68*s).Shrink(0).Border(1, settingsGlassCardBorder(p)).Radius(radiusCard).Background(settingsGlassControlBg(p, false)).Children(func() {
				ui.Box(c.Key("hero-icon-" + a.versionSwapKey())).Fill().Transition(heroSwap(c)).Children(func() {
					a.instIcon(c, r, v, 68*s)
				})
			})
			ui.Column(c.Key("hero-text-slot")).Label("版本标题").Height(68 * s).Grow(1).Basis(0).MinWidth(0).Gap(8 * s).Justify(ui.Center).Children(func() {
				ui.Box(c.Key("hero-name-slot")).FillWidth().Height(36 * s).Shrink(0).MinWidth(0).Justify(ui.Center).Children(func() {
					if v == nil {
						ui.Text(c, t.HomeHeroNoVersion).FillWidth().MinWidth(0).FontSize(typeHero * s).Bold().TextColor(ink).SingleLine()
						return
					}
					title := a.nameOf(r, *v).Title
					tags := a.versionTags(r, *v, true)
					ui.Box(c.Key("hero-name-" + title + fmt.Sprint(tags))).FillWidth().MinWidth(0).Clip().Transition(heroSwap(c)).Children(func() {
						titleWithTags(c, title, v.ID, typeHero*s, 750, tags, 4)
					})
				})
				ui.Row(c.Key("hero-meta")).Label("实例信息").FillWidth().Height(24 * s).MinWidth(0).Gap(12 * s).AlignItems(ui.Center).Children(func() {
					ui.Row(c.Key("hero-loader-slot")).Grow(1).Basis(0).MinWidth(0).Gap(8 * s).AlignItems(ui.Center).Clip().Children(func() {
						if v == nil {
							label(c, dirLabel(r)).FontSize(typeCallout * s).SingleLine()
							return
						}
						a.heroLoaderBadge(c, *v)
						if isPackVersion(r, *v) {
							switch r.Pack.Source {
							case "curseforge":
								heroChip(c, "", "CurseForge", false)
							case "modrinth":
								heroChip(c, "", "Modrinth", false)
							}
						}
						if isPackVersion(r, *v) {
							a.heroPackStatus(c, r)
						} else if loaderKey(v.Loader) == "horizon" {
							a.heroHorizonStatus(c, r, *v)
						}
					})
					if !historyBesideTitle {
						a.heroPlayRecord(c, r, false)
					}
				})
			})
			if historyBesideTitle {
				a.heroPlayRecord(c, r, true)
			}
			if iconOnlyButton(c, "hero-folder", "folder", a.L("addons_tab.open_folder"), btnLg*s, false) {
				a.openSub("")
			}
			if verRunning(&r) && fixedButton(c, "dock-stop", t.HomeStopBtn, "cross", 0, btnLg*s, false, a.instancePending("stop")) {
				a.requestStop(r.ID, "", r.Name)
			}
			launchText, icon := t.HomeLaunchBtn, "play"
			if verRunning(&r) {
				launchText, icon = a.L("i18n.run_another"), "plus"
			}
			why := whyOf(a.instancePending("launch", "launchAgain", "updateVersion"), t.WhyBusy, v == nil, t.WhyNoVersion)
			pendingWhy = why
			if fixedButton(c, "launch", launchText, icon, 136*s, btnLg*s, !verRunning(&r), why != "") {
				if verRunning(&r) {
					a.openLaunchAgain(r)
				} else {
					a.launch()
				}
			}
		})
	})
}
