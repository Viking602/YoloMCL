package nativeui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Variants are paint tokens for the existing ButtonBase helpers. Layout,
// keyboard handling, focus rings and disabled actions keep the same path.
type buttonVariant uint8

const (
	buttonPrimary buttonVariant = iota
	buttonSecondary
	buttonTertiary
	buttonGhost
	buttonText
)

type buttonMaterial struct {
	fill, hoverFill, pressedFill ui.Color
	edge, hoverEdge, pressedEdge ui.Color
	label, hoverLabel            ui.Color
}

var buttonMaterials [5]buttonMaterial

func init() {
	syncButtonMaterials(resolvePalette("graphite", false, ui.Preferences{}))
}

// syncButtonMaterials configures flat, modern, non-skeuomorphic button tokens
// synchronized with Akivili's Graphite monochrome palette in both Light and Dark modes.
func syncButtonMaterials(p palette) {
	secFill := settingsGlassControlBg(p, false)
	secHover := settingsGlassControlBg(p, true)
	secPress := p.SurfacePressed
	secEdge := settingsGlassCardBorder(p)
	terFill := settingsGlassTint(p, 0.52, 0.38)
	terHover := settingsGlassHoverBg(p)
	terEdge := settingsGlassCardBorder(p)
	if glassIsSolid(p.GlassLevel) {
		secFill = p.SurfaceRaised
		if p.Dark {
			secFill = p.Surface
		}
		secHover = p.SurfaceHover
		secEdge = p.BorderStrong
		terFill = p.Surface
		terHover = p.SurfaceHover
		terEdge = p.Border
	} else if !p.Dark {
		// Keep subtle hairline contrast on light translucent glass cards.
		secEdge = p.BorderStrong.Mix(ui.RGBA(255, 255, 255, 0.72), 0.25)
	}
	hoverEdge := p.BorderStrong.Mix(p.Text, 0.14)
	pressEdge := p.BorderStrong.Mix(p.Text, 0.24)
	buttonMaterials = [5]buttonMaterial{
		buttonPrimary: {
			fill:        p.PrimaryFill,
			hoverFill:   p.PrimaryHover,
			pressedFill: p.PrimaryPressed,
			edge:        ui.Transparent,
			hoverEdge:   ui.Transparent,
			pressedEdge: ui.Transparent,
			label:       p.PrimaryFg,
			hoverLabel:  p.PrimaryFg,
		},
		buttonSecondary: {
			fill:        secFill,
			hoverFill:   secHover,
			pressedFill: secPress,
			edge:        secEdge,
			hoverEdge:   hoverEdge,
			pressedEdge: pressEdge,
			label:       p.Text,
			hoverLabel:  p.Text,
		},
		buttonTertiary: {
			fill:        terFill,
			hoverFill:   terHover,
			pressedFill: p.SurfacePressed,
			edge:        terEdge,
			hoverEdge:   p.BorderStrong,
			pressedEdge: hoverEdge,
			label:       p.TextMuted,
			hoverLabel:  p.Text,
		},
		buttonGhost: {
			fill:        ui.Transparent,
			hoverFill:   settingsGlassHoverBg(p),
			pressedFill: p.SurfacePressed,
			edge:        ui.Transparent,
			hoverEdge:   ui.Transparent,
			pressedEdge: ui.Transparent,
			label:       p.TextMuted,
			hoverLabel:  p.Text,
		},
		buttonText: {
			fill:        ui.Transparent,
			hoverFill:   ui.Transparent,
			pressedFill: ui.Transparent,
			edge:        ui.Transparent,
			hoverEdge:   ui.Transparent,
			pressedEdge: ui.Transparent,
			label:       p.Accent,
			hoverLabel:  p.Accent.Mix(p.Text, 0.18),
		},
	}
	if p.Dark {
		disabledFill = p.PanelOpaque
		disabledEdge = p.Border
		disabledInk = ui.Hex("#969DAB")
	} else {
		disabledFill = p.Surface
		disabledEdge = p.Border
		disabledInk = ui.Hex("#525763")
	}
}

var (
	buttonTransformMotion = ui.Animation{Duration: 120 * time.Millisecond, Ease: easeOutCubic}
	buttonColorMotion     = ui.Animation{Duration: 140 * time.Millisecond, Ease: easeOutCubic}
)

func primaryButtonVariant(primary bool) buttonVariant {
	if primary {
		return buttonPrimary
	}
	return buttonSecondary
}

func variantForeground(variant buttonVariant, disabled bool) ui.Color {
	if disabled {
		return disabledInk
	}
	return buttonMaterials[variant].label
}

// styleButtonMaterial applies crisp flat Akivili / Lobe styling to every button:
// solid or subtle flat fill, 1px hairline border, smooth color hover/press transitions,
// and zero skeuomorphic shadows, inset bevels, or physical keycap shift.
func styleButtonMaterial(b ui.Element, u float32, variant buttonVariant, disabled bool) {
	m := buttonMaterials[variant]
	hovered, pressed := b.Hovered() && !disabled, b.Pressed() && !disabled
	fill, edge := m.fill, m.edge
	if hovered {
		fill, edge = m.hoverFill, m.hoverEdge
	}
	if pressed {
		fill, edge = m.pressedFill, m.pressedEdge
	}
	if disabled {
		fill, edge = disabledFill, disabledEdge
		if variant == buttonGhost || variant == buttonText {
			fill, edge = ui.Transparent, ui.Transparent
		}
		b.Cursor(ui.CursorDefault)
	} else {
		b.Cursor(ui.CursorPointer)
	}
	fillCol := b.AnimateColor("material-fill", fill, buttonColorMotion)
	edgeCol := b.AnimateColor("material-edge", edge, buttonColorMotion)
	borderW := max(float32(1), u)
	if edgeCol.A == 0 {
		borderW = 0
	}
	applySmoothSurface(b, radiusButton, fillCol, edgeCol, borderW)
}
