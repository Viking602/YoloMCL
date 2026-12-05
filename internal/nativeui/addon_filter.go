package nativeui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

type addonFilterMotion struct {
	scope, key string
	progress   float32
}

// Keep the buttons stationary and move just one selection surface beneath
// them. Measured widths also accommodate English labels and large counts.
func (a *App) addonFilterPills(c *ui.Context, total, on, off, updates int) {
	s := uiScale(c)
	type option struct {
		key, text, count string
		x, width         float32
	}
	options := []option{
		{key: "", text: a.L("addon_filter.all"), count: fmt.Sprint(total)},
		{key: "on", text: a.L("addon_filter.enabled"), count: fmt.Sprint(on)},
	}
	if off > 0 || a.addonFilterKind == "off" {
		options = append(options, option{key: "off", text: a.L("addon_filter.disabled"), count: fmt.Sprint(off)})
	}
	if updates > 0 || a.addonFilterKind == "update" {
		options = append(options, option{key: "update", text: a.L("addon_filter.updates"), count: fmt.Sprint(updates)})
	}
	selected := a.addonFilterKind
	var width, x, w float32
	for i := range options {
		o := &options[i]
		labelW, _ := measureTextCached(c, ui.Span{Text: o.text, Font: uiSansFamily(), Size: typeFootnote * s, Weight: 600})
		countW, _ := measureTextCached(c, ui.Span{Text: o.count, Font: uiSansFamily(), Features: "tnum", Size: typeFootnote * s, Weight: 500})
		o.x, o.width = width, labelW+countW+28*s
		if o.key == selected {
			x, w = o.x, o.width
		}
		width += o.width + space2*s
	}
	pal := activePalette
	trackBg, _ := glassChoiceTrackColors(pal)
	track := ui.Row(c.Key("addon-filter-track")).Label("资源筛选").Font(uiSansFamily()).FocusGroup(ui.Horizontal).Width(width - space2*s).Height(28 * s).Gap(space2 * s).Shrink(0)
	x = track.AnimateTo("selection-x", x, motionMove)
	w = track.AnimateTo("selection-width", w, motionMove)
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		for _, o := range options {
			p.Fill(ui.Rect{X: r.X + o.x, Y: r.Y, W: o.width, H: r.H}, trackBg, radiusButton)
		}
	}).Children(func() {
		ui.Box(c.Key("addon-filter-selection")).Label("筛选选中背景").Absolute().Left(x).Top(0).Width(w).Height(28 * s).Radius(radiusButton).ZIndex(-1).IgnoreInput(true).Draw(func(pt *ui.Painter, rect ui.Rect) {
			paintLiquidActivePill(pt, rect, radiusButton, pal, 1, false)
		})
		for _, o := range options {
			b := ui.ButtonBase(c.Key("addon-filter-" + o.key)).Label(o.text).Width(o.width).Height(28 * s).Gap(8 * s).Radius(radiusButton).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Cursor(ui.CursorPointer)
			fg, hover := pal.TextMuted, ui.Transparent
			if selected == o.key {
				fg = pal.Text
			} else if b.Hovered() {
				fg = pal.Text
				hover = settingsGlassHoverBg(pal)
			}
			fg = b.AnimateColor("fg", fg, motionFast)
			b.Background(b.AnimateColor("hover", hover, motionFast))
			if b.Children(func() {
				ui.Text(c, o.text).FontSize(typeFootnote * s).FontWeight(550).TextColor(fg).NoWrap()
				ui.Text(c, o.count).FontFeatures("tnum").FontSize(typeFootnote * s).FontWeight(500).TextColor(muted).NoWrap()
			}).Clicked() {
				a.addonFilterKind = o.key
			}
		}
	})
}

// Animate only a filter change, not background metadata refreshes. The new
// results are immediately interactive; rapid switches continue the entrance
// already in progress instead of flashing or retaining stale clickable cards.
func (a *App) addonResultBody(c *ui.Context) ui.Element {
	s := uiScale(c)
	body := ui.Column(c.Key("addon-results")).Label("筛选结果").FillWidth().Gap(20 * s)
	m := &a.addonFilterMotion
	scope := a.versionSwapKey() + "|" + a.addonTab
	if m.scope != scope || c.Preferences().ReduceMotion {
		body.Jump("reveal", 1)
	} else if m.key != a.addonFilterKind && m.progress == 1 {
		body.Jump("reveal", 0)
	}
	m.scope, m.key = scope, a.addonFilterKind
	m.progress = body.AnimateTo("reveal", 1, motionEnter)
	y := (1 - m.progress) * 6 * s
	// Layout offsets keep text at native resolution, without resampling the
	// whole virtualized list as a transformed layer on every animation frame.
	return body.Opacity(.55+.45*m.progress).Margin(y, 0, -y, 0)
}
