package nativeui

import (
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

type lazyCaptionSVG struct {
	once sync.Once
	svg  *ui.SVG
	raw  string
}

func (l *lazyCaptionSVG) get() *ui.SVG {
	l.once.Do(func() {
		l.svg = ui.MustParseSVG([]byte(l.raw))
	})
	return l.svg
}

// Crisp Windows 11 Fluent-proportioned vector glyphs (12x12 viewBox, 1.15-1.2px stroke)
// rendered inside the floating Liquid Glass topbar capsule so window controls never
// overflow the rounded capsule edges on Windows.
var (
	winCaptionMinimizeSVG = lazyCaptionSVG{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12" fill="none"><path d="M1.5 6H10.5" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`}
	winCaptionMaximizeSVG = lazyCaptionSVG{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12" fill="none"><path d="M3.25 1.75H8.75A1.5 1.5 0 0 1 10.25 3.25V8.75A1.5 1.5 0 0 1 8.75 10.25H3.25A1.5 1.5 0 0 1 1.75 8.75V3.25A1.5 1.5 0 0 1 3.25 1.75Z" fill="none" stroke="currentColor" stroke-width="1.15" stroke-linejoin="round"/></svg>`}
	winCaptionRestoreSVG  = lazyCaptionSVG{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12" fill="none"><path d="M3 3.5H7.25A1.25 1.25 0 0 1 8.5 4.75V9A1.25 1.25 0 0 1 7.25 10.25H3A1.25 1.25 0 0 1 1.75 9V4.75A1.25 1.25 0 0 1 3 3.5Z" fill="none" stroke="currentColor" stroke-width="1.15" stroke-linejoin="round"/><path d="M3.75 3.5V3A1.25 1.25 0 0 1 5 1.75H9A1.25 1.25 0 0 1 10.25 3V7A1.25 1.25 0 0 1 9 8.25H8.5" fill="none" stroke="currentColor" stroke-width="1.15" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
	winCaptionCloseSVG    = lazyCaptionSVG{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12" fill="none"><path d="M2.25 2.25L9.75 9.75M9.75 2.25L2.25 9.75" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`}
)

// hasModalCoveringTopbar prevents the invisible Win32 Snap-Layout HTMAXBUTTON overlay
// from intercepting pointer hover/clicks while a modal overlay covers the workbench.
func (a *App) hasModalCoveringTopbar() bool {
	return a.dialogOpen || a.confirmation != nil || a.quickAppearanceOpen
}

func (a *App) triggerWindowMinimize() {
	if a.win != nil {
		a.win.Minimize()
	}
}

func (a *App) triggerWindowMaximizeToggle() {
	if a.win == nil {
		return
	}
	if a.win.IsMaximized() {
		a.win.Unmaximize()
		a.winMaximized = false
	} else {
		a.win.Maximize()
		a.winMaximized = true
	}
}

func (a *App) triggerWindowClose() {
	if a.win != nil {
		a.win.Close()
	}
}

// renderWindowsCaptionControls renders concentric 32x28px rounded (8px radius) window
// control buttons seated cleanly inside the 40px (14px radius) floating Liquid Glass
// topbar capsule (6px top/bottom/right margin => exact concentric 14-6=8px corner arc).
// Marking the maximize button with .MaximizeButton() preserves native Windows 11 Snap Layouts.
func (a *App) renderWindowsCaptionControls(c *ui.Context, p palette, keyPrefix string, allowSnap bool) {
	t := a.tr()
	inactive := a.windowStateInit && !a.windowFocused
	restFg := p.TextMuted
	if inactive {
		restFg = p.TextSubtle.Alpha(0.72)
	}
	hoverBg := ui.RGBA(20, 24, 34, 0.075)
	pressBg := ui.RGBA(20, 24, 34, 0.13)
	if p.Dark {
		hoverBg = ui.RGBA(255, 255, 255, 0.11)
		pressBg = ui.RGBA(255, 255, 255, 0.17)
	}
	closeHoverBg := ui.Hex("#C42B1C")
	closePressBg := ui.Hex("#C42B1C").Alpha(0.84)
	closeHoverFg := ui.Hex("#FFFFFF")

	btnTrans := ui.ElementTransition{Duration: 80 * time.Millisecond, Colors: true}
	if a.reduceMotion(c) || p.Transition.Duration < 0 {
		btnTrans = ui.ElementTransition{Duration: -1, Colors: true}
	}

	ui.Row(c.Key(keyPrefix)).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
		// Subtle vertical hairline separating workbench controls from window controls.
		ui.Box(c).Width(1).Height(14).Background(p.BorderStrong.Alpha(0.36)).Margin(0, 4, 0, 2).Shrink(0)

		renderBtn := func(key, label string, glyph *ui.SVG, isClose, isMax bool, onClick func()) {
			btn := ui.ButtonBase(c.Key(key)).Label(label).
				Size(32, 28).Radius(radiusButton).Center().Shrink(0).
				Cursor(ui.CursorPointer)
			if btnTrans.Duration > 0 {
				btn.Transition(btnTrans)
			}
			if isMax && allowSnap {
				btn.MaximizeButton()
			}
			bg := ui.Transparent
			fg := restFg
			switch {
			case btn.Pressed() && isClose:
				bg = closePressBg
				fg = closeHoverFg
			case btn.Hovered() && isClose:
				bg = closeHoverBg
				fg = closeHoverFg
			case btn.Pressed():
				bg = pressBg
				fg = p.Text
			case btn.Hovered():
				bg = hoverBg
				fg = p.Text
			}
			if btnTrans.Duration > 0 {
				bg = btn.AnimateColor("win-bg", bg, ui.Animation{Duration: btnTrans.Duration, Ease: easeOutCubic})
			}
			applySmoothSurface(btn, radiusButton, bg, ui.Transparent, 0)
			btn.Children(func() {
				ic := ui.Icon(c, glyph).FontSize(11.5).TextColor(fg)
				if btnTrans.Duration > 0 {
					ic.Transition(btnTrans)
				}
			}).OnClick(onClick)
		}

		renderBtn(keyPrefix+"-min", t.WinMinimize, winCaptionMinimizeSVG.get(), false, false, a.triggerWindowMinimize)

		maxLabel := t.WinMaximize
		maxGlyph := winCaptionMaximizeSVG.get()
		if a.winMaximized {
			maxLabel = a.L("appearance.win_restore")
			maxGlyph = winCaptionRestoreSVG.get()
		}
		renderBtn(keyPrefix+"-max", maxLabel, maxGlyph, false, true, a.triggerWindowMaximizeToggle)

		renderBtn(keyPrefix+"-close", t.WinClose, winCaptionCloseSVG.get(), true, false, a.triggerWindowClose)
	})
}
