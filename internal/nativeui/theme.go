package nativeui

import (
	"math"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	ltheme "github.com/lobehub/lobe-mygo/pkg/theme"
)

type frameThemeKey struct {
	scaleBits    uint32
	dark         bool
	snapInstant  bool
	glassPct     int
	wallpaper    string
	wpBlur       int
	wpClarity    int
	wpFit        string
	uiFont       string
	codeFont     string
	reduceMotion bool
	prefs        ui.Preferences
}

type cachedFrameTheme struct {
	valid  bool
	key    frameThemeKey
	pal    palette
	theme  *ui.Theme
	tokens *ltheme.Tokens
}

type themePreset struct {
	ID, Name, Swatch string
}

var themePresets = []themePreset{
	{ID: "graphite", Name: "Graphite", Swatch: "#2F2F2F"},
}

func isValidThemePreset(id string) bool {
	return id == "graphite"
}

func normalizeThemePreset(id string) string {
	return "graphite"
}

func normalizeAppearanceMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "dark":
		return "dark"
	case "system":
		return "system"
	default:
		return "light"
	}
}

const defaultGlassTransparency = 60

func clampGlassTransparency(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func (a *App) glassTransparencyPref() int {
	if a.settings.GlassTransparency == nil {
		return defaultGlassTransparency
	}
	return clampGlassTransparency(*a.settings.GlassTransparency)
}

func (a *App) setGlassTransparencyPref(v int) {
	clamped := clampGlassTransparency(v)
	a.settings.GlassTransparency = &clamped
}

func (a *App) wallpaperBlurPref() int {
	if a.settings.WallpaperBlur == nil {
		return defaultWallpaperBlur
	}
	return clampWallpaperBlur(*a.settings.WallpaperBlur)
}

func (a *App) setWallpaperBlurPref(v int) {
	clamped := clampWallpaperBlur(v)
	a.settings.WallpaperBlur = &clamped
}

func (a *App) wallpaperTextClarityPref() int {
	if a.settings.WallpaperTextClarity == nil {
		return defaultWallpaperTextClarity
	}
	return clampWallpaperTextClarity(*a.settings.WallpaperTextClarity)
}

func (a *App) setWallpaperTextClarityPref(v int) {
	clamped := clampWallpaperTextClarity(v)
	a.settings.WallpaperTextClarity = &clamped
}

func (a *App) hasWallpaperPref() bool {
	return strings.TrimSpace(a.settings.Wallpaper) != ""
}

func (a *App) reduceMotion(c *ui.Context) bool {
	if a.settings.ReduceMotion {
		return true
	}
	return c != nil && c.Preferences().ReduceMotion
}

type palette struct {
	Dark   bool
	Nebula bool
	Spring bool
	Mono   bool

	Canvas        ui.Color
	Bg2           ui.Color
	Toolbar       ui.Color
	ToolbarBorder ui.Color

	Sidebar            ui.Color
	SidebarBorder      ui.Color
	SidebarControl     ui.Color
	SidebarRowHover    ui.Color
	SidebarRowSelected ui.Color

	Surface        ui.Color
	SurfaceRaised  ui.Color
	PanelOpaque    ui.Color
	SurfaceHover   ui.Color
	SurfacePressed ui.Color

	Border       ui.Color
	BorderSubtle ui.Color
	BorderStrong ui.Color
	Focus        ui.Color

	Text           ui.Color
	TextMuted      ui.Color
	TextSubtle     ui.Color
	MultiplierText ui.Color
	IconMuted      ui.Color

	Accent        ui.Color
	AccentFill    ui.Color
	AccentFg      ui.Color
	AccentSurface ui.Color
	AccentBorder  ui.Color
	Accent2       ui.Color
	Accent2Fill   ui.Color

	Primary        ui.Color
	PrimaryFill    ui.Color
	PrimaryFg      ui.Color
	PrimaryHover   ui.Color
	PrimaryPressed ui.Color

	MessageSurface ui.Color
	MessageBorder  ui.Color
	CodeBg         ui.Color
	CodeBorder     ui.Color

	Success        ui.Color
	SuccessSurface ui.Color
	SuccessBorder  ui.Color
	Warning        ui.Color
	WarningFill    ui.Color
	WarningSurface ui.Color
	WarningBorder  ui.Color
	Danger         ui.Color
	DangerSurface  ui.Color
	DangerBorder   ui.Color
	Info           ui.Color
	InfoSurface    ui.Color
	InfoBorder     ui.Color

	// V1 Breathing Trace state & diff tokens.
	RunAccent   ui.Color
	OkText      ui.Color
	DiffAdd     ui.Color
	DiffDel     ui.Color
	FailAccent  ui.Color
	WaitAccent  ui.Color
	HighlightBg ui.Color

	TerminalBg     ui.Color
	TerminalFg     ui.Color
	TerminalCursor ui.Color

	Shadow ui.Color

	UltraGrad [3]ui.Color
	FocusGrad [3]ui.Color
	SendGrad  [2]ui.Color

	GlassLevel float32

	Wallpaper            ui.ImageSource
	WallpaperFit         ui.Fit
	WallpaperBlur        float32
	WallpaperTextClarity float32
	wallpaperBlurScale   float32

	UIFont       string
	CodeFont     string
	ReduceMotion bool

	Transition ui.ElementTransition
}

func (p palette) hasWallpaper() bool {
	return p.Wallpaper != nil
}

var uiButtonTransition = ui.ElementTransition{Duration: 120 * time.Millisecond, Colors: true}

// Active frame palette and synced semantic tokens used across all screens.
// Synchronized each frame by applyTheme(c) and initialized to Graphite Light
// at startup so standalone widget tests always have valid calibrated colors.
var (
	activePalette = resolvePalette("graphite", false, ui.Preferences{})
	lobeLight     = lobeTokensPtr(activePalette)

	bg            ui.Color
	panel         ui.Color
	raised        ui.Color
	line          ui.Color
	lineStrong    ui.Color
	glassEdge     ui.Color
	ink           ui.Color
	inkSecondary  ui.Color
	muted         ui.Color
	lobePrimary   ui.Color
	accent        ui.Color
	accentIndigo  = ui.Hex("#4A59C4")
	accentViolet  = ui.Hex("#8B5CF6")
	accentSoft    ui.Color
	blue          ui.Color
	danger        ui.Color
	dangerSoft    ui.Color
	fieldColor    ui.Color
	fieldHover    ui.Color
	selectedColor ui.Color
	success       ui.Color
	successInk    ui.Color
	successSoft   ui.Color
	warning       ui.Color
	warningInk    ui.Color
	theme         *ui.Theme
	fastAnim      = motionFast

	chromeBg          ui.Color
	contentBackground ui.Color
)

func init() {
	syncLegacyTokens(activePalette, lobeLight)
}

func lobeTokensPtr(p palette) *ltheme.Tokens {
	tk := lobeTokensFrom(p)
	return &tk
}

func syncLegacyTokens(p palette, tk *ltheme.Tokens) {
	activePalette = p
	if tk != nil {
		lobeLight = tk
	}
	bg = p.Canvas
	panel = p.PanelOpaque
	if panel.A == 0 {
		panel = p.SurfaceRaised
	}
	if !p.Dark {
		panel = p.SurfaceRaised
		if panel.A < 230 {
			panel = p.PanelOpaque
		}
	}
	raised = p.Surface
	if p.Dark && raised.A < 180 {
		raised = frostedOpaqueFallback(p.PanelOpaque).Mix(ui.Hex("#FFFFFF"), 0.06)
	}
	line = p.Border
	lineStrong = p.BorderStrong
	glassEdge = p.Border
	ink = p.Text
	inkSecondary = p.TextMuted
	muted = p.TextSubtle
	lobePrimary = p.PrimaryFill
	if lobePrimary.A == 0 {
		lobePrimary = p.Primary
	}
	accent = p.Accent
	accentSoft = p.AccentSurface
	blue = p.Info
	danger = p.Danger
	dangerSoft = p.DangerSurface
	fieldColor = p.SurfaceRaised
	fieldHover = p.SurfaceHover
	if p.Dark {
		fieldColor = p.Surface
	}
	selectedColor = p.SidebarRowSelected
	success = p.Success
	successInk = p.Success
	successSoft = p.SuccessSurface
	warning = p.Warning
	warningInk = p.Warning
	accentIndigo = p.Info
	accentViolet = p.Accent2
	if p.Dark {
		disabledFill = p.PanelOpaque
		disabledEdge = p.Border
		disabledInk = ui.Hex("#969DAB")
	} else {
		disabledFill = p.Surface
		disabledEdge = p.Border
		disabledInk = ui.Hex("#525763")
	}
	tagNeutral = p.TextMuted
	chromeBg = p.Canvas
	contentBackground = p.Canvas
	overviewCardBackground = p.SurfaceRaised
	syncButtonMaterials(p)
}

type themeFontConfigKey struct {
	preset string
	uiFont string
}

var (
	themeConfigsOnce   sync.Once
	themeConfigs       map[string]*ltheme.Config
	themeFontConfigsMu sync.RWMutex
	themeFontConfigs   = map[themeFontConfigKey]*ltheme.Config{}
)

func textSelectionColor(p palette) ui.Color {
	switch {
	case p.Mono && p.Dark:
		return ui.RGBA(110, 146, 200, 0.28)
	case p.Mono:
		return ui.RGBA(56, 78, 112, 0.22)
	case p.Nebula && !p.Spring && p.Dark:
		return ui.RGBA(96, 165, 250, 0.34)
	case p.Nebula && !p.Spring && !p.Dark:
		return ui.RGBA(79, 129, 255, 0.25)
	case p.Dark:
		return ui.RGBA(96, 165, 250, 0.32)
	default:
		return ui.RGBA(59, 130, 246, 0.24)
	}
}

func themeScrollbarStyle(p palette) ui.ScrollbarStyle {
	var thumb, hover, active ui.Color
	switch {
	case p.Dark:
		thumb = ui.RGBA(255, 255, 255, 0.18)
		hover = ui.RGBA(255, 255, 255, 0.34)
		active = ui.RGBA(255, 255, 255, 0.52)
	case p.Mono:
		thumb = ui.RGBA(32, 32, 36, 0.22)
		hover = ui.RGBA(32, 32, 36, 0.40)
		active = ui.RGBA(32, 32, 36, 0.58)
	case p.Spring:
		thumb = ui.RGBA(48, 43, 36, 0.20)
		hover = ui.RGBA(48, 43, 36, 0.38)
		active = ui.RGBA(48, 43, 36, 0.56)
	default:
		thumb = ui.RGBA(34, 28, 66, 0.18)
		hover = ui.RGBA(34, 28, 66, 0.36)
		active = ui.RGBA(34, 28, 66, 0.54)
	}
	return ui.ScrollbarStyle{
		TrackWidth: scrollbarTrackWidth,
		ThumbWidth: scrollbarThumbWidth,
		Radius:     scrollbarThumbWidth / 2,
		MinLength:  28,
		Track:      ui.Transparent,
		Thumb:      thumb,
		Hover:      hover,
		Active:     active,
	}
}

func applyThemeConfigDefaults(cfg *ltheme.Config, lp, dp palette, uiFont string) {
	lt := cfg.Theme(false)
	dt := cfg.Theme(true)
	lt.Font = uiFont
	dt.Font = uiFont
	lt.Selection = textSelectionColor(lp)
	dt.Selection = textSelectionColor(dp)
	lt.Scrollbar = ui.Transparent
	lt.ScrollbarWidth = scrollHitWidth
	lt.ScrollbarStyle = ui.ScrollbarStyle{}
	dt.Scrollbar = ui.Transparent
	dt.ScrollbarWidth = scrollHitWidth
	dt.ScrollbarStyle = ui.ScrollbarStyle{}
}

func initThemeConfigs() {
	themeConfigsOnce.Do(func() {
		themeConfigs = make(map[string]*ltheme.Config, len(themePresets))
		for _, preset := range themePresets {
			lp := resolvePalette(preset.ID, false, ui.Preferences{})
			dp := resolvePalette(preset.ID, true, ui.Preferences{})
			cfg := ltheme.NewConfig(lobeTokensFrom(lp), lobeTokensFrom(dp))
			applyThemeConfigDefaults(cfg, lp, dp, defaultUIFont)
			themeConfigs[preset.ID] = cfg
		}
	})
}

func themeConfigFor(preset string) *ltheme.Config {
	initThemeConfigs()
	preset = normalizeThemePreset(preset)
	if cfg, ok := themeConfigs[preset]; ok {
		return cfg
	}
	return themeConfigs["graphite"]
}

func themeConfigForFont(preset, uiFont string) *ltheme.Config {
	initThemeConfigs()
	preset = normalizeThemePreset(preset)
	if uiFont == "" || uiFont == defaultUIFont {
		return themeConfigFor(preset)
	}
	key := themeFontConfigKey{preset: preset, uiFont: uiFont}
	themeFontConfigsMu.RLock()
	cfg, ok := themeFontConfigs[key]
	themeFontConfigsMu.RUnlock()
	if ok {
		return cfg
	}
	themeFontConfigsMu.Lock()
	defer themeFontConfigsMu.Unlock()
	if cfg, ok = themeFontConfigs[key]; ok {
		return cfg
	}
	lp := resolvePalette(preset, false, ui.Preferences{})
	dp := resolvePalette(preset, true, ui.Preferences{})
	cfg = ltheme.NewConfig(lobeTokensFrom(lp), lobeTokensFrom(dp))
	applyThemeConfigDefaults(cfg, lp, dp, uiFont)
	themeFontConfigs[key] = cfg
	return cfg
}

func lobeTokensFrom(p palette) ltheme.Tokens {
	var tk ltheme.Tokens
	elevated := p.PanelOpaque
	if elevated.A == 0 {
		elevated = p.SurfaceRaised
	}
	if p.Dark {
		tk = *ltheme.Dark()
		tk.BgBase = p.Canvas
		tk.BgLayout = p.Canvas
		if p.Nebula {
			tk.BgContainer = elevated
		} else {
			tk.BgContainer = p.SurfaceRaised
		}
		tk.BgContainerSecondary = p.Sidebar
		tk.BgElevated = elevated
		tk.Border = p.BorderStrong
		tk.BorderSecondary = p.Border
		tk.Split = p.BorderSubtle
		tk.Fill = ui.RGBA(255, 255, 255, 0.14)
		tk.FillSecondary = ui.RGBA(255, 255, 255, 0.09)
		tk.FillTertiary = ui.RGBA(255, 255, 255, 0.055)
		tk.FillQuaternary = ui.RGBA(255, 255, 255, 0.03)
	} else {
		tk = *ltheme.Light()
		tk.BgBase = p.Canvas
		tk.BgLayout = p.Sidebar
		if p.Nebula {
			tk.BgContainer = elevated
		} else {
			tk.BgContainer = p.SurfaceRaised
		}
		tk.BgContainerSecondary = p.Sidebar
		tk.BgElevated = elevated
		tk.Border = p.BorderStrong
		tk.BorderSecondary = p.Border
		tk.Split = p.BorderSubtle
		if p.Mono {
			tk.Fill = ui.RGBA(24, 24, 28, 0.068)
			tk.FillSecondary = ui.RGBA(24, 24, 28, 0.045)
			tk.FillTertiary = ui.RGBA(24, 24, 28, 0.028)
			tk.FillQuaternary = ui.RGBA(24, 24, 28, 0.016)
		} else if p.Spring {
			tk.Fill = ui.RGBA(35, 41, 53, 0.095)
			tk.FillSecondary = ui.RGBA(35, 41, 53, 0.06)
			tk.FillTertiary = ui.RGBA(35, 41, 53, 0.038)
			tk.FillQuaternary = ui.RGBA(35, 41, 53, 0.022)
		} else if p.Nebula {
			tk.Fill = ui.RGBA(34, 26, 82, 0.12)
			tk.FillSecondary = ui.RGBA(34, 26, 82, 0.08)
			tk.FillTertiary = ui.RGBA(34, 26, 82, 0.05)
			tk.FillQuaternary = ui.RGBA(34, 26, 82, 0.03)
		} else {
			tk.Fill = ui.RGBA(18, 18, 28, 0.12)
			tk.FillSecondary = ui.RGBA(18, 18, 28, 0.075)
			tk.FillTertiary = ui.RGBA(18, 18, 28, 0.045)
			tk.FillQuaternary = ui.RGBA(18, 18, 28, 0.025)
		}
	}
	tk.Dark = p.Dark
	primFill := p.PrimaryFill
	if primFill.A == 0 {
		primFill = p.Primary
	}
	tk.Primary = primFill
	tk.PrimaryHover = p.PrimaryHover
	tk.PrimaryActive = p.PrimaryPressed
	tk.PrimaryForeground = p.PrimaryFg
	tk.PrimaryBg = p.AccentSurface
	tk.PrimaryBorder = p.Accent.Alpha(0.35)

	tk.Text = p.Text
	tk.TextHeading = p.Text
	tk.TextLabel = p.Text
	tk.TextSecondary = p.TextMuted
	tk.TextTertiary = p.TextSubtle
	tk.TextDescription = p.TextMuted
	tk.TextPlaceholder = p.TextSubtle
	tk.Icon = p.IconMuted
	tk.IconHover = p.Text

	tk.Info = p.Accent
	tk.InfoText = p.Accent
	tk.InfoHover = p.Accent.Mix(p.Text, 0.2)
	tk.InfoActive = p.Accent
	tk.InfoBg = p.AccentSurface
	tk.InfoBorder = p.Accent.Alpha(0.30)
	tk.InfoFillTertiary = p.AccentSurface
	tk.InfoFillQuaternary = p.Accent.Alpha(0.08)
	tk.Link = p.Accent
	tk.LinkHover = p.Accent.Mix(p.Text, 0.18)

	tk.Success = p.Success
	tk.SuccessText = p.Success
	tk.SuccessBg = p.SuccessSurface
	tk.SuccessBorder = p.Success.Alpha(0.30)
	tk.SuccessFillTertiary = p.SuccessSurface
	tk.SuccessFillQuaternary = p.Success.Alpha(0.08)

	tk.Warning = p.Warning
	tk.WarningText = p.Warning
	tk.WarningBg = p.WarningSurface
	tk.WarningBorder = p.Warning.Alpha(0.30)
	tk.WarningFillTertiary = p.WarningSurface
	tk.WarningFillQuaternary = p.Warning.Alpha(0.08)

	tk.Error = p.Danger
	tk.ErrorText = p.Danger
	tk.ErrorBg = p.DangerSurface
	tk.ErrorBorder = p.Danger.Alpha(0.30)
	tk.ErrorFillTertiary = p.DangerSurface
	tk.ErrorFillQuaternary = p.Danger.Alpha(0.08)

	tk.BorderRadius = radiusControl
	tk.BorderRadiusLG = radiusCard
	tk.BorderRadiusSM = radiusBadge
	tk.BorderRadiusXS = radiusMin
	return tk
}

func (a *App) isDark(c *ui.Context) bool {
	switch normalizeAppearanceMode(a.settings.Appearance) {
	case "dark":
		return true
	case "light":
		return false
	default: // "system"
		if a.systemDarkKnown {
			return a.systemDark
		}
		if c != nil {
			if base := c.Theme(); base != nil {
				return base.Dark
			}
		}
		return false
	}
}

func (a *App) applyTheme(c *ui.Context) (*ltheme.Tokens, palette) {
	// Capture OS appearance before c.SetTheme overrides c.Theme() for this frame.
	if c != nil {
		if base := c.Theme(); base != nil {
			a.systemDark = base.Dark
			a.systemDarkKnown = true
		}
	}
	s := uiScale(c)
	dark := a.isDark(c)
	preset := "graphite"
	themeKey := preset + "|light"
	if dark {
		themeKey = preset + "|dark"
	}
	if a.lastThemeKey != "" && a.lastThemeKey != themeKey {
		// Hold instant color snap across the c.SetTheme rebuild + first painted frame so
		// buttons, pills, and cards never flash stale light/dark backgrounds on switch.
		a.themeSnapFrames = 3
	}
	a.lastThemeKey = themeKey

	snapInstant := a.themeSnapFrames > 0 || a.themeWave.active
	if a.themeSnapFrames > 0 {
		a.themeSnapFrames--
	}

	uiFont := a.uiFontFamilyPref()
	codeFont := a.codeFontFamilyPref()
	prefs := c.Preferences()
	rm := a.reduceMotion(c)
	key := frameThemeKey{
		scaleBits:    math.Float32bits(s),
		dark:         dark,
		snapInstant:  snapInstant,
		glassPct:     a.glassTransparencyPref(),
		wallpaper:    strings.TrimSpace(a.settings.Wallpaper),
		wpBlur:       a.wallpaperBlurPref(),
		wpClarity:    a.wallpaperTextClarityPref(),
		wpFit:        a.settings.WallpaperFit,
		uiFont:       uiFont,
		codeFont:     codeFont,
		reduceMotion: rm,
		prefs:        prefs,
	}
	if a.themeCache.valid && a.themeCache.key == key {
		p := a.themeCache.pal
		a.framePalette = p
		c.SetTheme(a.themeCache.theme)
		if theme != a.themeCache.theme {
			theme = a.themeCache.theme
			syncLegacyTokens(p, a.themeCache.tokens)
		}
		return a.themeCache.tokens, p
	}

	cfg := themeConfigForFont(preset, uiFont)

	p := resolvePalette(preset, dark, prefs)
	p.ReduceMotion = rm
	p.UIFont = uiFont
	p.CodeFont = codeFont
	p.GlassLevel = float32(key.glassPct) / 100.0
	p.Wallpaper, p.WallpaperFit = a.resolveActiveWallpaper()
	p.WallpaperBlur = float32(key.wpBlur) / 100.0
	if p.hasWallpaper() && !prefs.ReduceTransparency && !glassIsSolid(p.GlassLevel) {
		p.WallpaperTextClarity = float32(key.wpClarity) / 100.0
	}
	p = applyWallpaperTextContrast(p)
	if snapInstant {
		p.Transition = ui.ElementTransition{Duration: -1, Colors: true}
	} else {
		p.Transition = uiButtonTransition
	}

	baseTheme := *cfg.Theme(dark)
	baseTheme.Font = uiFont
	baseTheme.FontSize = 14.5 * s
	baseTheme.Radius = radiusControl
	baseTheme.Spacing = space2 * s
	baseTheme.Focus = p.Accent
	// Keep scrollArea's overlay bar responsible for visible auto-hiding thumbs;
	// clearing ScrollbarStyle keeps MyGo's native track transparent for hit-testing.
	baseTheme.Scrollbar = ui.Transparent
	baseTheme.ScrollbarWidth = scrollHitWidth
	baseTheme.ScrollbarStyle = ui.ScrollbarStyle{}
	baseTheme.Selection = textSelectionColor(p)
	c.SetTheme(&baseTheme)

	tk := lobeTokensPtr(p)
	a.framePalette = p
	theme = &baseTheme
	syncLegacyTokens(p, tk)
	a.themeCache = cachedFrameTheme{
		valid:  true,
		key:    key,
		pal:    p,
		theme:  &baseTheme,
		tokens: tk,
	}
	return tk, p
}

// newTheme initializes Akivili's Graphite Light launcher theme after assets load.
func newTheme() *ui.Theme {
	initThemeConfigs()
	lp := resolvePalette("graphite", false, ui.Preferences{})
	cfg := themeConfigFor("graphite")
	t := *cfg.Theme(false)
	t.Font = defaultUIFont
	t.FontSize = 14.5
	t.Radius = radiusControl
	t.Spacing = space2
	t.Focus = lp.Focus
	t.Selection = textSelectionColor(lp)
	syncLegacyTokens(lp, lobeTokensPtr(lp))
	return &t
}

// resolvePalette returns Akivili's calibrated Graphite industrial monochrome
// Liquid Glass palette (Silver-Quartz Light & Anodized Obsidian Dark).
func resolvePalette(preset string, dark bool, prefs ui.Preferences) palette {
	_ = preset
	var p palette
	if dark {
		p = palette{
			Dark:               true,
			Nebula:             true,
			Mono:               true,
			Canvas:             ui.Hex("#1E2026"),
			Bg2:                ui.Hex("#111317"),
			Toolbar:            ui.Hex("#1B1D23"),
			ToolbarBorder:      ui.RGBA(255, 255, 255, 0.12),
			Sidebar:            ui.Hex("#17191F"),
			SidebarBorder:      ui.RGBA(255, 255, 255, 0.11),
			SidebarControl:     ui.RGBA(255, 255, 255, 0.065),
			SidebarRowHover:    ui.RGBA(255, 255, 255, 0.06),
			SidebarRowSelected: ui.Hex("#282B33"),
			Surface:            ui.Hex("#24272F"),
			SurfaceRaised:      ui.Hex("#2C2F38"),
			PanelOpaque:        ui.Hex("#22252C"),
			SurfaceHover:       ui.Hex("#30343E"),
			SurfacePressed:     ui.Hex("#353944"),
			Border:             ui.RGBA(255, 255, 255, 0.105),
			BorderSubtle:       ui.RGBA(255, 255, 255, 0.062),
			BorderStrong:       ui.RGBA(255, 255, 255, 0.19),
			Text:               ui.Hex("#EFF1F5"),
			TextMuted:          ui.Hex("#B6BCC7"),
			TextSubtle:         ui.Hex("#A2A8B5"),
			MultiplierText:     ui.Hex("#A2A8B5"),
			IconMuted:          ui.Hex("#9EA5B2"),
			Primary:            ui.Hex("#EFF1F5"),
			PrimaryFill:        ui.Hex("#E6E9EF"),
			PrimaryFg:          ui.Hex("#16181D"),
			PrimaryHover:       ui.Hex("#F7F8FA"),
			PrimaryPressed:     ui.Hex("#D4D8E0"),
			Accent:             ui.Hex("#D8DCE4"),
			AccentFill:         ui.Hex("#BCC2CE"),
			AccentFg:           ui.Hex("#15171C"),
			Accent2:            ui.Hex("#A5ACB8"),
			Accent2Fill:        ui.Hex("#8B929F"),
			Warning:            ui.Hex("#D6B66F"),
			WarningFill:        ui.Hex("#C4A255"),
			Success:            ui.Hex("#6EC6A2"),
			Danger:             ui.Hex("#DB8D89"),
			Info:               ui.Hex("#A6B7CC"),
			MessageSurface:     ui.Hex("#2A2D36"),
			MessageBorder:      ui.RGBA(255, 255, 255, 0.12),
			CodeBg:             ui.Hex("#16181D"),
			CodeBorder:         ui.RGBA(255, 255, 255, 0.09),
			TerminalBg:         ui.Hex("#13151A"),
			TerminalFg:         ui.Hex("#E7EAEF"),
			Shadow:             ui.RGBA(0, 0, 0, 0.50),
			UltraGrad:          [3]ui.Color{ui.Hex("#78808F"), ui.Hex("#CBB073"), ui.Hex("#E5E8EE")},
			FocusGrad:          [3]ui.Color{ui.Hex("#7B8290"), ui.Hex("#D8DCE4"), ui.Hex("#585E6B")},
			SendGrad:           [2]ui.Color{ui.Hex("#383C46"), ui.Hex("#4F5563")},
			RunAccent:          ui.Hex("#A5B4C8"),
			OkText:             ui.Hex("#6FBF9A"),
			DiffAdd:            ui.Hex("#6FBF9A"),
			DiffDel:            ui.Hex("#D88A86"),
			FailAccent:         ui.Hex("#D88A86"),
			WaitAccent:         ui.Hex("#D4B46A"),
			HighlightBg:        ui.RGBA(255, 255, 255, 0.09),
		}
	} else {
		p = palette{
			Dark:               false,
			Nebula:             true,
			Mono:               true,
			Canvas:             ui.Hex("#F6F7F9"),
			Bg2:                ui.Hex("#E4E7EC"),
			Toolbar:            ui.Hex("#F3F5F8"),
			ToolbarBorder:      ui.RGBA(255, 255, 255, 0.82),
			Sidebar:            ui.Hex("#F0F2F5"),
			SidebarBorder:      ui.RGBA(255, 255, 255, 0.78),
			SidebarControl:     ui.RGBA(255, 255, 255, 0.68),
			SidebarRowHover:    ui.RGBA(255, 255, 255, 0.64),
			SidebarRowSelected: ui.Hex("#FFFFFF"),
			Surface:            ui.Hex("#EEF0F4"),
			SurfaceRaised:      ui.Hex("#FFFFFF"),
			PanelOpaque:        ui.Hex("#F5F6F9"),
			SurfaceHover:       ui.Hex("#E6E9EF"),
			SurfacePressed:     ui.Hex("#DCE0E8"),
			Border:             ui.RGBA(22, 26, 34, 0.095),
			BorderSubtle:       ui.RGBA(22, 26, 34, 0.055),
			BorderStrong:       ui.RGBA(22, 26, 34, 0.165),
			Text:               ui.Hex("#181A1F"),
			TextMuted:          ui.Hex("#383D46"),
			TextSubtle:         ui.Hex("#474C56"),
			MultiplierText:     ui.Hex("#474C56"),
			IconMuted:          ui.Hex("#474D57"),
			Primary:            ui.Hex("#1B1D22"),
			PrimaryFill:        ui.Hex("#23262D"),
			PrimaryFg:          ui.Hex("#F5F7FA"),
			PrimaryHover:       ui.Hex("#30343D"),
			PrimaryPressed:     ui.Hex("#14161A"),
			Accent:             ui.Hex("#242830"),
			AccentFill:         ui.Hex("#343944"),
			AccentFg:           ui.Hex("#FFFFFF"),
			Accent2:            ui.Hex("#484E58"),
			Accent2Fill:        ui.Hex("#636A76"),
			Warning:            ui.Hex("#6D551F"),
			WarningFill:        ui.Hex("#937532"),
			Success:            ui.Hex("#225F48"),
			Danger:             ui.Hex("#8B3F3C"),
			Info:               ui.Hex("#344152"),
			MessageSurface:     ui.Hex("#FFFFFF"),
			MessageBorder:      ui.RGBA(255, 255, 255, 0.88),
			CodeBg:             ui.Hex("#F3F5F8"),
			CodeBorder:         ui.RGBA(22, 26, 34, 0.08),
			TerminalBg:         ui.Hex("#1D1F24"),
			TerminalFg:         ui.Hex("#E7EAEF"),
			Shadow:             ui.RGBA(18, 24, 34, 0.09),
			UltraGrad:          [3]ui.Color{ui.Hex("#4A5362"), ui.Hex("#8C743E"), ui.Hex("#3B404B")},
			FocusGrad:          [3]ui.Color{ui.Hex("#333842"), ui.Hex("#78808E"), ui.Hex("#23262D")},
			SendGrad:           [2]ui.Color{ui.Hex("#202227"), ui.Hex("#333740")},
			RunAccent:          ui.Hex("#3B4554"),
			OkText:             ui.Hex("#306A4F"),
			DiffAdd:            ui.Hex("#306A4F"),
			DiffDel:            ui.Hex("#944743"),
			FailAccent:         ui.Hex("#944743"),
			WaitAccent:         ui.Hex("#765D24"),
			HighlightBg:        ui.RGBA(47, 47, 47, 0.09),
		}
	}

	tintMix := float32(0.10)
	borderAlpha := float32(0.28)
	if dark {
		tintMix = 0.14
		borderAlpha = 0.36
	}
	p.AccentSurface = p.Canvas.Mix(p.AccentFill, tintMix)
	p.SuccessSurface = p.Canvas.Mix(p.Success, tintMix)
	p.WarningSurface = p.Canvas.Mix(p.WarningFill, tintMix)
	p.DangerSurface = p.Canvas.Mix(p.Danger, tintMix)
	p.InfoSurface = p.Canvas.Mix(p.Info, tintMix)
	p.AccentBorder = p.Accent.Alpha(borderAlpha)
	p.SuccessBorder = p.Success.Alpha(borderAlpha)
	p.WarningBorder = p.Warning.Alpha(borderAlpha)
	p.DangerBorder = p.Danger.Alpha(borderAlpha)
	p.InfoBorder = p.Info.Alpha(borderAlpha)
	p.Focus = p.Accent.Alpha(0.75)
	p.TerminalCursor = p.Accent
	p.GlassLevel = float32(defaultGlassTransparency) / 100.0
	p.WallpaperFit = ui.Cover
	p.WallpaperBlur = float32(defaultWallpaperBlur) / 100.0
	p.UIFont = defaultUIFont
	p.CodeFont = defaultCodeFont
	p.ReduceMotion = prefs.ReduceMotion

	if prefs.HighContrast {
		p.Border = p.Border.Mix(p.Text, 0.40)
		p.BorderSubtle = p.BorderSubtle.Mix(p.Text, 0.30)
		p.BorderStrong = p.BorderStrong.Mix(p.Text, 0.45)
		p.TextMuted = p.TextMuted.Mix(p.Text, 0.35)
		p.TextSubtle = p.TextSubtle.Mix(p.Text, 0.24)
		p.MultiplierText = p.MultiplierText.Mix(p.Text, 0.24)
		p.Focus = p.Text
	}
	return p
}

// atelierChrome centralizes all material tokens for the unified Atelier Workbench Shell.
type atelierChrome struct {
	TopbarBg      ui.Color
	TopbarBorder  ui.Color
	SidebarBg     ui.Color
	SidebarBorder ui.Color
	SidebarShadow ui.Color
	IslandBorder  ui.Color
	IslandShadow  ui.Color
	RightIslandBg ui.Color
	RightIslandBd ui.Color
	RightIslandSh ui.Color
	RailActiveBg  ui.Color
	RailActiveBd  ui.Color
	RailActiveFg  ui.Color
	BrandChipBg   ui.Color
	BrandChipBd   ui.Color
	BrandChipFg   ui.Color
	RibbonGrad    [3]ui.Color
}

func resolveAtelierChrome(p palette) atelierChrome {
	if p.Dark {
		border := ui.RGBA(255, 255, 255, 0.12)
		topBd := ui.RGBA(255, 255, 255, 0.13)
		if glassIsSolid(p.GlassLevel) {
			border = p.Border
			topBd = p.Border
		}
		return atelierChrome{
			TopbarBg:      p.Toolbar,
			TopbarBorder:  topBd,
			SidebarBg:     p.Sidebar,
			SidebarBorder: border,
			SidebarShadow: ui.RGBA(0, 0, 0, 0.40),
			IslandBorder:  border,
			IslandShadow:  ui.RGBA(0, 0, 0, 0.42),
			RightIslandBg: p.Canvas,
			RightIslandBd: border,
			RightIslandSh: ui.RGBA(0, 0, 0, 0.40),
			RailActiveBg:  ui.RGBA(255, 255, 255, 0.13),
			RailActiveBd:  ui.RGBA(255, 255, 255, 0.22),
			RailActiveFg:  p.Text,
			BrandChipBg:   ui.RGBA(255, 255, 255, 0.08),
			BrandChipBd:   ui.RGBA(255, 255, 255, 0.14),
			BrandChipFg:   p.Text,
			RibbonGrad:    [3]ui.Color{ui.Hex("#8F96A4"), ui.Hex("#D4D8E0"), ui.Hex("#7B8290")},
		}
	}
	topBd := ui.RGBA(255, 255, 255, 0.66)
	sbBd := ui.RGBA(255, 255, 255, 0.62)
	islBd := ui.RGBA(255, 255, 255, 0.68)
	if glassIsSolid(p.GlassLevel) {
		topBd, sbBd, islBd = p.Border, p.Border, p.Border
	}
	return atelierChrome{
		TopbarBg:      p.Toolbar,
		TopbarBorder:  topBd,
		SidebarBg:     p.Sidebar,
		SidebarBorder: sbBd,
		SidebarShadow: ui.RGBA(18, 24, 34, 0.085),
		IslandBorder:  islBd,
		IslandShadow:  ui.RGBA(18, 24, 34, 0.09),
		RightIslandBg: p.Canvas,
		RightIslandBd: topBd,
		RightIslandSh: ui.RGBA(18, 24, 34, 0.085),
		RailActiveBg:  ui.RGBA(255, 255, 255, 0.72),
		RailActiveBd:  ui.RGBA(255, 255, 255, 0.90),
		RailActiveFg:  p.Text,
		BrandChipBg:   ui.RGBA(255, 255, 255, 0.45),
		BrandChipBd:   ui.RGBA(255, 255, 255, 0.72),
		BrandChipFg:   p.Text,
		RibbonGrad:    [3]ui.Color{ui.Hex("#282C34"), ui.Hex("#5B6270"), ui.Hex("#363B46")},
	}
}

func drawThemeBackdropRounded(pt *ui.Painter, r ui.Rect, p palette, radius float32) {
	drawMonoBackdropWithPalette(pt, r, p, radius)
}

func drawMonoBackdropWithPalette(pt *ui.Painter, r ui.Rect, p palette, radius float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	from, to := ui.Hex("#E9ECF0"), ui.Hex("#DFE3EA")
	if p.Dark {
		from, to = ui.Hex("#16181D"), ui.Hex("#0D0F13")
	}
	pt.FillGradient(r, ui.LinearGradient{From: from, To: to, Angle: 138}, radius)
	if p.hasWallpaper() && !pt.Preferences().ReduceTransparency && !glassIsSolid(p.GlassLevel) {
		drawWallpaperLayer(pt, r, p, radius)
		washA := wallpaperThemeWashAlpha(p.Dark, p.GlassLevel)
		pt.FillGradient(r, ui.LinearGradient{
			From:  from.Alpha(washA),
			To:    to.Alpha(washA),
			Angle: 138,
		}, radius)
	}
	if p.Dark {
		pt.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.10, Y: 0.03},
			Radius: max(r.W*0.52, 440),
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(255, 255, 255, 0.055), At: 0},
				{Color: ui.RGBA(255, 255, 255, 0), At: 0.72},
			},
		}, radius)
		pt.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.90, Y: 0.92},
			Radius: max(r.W*0.48, 400),
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(176, 194, 210, 0.038), At: 0},
				{Color: ui.RGBA(176, 194, 210, 0), At: 0.72},
			},
		}, radius)
		return
	}
	pt.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.10, Y: 0.03},
		Radius: max(r.W*0.56, 480),
		Stops: []ui.GradientStop{
			{Color: ui.RGBA(255, 255, 255, 0.52), At: 0},
			{Color: ui.RGBA(255, 255, 255, 0), At: 0.74},
		},
	}, radius)
	pt.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.88, Y: 0.90},
		Radius: max(r.W*0.50, 420),
		Stops: []ui.GradientStop{
			{Color: ui.RGBA(232, 238, 245, 0.36), At: 0},
			{Color: ui.RGBA(232, 238, 245, 0), At: 0.72},
		},
	}, radius)
}

func drawAtelierIslandBgWithBypass(pt *ui.Painter, r ui.Rect, p palette, radius float32, bypass bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	_ = bypass
	if glassIsSolid(p.GlassLevel) || pt.Preferences().ReduceTransparency {
		pt.Fill(r, p.Canvas, radius)
		return
	}
	if p.hasWallpaper() {
		tintA := wallpaperIslandTintAlpha(p, p.GlassLevel)
		pt.Fill(r, p.Canvas.Alpha(tintA), radius)
		sheen, spec := frostedGlassSheen(p.Dark, false)
		radii := [4]float32{radius, radius, radius, radius}
		paintGlassOpticalSheen(pt, r, radii,
			scaleGlassSheen(sheen.Alpha(0.65), p.GlassLevel),
			scaleGlassSheen(spec.Alpha(0.75), p.GlassLevel),
		)
		return
	}
	tintA := float32(0.76)
	if p.Dark {
		tintA = 0.80
	}
	tintA = scaleGlassTint(tintA, p.GlassLevel)
	pt.Fill(r, p.Canvas.Alpha(tintA), radius)
	if p.Dark {
		pt.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.08, Y: 0.04},
			Radius: max(r.W*0.48, 360),
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(255, 255, 255, 0.032), At: 0},
				{Color: ui.RGBA(255, 255, 255, 0), At: 0.74},
			},
		}, radius)
	} else {
		pt.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.08, Y: 0.04},
			Radius: max(r.W*0.52, 400),
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(255, 255, 255, 0.22), At: 0},
				{Color: ui.RGBA(255, 255, 255, 0), At: 0.74},
			},
		}, radius)
	}
	paintLiquidGlassBevel(pt, r, radius, p, false)
}

// tintGradient is a subtle two-tone fill for square badges or icon tiles.
func tintGradient(from, to ui.Color) ui.LinearGradient {
	return ui.LinearGradient{From: from, To: to, Angle: 135}
}

// glass styles elevated cards using zero-split Graphite optical silk glass
// (translucent silver-quartz wash in Light, anodized obsidian wash in Dark).
func glass(e ui.Element, radius, s float32) ui.Element {
	p := activePalette
	if glassIsSolid(p.GlassLevel) {
		return e.Radius(radius).
			Background(p.SurfaceRaised).
			Border(max(float32(1), s), p.Border).
			Shadow(0, s, 3*s, 0, settingsGlassCardShadow(p))
	}
	return e.Radius(radius).
		Material(settingsGlassCardMaterial(p)).
		Border(max(float32(1), s), settingsGlassCardBorder(p)).
		Shadow(0, 2*s, 10*s, 0, settingsGlassCardShadow(p))
}

// popover styles floating layers (dropdowns, menus, popovers) with true GPU
// Graphite Liquid Glass (curved bezel refraction + frosted tint + specular rim).
func popover(e ui.Element, radius, s float32) ui.Element {
	p := activePalette
	return e.Radius(radius).
		Material(liquidDropdownMaterial(p, false)).
		Border(max(float32(1), s), liquidGlassBorder(p)).
		Shadow(0, 16*s, 40*s, 0, liquidGlassShadow(p)).
		Clip()
}
