package nativeui

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

// Keep the selected target and its artwork fixed; only invisible sibling packs
// with the same Minecraft version change. No service or filesystem is involved.
func installedTargetFixture(tb testing.TB, versions int) (*ui.Tester, *int) {
	tb.Helper()
	if err := loadAssets(); err != nil {
		tb.Fatal(err)
	}
	r := launcher.Instance{Root: launcher.Root{ID: "root"}, Versions: make([]launcher.VersionSummary, versions)}
	for i := range r.Versions {
		build := fmt.Sprintf("0.17.%d", i)
		r.Versions[i] = launcher.VersionSummary{ID: "fabric-loader-" + build + "-1.21.1", Minecraft: "1.21.1", Loader: "fabric", LoaderVersion: build}
	}
	r.SelectedVersion = r.Versions[0].ID
	r.Versions[0].DisplayName = "Selected instance"
	a := &App{
		languageOverride: LangEN,
		snapshot:         launcher.Snapshot{ActiveRoot: r.ID, Instances: []launcher.Instance{r}},
		imageRetry:       map[string]time.Time{"version:" + r.ID + ":" + r.SelectedVersion: time.Now()},
	}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme)
		a.installTarget(c, r)
	}, 480, 56)
	tt.Advance(400 * time.Millisecond)
	if _, ok := tt.Find("Selected instance"); !ok {
		tb.Fatal("install target did not use the selected version's display name")
	}
	return tt, &builds
}

func TestInstallTargetDoesNotFormatInvisibleVersions(t *testing.T) {
	single, _ := installedTargetFixture(t, 1)
	many, _ := installedTargetFixture(t, 256)
	oneAllocs := testing.AllocsPerRun(5, single.Frame)
	manyAllocs := testing.AllocsPerRun(5, many.Frame)
	snapshotUI(t, many, "install-target-256-versions")
	if manyAllocs > oneAllocs+16 {
		t.Fatalf("formatting the unchanged target scales with other installed versions: %.0f vs %.0f allocs", oneAllocs, manyAllocs)
	}
	if !bytes.Equal(single.Image().Pix, many.Image().Pix) {
		t.Fatal("unselected versions changed the target's visible pixels")
	}
}

// Component build, layout and software paint, not a display timing measurement.
func BenchmarkInstallTargetManyVersions(b *testing.B) {
	for _, n := range []int{1, 256} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			tt, builds := installedTargetFixture(b, n)
			start := *builds
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
			if *builds-start != b.N {
				b.Fatalf("expected one component build per frame, got %d for %d frames", *builds-start, b.N)
			}
		})
	}
}
