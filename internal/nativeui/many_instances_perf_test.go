package nativeui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

// Each directory and version has a distinct ID, exactly as in a real snapshot.
// Shared game versions, distinct pack names and a selection near the end are
// deliberate: the active root and hero can't be answered using the first row.
// There is no service, filesystem or network. Warm negative icon lookups use
// the real bundled loader logos; they must not silently start image workers.
func manyInstancesApp(tb testing.TB, roots, versions int) *App {
	tb.Helper()
	if err := loadAssets(); err != nil {
		tb.Fatal(err)
	}
	a := &App{page: "home", instTab: "overview", imageRetry: make(map[string]time.Time), statusCache: make(map[string]launcher.InstanceStatus)}
	a.OverrideLanguage(LangZH)
	a.snapshot.Instances = make([]launcher.Instance, roots)
	now := time.Now()
	for i := range a.snapshot.Instances {
		r := &a.snapshot.Instances[i]
		r.ID, r.Name = fmt.Sprintf("root-%03d", i), fmt.Sprintf("Directory %03d", i)
		r.Available = true
		r.Versions = make([]launcher.VersionSummary, versions)
		for j := range r.Versions {
			id := fmt.Sprintf("pack-%03d-%03d", i, j)
			r.Versions[j] = launcher.VersionSummary{ID: id, DisplayName: fmt.Sprintf("Pack %03d-%03d", i, j), Minecraft: "1.21.1", Loader: "fabric", LoaderVersion: "0.16.14"}
			a.imageRetry["version:"+r.ID+":"+id] = now
			if i == 0 || i == roots-1 {
				a.statusCache[r.ID+"|"+id] = manyInstancesOverview(id)
			}
		}
		r.SelectedVersion = r.Versions[versions-1].ID
	}
	a.snapshot.ActiveRoot = a.snapshot.Instances[roots-1].ID
	return a
}

// A completed overview is important: an empty summary would leave animated
// skeletons on screen throughout the measurement, even with no disk workers.
func manyInstancesOverview(id string) launcher.InstanceStatus {
	return launcher.InstanceStatus{Dir: id, Mods: 48, EnabledMods: 46, Total: 8 << 20, Sizes: map[string]int64{"mods": 8 << 20}}
}

// Return to the home page after a real route transition, then click a visible
// neighbour. This exercises the hero, the virtual list's scroll-to-selection
// and pointer input together rather than checking a detached row model.
func TestManyInstancesHomeRoundTrip(t *testing.T) {
	a := manyInstancesApp(t, 24, 64)
	tt := ui.NewTester(a.View, 1280, 800)
	tt.Advance(400 * time.Millisecond)
	r := &a.snapshot.Instances[23]
	a.goPage("tasks")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(a.tr().TasksEmptyTitle) {
		t.Fatal("did not enter the tasks page")
	}
	a.goPage("home")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if a.root() != r || a.instStatus.Dir != r.SelectedVersion || !tt.HasText(r.Name) || !tt.HasText(r.Versions[63].DisplayName) {
		t.Fatal("the selected directory and pack were not rendered on return")
	}
	v := r.Versions[62]
	if err := tt.Click("版本卡片 " + v.ID); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if r.SelectedVersion != v.ID || a.instStatus.Dir != v.ID || a.gameVersion() == nil || a.gameVersion().ID != v.ID || !tt.HasText(v.DisplayName) {
		t.Fatal("the visible row did not switch to the requested pack")
	}
	snapshotUI(t, tt, "many-instances-home")
	view := a.instListBounds
	first, _ := a.instRows.Visible()
	tt.Scroll(view.X+view.W/2, view.Y+view.H/2, 0, -500)
	tt.Advance(400 * time.Millisecond)
	if after, _ := a.instRows.Visible(); first <= 0 || after >= first || r.SelectedVersion != v.ID {
		t.Fatalf("scroll did not reveal earlier rows without changing selection: %d → %d", first, after)
	}
}

// Wall time and allocations for a complete, warm home → tasks → home cycle,
// not FPS. Drive the real goPage and App.View through the headless renderer at
// its normal 60 Hz deadlines, with both 220 ms transitions at rest before
// the next input. Asset loading and both pages' first use are excluded.
func BenchmarkManyInstancesHomeRoundTrip(b *testing.B) {
	for _, shape := range [][2]int{{1, 2}, {64, 2}, {256, 2}, {1, 256}} {
		roots, versions := shape[0], shape[1]
		b.Run(fmt.Sprintf("roots=%d/versions=%d", roots, versions), func(b *testing.B) {
			a := manyInstancesApp(b, roots, versions)
			const period = 400 * time.Millisecond
			var origin time.Time
			switches := 0
			tt := ui.NewTester(func(c *ui.Context) {
				if origin.IsZero() {
					origin = c.Now()
				}
				i := int(c.Now().Sub(origin) / period)
				if i != switches {
					switches = i
					a.goPage([...]string{"home", "tasks"}[i%2])
				}
				c.After(origin.Add(time.Duration(i+1) * period).Sub(c.Now()))
				a.View(c)
			}, 1280, 800)
			// Check each page after it has arrived, never at the instant of a
			// timer boundary where the new layer can still be transparent.
			tt.Advance(period + 300*time.Millisecond)
			if a.page != "tasks" || !tt.HasText(a.tr().TasksEmptyTitle) {
				b.Fatal("warm-up did not reach tasks")
			}
			tt.Advance(period)
			r := &a.snapshot.Instances[roots-1]
			if a.page != "home" || a.instStatus.Dir != r.SelectedVersion || !tt.HasText(r.Name) || !tt.HasText(r.Versions[versions-1].DisplayName) {
				b.Fatal("warm-up did not reach the selected directory and pack")
			}
			// Start after the home entrance settles; each iteration ends at this
			// same phase, not at the first home frame.
			initialSwitches, views := switches, a.frameSerial.Load()
			b.ReportAllocs()
			for b.Loop() {
				tt.Advance(2 * period)
			}
			if switches-initialSwitches != 2*b.N || a.page != "home" {
				b.Fatalf("measured %d switches for %d round trips", switches-initialSwitches, b.N)
			}
			b.ReportMetric(float64(a.frameSerial.Load()-views)/float64(b.N), "views/roundtrip")
		})
	}
}

// Alternate two precise scrolls and click the row at the viewport's centre
// after each. Repeat the same visible distance with small and large inventories.
// Both selected packs and both scroll positions are visited before timing.
func BenchmarkManyInstancesVersionScrollSelect(b *testing.B) {
	for _, versions := range []int{32, 256} {
		b.Run(fmt.Sprintf("versions=%d", versions), func(b *testing.B) {
			a := manyInstancesApp(b, 1, versions)
			tt := ui.NewTester(a.View, 1280, 800)
			tt.Advance(400 * time.Millisecond)
			r := &a.snapshot.Instances[0]
			view := a.instListBounds
			x, y := view.X+view.W/2, view.Y+view.H/2
			step := func(dy float32) {
				tt.Scroll(x, y, 0, dy)
				tt.Advance(300 * time.Millisecond)
				tt.ClickAt(x, y)
				tt.Advance(400 * time.Millisecond)
			}
			start, _ := a.instRows.Visible()
			step(-480)
			up, _ := a.instRows.Visible()
			firstPick := r.SelectedVersion
			step(480)
			back, _ := a.instRows.Visible()
			secondPick := r.SelectedVersion
			if up >= start || back <= up || firstPick == secondPick || firstPick == r.Versions[versions-1].ID {
				b.Fatalf("scroll/selection warm-up missed rows: %d → %d → %d, %q → %q", start, up, back, firstPick, secondPick)
			}
			views := a.frameSerial.Load()
			b.ReportAllocs()
			for b.Loop() {
				step(-480)
				step(480)
			}
			if r.SelectedVersion != secondPick || a.instStatus.Dir != secondPick || !tt.HasText(a.gameVersion().DisplayName) {
				b.Fatal("scroll round trip ended on an unexpected pack")
			}
			b.ReportMetric(float64(a.frameSerial.Load()-views)/float64(b.N), "views/roundtrip")
		})
	}
}

// Pointer-open the directory picker, let its entrance settle, then close it
// with Escape. Unlike the route benchmark, this includes building the actual
// popup as well as the rest of the window. A small count controls for the cost
// of the same animations without a long option list.
func BenchmarkManyInstancesRootPicker(b *testing.B) {
	for _, roots := range []int{1, 64, 256} {
		b.Run(fmt.Sprintf("roots=%d", roots), func(b *testing.B) {
			a := manyInstancesApp(b, roots, 2)
			a.snapshot.ActiveRoot = a.snapshot.Instances[0].ID
			tt := ui.NewTester(a.View, 1280, 800)
			tt.Advance(400 * time.Millisecond)
			if a.instStatus.Dir != a.snapshot.Instances[0].SelectedVersion {
				b.Fatal("the underlying overview has not settled")
			}
			label := a.L("instance_rail.game_directory")
			open := func() {
				if err := tt.Click(label); err != nil {
					b.Fatal(err)
				}
				tt.Advance(300 * time.Millisecond)
			}
			closePopup := func() {
				tt.Key(0, ui.KeyEscape)
				tt.Advance(300 * time.Millisecond)
			}
			open()
			option := label + " " + a.snapshot.Instances[0].Name
			if _, ok := tt.Find(option); !ok {
				b.Fatal("directory picker did not produce its first option")
			}
			closePopup()
			if _, ok := tt.Find(option); ok {
				b.Fatal("Escape did not dismiss the directory picker")
			}
			views := a.frameSerial.Load()
			b.ReportAllocs()
			for b.Loop() {
				open()
				closePopup()
			}
			b.ReportMetric(float64(a.frameSerial.Load()-views)/float64(b.N), "views/open-close")
		})
	}
}
