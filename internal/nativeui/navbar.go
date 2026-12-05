package nativeui

import "github.com/egoist/mygo/ui"

type navItem struct{ page, text, icon string }

func (a *App) navItems() []navItem {
	return []navItem{
		{"home", a.L("navbar.instances"), "home"},
		{"discover", a.L("navbar.discover"), "search"},
		{"wardrobe", a.L("navbar.wardrobe"), "skin"},
		{"tasks", a.L("navbar.tasks"), "tasks"},
	}
}

func (a *App) activeNavPage() string {
	if a.dialogOpen && a.surfaceKind(a.dialog) == surfacePage {
		return ""
	}
	return a.page
}

// navBar renders the top navigation track using Akivili's glass choice track
// with the shared elastic Liquid Glass sliding active pill.
func (a *App) navBar(c *ui.Context, p palette) {
	s := uiScale(c)
	trackBg, trackBd := glassChoiceTrackColors(p)
	active := a.activeNavPage()
	items := a.navItems()

	track := ui.Row(c.Key("sidebar")).Label("导航标签").FocusGroup(ui.Horizontal).
		Height(30).Padding(2.5).Radius(radiusButton).
		Background(trackBg).Border(1, trackBd).Gap(2).Shrink(1).MinWidth(0).AlignItems(ui.Center)

	pillRadius := float32(radiusButton)
	paintPill := func(pt *ui.Painter, pr ui.Rect, alpha float32) {
		if alpha <= 0.01 || pr.W <= 0 || pr.H <= 0 {
			return
		}
		paintLiquidActivePill(pt, pr, pillRadius, p, alpha, false)
	}

	var pillItems []elasticPillItem
	track.Children(func() {
		for _, it := range items {
			el := a.textTab(c, p, s, it, active)
			pillItems = append(pillItems, elasticPillItem{Key: it.page, El: el})
		}
	})

	attachElasticPill(c, track, "top-nav", active, pillItems, elasticPillOpts{
		Axis:            elasticPillHorizontal,
		MaxCrossSqueeze: 0.09,
		ReduceMotion:    a.reduceMotion(c),
		Instant:         a.themeWave.active,
	}, paintPill)
}

func (a *App) textTab(
	c *ui.Context,
	p palette,
	s float32,
	it navItem,
	active string,
) ui.Element {
	selected := active == it.page
	b := ui.ButtonBase(c.Key("nav-" + it.page)).Label(it.text).
		Height(25).PaddingX(12 * s).Gap(6 * s).AlignItems(ui.Center).
		Radius(radiusButton).Shrink(0).Cursor(ui.CursorPointer)
	if !selected && b.Hovered() {
		b.Background(settingsGlassHoverBg(p))
	}
	fg := p.TextMuted
	if selected || b.Hovered() {
		fg = p.Text
	}
	fg = b.AnimateColor("fg", fg, fastAnim)
	weight := 520
	if selected {
		weight = 650
	}
	b.Children(func() {
		ui.Text(c, it.text).FontSize(typeCallout * s).FontWeight(weight).TextColor(fg).NoWrap()
		a.taskCount(c, p, s, it.page)
	}).OnClick(func() {
		// Commit navigation between passes: the highlight and the contents
		// must agree in the first rendered frame after the click.
		a.quickAppearanceOpen = false
		a.goPage(it.page)
	})
	return b
}

func (a *App) taskCount(c *ui.Context, p palette, s float32, page string) {
	if page != "tasks" {
		return
	}
	n := 0
	for _, j := range a.snapshot.Jobs {
		if j.State == "running" || j.State == "queued" {
			n++
		}
	}
	if n == 0 {
		return
	}
	ui.Row(c).Shrink(0).Height(16 * s).PaddingX(5 * s).Radius(radiusPill).Background(p.PrimaryFill).Center().Children(func() {
		ui.Text(c, itoa(n)).FontSize(typeCaption2 * s).FontWeight(650).TextColor(p.PrimaryFg).NoWrap()
	})
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return "9+"
}
