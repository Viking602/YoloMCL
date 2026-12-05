package nativeui

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	lobetheme "github.com/lobehub/lobe-mygo/pkg/theme"

	"github.com/Viking602/YoloMCL/internal/nativeui/kubai"
)

func heading(c *ui.Context, _, text, description string, actions func()) {
	pageHeader(c, nil, text, description, actions)
}

// pageHeader is the one page header: optional breadcrumb, large title,
// muted subtitle, actions on the right — aligned to the content grid.
func pageHeader(c *ui.Context, crumb func(), text, description string, actions func()) {
	s := uiScale(c)
	ui.Row(c).Label("页面标题栏").FillWidth().Gap(space5 * s).AlignItems(ui.End).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Shrink(1).Clip().Gap(space1 * s).Children(func() {
			if crumb != nil {
				crumb()
			}
			titleLabel := ui.Text(c, text).Label("页面标题 " + text).FontSize(typeDisplay * s).FontWeight(750).TextColor(ink).MinWidth(0).SingleLine()
			textTooltip(c, titleLabel, text, "", ui.Font{Family: c.Theme().Font, Size: typeDisplay * s, Weight: 750}, 1)
			if description != "" {
				bodyText(c, description).FontSize(typeCallout * s).TextColor(muted) // wraps: descriptive text never ellipsizes
			}
		})
		if actions != nil {
			ui.Row(c).Shrink(0).Gap(space2 * s).AlignItems(ui.Center).Children(actions)
		}
	})
}

func appleSoftIconBox(c *ui.Context, size float32, iconName string, from, to, fg ui.Color) {
	p := activePalette
	bgCol := p.Surface
	bdCol := p.Border
	iconCol := p.TextMuted
	if from != (ui.Color{}) && from != p.Surface && from != p.AccentSurface {
		bgCol = from.Alpha(0.11)
		bdCol = from.Alpha(0.22)
		iconCol = from
	} else if fg != (ui.Color{}) && fg != ui.Hex("#FFFFFF") {
		iconCol = fg
	}
	ui.Box(c).Size(size, size).Radius(iconRadius(size, uiScale(c))).Shrink(0).
		Background(bgCol).Border(1, bdCol).Center().Children(func() {
		if icons[iconName] != nil {
			ui.Icon(c, icons[iconName]).Size(size*.52, size*.52).TextColor(iconCol)
		}
	})
}

// badge renders Akivili's semantic soft-tinted status pill.
func badge(c *ui.Context, s string, color ui.Color) {
	scale := uiScale(c)
	p := activePalette
	fill, edge, fg := p.Surface, p.BorderSubtle, p.TextMuted
	switch color {
	case accent, blue:
		fill, edge, fg = p.InfoSurface, p.InfoBorder, p.Info
	case success, successInk:
		fill, edge, fg = p.SuccessSurface, p.SuccessBorder, p.Success
	case danger:
		fill, edge, fg = p.DangerSurface, p.DangerBorder, p.Danger
	case warning, warningInk:
		fill, edge, fg = p.WarningSurface, p.WarningBorder, p.Warning
	}
	ui.Row(c).Shrink(0).Padding(3*scale, space2*scale).Radius(radiusPill).Background(fill).Border(1, edge).Children(func() {
		ui.Text(c, s).FontSize(typeCaption * scale).FontWeight(550).TextColor(fg).NoWrap().Shrink(0)
	})
}

func tagChip(c *ui.Context, s string) {
	scale := uiScale(c)
	p := activePalette
	ui.Row(c).Shrink(0).Padding(3*scale, space2*scale).Radius(radiusPill).Background(p.Surface).Border(1, p.BorderSubtle).Children(func() {
		ui.Text(c, s).FontSize(typeCaption2 * scale).FontWeight(500).TextColor(p.TextMuted).NoWrap().Shrink(0)
	})
}

func card(c *ui.Context, key string, fn func()) {
	s := uiScale(c)
	glass(ui.Column(c.Key(key)).FillWidth().Clip().Gap(16*s).Padding(20*s, 24*s), radiusCard, s).Children(fn)
}

// textField is the one single-line input styled with a crisp flat white surface,
// subtle neutral border that deepens on hover, and a restrained accent focus ring.
func textField(c *ui.Context, value *string) ui.Element {
	s := uiScale(c)
	p := activePalette
	e := ui.TextInput(c, value).Height(btnMd*s).Padding(0, 12*s).FontSize(typeCallout * s).Radius(radiusControl).TextColor(p.Text)
	fill := settingsGlassControlBg(p, false)
	edge := p.BorderStrong
	if e.Focused() {
		edge = p.Accent
		e.Shadow(0, 0, 0, 2*s, p.AccentSurface)
	} else if e.Hovered() {
		edge = p.BorderStrong.Mix(p.Text, 0.16)
	}
	e.Background(e.AnimateColor("input-bg", fill, fastAnim)).Border(max(float32(1), s), e.AnimateColor("input-edge", edge, fastAnim))
	if inDialog && e.Shortcut(0, ui.KeyEnter) && lastDialogPrimary != "" {
		enterFired = lastDialogPrimary
	}
	return e
}

func empty(c *ui.Context, titleText, description string) {
	emptyState(c, "empty", "folder", titleText, description, nil)
}

// loadingState is the shared in-progress placeholder: a Lobe card whose
// icon and message are centered on both axes, so loading text never hugs a
// corner of its container.
func loadingState(c *ui.Context, key, text string) {
	s := uiScale(c)
	glass(ui.Column(c.Key(key)).Label(text).FillWidth().MinHeight(132*s).Padding(space6*s), radiusCard, s).AlignItems(ui.Center).Justify(ui.Center).Gap(space3 * s).Children(func() {
		statusSpinner(c, 22*s)
		ui.Text(c, text).FontSize(typeCallout * s).FontWeight(500).TextColor(muted).TextAlign(ui.Center).SingleLine()
	})
}

// statusLine centers a short status message inside a form or dialog body.
func statusLine(c *ui.Context, text string, color ui.Color, busy bool) {
	s := uiScale(c)
	p := activePalette
	ui.Row(c).FillWidth().MinHeight(44*s).Padding(space2*s, space4*s).Radius(radiusControl).Background(p.Surface).Border(1, p.BorderSubtle).AlignItems(ui.Center).Justify(ui.Center).Gap(space2 * s).Children(func() {
		if busy {
			statusSpinner(c, 16*s)
		}
		tooltip(c, ui.Text(c, text).FontSize(typeCallout*s).FontWeight(500).TextColor(color).TextAlign(ui.Center).MinWidth(0).Shrink(1).SingleLine(), text)
	})
}

// statusSpinner turns only the loader's artwork; the surrounding page and its
// layout do not need to be rebuilt for the next angle.
func statusSpinner(c *ui.Context, size float32) {
	p := activePalette
	paintSpinningIcon(c, "", kubai.LoaderCircle(), size, size, p.TextMuted, 900*time.Millisecond, p.ReduceMotion || c.Preferences().ReduceMotion)
}

// progressBar renders Lobe UI's feedback.Progress line bar.
func progressBar(c *ui.Context, frac float64, status feedback.ProgressStatus) {
	if status == feedback.ProgressActive && (activePalette.ReduceMotion || c.Preferences().ReduceMotion) {
		status = feedback.ProgressNormal
	}
	pct := float32(min(max(frac, 0), 1) * 100)
	feedback.Progress(c, pct, feedback.ProgressProps{
		Status: status,
		Size:   lobetheme.Middle,
	})
}
