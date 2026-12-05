package nativeui

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

func installFilterManifest() []launcher.MinecraftVersion {
	items := make([]launcher.MinecraftVersion, 1500)
	for i := range items {
		if i%2 == 0 {
			items[i] = launcher.MinecraftVersion{ID: fmt.Sprintf("1.21.%d", i), Type: "release"}
		} else {
			items[i] = launcher.MinecraftVersion{ID: fmt.Sprintf("%dw%02da", 20+i/52, i%52+1), Type: "snapshot"}
		}
	}
	return items
}

func TestInstallVersionFrameData(t *testing.T) {
	a := &App{minecraftVersions: installFilterManifest()}
	all := a.filteredMinecraftVersions()
	if !slices.Equal(all, a.minecraftVersions) || &all[0] != &a.filteredMinecraftVersions()[0] {
		t.Fatal("default filter must reuse every manifest row in source order")
	}
	a.versionKind, a.versionQuery = "快照 / 预发布", " SNAPSHOT "
	snapshots := a.filteredMinecraftVersions()
	if len(snapshots) != len(all)/2 {
		t.Fatalf("got %d snapshot rows", len(snapshots))
	}
	for i := range snapshots {
		if snapshots[i] != all[2*i+1] {
			t.Fatalf("snapshot row %d out of order: %+v", i, snapshots[i])
		}
	}
	a.versionQuery = snapshots[30].ID
	if matches := a.filteredMinecraftVersions(); len(matches) != 1 || matches[0] != snapshots[30] {
		t.Fatalf("query change returned stale rows: %+v", matches)
	}
	a.versionKind = "release"
	if len(a.filteredMinecraftVersions()) != 0 {
		t.Fatal("kind change retained a snapshot that no longer matched")
	}
	if snapshots[0] != all[1] || snapshots[30] != all[61] {
		t.Fatal("filtering overwrote rows retained by the preceding frame")
	}

	a.versionKind, a.versionQuery, a.form.Minecraft = "release", "1.21.", all[12].ID
	previous := a.filteredMinecraftVersions()
	if a.selectedMinecraftVersion() != &a.minecraftVersions[12] || a.latestReleaseVersionID() != all[0].ID {
		t.Fatal("wrong header selection or latest release before refresh")
	}
	refreshed := slices.Clone(a.minecraftVersions)
	refreshed[0].Type = "snapshot"
	refreshed[12].ReleaseTime = "2026-12-01T00:00:00Z"
	a.minecraftVersions = refreshed // published replacements need not change length or selected ID
	matches := a.filteredMinecraftVersions()
	if len(matches) != len(previous)-1 || matches[0] != refreshed[2] || matches[5] != refreshed[12] {
		t.Fatal("same-length replacement retained old version data")
	}
	if a.selectedMinecraftVersion() != &refreshed[12] || a.latestReleaseVersionID() != refreshed[2].ID {
		t.Fatal("header or latest badge retained the preceding manifest")
	}
	a.form.Minecraft = refreshed[14].ID
	if a.selectedMinecraftVersion() != &refreshed[14] || &a.filteredMinecraftVersions()[0] != &matches[0] {
		t.Fatal("selection change reused the old header or unnecessarily rebuilt rows")
	}
	a.minecraftVersions = refreshed[:2]
	if len(a.filteredMinecraftVersions()) != 0 || a.selectedMinecraftVersion() != nil || a.latestReleaseVersionID() != "" {
		t.Fatal("shortened manifest retained stale rows or header")
	}
	a.minecraftVersions = nil
	if len(a.filteredMinecraftVersions()) != 0 || a.selectedMinecraftVersion() != nil {
		t.Fatal("cleared manifest retained rows")
	}
}

// Prepare the data that an unchanged installer needs on each animation/scroll
// frame. This is not the cost of laying out or painting the full page.
func BenchmarkInstallVersionFrameData(b *testing.B) {
	items := installFilterManifest()
	for _, tc := range []struct{ name, kind, query string }{
		{"default", "全部版本", ""},
		{"query", "正式版", "1.21.12"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			a := &App{minecraftVersions: items, versionKind: tc.kind, versionQuery: tc.query}
			const selected = 1258
			a.form.Minecraft = items[selected].ID
			count := len(a.filteredMinecraftVersions())
			if count == 0 || a.selectedMinecraftVersion() != &items[selected] || a.latestReleaseVersionID() != items[0].ID {
				b.Fatal("invalid manifest fixture")
			}
			b.ReportAllocs()
			for b.Loop() {
				if len(a.filteredMinecraftVersions()) != count || a.selectedMinecraftVersion() != &items[selected] || a.latestReleaseVersionID() != items[0].ID {
					b.Fatal("manifest view changed without input")
				}
			}
		})
	}
}

// Include the shell, controls, virtual rows and layout rather than treating a
// hot data lookup as an entire frame. No disk scan or network fetch is needed.
func BenchmarkInstallVersionPageFrame(b *testing.B) {
	if err := loadAssets(); err != nil {
		b.Fatal(err)
	}
	a := &App{page: "home", dialog: "install", dialogOpen: true, minecraftVersions: installFilterManifest()}
	a.OverrideLanguage(LangZH)
	a.versionKind, a.versionQuery, a.form.Minecraft = "正式版", "1.21.12", a.minecraftVersions[1258].ID
	tt := ui.NewTester(a.View, 1536, 1024)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("Minecraft " + a.form.Minecraft) {
		b.Fatal("installer not visible")
	}
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}
