package nativeui

import (
	"context"
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/i18n"
	"github.com/Viking602/YoloMCL/internal/launcher"
)

type overviewPresentation struct {
	key    string
	root   launcher.Instance
	status launcher.InstanceStatus
}

// The overview only consumes cached data. Folder scans and thumbnail decoding
// use the existing background workers, including when switching cold packs.
func (a *App) instanceOverview(c *ui.Context, r launcher.Instance) {
	s := uiScale(c)
	if a.instStatusKey != r.ID+"|"+r.SelectedVersion {
		a.loadInstanceStatus()
	}
	st := a.instStatus
	a.autoCheckPack(r)
	requested := a.instStatusKey
	display := &a.overviewDisplay
	holding := st.Dir == "" && a.instStatusErr == "" && display.key != ""
	if holding {
		r, st = display.root, display.status
	} else if st.Dir != "" {
		display.key, display.root, display.status = requested, r, st
	}
	a.overviewHolding = holding
	defer func() { a.overviewHolding = false }()
	// The fixed overview canvas fits the viewport, so keep the dashboard grid
	// instead of turning small windows into a vertically scrolling page.
	narrow := false
	ui.Box(c.Key("overview-stage")).Label("概览过渡区域").FillWidth().Children(func() {
		ui.Column(c.Key("overview")).Label("整合包概览").FillWidth().Gap(16 * s).Children(func() {
			if a.instStatusErr != "" && st.Dir == "" {
				emptyState(c, "overview-error", "info", a.L("overview.couldn_t_read_this_instance"), a.instStatusErr, func() {
					if button(c, "overview-retry", a.L("overview.reload_overview"), "refresh", true, false) {
						a.loadInstanceStatus()
					}
				})
				return
			}
			a.ovStats(c, r, st, narrow)
			moments := []func(){func() { a.ovWorld(c, r, st) }, func() { a.ovServer(c, st) }, func() { a.ovScreenshot(c, r, st) }}
			if narrow {
				for i, panel := range moments {
					ui.Row(c.Key(fmt.Sprint("ov-moment-", i))).FillWidth().Height(260 * s).Shrink(0).Children(panel)
				}
			} else {
				ui.Row(c.Key("ov-moments")).FillWidth().Height(260 * s).Shrink(0).Gap(16 * s).AlignItems(ui.Stretch).Children(func() {
					for _, panel := range moments {
						panel()
					}
				})
			}
			// Reserve the full row height for every pack, including cold reads.
			// Storage categories and pack actions must not move the panel footer.
			ovPair(c, "ov-details", narrow, 340, func() {
				a.ovPanel(c, "ov-run", a.L("overview.runtime"), st, func() {
					if iconOnlyButton(c, "ov-config", "settings", a.L("overview.version_settings"), btnSm*s, false) && a.overviewActionReady("ov-run") {
						a.setInstTab("settings")
					}
				}, func() {
					var version *launcher.VersionSummary
					for i := range r.Versions {
						if r.Versions[i].ID == r.SelectedVersion {
							version = &r.Versions[i]
							break
						}
					}
					a.ovRuntime(c, r, version, st)
					if r.Pack != nil {
						a.ovPackActions(c, r)
					} else if version != nil && loaderKey(version.Loader) == "horizon" {
						a.ovHorizonActions(c, r, *version)
					}
					ui.Spacer(c).Grow(1)
					a.ovLastSession(c, r, st)
				})
			}, func() {
				a.ovPanel(c, "ov-dir", a.L("overview.storage"), st, func() {
					text := "—"
					if st.StoragePending {
						text = a.L("overview.calculating")
					} else if st.Dir != "" {
						text = fmtSize(st.Total)
					}
					a.fadeNumber(c, "storage-total", text, typeHeadline*s, 700, ink, true).Width(104 * s)
					if iconOnlyButton(c, "ov-refresh", "refresh", a.L("overview.refresh_overview"), btnSm*s, false) && a.overviewActionReady("ov-dir") {
						a.refreshInstanceStatus(true)
					}
				}, func() { a.ovDir(c, st, r, false) })
			})
		})
	})
}

func ovPair(c *ui.Context, key string, narrow bool, height float32, left, right func()) {
	s := uiScale(c)
	if narrow {
		ui.Column(c.Key(key)).FillWidth().Gap(16 * s).Children(func() {
			ui.Row(c.Key(key + "-first")).FillWidth().Height(height * s).Shrink(0).Children(left)
			ui.Row(c.Key(key + "-second")).FillWidth().Height(height * s).Shrink(0).Children(right)
		})
		return
	}
	ui.Row(c.Key(key)).FillWidth().Height(height * s).Shrink(0).Gap(16 * s).AlignItems(ui.Stretch).Children(func() {
		left()
		right()
	})
}

func (a *App) ovStats(c *ui.Context, r launcher.Instance, st launcher.InstanceStatus, narrow bool) {
	s := uiScale(c)
	ready := st.Dir != ""
	count := func(n int) string {
		if !ready {
			return "—"
		}
		return strconv.Itoa(n)
	}
	modHint := a.L("overview.manage_installed_mods")
	if ready {
		modHint = fmt.Sprintf(a.L("overview.enabled"), st.EnabledMods)
	}
	play, playHint := "—", a.L("overview.tracked_when_launched_here")
	if st.Play.Launches > 0 {
		play = durText(a, st.Play.TotalSec)
		playHint = fmt.Sprintf(a.L("overview.recorded_launches"), st.Play.Launches)
	}
	visualHint := a.L("overview.resource_packs_and_shaders")
	if ready {
		visualHint = fmt.Sprintf(a.L("overview.packs_shaders"), st.ResourcePacks, st.Shaders)
	}
	items := []struct {
		key, title, value, hint, icon, tab string
		tone                               ui.Color
	}{
		{"mods", a.L("overview.installed_mods"), count(st.Mods), modHint, "mods", "mods", accent},
		{"worlds", a.L("overview.local_worlds"), count(st.Saves), a.L("overview.manage_saves_and_backups"), "globe", "worlds", successInk},
		{"visuals", a.L("overview.visual_extras"), count(st.ResourcePacks + st.Shaders), visualHint, "layers", "resourcepack", accentViolet},
		{"play", a.L("overview.play_time"), play, playHint, "gamepad", "logs", accentIndigo},
	}
	cols := 4
	if narrow {
		cols = 2
	}
	ui.Column(c.Key("ov-stats")).FillWidth().Gap(12 * s).Children(func() {
		for start := 0; start < len(items); start += cols {
			ui.Row(c).FillWidth().Height(108 * s).Shrink(0).Gap(12 * s).Children(func() {
				for _, it := range items[start:min(start+cols, len(items))] {
					p := activePalette
					b := ui.ButtonBase(c.Key("ov-stat-"+it.key)).Label(it.title).Grow(1).Basis(0).MinWidth(0).FillHeight().Clip().Padding(16*s, 16*s).Radius(radiusCard).Cursor(ui.CursorPointer)
					if glassIsSolid(p.GlassLevel) {
						bg := p.SurfaceRaised
						if b.Hovered() {
							bg = p.SurfaceHover
						}
						b.Background(b.AnimateColor("bg", bg, fastAnim)).Border(1, p.Border)
					} else {
						mat := settingsGlassCardMaterial(p)
						bd := settingsGlassCardBorder(p)
						if b.Hovered() {
							mat = translucentGlassMaterial(p, settingsSurfaceBase(p).Mix(it.tone, 0.14), 0.64, 0.56)
							bd = settingsGlassHoverBorder(p)
						}
						b.Material(mat).Border(1, bd).Shadow(0, 2*s, 10*s, 0, settingsGlassCardShadow(p))
					}
					if b.Children(func() {
						ui.Column(c).Fill().Gap(8 * s).Children(func() {
							ui.Row(c).FillWidth().Gap(8 * s).AlignItems(ui.Center).Children(func() {
								ui.Icon(c, icons[it.icon]).Size(13*s, 13*s).TextColor(it.tone).Shrink(0)
								ui.Text(c, it.title).FontSize(typeFootnote * s).TextColor(muted).SingleLine().Grow(1).MinWidth(0)
							})
							key := "stat-value-" + it.key
							a.rollNumber(c, key, it.value, typeDisplay*s, 750, ink).FillWidth()
							hintKey := "stat-hint-" + it.key
							tooltip(c, a.fadeNumber(c, hintKey, it.hint, typeCaption*s, 400, muted).FillWidth(), it.hint)
						})
					}).Clicked() && a.overviewActionReady("stat-value-"+it.key) {
						a.setInstTab(it.tab)
					}
				}
			})
		}
	})
}

func (a *App) ovWorld(c *ui.Context, r launcher.Instance, st launcher.InstanceStatus) {
	s := uiScale(c)
	signature := struct {
		Ready, Present bool
		World          launcher.World
		IconScope      string
	}{Ready: st.Dir != ""}
	if w := st.RecentWorld; w != nil {
		signature.Present, signature.World = true, *w
		// Size and backup counts animate in their own child slots.
		signature.World.Size, signature.World.Backups = 0, 0
		if w.HasIcon {
			signature.IconScope = r.ID + "|" + r.SelectedVersion
		}
	}
	r, st = swappedOverviewPanel(a, c, "ov-world", signature, r, st)
	a.resetContentChildren("ov-world", "world-size", "world-backups")
	a.ovPanel(c, "ov-world", a.L("overview.recent_world"), st, func() {
		if fixedButton(c, "ov-worlds", a.L("overview.all_worlds"), "chevron", 0, btnSm*s, false, false) && a.overviewActionReady("ov-world") {
			a.setInstTab("worlds")
		}
	}, func() {
		if st.Dir == "" {
			ovLoading(c)
			return
		}
		w := st.RecentWorld
		if w == nil {
			emptyPanel(c, "world-empty", "world", a.L("overview.no_worlds_yet"), a.L("overview.create_and_play_a_world_to_see_your"))
			return
		}
		ui.Row(c).FillWidth().PaddingY(12 * s).Gap(16 * s).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(72*s, 72*s).Shrink(0).Radius(radiusCard).Clip().Background(successSoft).Center().Children(func() {
				var img ui.ImageSource
				if w.HasIcon {
					id, ver, dir := r.ID, r.SelectedVersion, w.Dir
					img = a.localIcon("world:"+id+":"+ver+":"+dir, func() ([]byte, error) { return a.service.WorldIcon(id, ver, dir) })
				}
				if img != nil {
					image := ui.Image(c.Key("world-preview-ready"), img).Size(72*s, 72*s).Fit(ui.Cover)
					if !c.Preferences().ReduceMotion {
						image.Transition(ui.ElementTransition{Animation: &motionEnter, Enter: &ui.Motion{Opacity: 0}})
					}
				} else {
					ui.Icon(c, icons["cube"]).Size(32*s, 32*s).TextColor(successInk)
				}
			})
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(8 * s).Children(func() {
				tooltip(c, ui.Text(c, w.Name).FontSize(typeTitle1*s).FontWeight(700).TextColor(ink).SingleLine().FillWidth(), w.Name)
				ui.Row(c).FillWidth().Gap(8 * s).AlignItems(ui.Center).Children(func() {
					if mode, ok := i18n.Lookup(a.isEN(), "world.mode."+w.Mode); ok {
						quietTag(c, mode, successInk)
					}
					ui.Text(c, a.L("overview.played")+agoText(a, w.LastPlayed)).FontSize(typeFootnote * s).TextColor(muted).SingleLine().Grow(1).MinWidth(0)
				})
			})
		})
		ui.Row(c).FillWidth().Height(64*s).Shrink(0).Padding(12*s, 16*s).Gap(20*s).Radius(radiusControl).Background(settingsGlassTint(activePalette, 0.44, 0.36)).Border(1, activePalette.BorderSubtle).Children(func() {
			size := fmtSize(w.Size)
			if st.StoragePending {
				size = a.L("overview.calculating")
			}
			for _, it := range [][3]string{
				{a.L("overview.world_size"), size, "world-size"},
				{a.L("overview.local_backups"), fmt.Sprintf(a.L("overview.saved"), w.Backups), "world-backups"},
			} {
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4 * s).Children(func() {
					ui.Text(c, it[0]).FontSize(typeCaption * s).TextColor(muted).SingleLine()
					a.fadeNumber(c, it[2], it[1], typeCallout*s, 650, ink).FillWidth()
				})
			}
		})
		ui.Spacer(c).Grow(1)
		ui.Row(c).FillWidth().Height(30 * s).Shrink(0).AlignItems(ui.Center).Children(func() {
			tooltip(c, ui.Text(c, w.Dir).FontSize(typeCaption*s).TextColor(muted).SingleLine().Grow(1).Basis(0).MinWidth(0), w.Dir)
			if fixedButton(c, "ov-world-backups", a.L("overview.manage_backups"), "folder", 0, btnSm*s, false, false) && a.overviewActionReady("ov-world") {
				a.setInstTab("worlds")
				a.wv.open = w.Dir
			}
		})
	})
}

func (a *App) ovScreenshot(c *ui.Context, r launcher.Instance, st launcher.InstanceStatus) {
	s := uiScale(c)
	imageKey := ""
	if st.LatestShot != nil {
		imageKey = overviewShotKey(r, *st.LatestShot)
	}
	signature := struct {
		Ready    bool
		Count    int
		ImageKey string
	}{st.Dir != "", st.Screenshots, imageKey}
	r, st = swappedOverviewPanel(a, c, "ov-shot", signature, r, st)
	a.ovPanel(c, "ov-shot", a.L("overview.screenshots"), st, func() {
		if st.Screenshots > 0 {
			quietTag(c, fmt.Sprintf(a.L("storage.count.screenshots"), st.Screenshots), muted)
		}
		if iconOnlyButton(c, "ov-shots-open", "folder", a.L("overview.open_screenshots_folder"), btnSm*s, false) && a.overviewActionReady("ov-shot") {
			a.openSub("screenshots")
		}
	}, func() {
		if st.Dir == "" {
			ovLoading(c)
			return
		}
		if st.LatestShot == nil {
			title, hint := a.L("overview.no_screenshots_yet"), a.L("overview.press_f2_in_game_to_save_a_moment")
			if st.Screenshots > 0 {
				title, hint = a.L("overview.screenshot_preview_unavailable"), a.L("overview.open_the_folder_to_view_the_original")
			}
			emptyPanel(c, "screenshot-empty", "image", title, hint)
			return
		}
		shot := st.LatestShot
		id, ver, file := r.ID, r.SelectedVersion, shot.File
		img := a.localIcon(overviewShotKey(r, *shot), func() ([]byte, error) { return a.service.ScreenshotPreview(id, ver, file) })
		ui.Box(c.Key("ov-shot-image")).FillWidth().Grow(1).Basis(0).MinHeight(0).Radius(radiusControl).Clip().Background(accentSoft).Children(func() {
			if img != nil {
				image := ui.Image(c.Key("screenshot-preview-ready"), img).Absolute().Left(0).Top(0).Right(0).Bottom(0).Fit(ui.Cover)
				if !c.Preferences().ReduceMotion {
					image.Transition(ui.ElementTransition{Animation: &motionEnter, Enter: &ui.Motion{Opacity: 0}})
				}
				return
			}
			ui.Image(c, landscape).Absolute().Left(0).Top(0).Right(0).Bottom(0).Fit(ui.Cover).Opacity(.16)
			ui.Column(c).Fill().Center().PaddingX(16 * s).Gap(8 * s).Children(func() {
				title, hint := a.L("overview.latest_screenshot"), a.L("overview.open_the_folder_to_view_the_original")
				ui.Text(c, title).FontSize(typeTitle * s).FontWeight(650).TextColor(ink).SingleLine()
				ui.Text(c, hint).FontSize(typeFootnote * s).TextColor(muted).SingleLine().FillWidth().TextAlign(ui.Center)
			})
		})
		ui.Row(c).FillWidth().Height(26 * s).Shrink(0).Gap(12 * s).AlignItems(ui.Center).Children(func() {
			text, date := shot.File, agoText(a, shot.Modified)
			tooltip(c, ui.Text(c, text).FontSize(typeCaption*s).TextColor(muted).SingleLine().Grow(1).Basis(0).MinWidth(0), text)
			ui.Text(c, date).FontSize(typeCaption * s).TextColor(muted).NoWrap().Shrink(0)
		})
	})
}

func overviewShotKey(r launcher.Instance, shot launcher.InstanceScreenshot) string {
	return fmt.Sprintf("screenshot:%s:%s:%s:%d:%d", r.ID, r.SelectedVersion, shot.File, shot.Modified.UnixNano(), shot.Size)
}

// Card surfaces and titles stay mounted. Only a changed content slot transitions.
func (a *App) ovPanel(c *ui.Context, key, title string, st launcher.InstanceStatus, actions, content func()) {
	ovRegion(c, key, title, func() {
		if actions != nil {
			ui.Row(c.Key(key + "-actions")).Gap(space2 * uiScale(c)).AlignItems(ui.Center).Children(actions)
		}
	}, func() {
		a.contentBody(c, key).Grow(1).MinHeight(0).Gap(4 * uiScale(c)).Children(content)
	})
}

func ovLoading(c *ui.Context) {
	s := uiScale(c)
	ui.Column(c).Label("概览加载占位").FillWidth().Grow(1).MinHeight(0).PaddingY(12 * s).Gap(12 * s).Children(func() {
		skeleton(c, "icon").Size(44*s, 44*s)
		for i, width := range []float32{.72, .48, .60} {
			ui.Row(c).FillWidth().Height(10 * s).Children(func() {
				skeleton(c, fmt.Sprint("line-", i)).Grow(width).Basis(0).FillHeight()
				ui.Spacer(c).Grow(1 - width).Basis(0)
			})
		}
	})
}

// Runs with the status scan's cancellation token, off the UI thread.
// Reports whether any thumbnail was newly decoded and requires a redraw.
func (a *App) prepareOverviewImages(ctx context.Context, id, ver string, st launcher.InstanceStatus) bool {
	loaded := false
	prepare := func(key string, read func() ([]byte, error)) {
		a.imageMu.Lock()
		known := a.cachedImageLocked(key) != nil || a.imagePendingLocked(key) || !a.imageRetry[key].IsZero()
		if known || ctx.Err() != nil {
			a.imageMu.Unlock()
			return
		}
		a.reserveImageLocked(key, ctx)
		a.imageMu.Unlock()
		a.loadLocalImage(ctx, key, read)
		loaded = true
	}
	if world := st.RecentWorld; world != nil && world.HasIcon {
		prepare("world:"+id+":"+ver+":"+world.Dir, func() ([]byte, error) { return a.service.WorldIcon(id, ver, world.Dir) })
	}
	if shot := st.LatestShot; shot != nil {
		r := launcher.Instance{Root: launcher.Root{ID: id, SelectedVersion: ver}}
		prepare(overviewShotKey(r, *shot), func() ([]byte, error) { return a.service.ScreenshotPreview(id, ver, shot.File) })
	}
	return loaded
}

func (a *App) ovLastSession(c *ui.Context, r launcher.Instance, st launcher.InstanceStatus) {
	s := uiScale(c)
	title, detail, tone := a.L("overview.no_recorded_sessions"), a.L("overview.launch_to_start_recording_sessions"), muted
	switch {
	case verRunning(&r):
		title, detail, tone = a.L("overview.game_is_running"), a.L("overview.view_live_output_in_logs"), successInk
	case st.Play.Launches > 0:
		title = a.L("overview.last_played") + durText(a, st.Play.LastSec)
		detail = agoText(a, st.Play.LastStart)
		if st.Play.LastExit == "crashed" {
			title, tone = a.L("overview.last_session_crashed"), danger
		} else if st.Play.LastExit == "exited" || st.Play.LastExit == "stopped" {
			detail += a.L("overview.finished")
		}
	case !st.LastLog.IsZero():
		title, detail = a.L("overview.recent_log"), agoText(a, st.LastLog)
	}
	b := ui.ButtonBase(c.Key("ov-last-session")).Font(uiSansFamily()).Label(a.L("overview.view_session_logs")).FillWidth().Height(58*s).Shrink(0).Padding(12*s, 12*s).Gap(12 * s).Radius(radiusControl).Background(raised).AlignItems(ui.Center)
	if b.Children(func() {
		ui.Box(c).Size(30*s, 32*s).Radius(radiusBadge).Background(panel).Border(1, line).Shrink(0).Center().Children(func() {
			ui.Icon(c, icons["terminal"]).Size(16*s, 16*s).TextColor(tone)
		})
		text := swappedContent(a, c, "last-session-text", [2]string{title, detail}, [2]string{title, detail})
		a.contentBody(c, "last-session-text").Grow(1).Basis(0).MinWidth(0).Gap(4 * s).Children(func() {
			ui.Text(c, text[0]).FontSize(typeFootnote * s).FontWeight(600).TextColor(tone).SingleLine().FillWidth()
			ui.Text(c, text[1]).FontSize(typeCaption * s).TextColor(muted).SingleLine().FillWidth()
		})
		ui.Icon(c, icons["chevron"]).Size(10*s, 10*s).TextColor(muted).Shrink(0)
	}).Clicked() && a.overviewActionReady("last-session-text") {
		a.setInstTab("logs")
	}
}
