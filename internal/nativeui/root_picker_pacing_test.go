package nativeui

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/launcher"
)

// This picker uses the same in-memory snapshots as the home rail. Its paths only
// supply display labels: no directory or launcher service is opened.
func rootPickerFixture(t testing.TB, n int) (*App, *ui.Tester) {
	t.Helper()
	if err := loadAssets(); err != nil {
		t.Fatal(err)
	}
	a := &App{}
	a.settings.Language = LangEN
	for i := range n {
		id := fmt.Sprintf("directory-%03d", i)
		a.snapshot.Instances = append(a.snapshot.Instances, launcher.Instance{Root: launcher.Root{
			ID: id, Name: "MC", Path: filepath.Join("fixtures", id, ".minecraft"),
		}})
	}
	a.snapshot.ActiveRoot = a.snapshot.Instances[n-1].ID
	tt := ui.NewTester(func(c *ui.Context) {
		a.scrollTracks = windowScrollTracks(c)
		c.SetTheme(theme)
		ui.Column(c).Fill().Background(bg).Justify(ui.End).Children(func() { a.rootPicker(c) })
	}, 340, 320)
	tt.Advance(time.Second)
	return a, tt
}

func TestRootPickerFollowsInventoryAndKeyboard(t *testing.T) {
	a, tt := rootPickerFixture(t, 64)
	roots := a.snapshot.Instances
	roots[0].Name, roots[1].Name = "Shared directory", "Shared directory"
	a.snapshot.ActiveRoot = roots[0].ID
	tt.Frame()
	label := a.L("instance_rail.game_directory")
	if !tt.HasText("Shared directory") {
		t.Fatal("closed picker did not update its title")
	}
	clickUI(t, tt, label)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if a.snapshot.ActiveRoot != roots[1].ID || !tt.Focused(label) {
		t.Fatalf("identical directory labels lost the second ID or trigger focus: %q", a.snapshot.ActiveRoot)
	}
	// Polling may replace the whole slice; a rename and a newly registered
	// directory must appear even with the same picker and selection.
	a.snapshot.Instances = append(slices.Clone(roots), launcher.Instance{Root: launcher.Root{ID: "last-id", Name: "New directory"}})
	a.snapshot.Instances[1].Name = "Renamed directory"
	tt.Frame()
	if !tt.HasText("Renamed directory") {
		t.Fatal("a snapshot refresh left a stale trigger title")
	}
	clickUI(t, tt, label)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	last, ok := tt.Find(label + " New directory")
	if !ok || last.W <= 0 || last.H <= 0 || last.Y < 0 || last.Y+last.H > 320 {
		t.Fatalf("keyboard End did not scroll the new directory into view: %+v", last)
	}
	snapshotUI(t, tt, "many-root-picker-end")
	clickUI(t, tt, label+" New directory")
	if a.snapshot.ActiveRoot != "last-id" || !tt.HasText("New directory") {
		t.Fatal("clicking the last directory did not choose its ID")
	}
}

func TestRootPickerBoundsDecorationsNotAccessibleChoices(t *testing.T) {
	const n = 256
	a, tt := rootPickerFixture(t, n)
	label := a.L("instance_rail.game_directory")
	clickUI(t, tt, label)
	tt.Advance(300 * time.Millisecond)
	options := 0
	for _, node := range tt.AccessAll() {
		if node.Role != ui.RoleOption {
			continue
		}
		options++
		if node.SetSize != n || node.PosInSet != options {
			t.Fatalf("accessible option %q is %d of %d, want %d of %d", node.Name, node.PosInSet, node.SetSize, options, n)
		}
	}
	if options != n {
		t.Fatalf("assistive technology sees %d of %d choices", options, n)
	}
	decors := 0
	for _, root := range a.snapshot.Instances {
		if _, ok := tt.Find(dirLabel(root)); ok {
			decors++
		}
	}
	if decors < 2 || decors > 32 {
		t.Fatalf("mounted %d directory titles for a single viewport", decors)
	}
}

func TestRootPickerKeepsVisibleRowsWhileScrolling(t *testing.T) {
	a, tt := rootPickerFixture(t, 128)
	a.snapshot.ActiveRoot = a.snapshot.Instances[0].ID
	tt.Frame()
	label := a.L("instance_rail.game_directory")
	clickUI(t, tt, label)
	tt.Advance(300 * time.Millisecond)
	first, _ := tt.Find(label + " " + dirLabel(a.snapshot.Instances[0]))
	trigger, _ := tt.Find(label)
	check := func() {
		t.Helper()
		visible := 0
		for i := range a.snapshot.Instances {
			title := dirLabel(a.snapshot.Instances[i])
			row, ok := tt.Find(label + " " + title)
			if !ok {
				t.Fatalf("option %d lost its accessible label", i)
			}
			// Find reports the clipped rectangle (zero area for offscreen items).
			if i == 0 || row.H < first.H-.5 || row.W <= 0 || row.Y < first.Y || row.Y+row.H > trigger.Y-12 {
				continue
			}
			text, ok := tt.Find(title)
			if !ok || text.W <= 0 || text.H <= 0 || text.Y < row.Y || text.Y+text.H > row.Y+row.H+1 {
				t.Fatalf("option %d scrolled into view without its contents: row %+v, text %+v", i, row, text)
			}
			visible++
		}
		if visible < 2 {
			t.Fatalf("only %d full options reached the viewport", visible)
		}
	}
	for _, delta := range []float32{800, 4800, -2300} {
		tt.Scroll(first.X+first.W/2, first.Y+first.H/2, 0, delta)
		for range 12 {
			tt.Advance(time.Second / 60)
			check()
		}
	}
	snapshotUI(t, tt, "many-root-picker-scroll")
}

// Force a steady widget rebuild rather than measuring an idle render loop.
// Only the inventory size changes; the active directory is at its end.
func BenchmarkClosedRootPicker(b *testing.B) {
	for _, n := range []int{1, 64, 256} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			a, tt := rootPickerFixture(b, n)
			if !tt.HasText(dirLabel(*a.root())) {
				b.Fatal("active directory not shown")
			}
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

// A warmed, open popup: jump across the inventory, then return. This measures
// two real SelectBase keyboard events and their synchronous tester passes.
func BenchmarkRootPickerJump(b *testing.B) {
	for _, n := range []int{64, 256} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			a, tt := rootPickerFixture(b, n)
			label := a.L("instance_rail.game_directory")
			if err := tt.Click(label); err != nil {
				b.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			scroll := a.scrollTracks["select-scroll-root-picker-"+label]
			if scroll == nil || scroll.st.MaxY < 1 {
				b.Fatal("popup is not scrollable")
			}
			b.ReportAllocs()
			for b.Loop() {
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyEnd)
			}
			if scroll.st.Y < scroll.st.MaxY-1 {
				b.Fatalf("last directory out of view at %.1f of %.1f", scroll.st.Y, scroll.st.MaxY)
			}
		})
	}
}
