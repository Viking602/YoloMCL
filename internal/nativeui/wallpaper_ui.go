package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/nativeui/kubai"
)

func (a *App) settingsWallpaperSection(c *ui.Context, p palette, narrow bool) {
	s := uiScale(c)
	hasWP := a.hasWallpaperPref()
	activeRef := strings.TrimSpace(a.settings.Wallpaper)
	curBlur := a.wallpaperBlurPref()
	curClarity := a.wallpaperTextClarityPref()
	reduceMotion := a.reduceMotion(c)

	if !a.wallpaperBlurDragging {
		a.wallpaperBlurVal = float64(curBlur)
	}
	if !a.wallpaperTextClarityDragging {
		a.wallpaperTextClarityVal = float64(curClarity)
	}

	rows := []func(){
		func() {
			heroWrap := ui.Column(c.Key("wallpaper-drop-zone")).FillWidth().Padding(14*s, settingPadX*s).Gap(12 * s)
			dragOver := a.handleWallpaperDrop(heroWrap)
			if dragOver {
				heroWrap.Background(p.Accent.Alpha(0.08))
			}

			renderPreviewCard := func(w, h float32) {
				previewFrame := ui.Box(c.Key("wallpaper-live-preview")).Size(w, h).Radius(radiusCard).Shrink(0)
				if dragOver {
					previewFrame.Border(1.5, p.Accent)
				} else if hasWP {
					previewFrame.Border(1, liquidGlassBorder(p))
				} else {
					previewFrame.Border(1, p.Border)
				}
				roundedPreviewContent(c, previewFrame, func(pt *ui.Painter, r ui.Rect) {
					drawThemeBackdropRounded(pt, r, p, 0)
				}, func() {
					chrome := resolveAtelierChrome(p)
					ui.Column(c).Fill().Children(func() {
						ui.Row(c).FillWidth().Height(14).Padding(0, 6).Gap(3).AlignItems(ui.Center).
							Material(wallpaperShellGlassMaterial(p, chrome.TopbarBg, 0.72, 0.70, true)).
							BorderWidth(0, 0, 1, 0).BorderColor(chrome.TopbarBorder).Children(func() {
							ui.Box(c).Size(4, 4).Radius(2).Background(p.TextSubtle.Alpha(0.55))
							ui.Box(c).Size(4, 4).Radius(2).Background(p.TextSubtle.Alpha(0.42))
							ui.Box(c).Size(4, 4).Radius(2).Background(p.TextSubtle.Alpha(0.32))
						})
						ui.Row(c).Grow(1).FillWidth().Padding(5).Gap(5).Children(func() {
							ui.Column(c).Width(38).FillHeight().Radius(radiusBadge).Clip().Padding(5, 4).Gap(3.5).
								Material(wallpaperShellGlassMaterial(p, chrome.SidebarBg, 0.76, 0.76, true)).
								Border(1, chrome.SidebarBorder).Children(func() {
								ui.Box(c).FillWidth().Height(5).Radius(2.5).Background(p.Accent.Alpha(0.75))
								ui.Box(c).FillWidth().Height(3.5).Radius(2).Background(p.TextMuted.Alpha(0.28))
								ui.Box(c).Width(18).Height(3.5).Radius(2).Background(p.TextMuted.Alpha(0.20))
							})
							miniIsland := ui.Column(c).Grow(1).FillHeight().Radius(radiusBadge).Clip().
								Border(1, chrome.IslandBorder).Padding(6, 7).Gap(4)
							miniIsland.Draw(func(pt *ui.Painter, r ui.Rect) {
								drawAtelierIslandBgWithBypass(pt, r, p, radiusBadge, true)
							})
							miniIsland.Children(func() {
								ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
									ui.Box(c).Width(36).Height(7).Radius(3.5).Background(p.MessageSurface)
								})
								inkK := wallpaperTextContrastFactor(p.WallpaperTextClarity)
								lineA1 := float32(0.46) + 0.54*inkK
								lineA2 := float32(0.36) + 0.58*inkK
								ui.Column(c).FillWidth().Gap(3.5).Children(func() {
									ui.Box(c).FillWidth().Height(3.5).Radius(2).Background(p.Text.Alpha(clampF32(lineA1, 0, 1)))
									ui.Box(c).Width(56).Height(3.5).Radius(2).Background(p.TextSubtle.Alpha(clampF32(lineA2, 0, 0.96)))
								})
								ui.Spacer(c)
								dockTint := floatingDockGlassTint(p, false)
								ui.Row(c).FillWidth().Height(14).Radius(radiusBadge).Padding(0, 4).AlignItems(ui.Center).Justify(ui.End).
									Material(liquidDockMaterial(p, dockTint, frostedOpaqueFallback(dockTint), 0.46, true)).
									Border(1, floatingDockGlassBorder(p)).Children(func() {
									ui.Box(c).Size(6.5, 6.5).Radius(3.5).Background(p.Accent)
								})
							})
						})
					})
					if dragOver {
						ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().Gap(4).
							Background(p.Accent.Alpha(0.24)).Children(func() {
							ui.Icon(c, kubai.Upload()).FontSize(16).TextColor(ui.RGB(255, 255, 255))
							ui.Text(c, a.L("appearance.wallpaper_drop")).FontSize(10.5).FontWeight(620).TextColor(ui.RGB(255, 255, 255))
						})
					}
				})
			}

			renderHeroCopy := func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(8 * s).Children(func() {
					ui.Column(c).FillWidth().Gap(3 * s).Children(func() {
						ui.Row(c).FillWidth().Gap(7 * s).AlignItems(ui.Center).Wrap().Children(func() {
							ui.Text(c, a.L("appearance.wallpaper_custom")).FontSize(typeBody * s).FontWeight(600).TextColor(p.Text).SingleLine()
							badgeText := a.wallpaperDisplayName(activeRef)
							badgeBg := settingsGlassTint(p, 0.52, 0.44)
							badgeFg := p.TextMuted
							badgeBd := p.BorderSubtle
							if hasWP {
								badgeBg = p.AccentSurface
								badgeFg = p.Accent
								badgeBd = p.Accent.Alpha(0.32)
							}
							ui.Row(c).Height(20).Padding(0, 7).Radius(radiusPill).AlignItems(ui.Center).
								Background(badgeBg).Border(1, badgeBd).Shrink(0).Children(func() {
								ui.Text(c, badgeText).FontSize(10.5).FontWeight(580).TextColor(badgeFg).
									SingleLine().Ellipsis("…").MaxWidth(180)
							})
						})
						bodyText(c, a.L("appearance.wallpaper_desc")).FontSize(typeFootnote * s).TextColor(p.TextMuted)
					})
					ui.Row(c).FillWidth().Gap(7 * s).AlignItems(ui.Center).Wrap().Children(func() {
						settingsGlassButton(c, p, "wallpaper-choose-btn", a.L("appearance.wallpaper_choose"), kubai.Image(), false, func() {
							a.openWallpaperPicker()
						})
						settingsGlassButton(c, p, "wallpaper-paste-btn", a.L("appearance.wallpaper_paste"), kubai.Upload(), false, func() {
							a.pasteWallpaperFromClipboard(c)
						})
						if hasWP {
							settingsGlassButton(c, p, "wallpaper-clear-btn", a.L("appearance.wallpaper_clear"), kubai.X(), false, func() {
								a.settings.Wallpaper = ""
								a.saveSettingsDraft("")
							})
						}
					})
				})
			}

			heroWrap.Children(func() {
				if narrow {
					ui.Column(c).FillWidth().Gap(12 * s).Children(func() {
						renderPreviewCard(220, 112)
						renderHeroCopy()
					})
				} else {
					ui.Row(c).FillWidth().Gap(16 * s).AlignItems(ui.Center).Children(func() {
						renderPreviewCard(180, 104)
						renderHeroCopy()
					})
				}

				ui.Row(c.Key("wallpaper-gallery")).FillWidth().Gap(8 * s).Wrap().Children(func() {
					const tileW, tileH float32 = 82, 50
					selTileBorderW := float32(1.5)
					selTileBorderCol := p.Accent.Alpha(0.84)
					selCheckBg := p.PrimaryFill
					selCheckFg := p.PrimaryFg
					if p.Mono {
						if p.Dark {
							selTileBorderCol = ui.RGBA(255, 255, 255, 0.56)
						} else {
							selTileBorderCol = ui.RGBA(28, 32, 40, 0.58)
						}
					}

					// 1. Default (No wallpaper)
					noneSelected := activeRef == ""
					noneTile := ui.ButtonBase(c.Key("wallpaper-tile-none")).Label(a.L("appearance.wallpaper_default")).
						Size(tileW, tileH).Radius(radiusControl).Shrink(0).Cursor(ui.CursorPointer).Transition(p.Transition)
					if noneSelected {
						noneTile.Border(selTileBorderW, selTileBorderCol)
					} else if noneTile.Hovered() {
						noneTile.Border(1, p.BorderStrong)
					} else {
						noneTile.Border(1, p.Border)
					}
					purePal := p
					purePal.Wallpaper = nil
					roundedPreviewContent(c, noneTile, func(pt *ui.Painter, r ui.Rect) {
						drawThemeBackdropRounded(pt, r, purePal, 0)
					}, func() {
						ui.Row(c).Absolute().Bottom(0).Left(0).Right(0).Height(18).Padding(0, 6).
							AlignItems(ui.Center).Justify(ui.Start).Background(ui.RGBA(10, 14, 24, 0.44)).Children(func() {
							ui.Text(c, a.L("appearance.wallpaper_none")).FontSize(10).FontWeight(600).TextColor(ui.RGB(255, 255, 255)).SingleLine()
						})
						if noneSelected {
							ui.Box(c).Absolute().Top(4).Right(4).Size(15, 15).Radius(7.5).Center().
								Background(selCheckBg).Children(func() {
								ui.Icon(c, kubai.Check()).FontSize(9.5).TextColor(selCheckFg)
							})
						}
					}).OnClick(func() {
						if a.settings.Wallpaper != "" {
							a.settings.Wallpaper = ""
							a.saveSettingsDraft("")
						}
					})
					tooltip(c, noneTile, a.L("appearance.wallpaper_default"))

					// 2. Imported Custom Wallpapers
					for idx, wpPath := range a.settings.CustomWallpapers {
						path := wpPath
						if strings.TrimSpace(path) == "" {
							continue
						}
						sel := activeRef == path
						thumbSrc := a.resolveWallpaperSource(path, true)
						thumbPal := p
						thumbPal.Wallpaper = thumbSrc
						thumbPal.WallpaperFit = ui.Cover
						thumbPal.WallpaperBlur = 0
						thumbPal.GlassLevel = 0.85

						rmClicked := false
						name := a.wallpaperDisplayName(path)
						tile := ui.ButtonBase(c.Key(fmt.Sprintf("wallpaper-custom-%d", idx))).Label(name).
							Size(tileW, tileH).Radius(radiusControl).Shrink(0).Cursor(ui.CursorPointer).Transition(p.Transition)
						if sel {
							tile.Border(selTileBorderW, selTileBorderCol)
						} else if tile.Hovered() {
							tile.Border(1, p.BorderStrong)
						} else {
							tile.Border(1, p.Border)
						}
						hovered := tile.Hovered()
						roundedPreviewContent(c, tile, func(pt *ui.Painter, r ui.Rect) {
							drawThemeBackdropRounded(pt, r, thumbPal, 0)
						}, func() {
							ui.Row(c).Absolute().Bottom(0).Left(0).Right(0).Height(18).Padding(0, 5).
								AlignItems(ui.Center).Background(ui.RGBA(10, 14, 24, 0.52)).Children(func() {
								ui.Text(c, name).FontSize(9.5).FontWeight(560).TextColor(ui.RGB(255, 255, 255)).
									SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
							})
							if sel && !hovered {
								ui.Box(c).Absolute().Top(4).Right(4).Size(15, 15).Radius(7.5).Center().
									Background(selCheckBg).Children(func() {
									ui.Icon(c, kubai.Check()).FontSize(9.5).TextColor(selCheckFg)
								})
							}
							if hovered {
								rm := ui.ButtonBase(c.Key(fmt.Sprintf("wallpaper-custom-rm-%d", idx))).
									Label(a.L("appearance.wallpaper_remove")).
									Absolute().Top(3).Right(3).Size(16, 16).Radius(8).Center().
									Background(ui.RGBA(15, 23, 42, 0.78)).Cursor(ui.CursorPointer).Transition(p.Transition)
								if rm.Hovered() {
									rm.Background(p.Danger)
								}
								rm.Children(func() {
									ui.Icon(c, kubai.X()).FontSize(9.5).TextColor(ui.RGB(255, 255, 255))
								})
								if rm.Clicked() {
									rmClicked = true
									a.removeCustomWallpaper(path)
								}
							}
						})
						if tile.Clicked() && !rmClicked {
							a.settings.Wallpaper = path
							a.saveSettingsDraft("")
						}
						tooltip(c, tile, name)
					}

					// 3. Built-in Curated Procedural Presets
					for _, preset := range wallpaperPresets {
						pr := preset
						ref := wallpaperPresetRef(pr.ID)
						sel := activeRef == ref
						thumbSrc := a.resolveWallpaperSource(ref, true)
						thumbPal := p
						thumbPal.Wallpaper = thumbSrc
						thumbPal.WallpaperFit = ui.Cover
						thumbPal.WallpaperBlur = 0
						thumbPal.GlassLevel = 0.85

						lbl := a.L(pr.NameKey)
						tile := ui.ButtonBase(c.Key("wallpaper-preset-"+pr.ID)).Label(lbl).
							Size(tileW, tileH).Radius(radiusControl).Shrink(0).Cursor(ui.CursorPointer).Transition(p.Transition)
						if sel {
							tile.Border(selTileBorderW, selTileBorderCol)
						} else if tile.Hovered() {
							tile.Border(1, p.BorderStrong)
						} else {
							tile.Border(1, p.Border)
						}
						roundedPreviewContent(c, tile, func(pt *ui.Painter, r ui.Rect) {
							drawThemeBackdropRounded(pt, r, thumbPal, 0)
						}, func() {
							ui.Row(c).Absolute().Bottom(0).Left(0).Right(0).Height(18).Padding(0, 5).
								AlignItems(ui.Center).Background(ui.RGBA(10, 14, 24, 0.48)).Children(func() {
								ui.Text(c, lbl).FontSize(9.5).FontWeight(580).TextColor(ui.RGB(255, 255, 255)).
									SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
							})
							if sel {
								ui.Box(c).Absolute().Top(4).Right(4).Size(15, 15).Radius(7.5).Center().
									Background(selCheckBg).Children(func() {
									ui.Icon(c, kubai.Check()).FontSize(9.5).TextColor(selCheckFg)
								})
							}
						}).OnClick(func() {
							if a.settings.Wallpaper != ref {
								a.settings.Wallpaper = ref
								a.saveSettingsDraft("")
							}
						})
						tooltip(c, tile, lbl)
					}

					// 4. Quick "+ Add" dashed tile
					addTile := ui.ButtonBase(c.Key("wallpaper-tile-add")).Label(a.L("appearance.wallpaper_add_tip")).
						Size(tileW, tileH).Radius(radiusControl).Center().Column().Gap(3).Shrink(0).
						Border(1, p.BorderStrong).BorderStyle(ui.BorderDashed).
						Cursor(ui.CursorPointer).Transition(p.Transition)
					if addTile.Hovered() {
						addTile.Background(settingsGlassControlBg(p, true)).BorderColor(p.Accent)
					} else {
						addTile.Background(settingsGlassTint(p, 0.34, 0.28))
					}
					addTile.Children(func() {
						icCol := p.IconMuted
						if addTile.Hovered() {
							icCol = p.Accent
						}
						ui.Icon(c, kubai.Plus()).FontSize(14).TextColor(icCol)
						ui.Text(c, a.L("appearance.wallpaper_add")).FontSize(10).FontWeight(560).TextColor(p.TextMuted).SingleLine()
					}).OnClick(func() {
						a.openWallpaperPicker()
					})
					tooltip(c, addTile, a.L("appearance.wallpaper_choose_title"))
				})
			})
		},
	}

	if hasWP {
		rows = append(rows,
			func() { a.settingsWallpaperBlurRow(c, p, narrow, curBlur, reduceMotion) },
			func() { a.settingsWallpaperTextClarityRow(c, p, narrow, curClarity, reduceMotion) },
			func() {
				fitCover := a.L("appearance.wallpaper_fit_cover")
				fitContain := a.L("appearance.wallpaper_fit_contain")
				curFit := fitCover
				if normalizeWallpaperFit(a.settings.WallpaperFit) == "contain" {
					curFit = fitContain
				}
				settingRow(c, nil, a.L("appearance.wallpaper_fit"), a.L("appearance.wallpaper_fit_desc"), func() {
					if picked, ok := segmented(c, "wallpaper-fit-seg", []string{fitCover, fitContain}, curFit, 25*s); ok && picked != curFit {
						if picked == fitContain {
							a.settings.WallpaperFit = "contain"
						} else {
							a.settings.WallpaperFit = "cover"
						}
						a.saveSettingsDraft("")
					}
				}, nil)
			},
		)
	}

	settingsGroup(c, "wallpaper-panel", a.L("appearance.wallpaper"), "", rows...)
}

func (a *App) settingsWallpaperBlurRow(c *ui.Context, p palette, narrow bool, curPct int, reduceMotion bool) {
	s := uiScale(c)
	solidGlass := glassIsSolid(p.GlassLevel)

	renderControls := func() {
		ui.Row(c.Key("wallpaper-blur-controls")).AlignItems(ui.Center).Gap(10 * s).Shrink(0).Children(func() {
			sliderW := float32(168) * s
			if narrow {
				sliderW = 140 * s
			}
			a.renderAtelierSlider(c, p, "wallpaper-blur-slider", a.L("appearance.wallpaper_blur"),
				&a.wallpaperBlurVal, &a.wallpaperBlurDragging, sliderW, defaultWallpaperBlur, reduceMotion,
				func(val int) {
					if val != a.wallpaperBlurPref() {
						a.setWallpaperBlurPref(val)
						a.saveSettingsDraft("")
					}
				})

			ui.Text(c, fmt.Sprintf("%d%%", curPct)).
				FontSize(typeFootnote * s).FontWeight(600).TextColor(p.Text).
				FontFeatures("tnum").MinWidth(38).TextAlign(ui.End).SingleLine().Shrink(0)

			isDefault := curPct == defaultWallpaperBlur
			resetBtn := ui.ButtonBase(c.Key("wallpaper-blur-reset")).
				Label(a.L("appearance.wallpaper_blur_reset")).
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
				a.setWallpaperBlurPref(defaultWallpaperBlur)
				a.wallpaperBlurVal = float64(defaultWallpaperBlur)
				a.saveSettingsDraft("")
			})
		})
	}

	ui.Column(c).FillWidth().Padding(13*s, settingPadX*s).Gap(10 * s).Children(func() {
		renderDesc := func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(3 * s).Children(func() {
				ui.Text(c, a.L("appearance.wallpaper_blur")).FontSize(typeBody * s).FontWeight(600).TextColor(p.Text)
				bodyText(c, a.L("appearance.wallpaper_blur_desc")).FontSize(typeFootnote * s).TextColor(p.TextMuted)
				if solidGlass {
					ui.Row(c).Gap(8 * s).AlignItems(ui.Center).Wrap().Children(func() {
						ui.Text(c, a.L("appearance.wallpaper_solid_hint")).FontSize(typeCaption * s).TextColor(p.Warning)
						settingsGlassButton(c, p, "wallpaper-restore-glass", a.L("appearance.wallpaper_restore_glass"), kubai.RotateCcw(), false, func() {
							a.setGlassTransparencyPref(defaultGlassTransparency)
							a.glassSliderVal = float64(defaultGlassTransparency)
							a.saveSettingsDraft("")
						})
					})
				}
			})
		}
		if narrow {
			renderDesc()
			renderControls()
		} else {
			ui.Row(c).FillWidth().Gap(18 * s).AlignItems(ui.Center).Children(func() {
				renderDesc()
				renderControls()
			})
		}
	})
}

func (a *App) settingsWallpaperTextClarityRow(c *ui.Context, p palette, narrow bool, curPct int, reduceMotion bool) {
	s := uiScale(c)
	renderControls := func() {
		ui.Row(c.Key("wallpaper-clarity-controls")).AlignItems(ui.Center).Gap(10 * s).Shrink(0).Children(func() {
			settingsSliderPreview(c, p, "wallpaper-clarity-preview", func(pt *ui.Painter, r ui.Rect) {
				drawThemeBackdropRounded(pt, r, p, 0)
			}, func() {
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Aa").FontSize(12).FontWeight(650).TextColor(p.Text).SingleLine()
					ui.Text(c, "Bb").FontSize(11).FontWeight(520).TextColor(p.TextMuted).SingleLine()
				})
			})

			sliderW := float32(168) * s
			if narrow {
				sliderW = 140 * s
			}
			a.renderAtelierSlider(c, p, "wallpaper-clarity-slider", a.L("appearance.text_clarity"),
				&a.wallpaperTextClarityVal, &a.wallpaperTextClarityDragging, sliderW, defaultWallpaperTextClarity, reduceMotion,
				func(val int) {
					if val != a.wallpaperTextClarityPref() {
						a.setWallpaperTextClarityPref(val)
						a.saveSettingsDraft("")
					}
				})

			ui.Text(c, fmt.Sprintf("%d%%", curPct)).
				FontSize(typeFootnote * s).FontWeight(600).TextColor(p.Text).
				FontFeatures("tnum").MinWidth(38).TextAlign(ui.End).SingleLine().Shrink(0)

			isDefault := curPct == defaultWallpaperTextClarity
			resetBtn := ui.ButtonBase(c.Key("wallpaper-clarity-reset")).
				Label(a.L("appearance.text_clarity_reset")).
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
				a.setWallpaperTextClarityPref(defaultWallpaperTextClarity)
				a.wallpaperTextClarityVal = float64(defaultWallpaperTextClarity)
				a.saveSettingsDraft("")
			})
		})
	}

	ui.Column(c).FillWidth().Padding(13*s, settingPadX*s).Gap(10 * s).Children(func() {
		if narrow {
			ui.Column(c).FillWidth().Gap(3 * s).Children(func() {
				ui.Text(c, a.L("appearance.text_clarity")).FontSize(typeBody * s).FontWeight(600).TextColor(p.Text)
				bodyText(c, a.L("appearance.text_clarity_desc")).FontSize(typeFootnote * s).TextColor(p.TextMuted)
			})
			renderControls()
		} else {
			ui.Row(c).FillWidth().Gap(18 * s).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(3 * s).Children(func() {
					ui.Text(c, a.L("appearance.text_clarity")).FontSize(typeBody * s).FontWeight(600).TextColor(p.Text)
					bodyText(c, a.L("appearance.text_clarity_desc")).FontSize(typeFootnote * s).TextColor(p.TextMuted)
				})
				renderControls()
			})
		}
	})
}
