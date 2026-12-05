package nativeui

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"

	"github.com/Viking602/YoloMCL/internal/nativeui/kubai"
)

const (
	// Shared live shimmer rhythm (Akivili §7.3): 2400ms cycle, 30 FPS step cap.
	liveShimmerPeriod = 2400 * time.Millisecond
	liveShimmerSweep  = 0.62
	liveShimmerFloor  = 0.55
	liveShimmerHalf   = 0.42
	liveShimmerFade   = 280 * time.Millisecond
	liveShimmerStep   = 33 * time.Millisecond

	// Shared elastic selection capsule timings (Akivili §7.1).
	elasticPillLeadDur       = 180 * time.Millisecond
	elasticPillTrailDelay    = 16 * time.Millisecond
	elasticPillTrailDur      = 274 * time.Millisecond
	elasticPillMidDur        = 230 * time.Millisecond
	elasticPillKeyLeadDur    = 125 * time.Millisecond
	elasticPillKeyTrailDelay = 12 * time.Millisecond
	elasticPillKeyTrailDur   = 188 * time.Millisecond
	elasticPillKeyMidDur     = 160 * time.Millisecond
	reduceMotionFadeDur      = 150 * time.Millisecond
)

func liveShimmerPhaseAt(now time.Time) float32 {
	p := int64(liveShimmerPeriod)
	ns := ((now.UnixNano() % p) + p) % p
	return float32(ns) / float32(p)
}

func liveBreathAt(now time.Time) float32 {
	ph := float64(liveShimmerPhaseAt(now))
	return float32(0.62 + 0.38*(0.5+0.5*math.Cos(2*math.Pi*ph)))
}

// A clipped loading indicator must neither draw nor arm a timer. The scene's
// broader culling bounds can include space for shadows just outside the clip.
func overlapsPaintClip(r, clip ui.Rect) bool {
	return min(r.X+r.W, clip.X+clip.W) > max(r.X, clip.X) &&
		min(r.Y+r.H, clip.Y+clip.H) > max(r.Y, clip.Y)
}

// paintSpinningIcon renders a continuously rotating vector icon inside a retained
// Painter.Draw callback paced at 30 FPS (zero full view rebuilds).
func paintSpinningIcon(c *ui.Context, key string, icon *ui.SVG, boxSize, iconSize float32, color ui.Color, period time.Duration, reduceMotion bool) ui.Element {
	if icon == nil {
		icon = kubai.LoaderCircle()
	}
	if boxSize <= 0 {
		boxSize = iconSize
	}
	if period <= 0 {
		period = 900 * time.Millisecond
	}
	var box ui.Element
	if key != "" {
		box = ui.Box(c.Key(key))
	} else {
		box = ui.Box(c)
	}
	box.Size(boxSize, boxSize).Center().Shrink(0)
	box.Draw(func(pt *ui.Painter, r ui.Rect) {
		if !overlapsPaintClip(r, pt.Visible()) {
			return
		}
		ir := ui.Rect{
			X: r.X + (r.W-iconSize)*0.5,
			Y: r.Y + (r.H-iconSize)*0.5,
			W: iconSize,
			H: iconSize,
		}
		if reduceMotion {
			pt.Icon(icon, ir, color)
			return
		}
		p := int64(period)
		ns := ((pt.Now().UnixNano() % p) + p) % p
		deg := float32(ns) / float32(p) * 360
		cx, cy := r.X+r.W*0.5, r.Y+r.H*0.5
		pt.Transform(ui.Rotation(deg), cx, cy, func() {
			pt.Icon(icon, ir, color)
		})
		// Keep the same cadence on displays with an unknown refresh rate too.
		pt.After(liveShimmerStep)
	})
	return box
}

type elasticPillAxis uint8

const (
	elasticPillHorizontal elasticPillAxis = iota
	elasticPillVertical
)

type elasticPillItem struct {
	Key string
	El  ui.Element
}

type elasticPillOpts struct {
	Axis              elasticPillAxis
	MaxCrossSqueeze   float32
	UnderlineHeight   float32
	ReduceMotion      bool
	Instant           bool
	KeyboardTriggered bool
}

// One motion per mounted track. Only the painter samples it; the rest of the
// page does not need building or laying out again as these six values move.
type pillPose struct {
	start, end, rest, cross, size, alpha float32
}

type elasticPillState struct {
	key                     string
	width, height           float32
	from, to                pillPose
	started                 time.Time
	lead, trail, delay, mid time.Duration
	forward, reduced        bool
	travel                  float32
}

func pillTarget(r ui.Rect, opts elasticPillOpts) pillPose {
	if opts.Axis == elasticPillVertical {
		return pillPose{r.Y, r.Y + r.H, r.H, r.X, r.W, 1}
	}
	if opts.UnderlineHeight > 0 {
		return pillPose{r.X, r.X + r.W, r.W, r.Y + r.H - opts.UnderlineHeight, opts.UnderlineHeight, 1}
	}
	return pillPose{r.X, r.X + r.W, r.W, r.Y, r.H, 1}
}

func (s *elasticPillState) sample(now time.Time) (pillPose, bool) {
	if s.started.IsZero() {
		return s.to, false
	}
	age := now.Sub(s.started)
	moving := false
	tween := func(from, to float32, delay, dur time.Duration, ease ui.Easing) float32 {
		if from == to || age >= delay+dur {
			return to
		}
		moving = true
		if age <= delay {
			return from
		}
		return from + (to-from)*ease(float32(age-delay)/float32(dur))
	}
	sd, ed, sDelay, eDelay := s.lead, s.trail, time.Duration(0), s.delay
	if s.forward {
		sd, ed, sDelay, eDelay = ed, sd, eDelay, sDelay
	}
	a, b := s.from, s.to
	p := pillPose{
		tween(a.start, b.start, sDelay, sd, motion.SoftEase), tween(a.end, b.end, eDelay, ed, motion.SoftEase),
		tween(a.rest, b.rest, 0, s.mid, motion.SoftEase), tween(a.cross, b.cross, 0, s.mid, motion.SoftEase), tween(a.size, b.size, 0, s.mid, motion.SoftEase),
		tween(a.alpha, b.alpha, 0, reduceMotionFadeDur, ui.EaseOut),
	}
	return p, moving
}

// A retarget always takes the current pose, even if another interaction
// interrupts it between paints. A layout change at rest follows the actual
// button without playing an entrance. In reduced motion only alpha moves.
func (s *elasticPillState) pose(now time.Time, key string, track, target ui.Rect, opts elasticPillOpts) (ui.Rect, float32, bool) {
	next := pillTarget(target, opts)
	changed := key != s.key
	resized := abs32(track.W-s.width) > 1 || abs32(track.H-s.height) > 1
	switch {
	case s.key == "" || opts.Instant || (!changed && (resized || opts.ReduceMotion != s.reduced)):
		s.to, s.started = next, time.Time{}
	case opts.ReduceMotion && changed:
		s.from, s.to, s.started = next, next, now
		s.from.alpha = 0
	case changed || (!opts.ReduceMotion && !s.started.IsZero() && next != s.to):
		// Changing the bold label may also change the track's intrinsic
		// width. A selection still moves; resizing alone snaps.
		p, moving := s.sample(now)
		s.from, s.to, s.started = p, next, now
		s.forward = next.start+next.end >= p.start+p.end
		s.travel = abs32((next.start + next.end - p.start - p.end) * .5)
		s.lead, s.trail, s.delay, s.mid = elasticPillLeadDur, elasticPillTrailDur, elasticPillTrailDelay, elasticPillMidDur
		if opts.KeyboardTriggered {
			s.lead, s.trail, s.delay, s.mid = elasticPillKeyLeadDur, elasticPillKeyTrailDur, elasticPillKeyTrailDelay, elasticPillKeyMidDur
		}
		if moving {
			s.delay = 0
		}
	case next != s.to:
		s.to, s.started = next, time.Time{}
	}
	s.key, s.width, s.height, s.reduced = key, track.W, track.H, opts.ReduceMotion
	p, moving := s.sample(now)
	if !moving {
		s.started = time.Time{}
	}
	length := abs32(p.end - p.start)
	squeeze := float32(0)
	if excess := length - p.rest; moving && !opts.ReduceMotion && excess > .25 {
		squeeze = opts.MaxCrossSqueeze * clamp01(excess/max(float32(14), s.travel*.38))
	}
	size := max(float32(0), p.size*(1-clampF32(squeeze, 0, .45)))
	cross := p.cross + (p.size-size)*.5
	start := min(p.start, p.end)
	if opts.Axis == elasticPillVertical {
		return ui.Rect{X: cross, Y: start, W: size, H: length}, p.alpha, moving
	}
	return ui.Rect{X: start, Y: cross, W: length, H: size}, p.alpha, moving
}

func attachElasticPill(c *ui.Context, track ui.Element, key, active string, items []elasticPillItem, opts elasticPillOpts, paint func(*ui.Painter, ui.Rect, float32)) {
	st := ui.Local(track, key, func() elasticPillState { return elasticPillState{} })
	// Keep one handle per track identity, not per visit: MyGo's window owns a
	// Handle binding until close. Its committed bounds are available in the
	// painter, including after first layout, text reflow and a DPI change.
	type anchorKey uint64 // a dialog and its parent may use the same control name
	anchor := ui.Local(c.Root(), anchorKey(track.ID()), func() ui.Handle { return ui.Handle{} })
	found := false
	for _, item := range items {
		if item.El.FocusVisible() {
			opts.KeyboardTriggered = true
		}
		if item.Key == active {
			item.El.Bind(anchor)
			found = true
		}
	}
	if !found {
		*st = elasticPillState{}
		return
	}
	opts.Instant = opts.Instant || c.Instant()
	hidden := c.WindowHidden()
	track.Draw(func(pt *ui.Painter, r ui.Rect) {
		if hidden || !overlapsPaintClip(r, pt.Visible()) {
			return
		}
		b := anchor.Bounds(c)
		if b.W <= 0 || b.H <= 0 {
			return
		}
		b.X -= r.X
		b.Y -= r.Y
		pr, alpha, moving := st.pose(pt.Now(), active, r, b, opts)
		pr.X += r.X
		pr.Y += r.Y
		paint(pt, pr, alpha)
		if moving {
			pt.AnimationFrame()
		}
	})
}
