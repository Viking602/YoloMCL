package nativeui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/nativeui/kubai"
)

// noticeTone returns Akivili's semantic colors, Kubai icon, and spoken label for a notice kind.
func (a *App) noticeTone(kind string) (fg, fill, border ui.Color, icon *ui.SVG, name string) {
	t := a.tr()
	p := activePalette
	switch kind {
	case "error":
		return p.Danger, p.DangerSurface, p.DangerBorder, kubai.CircleAlert(), t.NoticeError
	case "warning":
		return p.Warning, p.WarningSurface, p.WarningBorder, kubai.TriangleAlert(), t.NoticeWarning
	case "success":
		return p.Success, p.SuccessSurface, p.SuccessBorder, kubai.CheckCircle2(), t.NoticeInfo
	}
	return p.Accent, p.InfoSurface, p.InfoBorder, kubai.Info(), t.NoticeInfo
}

// noticeBody is the shared semantic inline alert notice.
func (a *App) noticeBody(c *ui.Context, kind, msg, detail string, actions func()) ui.Element {
	s := uiScale(c)
	p := activePalette
	fg, fill, border, icon, name := a.noticeTone(kind)
	row := ui.Row(c).Label(name+"通知").FillWidth().Padding(space3*s, space4*s).Radius(radiusRow).Background(fill).Border(1, border).Gap(space3 * s).AlignItems(ui.Center)
	return row.Children(func() {
		ui.Icon(c, icon).Size(17*s, 17*s).TextColor(fg).Shrink(0)
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3 * s).Children(func() {
			ui.Text(c, msg).FontSize(typeCallout * s).FontWeight(550).TextColor(p.Text).Wrap()
			if detail != "" && detail != msg {
				ui.Text(c, detail).FontSize(typeFootnote * s).TextColor(p.TextMuted).Wrap()
			}
		})
		if actions != nil {
			ui.Row(c).Gap(space2 * s).Shrink(0).AlignItems(ui.Center).Children(actions)
		}
	})
}

// inlineNotice shows a notice in place, where the problem is.
func (a *App) inlineNotice(c *ui.Context, kind, msg, detail string) {
	a.noticeBody(c, kind, msg, detail, nil)
}

// lobeAlert renders Akivili's soft semantic callout banner (works cleanly in Light & Dark).
func lobeAlert(c *ui.Context, kind, text string) {
	s := uiScale(c)
	p := activePalette
	fg, fill, border, icon := p.Info, p.InfoSurface, p.InfoBorder, kubai.Info()
	switch kind {
	case "success":
		fg, fill, border, icon = p.Success, p.SuccessSurface, p.SuccessBorder, kubai.CheckCircle2()
	case "warning":
		fg, fill, border, icon = p.Warning, p.WarningSurface, p.WarningBorder, kubai.TriangleAlert()
	case "error":
		fg, fill, border, icon = p.Danger, p.DangerSurface, p.DangerBorder, kubai.CircleAlert()
	}
	ui.Row(c).FillWidth().Padding(10*s, 12*s).Gap(10*s).Radius(radiusControl).
		Background(fill).Border(1, border).AlignItems(ui.Start).Children(func() {
		ui.Box(c).Height(18 * s).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
			ui.Icon(c, icon).Size(15*s, 15*s).TextColor(fg)
		})
		bodyText(c, text).FontSize(typeFootnote * s).TextColor(p.TextMuted).Grow(1).MinWidth(0)
	})
}

func topToastPillStyle(p palette, col ui.Color) (bg, border ui.Color, badgeAlpha float32) {
	if p.Dark {
		return p.PanelOpaque, col.Alpha(0.42), 0.18
	}
	return p.PanelOpaque, col.Alpha(0.32), 0.12
}

// toast renders Akivili's unified centered top-edge drop-down Liquid Glass pill
// (Radius 19, semantic circular badge, translucent frosted material, hover-to-pause).
// Errors stay until dismissed and offer Retry, Logs, Copy, and Dismiss actions.
func (a *App) toast(c *ui.Context) {
	s := uiScale(c)
	t := a.tr()
	p := activePalette
	if a.message != "" {
		a.noticeShown = a.message
		a.noticeShownKind = a.noticeKind
		if a.noticeShownKind == "" {
			a.noticeShownKind = "info"
			if a.errorMessage {
				a.noticeShownKind = "error"
			}
		}
	}
	if a.noticeFor != a.message {
		a.noticeRetry, a.noticeFor = nil, ""
	}
	winW, _ := c.Size()
	strip := ui.Column(c.Key("toast-strip")).Absolute().Top(0).Left(0).Width(winW).
		AlignItems(ui.Center).Padding(12, 16, 22, 16).Clip().PassThrough()

	target, anim := float32(0), motionExit
	undo := a.noticeUndo
	hasUndo := undo != nil && undo.message == a.message
	if a.message != "" && (a.dialog == "" || a.surfaceKind(a.dialog) == surfacePage) && a.confirmation == nil {
		target, anim = 1, motionEnter
	}
	presence := strip.AnimateTo("toast-presence", target, anim)
	if a.reduceMotion(c) {
		presence = strip.Jump("toast-presence", target)
	}
	if presence <= .01 || a.noticeShown == "" {
		if a.message == "" {
			a.noticeShown, a.noticeCopied = "", false
			a.toastUntil = time.Time{}
		}
		strip.Height(0)
		return
	}
	msg, kind := a.noticeShown, a.noticeShownKind
	fg, _, _, icon, name := a.noticeTone(kind)
	_, pillBorder, badgeAlpha := topToastPillStyle(p, fg)
	maxPillW := clampF32(winW-40, 260, 820)

	strip.Children(func() {
		host := ui.Box(c.Key("toast-host")).Label("页面通知").MaxWidth(maxPillW)
		// Ordinary info notices leave after 4 s; Undo stays until used or
		// dismissed. Hover and keyboard focus pause an ordinary notice's clock.
		if kind == "info" && a.message != "" && !hasUndo {
			if host.Hovered() || host.FocusWithin() {
				a.toastHeld = true
			} else if a.toastHeld {
				a.toastHeld = false
				a.toastGen++
			}
			key := fmt.Sprintf("toast-life-%d-%s", a.toastGen, msg)
			if a.toastHeld {
				a.toastUntil = time.Time{}
			} else {
				if a.toastLifeKey != key || a.toastUntil.IsZero() {
					a.toastLifeKey, a.toastUntil = key, c.Now().Add(toastLife)
				}
				remaining := a.toastUntil.Sub(c.Now())
				if remaining <= 0 {
					a.message, a.noticeKind = "", ""
				}
				c.After(max(0, remaining))
			}
		}

		slideY := -(float32(52)) * (1 - presence)
		host.Opacity(presence).Translate(0, slideY).Children(func() {
			pill := ui.Row(c.Key("top-toast-pill")).
				Role(ui.RoleAlert).Label(name+"通知").
				MinHeight(38).MaxWidth(maxPillW).
				Padding(7, 10, 7, 12).Gap(9).Radius(19).
				AlignItems(ui.Center).
				Material(liquidPopoverMaterial(p, a.themeWave.active)).
				Border(1, pillBorder).
				Shadow(0, 10, 28, 0, liquidGlassShadow(p)).Clip()
			pill.Children(func() {
				ui.Box(c).Size(22, 22).Radius(11).Center().Shrink(0).
					Background(fg.Alpha(badgeAlpha)).Children(func() {
					ui.Icon(c, icon).Size(13.5, 13.5).TextColor(fg)
				})
				ui.Text(c, msg).FontSize(13 * s).FontWeight(580).LineHeight(1.35).TextColor(p.Text).Shrink(1).MinWidth(0).Wrap()

				pillAction := func(key, labelText, iconKey string, disabled bool) bool {
					btn := ui.ButtonBase(c.Key(key)).Label(labelText).Height(24).Padding(0, 9).Gap(4).Radius(radiusButton).
						AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Cursor(ui.CursorPointer).
						Background(fg.Alpha(0.12)).Border(1, fg.Alpha(0.30))
					if btn.Hovered() && !disabled {
						btn.Background(fg.Alpha(0.22))
					}
					if disabled {
						btn.Opacity(0.45).Cursor(ui.CursorDefault)
					}
					return btn.Children(func() {
						if iconKey != "" && icons[iconKey] != nil {
							ui.Icon(c, icons[iconKey]).Size(11, 11).TextColor(fg).Shrink(0)
						}
						ui.Text(c, labelText).Label("按钮文字 " + key).FontSize(11.5).FontWeight(600).TextColor(fg).SingleLine()
					}).Clicked() && !disabled
				}

				ui.Row(c).Gap(6).Shrink(0).AlignItems(ui.Center).Children(func() {
					if hasUndo && pillAction("notice-undo", a.L("floating.undo"), "refresh", undo.pending) {
						a.undoRemoval()
					}
					if kind == "error" {
						if a.noticeRetry != nil && pillAction("notice-retry", t.NoticeRetry, "refresh", false) {
							retry := a.noticeRetry
							a.message, a.noticeRetry = "", nil
							retry()
						}
						if pillAction("notice-logs", t.NoticeLogs, "terminal", false) {
							a.message = ""
							a.openDialog("logs")
						}
						copyText := t.NoticeCopy
						if a.noticeCopied {
							copyText = t.NoticeCopied
						}
						if pillAction("notice-copy", copyText, "check", false) {
							c.WriteClipboard(msg)
							a.noticeCopied = true
						}
					}
					xBtn := ui.ButtonBase(c.Key("dismiss-msg")).Label(t.DismissNotice).
						Size(22, 22).Radius(11).Center().Shrink(0).Cursor(ui.CursorPointer)
					if xBtn.Hovered() {
						xBtn.Background(settingsGlassHoverBg(p))
					}
					if xBtn.Children(func() {
						ui.Icon(c, kubai.X()).Size(11.5, 11.5).TextColor(p.TextMuted)
					}).Clicked() {
						a.message, a.noticeKind, a.noticeCopied = "", "", false
					}
				})
			})
		})
	})
}

const toastLife = 4 * time.Second
