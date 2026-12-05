package nativeui

import (
	"fmt"
	"testing"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

func instanceSearchFixture(n int) (*App, *launcher.Instance) {
	a := &App{}
	a.OverrideLanguage(LangEN)
	r := &launcher.Instance{Root: launcher.Root{ID: "library"}, Versions: make([]launcher.VersionSummary, n)}
	for i := range r.Versions {
		name, loader := "Blue Sky", "fabric"
		if i%2 == 1 {
			name, loader = "Green Sky", "vanilla"
		}
		r.Versions[i] = launcher.VersionSummary{ID: fmt.Sprintf("slot-%04d", i), DisplayName: name, Minecraft: "1.21.1", Loader: loader}
	}
	return a, r
}

// A search hit uses the same duplicate names, subtitles and group counts as
// in the unfiltered list. Repeated input should allocate the result slice,
// not rebuild those names for every other entry.
func TestInstanceSearchDoesNotRenameTheInventoryPerKeystroke(t *testing.T) {
	allocs := func(n int) float64 {
		a, r := instanceSearchFixture(n)
		toggle := func() {
			if a.instFilter == "GREEN sky" {
				a.instFilter = " blue SKY "
			} else {
				a.instFilter = "GREEN sky"
			}
			rows, _ := a.instanceListItems(r)
			if len(rows) != 1+n/2 || rows[0].count != n/2 {
				t.Fatalf("%q returned %d rows, want a single group of %d", a.instFilter, len(rows), n/2)
			}
		}
		toggle()
		toggle()
		return testing.AllocsPerRun(10, toggle)
	}
	small, large := allocs(16), allocs(512)
	if large > small+12 {
		t.Fatalf("typing into a warm instance list scaled from %.0f to %.0f allocations (16 vs 512 versions)", small, large)
	}
	// A refreshed item must stop matching the old search, even if the active
	// query itself didn't change and the inventory was edited in place.
	a, r := instanceSearchFixture(16)
	a.instFilter = "blue sky"
	_, _ = a.instanceListItems(r)
	r.Versions[0].DisplayName = "Red Sand"
	rows, _ := a.instanceListItems(r)
	if len(rows) != 8 || rows[0].count != 7 || rows[1].version.ID != "slot-0002" {
		t.Fatalf("search kept an obsolete title or group count: %d rows", len(rows))
	}
	a.instFilter, a.instLoader = "red sa", "fabric"
	rows, _ = a.instanceListItems(r)
	if len(rows) != 2 || rows[1].version.ID != "slot-0000" {
		t.Fatal("updated title not found with both search and loader active")
	}
}

// Only the data preparation for two alternating queries is timed; this is
// not the latency of painting a whole window or the keyboard event itself.
func BenchmarkInstanceSearchRows(b *testing.B) {
	for _, n := range []int{16, 512} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			a, r := instanceSearchFixture(n)
			a.instFilter = "blue sky"
			_, _ = a.instanceListItems(r)
			b.ReportAllocs()
			for b.Loop() {
				if a.instFilter == "blue sky" {
					a.instFilter = "green sky"
				} else {
					a.instFilter = "blue sky"
				}
				rows, _ := a.instanceListItems(r)
				if len(rows) != 1+n/2 {
					b.Fatalf("filtered to %d rows, want %d", len(rows), 1+n/2)
				}
			}
		})
	}
}
