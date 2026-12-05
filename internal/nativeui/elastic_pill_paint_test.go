package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A real paint is necessary: layout bounds alone cannot prove the indicator
// keeps moving when nothing else in the page asks MyGo to rebuild the view.
func TestElasticPillPaintsBetweenBuilds(t *testing.T) {
	active := "a"
	builds, paints := 0, 0
	var last ui.Rect
	var alpha float32
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		track := ui.Row(c.Key("test-track")).FillWidth().Height(35).Padding(3).Gap(3).Background(ui.Hex("#ffffff"))
		var items []elasticPillItem
		track.Children(func() {
			for _, name := range []string{"a", "b", "c"} {
				e := ui.ButtonBase(c.Key(name)).Label(name).Grow(1).Basis(0).FillHeight()
				e.OnClick(func() { active = name })
				items = append(items, elasticPillItem{Key: name, El: e})
			}
		})
		attachElasticPill(c, track, "test", active, items, elasticPillOpts{MaxCrossSqueeze: .09, ReduceMotion: c.Preferences().ReduceMotion}, func(p *ui.Painter, r ui.Rect, a float32) {
			paints++
			last, alpha = r, a
			p.Fill(r, ui.Hex("#13579b").Alpha(a), 6)
		})
	}, 300, 80)
	tt.Image()
	rest := addonFilterBounds(t, tt, "a")
	if last != rest || alpha != 1 {
		t.Fatalf("first paint missing: %+v alpha %v, want %+v", last, alpha, rest)
	}
	clickUI(t, tt, "c")
	tt.Image()
	before, atClick := builds, paints
	tt.Advance(80 * time.Millisecond)
	tt.Image()
	mid := last
	if mid.X <= rest.X || mid.X >= 195 || mid.W <= rest.W || mid.H >= rest.H || paints <= atClick || builds != before {
		t.Fatalf("pill did not stretch in a retained paint: %+v builds %d→%d paints %d→%d", mid, before, builds, atClick, paints)
	}
	// Advance stops at the last display tick before its endpoint. Sample
	// the old route at the input timestamp before comparing the new route.
	tt.Frame()
	tt.Image()
	mid = last
	clickUI(t, tt, "a")
	tt.Image()
	if abs32(last.X-mid.X) > .01 || abs32((last.X+last.W)-(mid.X+mid.W)) > .01 {
		t.Fatalf("retarget jumped from %+v to %+v", mid, last)
	}
	before = builds
	tt.Advance(360 * time.Millisecond)
	tt.Image()
	if last != rest || tt.FramePending() || builds != before {
		t.Fatalf("did not settle at %+v: %+v builds %d→%d", rest, last, before, builds)
	}
	idle := paints
	tt.Advance(400 * time.Millisecond)
	if paints != idle {
		t.Fatal("settled pill requested another paint")
	}

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	clickUI(t, tt, "b")
	tt.Image()
	end := addonFilterBounds(t, tt, "b")
	if last != end || alpha != 0 {
		t.Fatalf("reduced-motion selection moved, or skipped fade: %+v alpha %v want %+v", last, alpha, end)
	}
	before = builds
	tt.Advance(60 * time.Millisecond)
	tt.Image()
	if last != end || alpha <= 0 || alpha >= 1 || builds != before {
		t.Fatalf("reduced-motion fade frame: %+v alpha %v builds %d→%d", last, alpha, before, builds)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Image()
	if alpha != 1 || tt.FramePending() {
		t.Fatal("reduced fade did not finish")
	}
	tt.SetSize(458, 80)
	tt.Frame()
	tt.Image()
	if target := addonFilterBounds(t, tt, "b"); last != target || tt.FramePending() {
		t.Fatalf("stale geometry after resize: %+v vs %+v", last, target)
	}
	tt.SetPreferences(ui.Preferences{})
	clickUI(t, tt, "a")
	tt.SetWindowHidden(true)
	idle = paints
	tt.Advance(time.Second)
	if paints != idle || tt.FramePending() {
		t.Fatal("hidden pill kept painting or scheduling")
	}
	tt.SetWindowHidden(false)
	tt.Image()
	if last != addonFilterBounds(t, tt, "a") || tt.FramePending() {
		t.Fatal("showing the window replayed an expired flight")
	}
}

func TestElasticPillDistinctTracksCanShareAControlName(t *testing.T) {
	var rects [2]ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			for i, parent := range []string{"page", "dialog"} {
				track := ui.Row(c.Key(parent)).FillWidth().Height(30)
				var child ui.Element
				track.Children(func() { child = ui.Box(c.Key("selected")).Label(parent).Width(60).FillHeight() })
				attachElasticPill(c, track, "seg-ver-mem-mode", "selected", []elasticPillItem{{"selected", child}}, elasticPillOpts{}, func(p *ui.Painter, r ui.Rect, alpha float32) { rects[i] = r; p.Fill(r, ui.Hex("#361830"), 6) })
			}
		})
	}, 200, 80)
	tt.Image()
	if rects[0] != addonFilterBounds(t, tt, "page") || rects[1] != addonFilterBounds(t, tt, "dialog") || rects[0].Y == rects[1].Y {
		t.Fatalf("page and dialog stole one another's anchor: %v", rects)
	}
}

func TestElasticPillKeyboardTimingAndResizeDuringFlight(t *testing.T) {
	start := time.Unix(10, 0)
	track := ui.Rect{W: 120, H: 180}
	first := ui.Rect{X: 8, Y: 6, W: 22, H: 32}
	last := ui.Rect{X: 8, Y: 106, W: 22, H: 32}
	for _, keyboard := range []bool{false, true} {
		var s elasticPillState
		opts := elasticPillOpts{Axis: elasticPillVertical, MaxCrossSqueeze: .09, KeyboardTriggered: keyboard}
		s.pose(start, "first", track, first, opts)
		track.H += 3 // changed bold label, not a reason to skip this selection
		s.pose(start, "last", track, last, opts)
		delay := elasticPillTrailDelay
		duration := elasticPillTrailDur
		if keyboard {
			delay = elasticPillKeyTrailDelay
			duration = elasticPillKeyTrailDur
		}
		mid, _, going := s.pose(start.Add(delay/2), "last", track, last, opts)
		if !going || mid.Y != first.Y || mid.Y+mid.H <= first.Y+first.H {
			t.Errorf("keyboard=%t missing leading edge: %+v", keyboard, mid)
		}
		settled, _, going := s.pose(start.Add(delay+duration), "last", track, last, opts)
		if going || settled != last {
			t.Errorf("keyboard=%t wrong duration or end: %+v", keyboard, settled)
		}
		s.pose(start.Add(time.Second), "first", track, first, opts)
		track.W += 10
		freeze, alpha, going := s.pose(start.Add(time.Second+20*time.Millisecond), "first", track, first, opts)
		if going || alpha != 1 || freeze != first {
			t.Errorf("keyboard=%t resize retained motion: %+v", keyboard, freeze)
		}
	}
}
