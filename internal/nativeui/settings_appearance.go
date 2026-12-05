package nativeui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"

	"github.com/Viking602/YoloMCL/internal/nativeui/kubai"
)

func (a *App) themePresetLabel(id string) string {
	switch id {
	case "nebula":
		return a.L("appearance.theme.nebula")
	case "graphite":
		return a.L("appearance.theme.graphite")
	default:
		return a.L("appearance.theme.firefly")
	}
}

// appearanceSettings renders Akivili's Graphite appearance controls (System / Light / Dark
// miniature previews, Graphite theme badge, Glass Transparency, Reduce Motion, optional
// Wallpaper + Blur/Text Clarity) and System Typography settings.
func (a *App) appearanceSettings(c *ui.Context) {
	p := activePalette
	winW, _ := c.Size()
	narrow := winW < 960

	settingsGroup(c, "appearance-panel", a.L("appearance.title"), "",
		func() { a.appearanceModeRow(c, p, "graphite", narrow) },
		func() { a.themePresetRow(c, p, "graphite") },
		func() { a.settingsGlassTransparencyRow(c, p, narrow) },
		func() {
			settingRow(c, nil, a.L("appearance.reduce_motion"), a.L("appearance.reduce_motion_desc"), func() {
				if nativeToggle(c, "reduce-motion-toggle", a.L("appearance.reduce_motion"), &a.settings.ReduceMotion).Changed() {
					a.saveSettingsDraft("")
				}
			}, nil)
		},
	)

	a.settingsWallpaperSection(c, p, narrow)
	a.settingsTypographySection(c, p, narrow)
}

func (a *App) appearanceModeRow(c *ui.Context, p palette, activeThemeID string, narrow bool) {
	s := uiScale(c)
	curMode := normalizeAppearanceMode(a.settings.Appearance)
	lightPal := resolvePalette(activeThemeID, false, ui.Preferences{})
	darkPal := resolvePalette(activeThemeID, true, ui.Preferences{})
	lightPal.GlassLevel, darkPal.GlassLevel = p.GlassLevel, p.GlassLevel
	lightPal.Wallpaper, darkPal.Wallpaper = p.Wallpaper, p.Wallpaper
	lightPal.WallpaperFit, darkPal.WallpaperFit = p.WallpaperFit, p.WallpaperFit
	lightPal.WallpaperBlur, darkPal.WallpaperBlur = p.WallpaperBlur, p.WallpaperBlur
	lightPal.WallpaperTextClarity, darkPal.WallpaperTextClarity = p.WallpaperTextClarity, p.WallpaperTextClarity

	ui.Column(c).FillWidth().Padding(14*s, settingPadX*s).Gap(10 * s).Children(func() {
		ui.Text(c, a.L("appearance.mode")).FontSize(typeBody * s).FontWeight(600).TextColor(p.Text).SingleLine()
		modes := []struct{ id, label string }{
			{"system", a.L("appearance.system")},
			{"light", a.L("appearance.light")},
			{"dark", a.L("appearance.dark")},
		}
		row := ui.Row(c).FillWidth().Gap(14 * s)
		if narrow {
			row.Wrap()
		}
		row.Children(func() {
			for _, item := range modes {
				m := item
				selected := curMode == m.id
				tileW := float32(152) * s
				if narrow {
					tileW = 132 * s
				}
				tile := ui.ButtonBase(c.Key("appearance-tile-" + m.id)).Label(m.label).
					Width(tileW).Column().AlignItems(ui.Center).Gap(7 * s).Cursor(ui.CursorPointer).Transition(p.Transition)
				tile.Children(func() {
					frame := ui.Row(c).FillWidth().Height(84 * s).Radius(radiusControl).Clip()
					if selected {
						if p.Mono {
							if p.Dark {
								frame.Border(1.5, ui.RGBA(255, 255, 255, 0.55)).Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.45))
							} else {
								frame.Border(1.5, ui.RGBA(28, 32, 40, 0.58)).Shadow(0, 5, 16, 0, ui.RGBA(18, 24, 34, 0.14))
							}
						} else if p.Dark {
							frame.Border(1.5, p.Accent.Alpha(0.82)).Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.42))
						} else {
							frame.Border(1.5, p.Accent.Alpha(0.78)).Shadow(0, 5, 16, 0, p.Accent.Alpha(0.16))
						}
					} else if tile.Hovered() {
						frame.Border(1, p.BorderStrong)
					} else {
						frame.Border(1, p.Border)
					}
					frame.Children(func() {
						switch m.id {
						case "light":
							renderMiniWindow(c, lightPal)
						case "dark":
							renderMiniWindow(c, darkPal)
						default:
							ui.Row(c).Grow(1).Basis(0).FillHeight().Clip().BorderWidth(0, 1, 0, 0).BorderColor(p.Border).Children(func() {
								renderMiniWindowLeftHalf(c, lightPal)
							})
							ui.Row(c).Grow(1).Basis(0).FillHeight().Clip().Children(func() {
								renderMiniWindowRightHalf(c, darkPal)
							})
						}
					})
					lblCol := p.TextMuted
					if selected {
						lblCol = p.Text
					}
					ui.Text(c, m.label).FontSize(typeCaption * s).FontWeight(540).TextColor(lblCol).SingleLine()
				}).OnClick(func() {
					a.setAppearanceFrom(c, p, m.id, tile.Bounds())
				})
			}
		})
	})
}

func (a *App) themePresetRow(c *ui.Context, p palette, activeThemeID string) {
	s := uiScale(c)
	ui.Column(c).FillWidth().Padding(14*s, settingPadX*s).Gap(10 * s).Children(func() {
		ui.Text(c, a.L("appearance.theme")).FontSize(typeBody * s).FontWeight(600).TextColor(p.Text).SingleLine()
		ui.Row(c).FillWidth().Gap(8 * s).Wrap().Children(func() {
			for _, preset := range themePresets {
				pr := preset
				active := activeThemeID == pr.ID
				pp := resolvePalette(pr.ID, p.Dark, ui.Preferences{})
				lbl := a.themePresetLabel(pr.ID)
				chip := ui.ButtonBase(c.Key("theme-"+pr.ID)).Label(lbl).
					Height(36*s).Padding(0, 12*s).Gap(7 * s).Radius(radiusControl).AlignItems(ui.Center).
					Shrink(0).Cursor(ui.CursorPointer).Transition(p.Transition)
				switch {
				case active:
					chip.Border(1, ui.Transparent).Draw(func(pt *ui.Painter, r ui.Rect) {
						paintLiquidActivePill(pt, r, radiusControl, p, 1, false)
					})
				case chip.Hovered():
					chip.Background(settingsGlassControlBg(p, true)).Border(1, p.BorderStrong)
				default:
					chip.Background(settingsGlassTint(p, 0.58, 0.52)).Border(1, p.BorderSubtle)
				}
				chip.Children(func() {
					ui.Row(c).Size(14, 14).Radius(7).Clip().Border(1, pp.BorderStrong).Shrink(0).Children(func() {
						ui.Box(c).Grow(1).FillHeight().Background(pp.Sidebar)
						ui.Box(c).Grow(1).FillHeight().Background(ui.Hex(pr.Swatch))
					})
					ui.Text(c, lbl).FontSize(typeFootnote * s).FontWeight(550).TextColor(p.Text).SingleLine()
				}).OnClick(func() {
					a.setThemePreset(pr.ID)
				})
			}
		})
	})
}

func (a *App) settingsGlassTransparencyRow(c *ui.Context, p palette, narrow bool) {
	s := uiScale(c)
	curPct := a.glassTransparencyPref()
	sysOpaque := c.Preferences().ReduceTransparency
	reduceMotion := a.reduceMotion(c)

	if !a.glassSliderDragging {
		a.glassSliderVal = float64(curPct)
	}

	renderControls := func() {
		ui.Row(c.Key("glass-transparency-controls")).AlignItems(ui.Center).Gap(10 * s).Shrink(0).Children(func() {
			settingsSliderPreview(c, p, "glass-transparency-preview", func(pt *ui.Painter, r ui.Rect) {
				if p.hasWallpaper() && !pt.Preferences().ReduceTransparency && !glassIsSolid(p.GlassLevel) {
					drawThemeBackdropRounded(pt, r, p, 0)
					return
				}
				if p.Mono {
					if p.Dark {
						pt.FillGradient(r, ui.LinearGradient{
							Angle: 135,
							Stops: []ui.GradientStop{
								{Color: ui.Hex("#1A1D24"), At: 0},
								{Color: ui.Hex("#2F3542"), At: 0.52},
								{Color: ui.Hex("#14171D"), At: 1},
							},
						}, 0)
						pt.Fill(ui.Rect{X: r.X + 7, Y: r.Y + 4, W: 16, H: 16}, ui.RGBA(228, 234, 242, 0.52), 8)
						pt.Fill(ui.Rect{X: r.X + r.W - 22, Y: r.Y + r.H - 17, W: 16, H: 16}, ui.RGBA(110, 198, 162, 0.36), 8)
					} else {
						pt.FillGradient(r, ui.LinearGradient{
							Angle: 135,
							Stops: []ui.GradientStop{
								{Color: ui.Hex("#D2D7E0"), At: 0},
								{Color: ui.Hex("#EFF2F7"), At: 0.50},
								{Color: ui.Hex("#C6CDD8"), At: 1},
							},
						}, 0)
						pt.Fill(ui.Rect{X: r.X + 7, Y: r.Y + 4, W: 16, H: 16}, ui.RGBA(28, 32, 40, 0.48), 8)
						pt.Fill(ui.Rect{X: r.X + r.W - 22, Y: r.Y + r.H - 17, W: 16, H: 16}, ui.RGBA(255, 255, 255, 0.92), 8)
					}
					return
				}
				if p.Spring {
					if p.Dark {
						pt.FillGradient(r, ui.LinearGradient{
							Angle: 135,
							Stops: []ui.GradientStop{
								{Color: ui.Hex("#132333"), At: 0},
								{Color: ui.Hex("#278B7F"), At: 0.52},
								{Color: ui.Hex("#5B58B6"), At: 1},
							},
						}, 0)
						pt.Fill(ui.Rect{X: r.X + 6, Y: r.Y + 4, W: 17, H: 17}, ui.RGBA(82, 222, 201, 0.62), 8.5)
						pt.Fill(ui.Rect{X: r.X + r.W - 22, Y: r.Y + r.H - 18, W: 17, H: 17}, ui.RGBA(228, 139, 164, 0.56), 8.5)
					} else {
						pt.FillGradient(r, ui.LinearGradient{
							Angle: 135,
							Stops: []ui.GradientStop{
								{Color: ui.Hex("#CBEFE9"), At: 0},
								{Color: ui.Hex("#EFE0B6"), At: 0.52},
								{Color: ui.Hex("#D8CCF6"), At: 1},
							},
						}, 0)
						pt.Fill(ui.Rect{X: r.X + 6, Y: r.Y + 4, W: 17, H: 17}, ui.RGBA(36, 179, 162, 0.56), 8.5)
						pt.Fill(ui.Rect{X: r.X + r.W - 22, Y: r.Y + r.H - 18, W: 17, H: 17}, ui.RGBA(231, 143, 168, 0.54), 8.5)
					}
					return
				}
				if p.Dark {
					pt.FillGradient(r, ui.LinearGradient{
						Angle: 135,
						Stops: []ui.GradientStop{
							{Color: ui.Hex("#2E1A5C"), At: 0},
							{Color: ui.Hex("#5B34C7"), At: 0.52},
							{Color: ui.Hex("#0E7490"), At: 1},
						},
					}, 0)
				} else {
					pt.FillGradient(r, ui.LinearGradient{
						Angle: 135,
						Stops: []ui.GradientStop{
							{Color: ui.Hex("#DCD0FF"), At: 0},
							{Color: ui.Hex("#BAE6FD"), At: 0.54},
							{Color: ui.Hex("#FBCFE8"), At: 1},
						},
					}, 0)
				}
			}, func() {
				chip := ui.Box(c.Key("glass-transparency-preview-chip")).
					Size(48, 20).Radius(radiusBadge).Center().Clip().
					Border(1, liquidGlassBorder(p))
				if a.themeWave.active {
					chip.Material(translucentGlassMaterial(p, p.PanelOpaque, 0.40, 0.44))
				} else {
					chip.Material(liquidPopoverMaterial(p, false))
				}
				chip.Children(func() {
					ui.Text(c, "Aa").FontSize(10.5).FontWeight(650).TextColor(p.Text).SingleLine()
				})
			})

			sliderW := float32(168) * s
			if narrow {
				sliderW = 140 * s
			}
			a.renderAtelierSlider(c, p, "glass-transparency-slider", a.L("appearance.glass_transparency"),
				&a.glassSliderVal, &a.glassSliderDragging, sliderW, defaultGlassTransparency, reduceMotion,
				func(val int) {
					if val != a.glassTransparencyPref() {
						a.setGlassTransparencyPref(val)
						a.saveSettingsDraft("")
					}
				})

			ui.Text(c, fmt.Sprintf("%d%%", curPct)).
				FontSize(typeFootnote * s).FontWeight(600).TextColor(p.Text).
				FontFeatures("tnum").MinWidth(38).TextAlign(ui.End).SingleLine().Shrink(0)

			isDefault := curPct == defaultGlassTransparency
			resetBtn := ui.ButtonBase(c.Key("glass-transparency-reset")).
				Label(a.L("appearance.glass_reset")).
				Size(24, 24).Radius(radiusButton).Center().Shrink(0).
				Disabled(isDefault).Transition(p.Transition)
			if isDefault {
				resetBtn.Opacity(0.32).Cursor(ui.CursorDefault)
			} else {
				resetBtn.Cursor(ui.CursorPointer)
				if resetBtn.Hovered() {
					resetBtn.Background(p.SurfaceHover).Border(1, p.BorderStrong)
				} else {
					resetBtn.Background(p.Surface).Border(1, p.BorderSubtle)
				}
			}
			resetBtn.Children(func() {
				ui.Icon(c, kubai.RotateCcw()).FontSize(12).TextColor(p.IconMuted)
			}).OnClick(func() {
				a.setGlassTransparencyPref(defaultGlassTransparency)
				a.glassSliderVal = float64(defaultGlassTransparency)
				a.saveSettingsDraft("")
			})
		})
	}

	ui.Column(c).FillWidth().Padding(13*s, settingPadX*s).Gap(10 * s).Children(func() {
		if narrow {
			ui.Column(c).FillWidth().Gap(3 * s).Children(func() {
				ui.Text(c, a.L("appearance.glass_transparency")).FontSize(typeBody * s).FontWeight(600).TextColor(p.Text)
				bodyText(c, a.L("appearance.glass_transparency_desc")).FontSize(typeFootnote * s).TextColor(p.TextMuted)
				if sysOpaque {
					bodyText(c, a.L("appearance.system_reduce_transparency")).FontSize(typeCaption * s).TextColor(p.Warning)
				}
			})
			renderControls()
		} else {
			ui.Row(c).FillWidth().Gap(18 * s).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(3 * s).Children(func() {
					ui.Text(c, a.L("appearance.glass_transparency")).FontSize(typeBody * s).FontWeight(600).TextColor(p.Text)
					bodyText(c, a.L("appearance.glass_transparency_desc")).FontSize(typeFootnote * s).TextColor(p.TextMuted)
					if sysOpaque {
						bodyText(c, a.L("appearance.system_reduce_transparency")).FontSize(typeCaption * s).TextColor(p.Warning)
					}
				})
				renderControls()
			})
		}
	})
}

// renderAtelierSlider paints Akivili's tactile slider track with default-value notch and animated thumb.
func (a *App) renderAtelierSlider(
	c *ui.Context,
	p palette,
	key, label string,
	val *float64,
	dragging *bool,
	width float32,
	defaultNotch int,
	reduceMotion bool,
	onCommit func(int),
) {
	const padSliderX = float32(8)
	sl := ui.SliderBase(c.Key(key), val, 0, 100).
		Step(5).Width(width).Height(26).PaddingX(padSliderX).
		Label(label).FocusRing(false).Cursor(ui.CursorGrab)
	hovered := sl.Hovered()
	pressed := sl.Pressed()
	*dragging = pressed
	if sl.Changed() {
		snapped := int(math.Round(*val/5.0) * 5)
		snapped = max(0, min(100, snapped))
		*val = float64(snapped)
		if onCommit != nil {
			onCommit(snapped)
		}
	}

	frac := clampF32(float32(*val)/100.0, 0, 1)
	animFrac := frac
	if !reduceMotion && !pressed {
		animFrac = clampF32(sl.AnimateTo("sl-frac", frac, ui.Animation{
			Duration: 140 * time.Millisecond,
			Ease:     motion.SoftEase,
		}), 0, 1)
	} else {
		sl.Jump("sl-frac", frac)
	}

	thumbTarget := float32(1.0)
	if pressed {
		thumbTarget = 1.15
	} else if hovered {
		thumbTarget = 1.07
	}
	thumbScale := thumbTarget
	if !reduceMotion {
		thumbScale = sl.AnimateTo("sl-thumb", thumbTarget, ui.Animation{
			Duration: 110 * time.Millisecond,
			Ease:     motion.SoftEase,
		})
	} else {
		sl.Jump("sl-thumb", thumbTarget)
	}

	sl.Draw(func(pt *ui.Painter, r ui.Rect) {
		trackH := float32(5)
		trackX := r.X + padSliderX
		trackW := max(float32(1), r.W-padSliderX*2)
		trackY := r.Y + (r.H-trackH)*0.5
		trackBg, _ := glassChoiceTrackColors(p)
		pt.Fill(ui.Rect{X: trackX, Y: trackY, W: trackW, H: trackH}, trackBg, trackH*0.5)

		if defaultNotch > 0 && defaultNotch < 100 {
			nx := trackX + trackW*(float32(defaultNotch)/100.0)
			notchCol := p.BorderStrong.Alpha(0.75)
			pt.Fill(ui.Rect{X: nx - 0.75, Y: trackY - 2, W: 1.5, H: trackH + 4}, notchCol, 0.75)
		}

		fillW := trackW * animFrac
		if fillW > 1 {
			fillCol := p.Accent
			if p.AccentFill.A > 0 {
				fillCol = p.AccentFill
			}
			pt.Fill(ui.Rect{X: trackX, Y: trackY, W: fillW, H: trackH}, fillCol, trackH*0.5)
		}

		thumbD := float32(14) * thumbScale
		cx := trackX + fillW
		cy := r.Y + r.H*0.5
		thumbR := ui.Rect{X: cx - thumbD*0.5, Y: cy - thumbD*0.5, W: thumbD, H: thumbD}
		shadowCol := ui.RGBA(15, 23, 42, 0.18)
		if p.Dark {
			shadowCol = ui.RGBA(0, 0, 0, 0.45)
		}
		pt.Fill(ui.Rect{X: thumbR.X, Y: thumbR.Y + 1, W: thumbR.W, H: thumbR.H}, shadowCol, thumbD*0.5)
		thumbFill := ui.Hex("#FFFFFF")
		if p.Dark {
			thumbFill = ui.Hex("#F3F6FA")
		}
		pt.Fill(thumbR, thumbFill, thumbD*0.5)
		ringCol := p.Accent.Alpha(0.45)
		if hovered || pressed {
			ringCol = p.Accent.Alpha(0.85)
		}
		pt.Stroke(thumbR, ringCol, thumbD*0.5, 1.25)
	})
}

type fontPickerRowKind int

const (
	fontRowSystem fontPickerRowKind = iota
	fontRowSection
	fontRowOption
)

type fontPickerRow struct {
	kind  fontPickerRowKind
	title string
	opt   fontPickerOption
}

func (a *App) settingsTypographySection(c *ui.Context, p palette, narrow bool) {
	s := uiScale(c)
	hasAnyCustom := normalizeFontPref(a.settings.UIFont) != "" || normalizeFontPref(a.settings.CodeFont) != ""

	settingsGroup(c, "typography-panel", a.L("appearance.typography"), "",
		func() {
			settingRow(c, nil, a.L("appearance.ui_font"), a.L("appearance.ui_font_desc"), func() {
				a.settingsFontPickerControl(c, p, false)
			}, nil)
		},
		func() {
			settingRow(c, nil, a.L("appearance.code_font"), a.L("appearance.code_font_desc"), func() {
				a.settingsFontPickerControl(c, p, true)
			}, nil)
		},
		func() {
			ui.Column(c).FillWidth().Padding(12*s, settingPadX*s).Gap(8 * s).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8 * s).Children(func() {
					ui.Text(c, a.L("appearance.font_preview")).FontSize(typeCaption * s).FontWeight(600).TextColor(p.TextSubtle).SingleLine()
					ui.Spacer(c).Grow(1)
					if hasAnyCustom {
						resetAll := ui.ButtonBase(c.Key("fonts-reset-all")).Label(a.L("appearance.font_reset_all")).
							Height(24).Padding(0, 9).Gap(4).Radius(radiusButton).AlignItems(ui.Center).
							Shrink(0).Cursor(ui.CursorPointer).Transition(p.Transition).
							Background(settingsGlassControlBg(p, false)).Border(1, settingsGlassCardBorder(p))
						if resetAll.Hovered() {
							resetAll.Background(settingsGlassControlBg(p, true)).Border(1, p.BorderStrong)
						}
						resetAll.Children(func() {
							ui.Icon(c, kubai.RotateCcw()).FontSize(11).TextColor(p.TextMuted).Shrink(0)
							ui.Text(c, a.L("appearance.font_reset_all")).FontSize(11).FontWeight(520).TextColor(p.TextMuted).SingleLine()
						}).OnClick(func() {
							a.settings.UIFont = ""
							a.settings.CodeFont = ""
							a.saveSettingsDraft("")
						})
					}
				})

				proseSample := a.L("appearance.font_sample_prose")
				codeSample := `-XX:+UseG1GC -Xmx4096M // 0O1l != => fabric-1.21.4`
				ui.Column(c).FillWidth().Padding(11*s, 13*s).Gap(6*s).Radius(radiusControl).
					Background(p.CodeBg).Border(1, p.CodeBorder).Children(func() {
					ui.Text(c, proseSample).Font(p.UIFont).FontFeatures("tnum").
						FontSize(typeCallout * s).LineHeight(1.55).TextColor(p.Text)
					ui.Text(c, codeSample).Font(p.CodeFont).
						FontSize(typeFootnote * s).LineHeight(1.48).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
				})
			})
		},
	)
}

func (a *App) settingsFontPickerControl(c *ui.Context, p palette, codeOnly bool) {
	var (
		pref      *string
		open      *bool
		otherOpen *bool
		query     *string
		listState *ui.ListState
		keyPrefix string
		sysLabel  string
		sysSub    string
		searchPh  string
	)
	if codeOnly {
		pref = &a.settings.CodeFont
		open = &a.codeFontPopOpen
		otherOpen = &a.uiFontPopOpen
		query = &a.codeFontQuery
		listState = &a.codeFontList
		keyPrefix = "settings-code-font"
		sysLabel = a.L("appearance.font_system_mono")
		sysSub = a.systemCodeFontSubtitle()
		searchPh = a.L("appearance.font_search_code")
	} else {
		pref = &a.settings.UIFont
		open = &a.uiFontPopOpen
		otherOpen = &a.codeFontPopOpen
		query = &a.uiFontQuery
		listState = &a.uiFontList
		keyPrefix = "settings-ui-font"
		sysLabel = a.L("appearance.font_system")
		sysSub = a.systemUIFontSubtitle()
		searchPh = a.L("appearance.font_search_ui")
	}

	curPref := normalizeFontPref(*pref)
	triggerLabel := sysLabel
	triggerFont := p.UIFont
	if codeOnly {
		triggerFont = p.CodeFont
	}
	if curPref != "" {
		triggerLabel = curPref
	}

	ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
		if curPref != "" {
			resetBtn := ui.ButtonBase(c.Key(keyPrefix+"-reset")).Label(a.L("appearance.font_reset_one")).
				Size(26, 26).Radius(radiusButton).Center().Shrink(0).Cursor(ui.CursorPointer).Transition(p.Transition).
				Background(settingsGlassControlBg(p, false)).Border(1, settingsGlassCardBorder(p))
			if resetBtn.Hovered() {
				resetBtn.Background(settingsGlassControlBg(p, true)).Border(1, p.BorderStrong)
			}
			resetBtn.Children(func() {
				ui.Icon(c, kubai.RotateCcw()).FontSize(11.5).TextColor(p.IconMuted)
			}).OnClick(func() {
				*pref = ""
				*open = false
				a.saveSettingsDraft("")
			})
		}

		trigger := ui.ButtonBase(c.Key(keyPrefix+"-trigger")).Label(triggerLabel).
			Height(30).Padding(0, 10, 0, 11).Gap(7).Radius(radiusControl).AlignItems(ui.Center).
			Cursor(ui.CursorPointer).Transition(p.Transition)
		hovered := trigger.Hovered() || *open
		trigger.Background(settingsGlassControlBg(p, hovered)).Border(1, settingsGlassCardBorder(p))
		if hovered {
			trigger.BorderColor(p.BorderStrong)
		}
		if !glassIsSolid(p.GlassLevel) {
			trigger.Shadow(0, 1, 4, 0, settingsGlassCardShadow(p))
		}
		trigger.Children(func() {
			ui.Text(c, triggerLabel).Font(triggerFont).FontSize(12.5).FontWeight(540).
				TextColor(p.Text).SingleLine().Ellipsis("…").MaxWidth(176)
			ui.Icon(c, kubai.ChevronDown()).FontSize(13).TextColor(p.IconMuted).Shrink(0)
		})
		if trigger.Clicked() {
			next := !*open
			*open = next
			if next {
				*otherOpen = false
				*query = ""
			}
		}

		ui.PopoverBase(c.Key(keyPrefix+"-pop"), trigger, open, func(pop ui.Element) {
			pop.AttachTo(trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(6, 0, 0, 0)
			pop.Width(320).Radius(radiusPanel).Material(liquidDropdownMaterial(p, a.themeWave.active)).
				Border(1, liquidGlassBorder(p)).Shadow(0, 14, 34, 0, liquidGlassShadow(p)).
				Clip().TextColor(p.Text)
			if !a.reduceMotion(c) {
				pop.Transition(ui.ElementTransition{Animation: &motionDialogEnter, Colors: true, Enter: &ui.Motion{Opacity: 0, Y: -6}, Exit: &ui.Motion{Opacity: 0, Y: -4}})
			}

			pop.Children(func() {
				ui.Column(c).FillWidth().Children(func() {
					ui.Row(c).FillWidth().Height(36).Padding(0, 10).Gap(7).AlignItems(ui.Center).
						BorderWidth(0, 0, 1, 0).BorderColor(p.BorderSubtle).Children(func() {
						ui.Icon(c, kubai.Search()).FontSize(13.5).TextColor(p.IconMuted).Shrink(0)
						inp := ui.TextInput(c.Key(keyPrefix+"-search"), query).
							Placeholder(searchPh).Grow(1).MinWidth(0).Height(28).
							FontSize(12.5).TextColor(p.Text).Background(ui.Transparent).
							Border(0, ui.Transparent).FocusRing(false)
						if inp.Shortcut(0, ui.KeyEscape) {
							*open = false
						}
						if strings.TrimSpace(*query) != "" {
							clr := ui.ButtonBase(c.Key(keyPrefix+"-search-clr")).Label(a.L("discover.clear_search")).
								Size(20, 20).Radius(radiusButton).Center().Shrink(0).Cursor(ui.CursorPointer)
							if clr.Hovered() {
								clr.Background(settingsGlassHoverBg(p))
							}
							clr.Children(func() {
								ui.Icon(c, kubai.X()).FontSize(11).TextColor(p.TextMuted)
							}).OnClick(func() { *query = "" })
						}
					})

					fams := installedFontFamilies()
					recommended, others := buildFontPickerOptions(fams, codeOnly, *query)
					qLower := strings.ToLower(strings.TrimSpace(*query))

					var rows []fontPickerRow
					if qLower == "" || strings.Contains(strings.ToLower(sysLabel), qLower) || strings.Contains(strings.ToLower(sysSub), qLower) {
						rows = append(rows, fontPickerRow{kind: fontRowSystem, title: sysLabel})
					}
					if len(recommended) > 0 {
						sec := a.L("appearance.font_recommended")
						if codeOnly {
							sec = a.L("appearance.font_recommended_mono")
						}
						rows = append(rows, fontPickerRow{kind: fontRowSection, title: sec})
						for _, opt := range recommended {
							rows = append(rows, fontPickerRow{kind: fontRowOption, opt: opt})
						}
					}
					if len(others) > 0 {
						sec := a.L("appearance.font_installed")
						if codeOnly {
							sec = a.L("appearance.font_all_mono")
						}
						rows = append(rows, fontPickerRow{kind: fontRowSection, title: sec})
						for _, opt := range others {
							rows = append(rows, fontPickerRow{kind: fontRowOption, opt: opt})
						}
					}

					if len(rows) == 0 {
						ui.Column(c).FillWidth().Padding(22, 16).AlignItems(ui.Center).Children(func() {
							ui.Text(c, a.L("appearance.font_no_match")).FontSize(12.5).TextColor(p.TextMuted)
						})
						return
					}

					listH := min(float32(280), float32(len(rows))*34+12)
					listKey := keyPrefix + "-list"
					track := scrollTracks[listKey]
					if track == nil {
						track = &scrollTrack{}
						scrollTracks[listKey] = track
					}
					list := ui.List(c.Key(listKey), listState, len(rows)).
						TrackScroll(&track.st).
						FillWidth().Height(listH).Padding(6, 12, 6, 6).Gap(2)
					overlayScrollbar(list, track).Rows(func(row ui.ListRow) {
						rc := row.Context
						r := rows[row.Index]
						switch r.kind {
						case fontRowSection:
							ui.Row(rc).FillWidth().Height(24).Padding(4, 10, 0, 10).AlignItems(ui.Center).Children(func() {
								ui.Text(rc, r.title).FontSize(11).FontWeight(600).TextColor(p.TextSubtle).SingleLine()
							})
						case fontRowSystem:
							sel := curPref == ""
							btn := ui.ButtonBase(rc.Key("font-opt-system")).Label(sysLabel).
								FillWidth().Height(34).Padding(0, 10).Gap(8).Radius(radiusControl).
								AlignItems(ui.Center).Cursor(ui.CursorPointer)
							styleGlassOptionRow(btn, p, sel, btn.Hovered())
							btn.Children(func() {
								ui.Column(rc).Grow(1).MinWidth(0).Gap(1).Children(func() {
									ui.Text(rc, sysLabel).FontSize(12.5).FontWeight(560).TextColor(p.Text).SingleLine()
									ui.Text(rc, sysSub).FontSize(10.5).TextColor(p.TextSubtle).SingleLine()
								})
								if sel {
									ui.Icon(rc, kubai.Check()).FontSize(13).TextColor(p.Accent).Shrink(0)
								}
							}).OnClick(func() {
								*pref = ""
								*open = false
								a.saveSettingsDraft("")
							})
						case fontRowOption:
							opt := r.opt
							sel := strings.EqualFold(curPref, opt.Name)
							btn := ui.ButtonBase(rc.Key("font-opt-"+opt.Name)).Label(opt.Name).
								FillWidth().Height(32).Padding(0, 10).Gap(8).Radius(radiusControl).
								AlignItems(ui.Center).Cursor(ui.CursorPointer)
							styleGlassOptionRow(btn, p, sel, btn.Hovered())
							optStack := resolveUIFontStack(opt.Name)
							if codeOnly {
								optStack = resolveCodeFontStack(opt.Name)
							}
							btn.Children(func() {
								ui.Text(rc, opt.Name).Font(optStack).FontSize(12.5).FontWeight(520).
									TextColor(p.Text).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
								if opt.Bundled {
									ui.Row(rc).Height(18).Padding(0, 6).Radius(radiusPill).AlignItems(ui.Center).
										Background(p.AccentSurface).Shrink(0).Children(func() {
										ui.Text(rc, a.L("appearance.font_bundled")).FontSize(10).FontWeight(560).TextColor(p.Accent).SingleLine()
									})
								}
								if sel {
									ui.Icon(rc, kubai.Check()).FontSize(13).TextColor(p.Accent).Shrink(0)
								}
							}).OnClick(func() {
								*pref = opt.Name
								*open = false
								a.saveSettingsDraft("")
							})
						}
					})
				})
			})
		})
	})
}

// renderQuickAppearancePopover displays a compact floating Liquid Glass control
// panel from the top command bar's palette button for instant theme, light/dark
// wave, and glass transparency switching without leaving the current page.
func (a *App) renderQuickAppearancePopover(c *ui.Context, p palette) {
	if !a.quickAppearanceOpen {
		return
	}
	activeThemeID := normalizeThemePreset(a.settings.Theme)
	curMode := normalizeAppearanceMode(a.settings.Appearance)
	curPct := a.glassTransparencyPref()
	if !a.glassSliderDragging {
		a.glassSliderVal = float64(curPct)
	}

	panel := ui.Column(c.Key("quick-appearance-popover")).Label(a.L("appearance.quick_title")).
		Absolute().Top(56).Right(14).Width(300).Padding(14).Gap(12).
		Radius(radiusPanel).Material(liquidDropdownMaterial(p, a.themeWave.active)).
		Border(1, liquidGlassBorder(p)).Shadow(0, 14, 34, 0, liquidGlassShadow(p)).
		TextColor(p.Text).Focusable().AutoFocus().FocusRing(false)
	if !a.reduceMotion(c) {
		panel.Transition(ui.ElementTransition{Animation: &motionDialogEnter, Colors: true, Enter: &ui.Motion{Opacity: 0, Y: -6}, Exit: &ui.Motion{Opacity: 0, Y: -4}})
	}
	if panel.PressedOutside() || panel.Shortcut(0, ui.KeyEscape) {
		a.quickAppearanceOpen = false
		return
	}

	panel.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.L("appearance.title")).FontSize(13.5).FontWeight(650).TextColor(p.Text).SingleLine()
			ui.Spacer(c).Grow(1)
			closeBtn := ui.ButtonBase(c.Key("quick-appearance-close")).Label(a.tr().DialogCloseBtn).
				Size(24, 24).Radius(radiusButton).Center().Cursor(ui.CursorPointer)
			if closeBtn.Hovered() {
				closeBtn.Background(settingsGlassHoverBg(p))
			}
			if closeBtn.Children(func() {
				ui.Icon(c, kubai.X()).FontSize(12).TextColor(p.TextMuted)
			}).Clicked() {
				a.quickAppearanceOpen = false
			}
		})

		// Mode selector (System / Light / Dark) with radial GPU shader wave.
		trackBg, trackBd := glassChoiceTrackColors(p)
		ui.Row(c.Key("quick-appearance-modes")).FillWidth().Padding(2.5).Gap(2).Radius(radiusButton).
			Background(trackBg).Border(1, trackBd).Children(func() {
			for _, m := range []struct{ id, label string }{
				{"system", a.L("appearance.system")},
				{"light", a.L("appearance.light")},
				{"dark", a.L("appearance.dark")},
			} {
				item := m
				sel := curMode == item.id
				btn := ui.ButtonBase(c.Key("quick-mode-" + item.id)).Label(item.label).
					Grow(1).Basis(0).Height(26).Radius(radiusButton).Center().Cursor(ui.CursorPointer)
				fg := p.TextMuted
				if sel {
					fg = p.Text
					btn.Draw(func(pt *ui.Painter, r ui.Rect) {
						paintLiquidActivePill(pt, r, radiusButton, p, 1, false)
					})
				} else if btn.Hovered() {
					fg = p.Text
					btn.Background(settingsGlassHoverBg(p))
				}
				if btn.Children(func() {
					ui.Text(c, item.label).FontSize(12).FontWeight(580).TextColor(fg).SingleLine()
				}).Clicked() {
					a.setAppearanceFrom(c, p, item.id, btn.Bounds())
				}
			}
		})

		// 3 Theme Swatches (FireFly, Nebula Glass, Graphite).
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, a.L("appearance.theme")).FontSize(11.5).FontWeight(600).TextColor(p.TextSubtle).SingleLine()
			ui.Column(c).FillWidth().Gap(5).Children(func() {
				for _, pr := range themePresets {
					preset := pr
					active := activeThemeID == preset.ID
					pp := resolvePalette(preset.ID, p.Dark, ui.Preferences{})
					lbl := a.themePresetLabel(preset.ID)
					btn := ui.ButtonBase(c.Key("quick-theme-"+preset.ID)).Label(lbl).
						FillWidth().Height(32).Padding(0, 10).Gap(8).Radius(radiusControl).AlignItems(ui.Center).Cursor(ui.CursorPointer)
					styleGlassOptionRow(btn, p, active, btn.Hovered())
					btn.Children(func() {
						ui.Row(c).Size(14, 14).Radius(7).Clip().Border(1, pp.BorderStrong).Shrink(0).Children(func() {
							ui.Box(c).Grow(1).FillHeight().Background(pp.Sidebar)
							ui.Box(c).Grow(1).FillHeight().Background(ui.Hex(preset.Swatch))
						})
						ui.Text(c, lbl).FontSize(12.5).FontWeight(550).TextColor(p.Text).SingleLine().Grow(1)
						if active {
							ui.Icon(c, kubai.Check()).FontSize(12.5).TextColor(p.Accent).Shrink(0)
						}
					}).OnClick(func() {
						a.setThemePreset(preset.ID)
					})
				}
			})
		})

		// Quick Glass Transparency slider.
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.L("appearance.glass_transparency")).FontSize(11.5).FontWeight(600).TextColor(p.TextSubtle).SingleLine()
				ui.Spacer(c).Grow(1)
				ui.Text(c, fmt.Sprintf("%d%%", curPct)).FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(p.Text).SingleLine()
			})
			a.renderAtelierSlider(c, p, "quick-glass-slider", a.L("appearance.glass_transparency"),
				&a.glassSliderVal, &a.glassSliderDragging, 272, defaultGlassTransparency, a.reduceMotion(c),
				func(val int) {
					if val != a.glassTransparencyPref() {
						a.setGlassTransparencyPref(val)
						a.saveSettingsDraft("")
					}
				})
		})

		ui.Box(c).FillWidth().Height(1).Background(p.BorderSubtle)
		moreBtn := ui.ButtonBase(c.Key("quick-appearance-more")).Label(a.tr().NavSettings).
			FillWidth().Height(30).Padding(0, 10).Gap(6).Radius(radiusButton).AlignItems(ui.Center).Cursor(ui.CursorPointer)
		if moreBtn.Hovered() {
			moreBtn.Background(settingsGlassHoverBg(p))
		}
		if moreBtn.Children(func() {
			ui.Icon(c, kubai.Image()).FontSize(13).TextColor(p.Accent).Shrink(0)
			ui.Text(c, a.L("appearance.wallpaper")+" & "+a.L("appearance.typography")).FontSize(12).FontWeight(560).TextColor(p.Text).SingleLine().Grow(1)
			ui.Icon(c, kubai.ChevronRight()).FontSize(13).TextColor(p.TextMuted).Shrink(0)
		}).Clicked() {
			a.quickAppearanceOpen = false
			a.goPage("settings")
		}
	})
}

func renderMiniWindow(c *ui.Context, pp palette) {
	w := ui.Row(c).Fill().Cache()
	w.Draw(func(pt *ui.Painter, r ui.Rect) {
		drawThemeBackdropRounded(pt, r, pp, 0)
	})
	w.Children(func() {
		sbCol := pp.Sidebar
		if pp.hasWallpaper() && !glassIsSolid(pp.GlassLevel) {
			sbCol = pp.Sidebar.Alpha(scaleGlassTint(0.68, pp.GlassLevel))
		}
		ui.Column(c).Width(38).FillHeight().Background(sbCol).
			BorderWidth(0, 1, 0, 0).BorderColor(pp.SidebarBorder).Padding(8, 5).Gap(5).Children(func() {
			ui.Row(c).Gap(3).Children(func() {
				ui.Box(c).Size(4, 4).Radius(2).Background(pp.TextSubtle.Alpha(0.45))
				ui.Box(c).Size(4, 4).Radius(2).Background(pp.TextSubtle.Alpha(0.35))
			})
			ui.Box(c).FillWidth().Height(5).Radius(2.5).Background(pp.Accent.Alpha(0.65))
			ui.Box(c).FillWidth().Height(4).Radius(2).Background(pp.Border)
			ui.Box(c).Width(14).Height(4).Radius(2).Background(pp.BorderSubtle)
		})
		ui.Column(c).Grow(1).FillHeight().Padding(9, 8).Gap(6).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
				ui.Box(c).Width(36).Height(8).Radius(4).Background(pp.MessageSurface)
			})
			ui.Box(c).FillWidth().Height(4).Radius(2).Background(pp.TextMuted.Alpha(0.28))
			ui.Box(c).Width(46).Height(4).Radius(2).Background(pp.TextMuted.Alpha(0.18))
			ui.Spacer(c)
			ui.Row(c).FillWidth().Height(14).Radius(5).Background(pp.SurfaceRaised).Border(1, pp.Border).
				Padding(0, 4).AlignItems(ui.Center).Justify(ui.End).Children(func() {
				ui.Box(c).Size(7, 7).Radius(3.5).Background(pp.Accent)
			})
		})
	})
}

func renderMiniWindowLeftHalf(c *ui.Context, pp palette) {
	w := ui.Row(c).Fill().Cache()
	w.Draw(func(pt *ui.Painter, r ui.Rect) {
		drawThemeBackdropRounded(pt, r, pp, 0)
	})
	w.Children(func() {
		sbCol := pp.Sidebar
		if pp.hasWallpaper() && !glassIsSolid(pp.GlassLevel) {
			sbCol = pp.Sidebar.Alpha(scaleGlassTint(0.68, pp.GlassLevel))
		}
		ui.Column(c).Width(34).FillHeight().Background(sbCol).
			BorderWidth(0, 1, 0, 0).BorderColor(pp.SidebarBorder).Padding(8, 5).Gap(5).Children(func() {
			ui.Row(c).Gap(3).Children(func() {
				ui.Box(c).Size(4, 4).Radius(2).Background(pp.TextSubtle.Alpha(0.45))
				ui.Box(c).Size(4, 4).Radius(2).Background(pp.TextSubtle.Alpha(0.35))
			})
			ui.Box(c).FillWidth().Height(5).Radius(2.5).Background(pp.Accent.Alpha(0.65))
			ui.Box(c).FillWidth().Height(4).Radius(2).Background(pp.Border)
			ui.Box(c).Width(12).Height(4).Radius(2).Background(pp.BorderSubtle)
		})
		ui.Column(c).Grow(1).FillHeight().Padding(21, 0, 9, 7).Gap(6).Children(func() {
			ui.Box(c).FillWidth().Height(4).Radius(2).Background(pp.TextMuted.Alpha(0.28))
			ui.Box(c).Width(24).Height(4).Radius(2).Background(pp.TextMuted.Alpha(0.18))
			ui.Spacer(c)
			ui.Box(c).FillWidth().Height(14).Radius(4).Background(pp.SurfaceRaised).BorderWidth(1, 0, 1, 1).BorderColor(pp.Border)
		})
	})
}

func renderMiniWindowRightHalf(c *ui.Context, pp palette) {
	w := ui.Column(c).Fill().Padding(9, 8, 9, 0).Gap(6).Cache()
	w.Draw(func(pt *ui.Painter, r ui.Rect) {
		drawThemeBackdropRounded(pt, r, pp, 0)
	})
	w.Children(func() {
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			ui.Box(c).Width(36).Height(8).Radius(4).Background(pp.MessageSurface)
		})
		ui.Box(c).Width(42).Height(4).Radius(2).Background(pp.TextMuted.Alpha(0.28))
		ui.Box(c).Width(28).Height(4).Radius(2).Background(pp.TextMuted.Alpha(0.18))
		ui.Spacer(c)
		ui.Row(c).FillWidth().Height(14).Radius(4).Background(pp.SurfaceRaised).BorderWidth(1, 1, 1, 0).BorderColor(pp.Border).
			Padding(0, 4).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			ui.Box(c).Size(7, 7).Radius(3.5).Background(pp.Accent)
		})
	})
}
