package nativeui

import (
	"time"

	mygoglass "github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/nativeui/kubai"
)

func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01(v float32) float32 {
	return clampF32(v, 0, 1)
}

func clamp01F64(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func boolToF32(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func scaleColorAlpha(col ui.Color, mult float32) ui.Color {
	col.A = uint8(clampF32(float32(col.A)*clamp01(mult), 0, 255))
	return col
}

// frostedMaterial paints Akivili's calibrated frosted or zero-split translucent silk glass surface.
type frostedMaterial struct {
	Radius     float32
	Tint       ui.Color
	Fallback   ui.Color
	SheenTop   ui.Color
	SpecEdge   ui.Color
	BypassBlur bool
}

func (m frostedMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	if p.Preferences().ReduceTransparency {
		fb := m.Fallback
		if fb.A == 0 {
			fb = frostedOpaqueFallback(m.Tint)
		}
		if fb.A > 0 {
			p.FillRadii(box, radii, fb)
		}
		return
	}
	if m.Radius > 0 && !m.BypassBlur {
		mygoglass.Blur{Radius: m.Radius}.PaintMaterial(p, box, radii)
	}
	tint := m.Tint
	if m.Radius > 0 && m.BypassBlur {
		if m.Fallback.A > 0 {
			tint = m.Fallback
		} else {
			tint = frostedOpaqueFallback(tint)
		}
	}
	if tint.A > 0 {
		p.FillRadii(box, radii, tint)
	}
	paintGlassOpticalSheen(p, box, radii, m.SheenTop, m.SpecEdge)
}

// liquidGlassMaterial paints Akivili's macOS 26-style Liquid Glass (curved optical bezel
// refraction + Gaussian blur + adaptive tone mapping + specular rim).
type liquidGlassMaterial struct {
	Glass      mygoglass.Glass
	Fallback   ui.Color
	SheenTop   ui.Color
	BypassBlur bool
}

func (m liquidGlassMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	if m.BypassBlur || p.Preferences().ReduceTransparency {
		fb := m.Fallback
		if fb.A == 0 {
			fb = frostedOpaqueFallback(m.Glass.Tint)
		}
		if fb.A > 0 {
			p.FillRadii(box, radii, fb)
		}
		return
	}
	m.Glass.PaintMaterial(p, box, radii)
	if m.SheenTop.A > 0 {
		specA := float32(m.SheenTop.A) / 255.0 * 2.2
		if specA > 0.82 {
			specA = 0.82
		}
		paintGlassOpticalSheen(p, box, radii, m.SheenTop, ui.Color{
			R: m.SheenTop.R, G: m.SheenTop.G, B: m.SheenTop.B,
			A: uint8(clampF32(specA*255, 0, 255)),
		})
	}
}

func paintGlassOpticalSheen(p *ui.Painter, box ui.Rect, radii [4]float32, sheenTop, specEdge ui.Color) {
	if sheenTop.A == 0 && specEdge.A == 0 {
		return
	}
	rad := radii[0]
	for _, r := range radii[1:] {
		if r > rad {
			rad = r
		}
	}
	if sheenTop.A > 0 {
		sheenH := min(box.H*0.44, 72)
		if sheenH > 4 {
			clipH := min(box.H, max(sheenH, rad*2))
			clipRect := ui.Rect{X: box.X, Y: box.Y, W: box.W, H: clipH}
			p.Clip(clipRect, rad, func() {
				p.FillGradient(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: sheenH}, ui.LinearGradient{
					Angle: 152,
					Stops: []ui.GradientStop{
						{Color: sheenTop, At: 0},
						{Color: sheenTop.Alpha(float32(sheenTop.A) / 255.0 * 0.42), At: 0.45},
						{Color: sheenTop.Alpha(0), At: 1},
					},
				}, 0)
			})
		}
	}
	if specEdge.A > 0 {
		// Specular edge lines are already inset clear of corner arcs, so they
		// do not need a rounded clip push/pop.
		inset := min(rad*0.52, 10)
		w := box.W - inset*2
		baseA := float32(specEdge.A) / 255.0
		if w > 8 {
			p.FillGradient(ui.Rect{X: box.X + inset, Y: box.Y + 0.5, W: w, H: 1}, ui.LinearGradient{
				Angle: 90,
				Stops: []ui.GradientStop{
					{Color: specEdge.Alpha(0), At: 0},
					{Color: specEdge, At: 0.14},
					{Color: specEdge.Alpha(baseA * 0.82), At: 0.58},
					{Color: specEdge.Alpha(baseA * 0.52), At: 0.88},
					{Color: specEdge.Alpha(0), At: 1},
				},
			}, 0.5)
			if box.H > 26 {
				botA := baseA * 0.30
				p.FillGradient(ui.Rect{X: box.X + inset, Y: box.Y + box.H - 1.3, W: w, H: 0.8}, ui.LinearGradient{
					Angle: 90,
					Stops: []ui.GradientStop{
						{Color: specEdge.Alpha(0), At: 0},
						{Color: specEdge.Alpha(botA * 0.65), At: 0.24},
						{Color: specEdge.Alpha(botA), At: 0.72},
						{Color: specEdge.Alpha(0), At: 1},
					},
				}, 0.4)
			}
		}
		leftH := min(box.H-inset*2, max(box.H*0.64, 24))
		if leftH > 10 && box.W > 24 {
			leftA := baseA * 0.68
			p.FillGradient(ui.Rect{X: box.X + 0.5, Y: box.Y + inset, W: 1, H: leftH}, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: specEdge.Alpha(0), At: 0},
					{Color: specEdge.Alpha(leftA), At: 0.14},
					{Color: specEdge.Alpha(leftA * 0.38), At: 0.62},
					{Color: specEdge.Alpha(0), At: 1},
				},
			}, 0.5)
		}
	}
}

func paintLiquidGlassBevel(pt *ui.Painter, r ui.Rect, radius float32, p palette, prominent bool) {
	if r.W <= 8 || r.H <= 8 || glassIsSolid(p.GlassLevel) || pt.Preferences().ReduceTransparency {
		return
	}
	var sheen, spec ui.Color
	if p.Dark {
		sheen = ui.RGBA(255, 255, 255, 0.046)
		spec = ui.RGBA(255, 255, 255, 0.19)
		if prominent {
			sheen = ui.RGBA(255, 255, 255, 0.070)
			spec = ui.RGBA(255, 255, 255, 0.27)
		}
	} else {
		sheen = ui.RGBA(255, 255, 255, 0.23)
		spec = ui.RGBA(255, 255, 255, 0.85)
		if prominent {
			sheen = ui.RGBA(255, 255, 255, 0.33)
			spec = ui.RGBA(255, 255, 255, 0.94)
		}
	}
	paintGlassOpticalSheen(pt, r, [4]float32{radius, radius, radius, radius},
		scaleGlassSheen(sheen, p.GlassLevel),
		scaleGlassSheen(spec, p.GlassLevel),
	)
}

func paintLiquidActivePill(pt *ui.Painter, r ui.Rect, radius float32, p palette, alpha float32, prominent ...bool) {
	_ = prominent
	op := clampF32(alpha, 0, 1)
	if r.W <= 4 || r.H <= 4 || op <= 0.01 {
		return
	}
	rad := min(radius, min(r.W, r.H)*0.5)
	if glassIsSolid(p.GlassLevel) || pt.Preferences().ReduceTransparency {
		bg := ui.Hex("#EAEDF1")
		bd := ui.Hex("#B8BDC6")
		if p.Dark {
			bg = p.SidebarRowSelected
			bd = p.BorderStrong
		}
		paintSmoothSurface(pt, r, rad, scaleColorAlpha(bg, op), scaleColorAlpha(bd, op), 1)
		return
	}
	if p.Dark {
		// Graphite Dark smoked-quartz Liquid Glass active capsule.
		pt.Shadow(r, rad, 0, 4, 14, 0, ui.RGBA(0, 0, 0, 0.42*op))
		pt.Fill(r, ui.RGBA(255, 255, 255, 0.04*op), rad)
		pt.FillGradient(r, ui.LinearGradient{
			Angle: 102,
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(255, 255, 255, 0.13*op), At: 0},
				{Color: ui.RGBA(206, 224, 224, 0.095*op), At: 0.56},
				{Color: ui.RGBA(244, 248, 252, 0.15*op), At: 1},
			},
		}, rad)
		pt.Stroke(r, ui.RGBA(255, 255, 255, 0.22*op), rad, 1)
		paintGlassOpticalSheen(pt, r, [4]float32{rad, rad, rad, rad},
			scaleGlassSheen(ui.RGBA(255, 255, 255, 0.055*op), p.GlassLevel),
			scaleGlassSheen(ui.RGBA(255, 255, 255, 0.34*op), p.GlassLevel),
		)
		return
	}
	// Graphite Light luminous silver-quartz Liquid Glass active capsule.
	pt.Shadow(r, rad, 0, 5, 16, 0, ui.RGBA(18, 24, 34, 0.095*op))
	pt.Shadow(r, rad, 0, 1, 3, 0, ui.RGBA(18, 24, 34, 0.05*op))
	pt.FillGradient(r, ui.LinearGradient{
		Angle: 98,
		Stops: []ui.GradientStop{
			{Color: ui.RGBA(255, 255, 255, 0.90*op), At: 0},
			{Color: ui.RGBA(244, 248, 250, 0.84*op), At: 0.54},
			{Color: ui.RGBA(255, 255, 255, 0.96*op), At: 1},
		},
	}, rad)
	pt.Stroke(r, ui.RGBA(22, 26, 34, 0.075*op), rad, 1)
	paintGlassOpticalSheen(pt, r, [4]float32{rad, rad, rad, rad},
		scaleGlassSheen(ui.RGBA(255, 255, 255, 0.30*op), p.GlassLevel),
		scaleGlassSheen(ui.RGBA(255, 255, 255, 0.96*op), p.GlassLevel),
	)
}

func frostedOpaqueFallback(c ui.Color) ui.Color {
	c.A = 255
	return c
}

func frostedGlassSheen(dark bool, prominent bool) (sheen, spec ui.Color) {
	if dark {
		if prominent {
			return ui.RGBA(255, 255, 255, 0.055), ui.RGBA(255, 255, 255, 0.16)
		}
		return ui.RGBA(255, 255, 255, 0.036), ui.RGBA(255, 255, 255, 0.11)
	}
	if prominent {
		return ui.RGBA(255, 255, 255, 0.28), ui.RGBA(255, 255, 255, 0.84)
	}
	return ui.RGBA(255, 255, 255, 0.22), ui.RGBA(255, 255, 255, 0.72)
}

const (
	defaultGlassLevel float32 = float32(defaultGlassTransparency) / 100.0
	glassSolidEpsilon float32 = 0.005
)

func glassIsSolid(level float32) bool {
	return level <= glassSolidEpsilon
}

func scaleGlassTint(baseAlpha, glassLevel float32) float32 {
	level := clampF32(glassLevel, 0, 1)
	if glassIsSolid(level) {
		return 1.0
	}
	base := clampF32(baseAlpha, 0, 1)
	if level <= defaultGlassLevel {
		t := level / defaultGlassLevel
		return 1.0 + (base-1.0)*t
	}
	t := (level - defaultGlassLevel) / (1.0 - defaultGlassLevel)
	minAlpha := min(base, max(base*0.25, float32(0.04)))
	return base + (minAlpha-base)*t
}

func scaleGlassClarity(baseClarity, glassLevel float32) float32 {
	level := clampF32(glassLevel, 0, 1)
	if glassIsSolid(level) {
		return 0
	}
	base := clampF32(baseClarity, 0, 1)
	if level <= defaultGlassLevel {
		t := level / defaultGlassLevel
		minC := min(base, float32(0.08))
		return minC + (base-minC)*t
	}
	t := (level - defaultGlassLevel) / (1.0 - defaultGlassLevel)
	maxC := clampF32(max(base+0.26, 0.72), base, 0.80)
	return base + (maxC-base)*t
}

func scaleGlassSheen(c ui.Color, glassLevel float32) ui.Color {
	level := clampF32(glassLevel, 0, 1)
	if glassIsSolid(level) || c.A == 0 {
		return ui.Transparent
	}
	var mult float32
	if level <= defaultGlassLevel {
		mult = level / defaultGlassLevel
	} else {
		t := (level - defaultGlassLevel) / (1.0 - defaultGlassLevel)
		mult = 1.0 + 0.18*t
	}
	c.A = uint8(clampF32(float32(c.A)*mult, 0, 255))
	return c
}

func scaleGlassBlurRadius(baseRadius, glassLevel float32) float32 {
	level := clampF32(glassLevel, 0, 1)
	if glassIsSolid(level) || baseRadius <= 0 {
		return 0
	}
	if level <= defaultGlassLevel {
		t := level / defaultGlassLevel
		return baseRadius * (0.45 + 0.55*t)
	}
	t := (level - defaultGlassLevel) / (1.0 - defaultGlassLevel)
	return baseRadius * (1.0 - 0.15*t)
}

func liquidGlassBorder(p palette) ui.Color {
	level := clampF32(p.GlassLevel, 0, 1)
	if glassIsSolid(level) {
		return p.Border
	}
	rim := ui.RGBA(255, 255, 255, 0.74)
	if p.Dark {
		rim = ui.RGBA(255, 255, 255, 0.18)
	}
	if level < defaultGlassLevel {
		return p.Border.Mix(rim, level/defaultGlassLevel)
	}
	if level > defaultGlassLevel {
		t := (level - defaultGlassLevel) / (1.0 - defaultGlassLevel)
		boost := float32(0.08)
		if p.Dark {
			boost = 0.06
		}
		rim.A = uint8(clampF32(float32(rim.A)+boost*255*t, 0, 255))
	}
	return rim
}

func liquidGlassShadow(p palette) ui.Color {
	if p.Dark {
		return ui.RGBA(0, 0, 0, 0.58)
	}
	return ui.RGBA(18, 24, 38, 0.14)
}

func translucentGlassMaterial(p palette, base ui.Color, lightAlpha, darkAlpha float32) frostedMaterial {
	if glassIsSolid(p.GlassLevel) {
		fb := frostedOpaqueFallback(base)
		return frostedMaterial{
			Radius:     0,
			Tint:       fb,
			Fallback:   fb,
			BypassBlur: true,
		}
	}
	a := lightAlpha
	if p.Dark {
		a = darkAlpha
	}
	if p.Mono {
		if p.Dark {
			a = max(a, 0.44)
		} else {
			a = max(a, 0.40)
		}
	}
	a = scaleGlassTint(a, p.GlassLevel)
	sheen, spec := frostedGlassSheen(p.Dark, false)
	return frostedMaterial{
		Radius:   0,
		Tint:     ui.Color{R: base.R, G: base.G, B: base.B, A: uint8(clampF32(a*255, 0, 255))},
		Fallback: frostedOpaqueFallback(base),
		SheenTop: scaleGlassSheen(sheen, p.GlassLevel),
		SpecEdge: scaleGlassSheen(spec, p.GlassLevel),
	}
}

func wallpaperShellGlassMaterial(p palette, base ui.Color, lightAlpha, darkAlpha float32, bypass bool) frostedMaterial {
	_ = bypass
	return translucentGlassMaterial(p, base, lightAlpha, darkAlpha)
}

// liquidPillMaterial builds interactive macOS 26 Liquid Glass for floating pills and capsules:
// vivid optical lens bezel refraction, rim lighting on hover, and subtle press expansion.
func liquidPillMaterial(p palette, tint, fallback ui.Color, interactive, bypass bool) ui.Material {
	if fallback.A == 0 {
		fallback = frostedOpaqueFallback(tint)
	}
	if bypass || glassIsSolid(p.GlassLevel) {
		return frostedMaterial{
			Radius:     0,
			Tint:       fallback,
			Fallback:   fallback,
			BypassBlur: true,
		}
	}
	scaledAlpha := scaleGlassTint(float32(tint.A)/255.0, p.GlassLevel)
	scaledTint := ui.Color{R: tint.R, G: tint.G, B: tint.B, A: uint8(clampF32(scaledAlpha*255, 0, 255))}
	style := mygoglass.Regular
	if p.GlassLevel >= 0.85 {
		style = mygoglass.Clear
	}
	if interactive {
		return mygoglass.Glass{
			Style:       style,
			Tint:        scaledTint,
			Interactive: true,
		}
	}
	return liquidGlassMaterial{
		Glass: mygoglass.Glass{
			Style: style,
			Tint:  scaledTint,
		},
		Fallback: fallback,
	}
}

// liquidDockMaterial builds vivid Liquid Glass for floating hero/dock cards
// with wide 48px optical bezel refraction and bright specular rim.
func liquidDockMaterial(p palette, tint, fallback ui.Color, clarity float32, bypass bool) ui.Material {
	if fallback.A == 0 {
		fallback = frostedOpaqueFallback(tint)
	}
	if glassIsSolid(p.GlassLevel) {
		return liquidGlassMaterial{
			Fallback:   fallback,
			BypassBlur: true,
		}
	}
	scaledAlpha := scaleGlassTint(float32(tint.A)/255.0, p.GlassLevel)
	scaledTint := ui.Color{R: tint.R, G: tint.G, B: tint.B, A: uint8(clampF32(scaledAlpha*255, 0, 255))}
	sheen, _ := frostedGlassSheen(p.Dark, false)
	return liquidGlassMaterial{
		Glass: mygoglass.Glass{
			Style:   mygoglass.Regular,
			Tint:    scaledTint,
			Clarity: scaleGlassClarity(clarity, p.GlassLevel),
		},
		Fallback:   fallback,
		SheenTop:   scaleGlassSheen(sheen.Alpha(0.75), p.GlassLevel),
		BypassBlur: bypass,
	}
}

// translucentDockMaterial paints a floating dock with the exact same calibrated translucent
// tint and optical specular sheen as liquidDockMaterial without a live backdrop-blur split
// (used transiently during the 380ms circular theme reveal wave).
func translucentDockMaterial(p palette, tint, fallback ui.Color) ui.Material {
	if fallback.A == 0 {
		fallback = frostedOpaqueFallback(tint)
	}
	if glassIsSolid(p.GlassLevel) {
		return frostedMaterial{
			Radius:     0,
			Tint:       fallback,
			Fallback:   fallback,
			BypassBlur: true,
		}
	}
	scaledAlpha := scaleGlassTint(float32(tint.A)/255.0, p.GlassLevel)
	scaledTint := ui.Color{R: tint.R, G: tint.G, B: tint.B, A: uint8(clampF32(scaledAlpha*255, 0, 255))}
	sheen, spec := frostedGlassSheen(p.Dark, false)
	return frostedMaterial{
		Radius:   0,
		Tint:     scaledTint,
		Fallback: fallback,
		SheenTop: scaleGlassSheen(sheen.Alpha(0.75), p.GlassLevel),
		SpecEdge: scaleGlassSheen(spec, p.GlassLevel),
	}
}

// floatingDockGlassTint returns Akivili's Graphite-calibrated Liquid Glass tint for floating
// hero docks and glass capsules.
func floatingDockGlassTint(p palette, elevated bool) ui.Color {
	if p.Dark {
		if elevated {
			return ui.RGBA(34, 37, 44, 0.48)
		}
		return ui.RGBA(28, 31, 37, 0.36)
	}
	if elevated {
		return ui.RGBA(255, 255, 255, 0.58)
	}
	return ui.RGBA(255, 255, 255, 0.44)
}

// floatingDockGlassBorder returns Akivili's crystalline hairline rim for floating Liquid Glass docks.
func floatingDockGlassBorder(p palette) ui.Color {
	if glassIsSolid(p.GlassLevel) {
		if p.Dark {
			return p.BorderStrong.Alpha(0.85)
		}
		return p.Border
	}
	if p.Dark {
		return ui.RGBA(255, 255, 255, 0.16)
	}
	return ui.RGBA(24, 30, 42, 0.11)
}

// floatingDockGlassShadow returns Akivili's soft ambient lift for floating Liquid Glass docks.
func floatingDockGlassShadow(p palette) ui.Color {
	if p.Dark {
		return ui.RGBA(0, 0, 0, 0.46)
	}
	return ui.RGBA(18, 24, 34, 0.11)
}

// paintFloatingDockTopCatchlight draws Akivili's signature directional top-left white
// specular lip along the upper rim of floating Liquid Glass docks.
func paintFloatingDockTopCatchlight(pt *ui.Painter, r ui.Rect, p palette, vis float32) {
	if glassIsSolid(p.GlassLevel) || vis <= 0.01 || r.W <= 64 {
		return
	}
	inset := min(r.W*0.12, 28)
	specA := float32(0.84) * vis
	if p.Dark {
		specA = 0.24 * vis
	}
	spec := scaleGlassSheen(ui.RGBA(255, 255, 255, specA), p.GlassLevel)
	if spec.A > 0 {
		pt.FillGradient(ui.Rect{X: r.X + inset*0.65, Y: r.Y + 0.5, W: r.W - inset*1.3, H: 1}, ui.LinearGradient{
			Angle: 90,
			Stops: []ui.GradientStop{
				{Color: spec.Alpha(0), At: 0},
				{Color: spec, At: 0.16},
				{Color: spec.Alpha(specA * 0.72), At: 0.65},
				{Color: spec.Alpha(0), At: 1},
			},
		}, 0.5)
	}
}

// liquidDropdownMaterial builds Akivili's vivid Liquid Glass for dropdown menus and pickers
// (Clarity 0.52 -> 48px curved optical lens bezel, bright directional rim, 5px liquid blur).
func liquidDropdownMaterial(p palette, bypass bool) ui.Material {
	return liquidPopoverMaterialAlpha(p, 0.18, 0.24, 0.52, bypass)
}

// liquidPopoverMaterial builds Akivili's crystal-clear Liquid Glass for floating popovers.
func liquidPopoverMaterial(p palette, bypass bool) ui.Material {
	return liquidPopoverMaterialAlpha(p, 0.24, 0.30, 0.44, bypass)
}

// liquidDialogMaterial builds Akivili's carved Liquid Frosted Glass for spotlight modals and dialogs.
func liquidDialogMaterial(p palette, bypass bool) ui.Material {
	return liquidPopoverMaterialAlpha(p, 0.32, 0.38, 0.38, bypass)
}

func liquidPopoverMaterialAlpha(p palette, lightAlpha, darkAlpha, clarity float32, bypass bool) liquidGlassMaterial {
	base := frostedOpaqueFallback(p.PanelOpaque)
	if base.A == 0 {
		base = frostedOpaqueFallback(p.SurfaceRaised)
	}
	if glassIsSolid(p.GlassLevel) {
		return liquidGlassMaterial{
			Fallback:   base,
			BypassBlur: true,
		}
	}
	a := lightAlpha
	if p.Dark {
		a = darkAlpha
	}
	if p.Dark {
		a = max(a, 0.38)
	} else {
		a = max(a, 0.34)
	}
	if p.Mono {
		if p.Dark {
			a = max(a, 0.44)
		} else {
			a = max(a, 0.40)
		}
	}
	a = scaleGlassTint(a, p.GlassLevel)
	sheen, _ := frostedGlassSheen(p.Dark, true)
	return liquidGlassMaterial{
		Glass: mygoglass.Glass{
			Style:   mygoglass.Regular,
			Tint:    base.Alpha(a),
			Clarity: scaleGlassClarity(clarity, p.GlassLevel),
		},
		Fallback:   base,
		SheenTop:   scaleGlassSheen(sheen.Alpha(0.65), p.GlassLevel),
		BypassBlur: bypass,
	}
}

func modalScrimGlassMaterial(p palette, scrim ui.Color, radius float32) frostedMaterial {
	level := clampF32(p.GlassLevel, 0, 1)
	if glassIsSolid(level) {
		return frostedMaterial{
			Radius:     0,
			Tint:       scrim,
			Fallback:   scrim,
			BypassBlur: true,
		}
	}
	tint := scrim
	if level > defaultGlassLevel {
		t := (level - defaultGlassLevel) / (1.0 - defaultGlassLevel)
		a := (float32(scrim.A) / 255.0) * (1.0 - 0.25*t)
		tint.A = uint8(clampF32(a*255, 0, 255))
	}
	return frostedMaterial{
		Radius:   scaleGlassBlurRadius(radius, level),
		Tint:     tint,
		Fallback: scrim,
	}
}

func settingsSurfaceBase(p palette) ui.Color {
	if !p.Dark {
		if p.SurfaceRaised.A >= 200 {
			return p.SurfaceRaised
		}
		return ui.Hex("#FFFFFF")
	}
	if p.Surface.A >= 200 {
		return p.Surface
	}
	return frostedOpaqueFallback(p.PanelOpaque).Mix(ui.Hex("#FFFFFF"), 0.06)
}

func settingsGlassTint(p palette, lightAlpha, darkAlpha float32) ui.Color {
	base := settingsSurfaceBase(p)
	a := lightAlpha
	if p.Dark {
		a = darkAlpha
	}
	return base.Alpha(scaleGlassTint(a, p.GlassLevel))
}

func settingsGlassCardMaterial(p palette) frostedMaterial {
	return translucentGlassMaterial(p, settingsSurfaceBase(p), 0.50, 0.44)
}

func settingsGlassCardBorder(p palette) ui.Color {
	if glassIsSolid(p.GlassLevel) {
		return p.Border
	}
	if p.Dark {
		return p.Border.Mix(ui.RGBA(255, 255, 255, 0.24), 0.34)
	}
	return p.Border.Mix(ui.RGBA(255, 255, 255, 0.78), 0.38)
}

func settingsGlassCardShadow(p palette) ui.Color {
	if p.Dark {
		return ui.RGBA(0, 0, 0, 0.26)
	}
	return ui.RGBA(18, 28, 42, 0.045)
}

func settingsGlassControlBg(p palette, hovered bool) ui.Color {
	if hovered {
		return settingsGlassTint(p, 0.84, 0.64)
	}
	return settingsGlassTint(p, 0.64, 0.48)
}

func settingsGlassHoverBg(p palette) ui.Color {
	if glassIsSolid(p.GlassLevel) {
		return p.SurfaceHover
	}
	if p.Dark {
		return ui.RGBA(255, 255, 255, 0.085)
	}
	return ui.Hex("#FFFFFF").Alpha(0.60)
}

func settingsGlassHoverBorder(p palette) ui.Color {
	if glassIsSolid(p.GlassLevel) {
		return p.BorderSubtle
	}
	if p.Dark {
		return ui.RGBA(255, 255, 255, 0.15)
	}
	return p.Border.Mix(ui.Hex("#FFFFFF"), 0.52)
}

func settingsGlassActivePillBg(p palette) ui.Color {
	if p.Dark {
		if glassIsSolid(p.GlassLevel) {
			return p.SidebarRowSelected
		}
		return ui.RGBA(255, 255, 255, 0.13)
	}
	if glassIsSolid(p.GlassLevel) {
		return ui.Hex("#EAEDF1")
	}
	return ui.RGBA(255, 255, 255, scaleGlassTint(0.76, p.GlassLevel))
}

func glassChoiceTrackColors(p palette) (ui.Color, ui.Color) {
	if glassIsSolid(p.GlassLevel) {
		return p.SurfacePressed, p.Border
	}
	if p.Dark {
		return ui.RGBA(255, 255, 255, 0.075), ui.RGBA(255, 255, 255, 0.12)
	}
	return ui.RGBA(22, 26, 34, 0.072), ui.RGBA(255, 255, 255, 0.50)
}

func styleGlassOptionRow(row ui.Element, p palette, selected, hovered bool) {
	row.Border(1, ui.Transparent).Transition(p.Transition)
	switch {
	case selected:
		row.Background(settingsGlassActivePillBg(p)).Border(1, p.Accent.Alpha(0.32))
		if !glassIsSolid(p.GlassLevel) && !p.Dark {
			row.Shadow(0, 1, 5, 0, p.PrimaryFill.Alpha(0.10))
		}
	case hovered:
		row.Background(settingsGlassHoverBg(p)).Border(1, settingsGlassHoverBorder(p))
		if !glassIsSolid(p.GlassLevel) {
			sh := p.Shadow.Alpha(0.18)
			if p.Dark {
				sh = ui.RGBA(0, 0, 0, 0.24)
			}
			row.Shadow(0, 1, 6, 0, sh)
		}
	}
}

func sidebarSectionDividerColor(p palette) ui.Color {
	if p.Dark {
		return ui.RGBA(255, 255, 255, 0.15)
	}
	switch {
	case p.Mono:
		return ui.RGBA(22, 26, 34, 0.15)
	case p.Spring:
		return ui.RGBA(42, 46, 54, 0.16)
	case p.Nebula:
		return ui.RGBA(34, 26, 82, 0.15)
	default:
		return p.Border
	}
}

// sidebarEtchedDivider paints Akivili's signature full-width 2px etched glass seam.
func sidebarEtchedDivider(c *ui.Context, p palette, key string) {
	lineCol := sidebarSectionDividerColor(p)
	bevelCol := ui.RGBA(255, 255, 255, 0.68)
	if p.Dark {
		bevelCol = ui.RGBA(0, 0, 0, 0.28)
	}
	ui.Box(c.Key(key)).FillWidth().Height(2).Shrink(0).Draw(func(pt *ui.Painter, r ui.Rect) {
		pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, lineCol, 0)
		pt.Fill(ui.Rect{X: r.X, Y: r.Y + 1, W: r.W, H: 1}, bevelCol, 0)
	})
}

// scrollUnderLip paints Akivili's soft downward scroll-under gradient beneath a fixed bar.
func scrollUnderLip(c *ui.Context, p palette, key string, height, opacity float32) {
	if opacity <= 0.01 {
		return
	}
	topSh := ui.RGBA(20, 26, 36, 0.055*opacity)
	if p.Dark {
		topSh = ui.RGBA(0, 0, 0, 0.22*opacity)
	}
	ui.Box(c.Key(key)).Absolute().Top(0).Left(0).Right(0).Height(height).
		ZIndex(2).IgnoreInput(true).Draw(func(pt *ui.Painter, r ui.Rect) {
		pt.FillGradient(r, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: topSh, At: 0},
				{Color: topSh.Alpha(0), At: 1},
			},
		}, 0)
	})
}

func nebulaModalBackdropColor(dark bool) ui.Color {
	if dark {
		return ui.RGBA(5, 7, 16, 0.56)
	}
	return ui.RGBA(18, 22, 34, 0.34)
}

// nebulaToggleSwitch renders a crisp flat spring pill toggle switch.
func nebulaToggleSwitch(c *ui.Context, p palette, key, label string, on *bool, disabled bool) ui.Element {
	btn := ui.SwitchBase(c.Key(key), on).Label(label).Size(34, 20).Radius(radiusPill).
		Disabled(disabled).Transition(p.Transition).Shrink(0)
	if disabled {
		btn.Opacity(0.42).Cursor(ui.CursorNotAllowed)
	} else {
		btn.Cursor(ui.CursorPointer)
	}
	target := boolToF32(*on)
	pos := target
	if p.ReduceMotion || c.Preferences().ReduceMotion || p.Transition.Duration < 0 {
		btn.Jump("sw-pos", target)
	} else {
		pos = clampF32(btn.AnimateTo("sw-pos", target, ui.Animation{
			Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.12},
		}), 0, 1)
	}
	bg, border := ui.Hex("#DCE0E8"), ui.Hex("#C5CAD4")
	if p.Dark {
		bg, border = ui.RGBA(255, 255, 255, 0.14), ui.RGBA(255, 255, 255, 0.22)
	}
	if btn.Hovered() && !disabled {
		border = p.BorderStrong
	}
	btn.Draw(func(pt *ui.Painter, r ui.Rect) {
		trackRadius := r.H / 2
		trackFill := bg.Mix(p.PrimaryFill, pos)
		trackEdge := border.Alpha(clampF32(1-pos, 0, 1))
		paintSmoothSurface(pt, r, trackRadius, trackFill, trackEdge, 1)
		knobD := r.H - 6
		kx := r.X + 3 + pos*(r.W-knobD-6)
		ky := r.Y + 3
		kr := ui.Rect{X: kx, Y: ky, W: knobD, H: knobD}
		knobCol := ui.Hex("#FFFFFF")
		if p.Dark {
			knobCol = ui.Hex("#EFF1F5").Mix(p.PrimaryFg, pos)
		}
		paintSmoothSurface(pt, kr, knobD/2, knobCol, ui.Transparent, 0)
	})
	return btn
}

func nebulaCheckbox(c *ui.Context, p palette, checked bool) {
	const checkboxRadius float32 = 4
	box := ui.Box(c).Size(16, 16).Radius(checkboxRadius).Center().Shrink(0)
	if checked {
		box.Background(p.PrimaryFill)
		box.Children(func() {
			ui.Icon(c, kubai.Check()).FontSize(10).TextColor(p.PrimaryFg)
		})
	} else {
		box.Background(settingsGlassControlBg(p, false)).Border(1.5, p.BorderStrong)
	}
}

func settingsSliderPreview(c *ui.Context, p palette, key string, draw func(*ui.Painter, ui.Rect), content func()) {
	frame := ui.Box(c.Key(key)).Size(68, 30).Radius(radiusControl).Border(1, p.Border).Shrink(0)
	roundedPreviewContent(c, frame, draw, content)
}

func roundedPreviewContent(c *ui.Context, frame ui.Element, draw func(*ui.Painter, ui.Rect), content func()) ui.Element {
	return frame.Clip().Children(func() {
		ui.Box(c.Key("preview-content")).Fill().Center().Cache().Draw(draw).Children(content)
	})
}

func settingsGlassButton(
	c *ui.Context,
	p palette,
	key, label string,
	icon *ui.SVG,
	disabled bool,
	onClick func(),
) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Label(label).
		Height(28).Padding(0, 11).Gap(5.5).Radius(radiusButton).
		AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
		Disabled(disabled).Transition(p.Transition)
	hovered := btn.Hovered() && !disabled
	var fill, edge ui.Color
	switch {
	case disabled:
		btn.Opacity(0.45).Cursor(ui.CursorNotAllowed)
		fill, edge = settingsGlassTint(p, 0.44, 0.36), p.BorderSubtle
	case hovered:
		btn.Cursor(ui.CursorPointer)
		fill, edge = settingsGlassControlBg(p, true), p.BorderStrong
	default:
		btn.Cursor(ui.CursorPointer)
		fill, edge = settingsGlassControlBg(p, false), settingsGlassCardBorder(p)
	}
	if !disabled && !glassIsSolid(p.GlassLevel) {
		btn.Shadow(0, 1, 4, 0, settingsGlassCardShadow(p))
	}
	applySmoothSurface(btn, radiusButton,
		btn.AnimateColor("sgb-fill", fill, buttonColorMotion),
		btn.AnimateColor("sgb-edge", edge, buttonColorMotion), 1)
	btn.Children(func() {
		if icon != nil {
			icCol := p.IconMuted
			if hovered {
				icCol = p.Accent
			}
			ui.Icon(c, icon).FontSize(12.5).TextColor(icCol).Shrink(0)
		}
		txtCol := p.Text
		if !hovered {
			txtCol = p.Text.Mix(p.TextMuted, 0.20)
		}
		ui.Text(c, label).FontSize(12).FontWeight(540).TextColor(txtCol).SingleLine()
	})
	if onClick != nil && !disabled {
		btn.OnClick(onClick)
	}
	return btn
}
