package nativeui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type surfaceKind uint8

const (
	surfaceDialog surfaceKind = iota
	surfaceDrawer
	surfacePage
)

func (a *App) surfaceKind(name string) surfaceKind {
	switch name {
	case "install", "logs", "java":
		return surfacePage
	case "launcherUpdate":
		if a.launcherUpdateRequired() {
			return surfacePage
		}
	case "project":
		if a.project != nil && a.project.Type == "modpack" {
			return surfacePage
		}
		return surfaceDrawer
	case "account", "export", "keyBindings", "packReport":
		return surfaceDrawer
	case "packUpdate":
		if a.packPlanReport {
			return surfaceDrawer
		}
	}
	return surfaceDialog
}

type taskPageMotion struct {
	page, task      string
	alternate       bool
	seedAt, landsAt time.Time
}

// Two keyed layers suffice for a crossfade. On a third click MyGo retargets
// the fading layer from its current pose instead of compositing another old
// page. Keep the actual route keyed inside it: controls must never inherit
// the input, focus or local state of a previous occupant. Tasks use the same
// layer so opening one does not add a second viewport animation.
func (a *App) pageBody(c *ui.Context) ui.Element {
	s := uiScale(c)
	m := ui.Local(c.Root(), "task-page-arrival", func() taskPageMotion { return taskPageMotion{} })
	changedPage := m.page != "" && m.page != a.page
	if changedPage {
		m.alternate = !m.alternate
		m.seedAt = time.Time{}
	}
	m.page = a.page
	key := "nav-layer-a"
	if m.alternate {
		key = "nav-layer-b"
	}
	layer := ui.Column(c.Key(key)).Absolute().Left(0).Top(0).Right(0).Bottom(0)
	task := ""
	if a.dialogOpen && a.surfaceKind(a.dialog) == surfacePage {
		task = a.dialog
	}
	arriving := !changedPage && m.task != task
	m.task = task
	contentKey := "page-" + a.page
	if task != "" {
		contentKey += "/" + task
	}
	var body ui.Element
	layer.Children(func() {
		body = ui.Column(c.Key(contentKey)).Fill().MinWidth(0).MinHeight(0).Padding(10)
	})
	if arriving {
		m.seedAt, m.landsAt = c.Now(), time.Time{}
	}
	if c.Instant() {
		m.seedAt = time.Time{}
	}
	if !m.seedAt.IsZero() {
		// Multiple View passes can run before a frame commits. Keep its first
		// pose for that whole timestamp; arm one build for the destination.
		// The remaining frames paint and hit-test without rebuilding View.
		seed := c.Now().Equal(m.seedAt)
		var pose ui.Pose
		anim := motionEnter
		if a.reduceMotion(c) {
			anim = motionFast
			if seed {
				pose.Fade = .18
			}
		} else if seed {
			pose.Y = motionSlide * s
			if task == "" {
				pose.Y = -pose.Y
			}
		}
		body.AnimatePose(pose, anim)
		if seed {
			c.After(time.Nanosecond)
		} else {
			// Paint-only frames move hit targets but do not publish an updated
			// accessibility tree. Publish the final geometry exactly once.
			if m.landsAt.IsZero() {
				m.landsAt = c.Now().Add(anim.Duration)
			}
			if left := m.landsAt.Sub(c.Now()); left > 0 {
				c.After(left)
			} else {
				m.seedAt = time.Time{}
			}
		}
	}
	switch {
	case task != "":
		layer.Transition(ui.ElementTransition{Duration: -1, Colors: true})
	case a.reduceMotion(c):
		layer.Transition(a.surfaceEntrance(c, 0, 0))
	default:
		layer.Transition(navPageTransition(s, a.pageDir))
	}
	return body
}

// Main tasks occupy the existing page slot. Navigation and the original close
// action return to the page behind them, with the same draft guard as a dialog.
func (a *App) taskPage(c *ui.Context) bool {
	if !a.dialogOpen || a.surfaceKind(a.dialog) != surfacePage {
		return false
	}
	s := uiScale(c)
	a.dialogShown = a.dialog
	if a.dialog == "install" {
		a.gameInstallWorkspace(c)
		return true
	}
	_, h := c.Size()
	atelierStageIsland(c, "task-page-"+a.dialog, "", func() {
		ui.Column(c).Lang(a.lang()).Fill().MaxWidth(1160 * s).AlignSelf(ui.Center).Padding(24 * s).Children(func() {
			box := ui.Column(c).Fill().MinHeight(0)
			box.Children(func() { a.surfacePanel(c, box, 1, s, h-24*s, surfacePage) })
		})
	})
	return true
}
