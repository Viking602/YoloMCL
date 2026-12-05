package nativeui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

type cachedProjectVersions struct {
	// Source slice fingerprint (pointer of element 0 + len + boundary IDs).
	dataPtr    *launcher.ProjectVersion
	dataLen    int
	firstID    string
	lastID     string
	mcVersions []string
	loaders    []string

	// Filtered-view key.
	visValid   bool
	filter     verFilter
	query      string
	showAll    bool
	projType   string
	instMC     string
	instLoader string
	visible    []launcher.ProjectVersion

	// Recommended-version key.
	recValid    bool
	recProjType string
	recInstMC   string
	recInstLoad string
	recommended string
}

func (a *App) ensureProjectVersionMeta() *cachedProjectVersions {
	cv := &a.projectVerCache
	var ptr *launcher.ProjectVersion
	var firstID, lastID string
	n := len(a.projectVersions)
	if n > 0 {
		ptr = &a.projectVersions[0]
		firstID = a.projectVersions[0].ID
		lastID = a.projectVersions[n-1].ID
	}
	if cv.dataPtr == ptr && cv.dataLen == n && cv.firstID == firstID && cv.lastID == lastID && (n == 0 || cv.mcVersions != nil) {
		return cv
	}
	*cv = cachedProjectVersions{
		dataPtr:    ptr,
		dataLen:    n,
		firstID:    firstID,
		lastID:     lastID,
		mcVersions: mcVersionsOf(a.projectVersions),
		loaders:    loadersOf(a.projectVersions),
	}
	return cv
}

type verFilter struct {
	key        string
	mc, loader string // empty = any
	allTypes   bool
}

func mcVersionsOf(vs []launcher.ProjectVersion) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range vs {
		for _, g := range v.GameVersions {
			if g != "" && !seen[g] {
				seen[g] = true
				out = append(out, g)
			}
		}
	}
	slices.SortStableFunc(out, func(x, y string) int { return compareMC(y, x) })
	return out
}

// Natural ordering includes the qualifier's number: snapshot-10 > snapshot-5,
// rc2 > rc1, and a final release follows its pre-releases. Zero-allocation scanner.
func compareMC(x, y string) int {
	nextToken := func(s string, pos int) (tok string, num int, isNum bool, next int) {
		if pos >= len(s) {
			return "", 0, false, pos
		}
		if s[pos] >= '0' && s[pos] <= '9' {
			end := pos
			n := 0
			for end < len(s) && s[end] >= '0' && s[end] <= '9' {
				n = n*10 + int(s[end]-'0')
				end++
			}
			return s[pos:end], n, true, end
		}
		end := pos
		for end < len(s) && (s[end] < '0' || s[end] > '9') {
			end++
		}
		return s[pos:end], 0, false, end
	}
	phase := func(s string) int {
		switch {
		case strings.HasPrefix(s, "-rc"):
			return 3
		case strings.HasPrefix(s, "-pre"):
			return 2
		case strings.HasPrefix(s, "-snapshot"):
			return 1
		}
		return 0
	}
	xi, yi := 0, 0
	for xi < len(x) && yi < len(y) {
		xt, xn, xNum, nx := nextToken(x, xi)
		yt, yn, yNum, ny := nextToken(y, yi)
		xi, yi = nx, ny
		if xNum && yNum {
			if n := cmp.Compare(xn, yn); n != 0 {
				return n
			}
		} else if n := strings.Compare(xt, yt); n != 0 {
			if xp, yp := phase(xt), phase(yt); xp > 0 && yp > 0 && xp != yp {
				return cmp.Compare(xp, yp)
			}
			return n
		}
	}
	if xi >= len(x) && yi < len(y) && y[yi] == '-' {
		return 1
	}
	if yi >= len(y) && xi < len(x) && x[xi] == '-' {
		return -1
	}
	return cmp.Compare(len(x)-xi, len(y)-yi)
}

func loadersOf(vs []launcher.ProjectVersion) []string {
	var out []string
	for _, v := range vs {
		for _, l := range v.Loaders {
			l = strings.ToLower(l)
			if loaderLabel(l) != "" && !slices.Contains(out, l) {
				out = append(out, l)
			}
		}
	}
	slices.Sort(out)
	return out
}

func hasLoader(v launcher.ProjectVersion, loader string) bool {
	return slices.ContainsFunc(v.Loaders, func(l string) bool { return strings.EqualFold(l, loader) })
}

func (a *App) projectVersionFits(v launcher.ProjectVersion) bool {
	g := a.gameVersion()
	if g == nil || a.project == nil || a.project.Type == "modpack" {
		return true
	}
	if g.Minecraft != "" && !slices.Contains(v.GameVersions, g.Minecraft) {
		return false
	}
	if a.project.Type == "mod" {
		return g.Loader != "" && g.Loader != "vanilla" && hasLoader(v, g.Loader)
	}
	if a.project.Type == "shader" && hasLoader(v, "horizon") {
		return strings.EqualFold(g.Loader, "horizon")
	}
	return true
}

func (a *App) selectedProjectVersionFits() bool {
	for _, v := range a.projectVersions {
		if v.ID == a.form.VersionID {
			return a.projectVersionFits(v)
		}
	}
	return false
}

func (a *App) initProjectFilters() {
	key := a.project.Source + ":" + a.project.ID
	if a.verFilter.key == key {
		return
	}
	a.verFilter = verFilter{key: key, allTypes: true}
	if a.project.Type != "modpack" && !a.projShowAll {
		a.filterForInstance()
	}
}

func (a *App) filterForInstance() {
	if v := a.gameVersion(); v != nil {
		a.verFilter.mc = v.Minecraft
		if a.project.Type == "mod" {
			a.verFilter.loader = strings.ToLower(v.Loader)
			if a.verFilter.loader == "vanilla" {
				a.verFilter.loader = ""
			}
		}
	}
}

func (a *App) visibleVersions() []launcher.ProjectVersion {
	cv := a.ensureProjectVersionMeta()
	f := a.verFilter
	q := strings.ToLower(strings.TrimSpace(a.projectVersionFilter))
	projType, instMC, instLoader := "", "", ""
	if a.project != nil {
		projType = a.project.Type
	}
	if g := a.gameVersion(); g != nil {
		instMC, instLoader = g.Minecraft, g.Loader
	}
	if cv.visValid && cv.filter == f && cv.query == q && cv.showAll == a.projShowAll &&
		cv.projType == projType && cv.instMC == instMC && cv.instLoader == instLoader {
		return cv.visible
	}
	var out []launcher.ProjectVersion
	for _, v := range a.projectVersions {
		if (f.mc != "" && !slices.Contains(v.GameVersions, f.mc)) ||
			(f.loader != "" && !hasLoader(v, f.loader)) ||
			(!f.allTypes && v.Type != "" && v.Type != "release") ||
			(!a.projShowAll && !a.projectVersionFits(v)) ||
			(q != "" && !strings.Contains(strings.ToLower(v.Name+" "+v.Number), q)) {
			continue
		}
		out = append(out, v)
	}
	cv.visValid = true
	cv.filter, cv.query, cv.showAll = f, q, a.projShowAll
	cv.projType, cv.instMC, cv.instLoader = projType, instMC, instLoader
	cv.visible = out
	return out
}

func (a *App) projectFilterControls(c *ui.Context) {
	s, f := uiScale(c), &a.verFilter
	cv := a.ensureProjectVersionMeta()
	ui.Row(c.Key("project-filters")).Label("项目版本筛选").FillWidth().Gap(12 * s).Children(func() {
		ui.Box(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
			if a.projectMinecraftChoice(c, cv.mcVersions) {
				a.projShowAll = true
				// An instance's default loader must not hide every file when
				// browsing a Minecraft version that predates that loader.
				if f.loader != "" && !slices.ContainsFunc(a.projectVersions, func(v launcher.ProjectVersion) bool {
					return (f.mc == "" || slices.Contains(v.GameVersions, f.mc)) && hasLoader(v, f.loader)
				}) {
					f.loader = ""
				}
			}
		})
		if ls := cv.loaders; len(ls) > 0 || a.project.Type == "mod" {
			if f.loader != "" && !slices.Contains(ls, f.loader) {
				ls = append(ls, f.loader)
			}
			if selectBoxFull(c, "project-loader", a.L("project_version_filters.version_loader_filter"), &f.loader, append([]string{""}, ls...), nil, func(l string) string {
				if l == "" {
					return a.L("instance_rail.all_loaders")
				}
				return loaderLabel(l)
			}).Width(190 * s).Shrink(0).Changed() {
				a.projShowAll = true
			}
		}
	})
	ui.Row(c.Key("ver-chips")).FillWidth().Height(26 * s).Gap(8 * s).AlignItems(ui.Center).Children(func() {
		if a.pickerChip(c, "release", a.L("project_version_filters.releases_only"), !f.allTypes) {
			f.allTypes = !f.allTypes
		}
		if a.gameVersion() != nil && a.project.Type != "modpack" {
			if a.pickerChip(c, "compat", a.L("project_version_filters.compatible_only"), !a.projShowAll) {
				a.projShowAll = !a.projShowAll
				if !a.projShowAll {
					a.filterForInstance()
				} else {
					f.mc, f.loader = "", ""
				}
			}
		}
		ui.Spacer(c).Grow(1)
		if a.pickerChip(c, "reset", a.L("project_version_filters.reset_filters"), false) {
			f.mc, f.loader, f.allTypes = "", "", true
			a.projShowAll, a.projectVersionFilter = true, ""
		}
	})
}

func (a *App) versionGameBadge(c *ui.Context, v launcher.ProjectVersion) {
	mcs := mcVersionsOf([]launcher.ProjectVersion{v})
	if len(mcs) == 0 {
		return
	}
	primary := a.verFilter.mc
	if primary == "" && !a.projShowAll && a.project.Type != "modpack" {
		if g := a.gameVersion(); g != nil {
			primary = g.Minecraft
		}
	}
	if !slices.Contains(mcs, primary) {
		primary = mcs[0]
	}
	text := primary
	if len(mcs) > 1 {
		text += fmt.Sprintf(" +%d", len(mcs)-1)
	}
	tooltip(c, ui.Box(c.Key("version-game-"+v.ID)).Label("版本适配 "+v.ID).Shrink(1).MinWidth(0), strings.Join(mcs, ", ")).Children(func() {
		quietTag(c, text, inkSecondary)
	})
}
