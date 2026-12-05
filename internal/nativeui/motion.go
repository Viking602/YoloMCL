package nativeui

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
)

// Shared timing for UI transitions synced with Akivili desktop continuity
// (175–280ms SoftEase; strictly 0 FPS at rest).
const (
	motionDurEnter = 220 * time.Millisecond // panels, pages, drawers opening
	motionDurExit  = 175 * time.Millisecond // things leaving: crisp exit
	motionDurFast  = 120 * time.Millisecond // hover / press colors
	motionDurMove  = 240 * time.Millisecond // thumbs, sliders, selection
	motionSlide    = 14                     // DIPs a page / form slides
)

// easeOutCubic decelerates into place (enter); easeInCubic accelerates
// away (exit); easeStandard uses Akivili's calm SoftEase desktop curve.
func easeOutCubic(t float32) float32 { u := 1 - t; return 1 - u*u*u }
func easeInCubic(t float32) float32  { return t * t * t }

var easeStandard = motion.SoftEase

var (
	motionEnter       = ui.Animation{Duration: motionDurEnter, Ease: motion.SoftEase}
	motionExit        = ui.Animation{Duration: motionDurExit, Ease: easeInCubic}
	motionFast        = ui.Animation{Duration: motionDurFast, Ease: easeOutCubic}
	motionMove        = ui.Animation{Duration: motionDurMove, Ease: motion.SoftEase}
	motionPack        = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)}
	motionDialogEnter = ui.Animation{Duration: 220 * time.Millisecond, Ease: motion.SoftEase}
	motionDialogExit  = ui.Animation{Duration: 175 * time.Millisecond, Ease: easeOutCubic}
)

// The hero always shows the current selection. Keeping outgoing titles around
// makes rapid switches overlap. Fade only the incoming artwork and text,
// in fixed slots; the card surface and launch controls stay in place.
func heroSwap(c *ui.Context) ui.ElementTransition {
	if c.Preferences().ReduceMotion {
		return ui.ElementTransition{Colors: true}
	}
	return ui.ElementTransition{
		Animation: &motionFast, Colors: true,
		Enter: &ui.Motion{Opacity: 0},
	}
}

// navOrder is the top navigation order, used to slide pages in the
// direction of travel.
var navOrder = []string{"home", "discover", "wardrobe", "tasks", "settings"}

func navIndex(page string) int {
	for i, p := range navOrder {
		if p == page {
			return i
		}
	}
	return 0
}

// Slide the live destination over the outgoing page, which fades in place.
// Its glass, text and clips keep the same origin throughout the crossfade.
func navPageTransition(s, dir float32) ui.ElementTransition {
	return ui.ElementTransition{Animation: &motionEnter, Colors: true,
		Enter: &ui.Motion{X: dir * motionSlide * s, Opacity: 0},
		Exit:  &ui.Motion{Opacity: 0},
	}
}

// surfaceEntrance moves only the live destination. Keeping it opaque avoids an
// extra full-page blending layer and leaves live glass sampling its backdrop.
// Reduced motion replaces travel with a short, stationary fade.
func (a *App) surfaceEntrance(c *ui.Context, x, y float32) ui.ElementTransition {
	if a.reduceMotion(c) {
		return ui.ElementTransition{Animation: &motionFast, Colors: true, Enter: &ui.Motion{Opacity: .82}}
	}
	return ui.ElementTransition{Animation: &motionEnter, Colors: true, Enter: &ui.Motion{X: x, Y: y, Opacity: 1}}
}
