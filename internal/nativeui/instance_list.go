package nativeui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

type instanceListRow struct {
	key, heading string
	count        int
	version      *launcher.VersionSummary
}

type instanceListEntry struct {
	version             *launcher.VersionSummary
	key, loader, search string
}

// Keep one directory. Compare values, not snapshot pointers: polling replaces
// snapshots and versions can be renamed in place. A filter change only selects
// rows from this inventory; it doesn't rename or regroup every pack.
type instanceListData struct {
	rootID, language                                   string
	packName, packVersion, packGame, packLoaderVersion string
	versions                                           []launcher.VersionSummary
	names                                              map[string]versionName
	groups                                             [2][]instanceListEntry // packs, then vanilla
	loaders                                            map[string]bool
	loaderOptions                                      []string
	filter, loader                                     string
	rows                                               []instanceListRow
}

func (a *App) instanceInventory(r *launcher.Instance) *instanceListData {
	prev := &a.instListData
	if r == nil {
		*prev = instanceListData{}
		return prev
	}
	next := instanceListData{rootID: r.ID, language: a.lang()}
	if p := r.Pack; p != nil {
		next.packName, next.packVersion, next.packGame, next.packLoaderVersion = p.Name, p.Version, p.GameVersion, p.LoaderVersion
	}
	if prev.names != nil && prev.rootID == next.rootID && prev.language == next.language &&
		prev.packName == next.packName && prev.packVersion == next.packVersion && prev.packGame == next.packGame && prev.packLoaderVersion == next.packLoaderVersion &&
		slices.Equal(prev.versions, r.Versions) {
		return prev
	}
	next.versions = slices.Clone(r.Versions)
	next.names = a.instanceNames(*r)
	next.loaders = make(map[string]bool)
	for i := range next.versions {
		v := &next.versions[i]
		loader := loaderKey(v.Loader)
		next.loaders[loader] = true
		group := 0
		if loader == "vanilla" {
			group = 1
		}
		next.groups[group] = append(next.groups[group], instanceListEntry{version: v, key: r.ID + "/version/" + v.ID, loader: loader})
	}
	next.loaderOptions = []string{""} // all loaders
	for _, k := range [...]string{"fabric", "forge", "neoforge", "quilt", "horizon", "vanilla"} {
		if next.loaders[k] {
			next.loaderOptions = append(next.loaderOptions, k)
		}
	}
	*prev = next
	return prev
}

func (d *instanceListData) filteredRows(a *App) []instanceListRow {
	filter := strings.TrimSpace(a.instFilter)
	if d.names == nil || d.rows != nil && d.filter == filter && d.loader == a.instLoader {
		return d.rows
	}
	query := strings.ToLower(filter)
	rows := make([]instanceListRow, 0, len(d.versions)+2)
	for g, entries := range d.groups {
		header := len(rows)
		for i := range entries {
			e := &entries[i]
			if a.instLoader != "" && e.loader != a.instLoader {
				continue
			}
			if query != "" {
				if e.search == "" {
					n := d.names[e.version.ID]
					e.search = strings.ToLower(n.Title + " " + n.Sub + " " + e.version.ID + " " + e.version.Minecraft)
				}
				if !strings.Contains(e.search, query) {
					continue
				}
			}
			if len(rows) == header {
				key, title := "packs", a.L("instance_rail.modpacks")
				if g == 1 {
					key, title = "vanilla", a.tr().LoaderVanilla
				}
				rows = append(rows, instanceListRow{key: d.rootID + "/group/" + key, heading: title})
			}
			rows = append(rows, instanceListRow{key: e.key, version: e.version})
			rows[header].count++
		}
	}
	d.filter, d.loader, d.rows = filter, a.instLoader, rows
	return rows
}

// MyGo's public List builds only the visible rows and two neighbours. Besides
// avoiding text layout for every installed pack, this prevents offscreen rows
// from starting icon reads before the first frame. Its measured anchor handles
// mixed header/instance heights, filtering, DPI changes and scroll-to-selection.
func (a *App) instanceVirtualList(c *ui.Context, r *launcher.Instance, data *instanceListData) {
	s := uiScale(c)
	rows, names := data.filteredRows(a), data.names
	if a.instScrollPending && r != nil {
		for i, item := range rows {
			if item.version != nil && item.version.ID == r.SelectedVersion {
				a.instRows.ScrollTo(i, ui.Center)
				a.instScrollPending = false
				break
			}
		}
	}
	track := scrollTracks["inst-list-scroll"]
	if track == nil {
		track = &scrollTrack{}
		scrollTracks["inst-list-scroll"] = track
	}
	list := ui.List(c.Key("inst-list-scroll"), &a.instRows, len(rows)).
		ItemKey(func(i int) any { return rows[i].key }).TrackScroll(&track.st).
		Grow(1).MinHeight(0).FillWidth().Padding(4*s, 12*s, 16*s).Gap(4 * s)
	a.instListBounds = list.LayoutBounds()
	overlayScrollbar(list, track).Rows(func(row ui.ListRow) {
		c, item := row.Context, rows[row.Index]
		if item.version == nil {
			ui.Row(c).FillWidth().Padding(16*s, 12*s, 8*s, 12*s).Gap(8 * s).AlignItems(ui.Center).Children(func() {
				label(c, item.heading).FontSize(typeFootnote * s).FontWeight(650).TextColor(muted).SingleLine().Shrink(0)
				label(c, fmt.Sprint(item.count)).FontSize(typeFootnote * s).TextColor(muted).SingleLine().Shrink(0)
			})
			return
		}
		a.instRow(c, *r, *item.version, names[item.version.ID])
	})
}

// Disambiguate once per inventory, including renames and language changes.
func (a *App) instanceNames(r launcher.Instance) map[string]versionName {
	names := make(map[string]versionName, len(r.Versions))
	counts := make(map[[2]string]int, len(r.Versions))
	for _, v := range r.Versions {
		n := a.nameOf(r, v)
		names[v.ID] = n
		counts[[2]string{n.Title, v.Minecraft}]++
	}
	for _, v := range r.Versions {
		n := names[v.ID]
		if counts[[2]string{n.Title, v.Minecraft}] > 1 {
			n.Sub = joinDistinct(n.Sub, v.ID)
			names[v.ID] = n
		}
	}
	return names
}
