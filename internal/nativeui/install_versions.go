package nativeui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

func minecraftKindKey(kind string) string {
	switch kind {
	case "release":
		return "release"
	case "snapshot":
		return "snapshot"
	case "old_beta":
		return "old_beta"
	case "old_alpha":
		return "old_alpha"
	}
	return "other"
}

func minecraftKind(kind string) string {
	switch minecraftKindKey(kind) {
	case "release":
		return "正式版"
	case "snapshot":
		return "快照 / 预发布"
	case "old_beta":
		return "历史 Beta"
	case "old_alpha":
		return "历史 Alpha"
	}
	return "其他版本"
}

func filterMinecraftVersions(items []launcher.MinecraftVersion, kind, query string) []launcher.MinecraftVersion {
	out := []launcher.MinecraftVersion{}
	query = strings.ToLower(strings.TrimSpace(query))
	targetKey := normalizeVersionKindKey(kind)
	for _, item := range items {
		itemKey := minecraftKindKey(item.Type)
		if targetKey != "all" && itemKey != targetKey {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(item.ID+" "+item.Type+" "+minecraftKind(item.Type)+" "+itemKey), query) {
			continue
		}
		out = append(out, item)
	}
	return out
}

// loadManifest publishes immutable slices. Keep just the current filter and
// selection, not every query the user has typed. Older list callbacks may still
// hold their rows, so a cache miss never overwrites the previous result.
type installManifestView struct {
	first       *launcher.MinecraftVersion
	count       int
	latest      string
	kind, query string
	filtered    []launcher.MinecraftVersion
	selectedID  string
	selected    *launcher.MinecraftVersion
	selectedSet bool
}

func (a *App) installManifestView() *installManifestView {
	v := &a.installManifestCache
	items := a.minecraftVersions
	var first *launcher.MinecraftVersion
	if len(items) != 0 {
		first = &items[0]
	}
	if v.first != first || v.count != len(items) {
		*v = installManifestView{first: first, count: len(items)}
		for i := range items {
			if items[i].Type == "release" {
				v.latest = items[i].ID
				break
			}
		}
	}
	return v
}

// filteredMinecraftVersions returns read-only rows in manifest order.
func (a *App) filteredMinecraftVersions() []launcher.MinecraftVersion {
	v := a.installManifestView()
	if v.filtered == nil || v.kind != a.versionKind || v.query != a.versionQuery {
		v.filtered = filterMinecraftVersions(a.minecraftVersions, a.versionKind, a.versionQuery)
		v.kind, v.query = a.versionKind, a.versionQuery
	}
	return v.filtered
}

func (a *App) applyMinecraftFilter() {
	items := a.filteredMinecraftVersions()
	previous := a.form.Minecraft
	if !slices.ContainsFunc(items, func(v launcher.MinecraftVersion) bool { return v.ID == previous }) {
		a.form.Minecraft = ""
		if len(items) > 0 {
			a.form.Minecraft = items[0].ID
		}
	}
	if previous != a.form.Minecraft {
		a.installVerScrollPending = true
		a.loadLoaderVersions()
	}
}

func (a *App) loadManifest() {
	if a.manifestLoading || a.service == nil {
		return
	}
	a.manifestRevision++
	revision := a.manifestRevision
	a.manifestLoading = true
	a.manifestError = ""
	ready := a.firstFrame
	a.bgWG.Add(1)
	go func() {
		defer a.bgWG.Done()
		if !waitForFirstFrame(a.ctx, ready) {
			return
		}
		ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
		defer cancel()
		manifest, e := a.service.Manifest(ctx)
		a.post(func() {
			if revision != a.manifestRevision {
				return
			}
			a.manifestLoading = false
			if e != nil {
				a.manifestError = a.friendlyErr(e)
				return
			}
			a.minecraftVersions = manifest.Versions
			a.installManifestCache = installManifestView{} // drop old rows even if the installer is closed
			if a.dialog != "install" || !a.dialogOpen {
				return
			}
			if a.form.Minecraft == "" {
				a.form.Minecraft = manifest.Latest.Release
				a.dialogInitial.Minecraft = a.form.Minecraft
			}
			a.installVerScrollPending = true
			a.applyMinecraftFilter()
		})
	}()
}

func (a *App) loadLoaderVersions() {
	a.requestLoaderVersions(false)
}

func (a *App) requestLoaderVersions(refresh bool) {
	a.loaderRevision++
	revision := a.loaderRevision
	a.loaders = nil
	a.loaderError = ""
	a.loaderLoading = false
	a.horizonTargetMC = ""
	a.form.LoaderVersion = ""
	loader, mc := loaderKey(a.form.Loader), a.form.Minecraft
	if loader == "vanilla" || mc == "" || a.service == nil {
		return
	}
	a.loaderLoading = true
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
		defer cancel()
		var items []string
		var horizonMC string
		var e error
		if loader == "horizon" {
			items, horizonMC, e = a.service.HorizonLoaderVersions(ctx, mc, refresh)
		} else {
			items, e = a.service.LoaderVersions(ctx, loader, mc)
		}
		a.post(func() {
			if revision != a.loaderRevision || a.dialog != "install" {
				return
			}
			a.loaderLoading = false
			a.horizonTargetMC = horizonMC
			if e != nil {
				a.loaderError = a.friendlyErr(e)
				return
			}
			a.loaders = items
			if len(items) > 0 {
				a.form.LoaderVersion = items[0]
				a.dialogInitial.LoaderVersion = a.form.LoaderVersion
			}
		})
	}()
}

func (a *App) selectedMinecraftVersion() *launcher.MinecraftVersion {
	v := a.installManifestView()
	if !v.selectedSet || v.selectedID != a.form.Minecraft {
		v.selectedSet, v.selectedID, v.selected = true, a.form.Minecraft, nil
		for i := range a.minecraftVersions {
			if a.minecraftVersions[i].ID == v.selectedID {
				v.selected = &a.minecraftVersions[i]
				break
			}
		}
	}
	return v.selected
}

func (a *App) latestReleaseVersionID() string {
	return a.installManifestView().latest
}

func (a *App) versionKindShort(kind string) string {
	switch minecraftKindKey(kind) {
	case "release":
		return a.L("install.kind_short.release")
	case "snapshot":
		return a.L("install.kind_short.snapshot")
	case "old_beta":
		return a.L("install.kind_short.old_beta")
	case "old_alpha":
		return a.L("install.kind_short.old_alpha")
	default:
		return a.L("install.kind_short.other")
	}
}

func (a *App) installVersionRail(c *ui.Context, railW float32) {
	s := uiScale(c)
	t := a.tr()
	items := a.filteredMinecraftVersions()
	latestRelease := a.latestReleaseVersionID()
	showKindTag := normalizeVersionKindKey(a.versionKind) == "all"

	p := activePalette
	atelierSidebarIsland(c, "install-version-rail", railW, func(col ui.Element) {
		col.Children(func() {
			// Rail header, search box and category filter.
			ui.Column(c).FillWidth().Shrink(0).Padding(16*s, 14*s, 12*s, 16*s).Gap(10 * s).Children(func() {
				ui.Row(c).FillWidth().Gap(8 * s).AlignItems(ui.Center).Children(func() {
					ui.Text(c, t.InstallMCLabel).FontSize(typeSubhead * s).FontWeight(700).TextColor(ink).SingleLine().Grow(1).MinWidth(0)
					if len(a.minecraftVersions) > 0 {
						countText := fmt.Sprintf("%d", len(items))
						if len(items) != len(a.minecraftVersions) {
							countText = fmt.Sprintf("%d / %d", len(items), len(a.minecraftVersions))
						}
						tagChip(c, countText)
					}
					if iconOnlyButton(c, "refresh-minecraft", "refresh", t.InstallRefreshBtn, btnSm*s, a.manifestLoading) {
						a.loadManifest()
					}
				})
				if textField(c.Key("minecraft-query"), &a.versionQuery).Label(t.InstallQueryAria).Placeholder(t.InstallQueryHint).FillWidth().Changed() {
					a.applyMinecraftFilter()
					a.installVerScrollPending = true
				}
				if selectBox(c, "minecraft-kind", t.InstallKindAria, &a.versionKind, a.versionKindOptions()).FillWidth().Changed() {
					a.applyMinecraftFilter()
					a.installVerScrollPending = true
				}
			})

			sidebarEtchedDivider(c, p, "install-rail-div")

			// Virtualized version list.
			switch {
			case a.manifestLoading && len(a.minecraftVersions) == 0:
				ui.Column(c).FillWidth().Grow(1).MinHeight(0).Padding(24 * s).AlignItems(ui.Center).Justify(ui.Center).Gap(10 * s).Children(func() {
					statusSpinner(c, 20*s)
					ui.Text(c, t.InstallFetchingManifest).FontSize(typeFootnote * s).TextColor(muted).TextAlign(ui.Center)
				})
			case a.manifestError != "":
				ui.Column(c).FillWidth().Grow(1).MinHeight(0).Padding(16 * s).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					if a.loadFailed(c, "manifest-failed", failInline, a.manifestLoading) {
						a.loadManifest()
					}
				})
			case len(items) == 0:
				ui.Column(c).FillWidth().Grow(1).MinHeight(0).Padding(24*s, 18*s).AlignItems(ui.Center).Justify(ui.Center).Gap(8 * s).Children(func() {
					ui.Icon(c, icons["search"]).Size(22*s, 22*s).TextColor(muted.Alpha(.6))
					bodyText(c, t.InstallNoMatch).FontSize(typeFootnote * s).TextColor(muted).TextAlign(ui.Center)
				})
			default:
				if a.installVerScrollPending {
					for i, mv := range items {
						if mv.ID == a.form.Minecraft {
							a.installVerList.ScrollTo(i, ui.Center)
							break
						}
					}
					a.installVerScrollPending = false
				}
				track := windowScrollTracks(c).track("install-mc-list")
				list := ui.List(c.Key("install-mc-list"), &a.installVerList, len(items)).
					ItemKey(func(i int) any { return items[i].ID }).TrackScroll(&track.st).
					Grow(1).MinHeight(0).FillWidth().Padding(8*s, 12*s, 16*s, 12*s).Gap(4 * s)
				overlayScrollbar(list, track).Rows(func(row ui.ListRow) {
					rc, v := row.Context, items[row.Index]
					sel := v.ID == a.form.Minecraft
					b := ui.ButtonBase(rc.Key("mc-ver-"+v.ID)).Label(v.ID).FillWidth().Height(48*s).Padding(0, 12*s, 0, 14*s).Radius(radiusRow).AlignItems(ui.Center).Cursor(ui.CursorPointer)
					bg, fg, sub := ui.Transparent, p.Text, p.TextMuted
					if sel {
						fg, sub = p.Text, p.TextMuted
						bg = p.SidebarRowSelected
						b.Border(1, p.BorderStrong)
						b.Draw(func(pt *ui.Painter, rect ui.Rect) {
							barH := rect.H * .44
							pt.Fill(ui.Rect{X: rect.X + 3*s, Y: rect.Y + (rect.H-barH)/2, W: 2.5 * s, H: barH}, p.PrimaryFill, 1.25*s)
						})
					} else if b.Hovered() {
						bg = settingsGlassHoverBg(p)
					}
					b.Background(b.AnimateColor("bg", bg, fastAnim))
					if b.Children(func() {
						ui.Column(rc).Grow(1).Basis(0).MinWidth(0).Gap(2 * s).Children(func() {
							ui.Row(rc).FillWidth().MinWidth(0).Gap(6 * s).AlignItems(ui.Center).Children(func() {
								weight := 550
								if sel {
									weight = 650
								}
								ui.Text(rc, v.ID).FontSize(typeCallout * s).FontWeight(weight).TextColor(fg).SingleLine().Shrink(1).MinWidth(0)
								if v.ID == latestRelease {
									ui.Row(rc).Shrink(0).Padding(2*s, 6*s).Radius(radiusPill).Background(p.InfoSurface).Border(1, p.InfoBorder).Children(func() {
										ui.Text(rc, a.L("install.latest_badge")).FontSize(typeCaption2 * s).FontWeight(600).TextColor(p.Info).NoWrap()
									})
								}
								if showKindTag || v.Type != "release" {
									ui.Spacer(rc).Grow(1)
									ui.Row(rc).Shrink(0).Padding(2*s, 6*s).Radius(radiusPill).Background(p.Surface).Border(1, p.BorderSubtle).Children(func() {
										ui.Text(rc, a.versionKindShort(v.Type)).FontSize(typeCaption2 * s).FontWeight(500).TextColor(p.TextMuted).NoWrap()
									})
								}
							})
							if len(v.ReleaseTime) >= 10 {
								ui.Text(rc, v.ReleaseTime[:10]).FontSize(typeCaption * s).TextColor(sub).SingleLine()
							}
						})
					}).Clicked() && !sel {
						a.form.Minecraft = v.ID
						a.loadLoaderVersions()
					}
				})
			}
		})
	})
}
