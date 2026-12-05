package nativeui

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

const (
	themeWaveDuration = 380 * time.Millisecond
	// Pace the full-window circular backdrop reveal at 60 FPS (16ms step) across 120–500Hz monitors.
	themeWaveStep = 16 * time.Millisecond
)

var themeWaveEase = ui.CubicBezier(0.22, 0.85, 0.32, 1.0)

var (
	themeWaveShaderOnce sync.Once
	themeWaveShader     *shader.Shader
	themeWaveUOrigin    shader.Uniform
	themeWaveUCurR      shader.Uniform
	themeWaveURingAlpha shader.Uniform
	themeWaveURingCol   shader.Uniform
	themeWaveUSheenCol  shader.Uniform
)

func getThemeWaveShader() *shader.Shader {
	themeWaveShaderOnce.Do(func() {
		themeWaveShader = shader.MustCompile(`package main

var Origin vec2
var CurR float
var RingAlpha float
var RingCol vec4
var SheenCol vec4

func Fragment(dst vec4, pos vec2) vec4 {
	d := length(pos - Origin)
	uv := pos * (image0Size() / rectSize())
	if CurR > 1.0 && d <= CurR-30.0 {
		return image0At(uv)
	}
	if CurR <= 1.0 || d >= CurR+2.5 {
		return image1At(uv)
	}
	base := image0At(uv)
	if d > CurR-14.0 {
		oldPx := image1At(uv)
		t := clamp((d-(CurR-14.0))/14.0, 0.0, 1.0)
		base = mix(base, oldPx, t)
	}
	if RingAlpha > 0.03 && CurR > 6.0 {
		glow := vec4(0.0)
		if d < CurR-2.2 {
			g := clamp((d-(CurR-30.0))/27.8, 0.0, 1.0)
			glow = SheenCol * g
		} else if d < CurR {
			g := clamp((d-(CurR-2.2))/2.2, 0.0, 1.0)
			glow = mix(SheenCol, RingCol, g)
		} else {
			g := clamp((CurR+2.5-d)/2.5, 0.0, 1.0)
			glow = RingCol * g
		}
		return glow + base*(1.0-glow.a)
	}
	return base
}
`)
		themeWaveUOrigin = themeWaveShader.Uniform("Origin")
		themeWaveUCurR = themeWaveShader.Uniform("CurR")
		themeWaveURingAlpha = themeWaveShader.Uniform("RingAlpha")
		themeWaveURingCol = themeWaveShader.Uniform("RingCol")
		themeWaveUSheenCol = themeWaveShader.Uniform("SheenCol")
	})
	return themeWaveShader
}

func premulVec4(c ui.Color) (r, g, b, a float32) {
	a = float32(c.A) / 255.0
	return (float32(c.R) / 255.0) * a, (float32(c.G) / 255.0) * a, (float32(c.B) / 255.0) * a, a
}

type backdropCacheKey struct {
	theme         string
	dark          bool
	mono          bool
	spring        bool
	nebula        bool
	canvas        ui.Color
	accent        ui.Color
	send0         ui.Color
	send1         ui.Color
	pixW          int
	pixH          int
	scale         float32
	wallpaper     ui.ImageSource
	wallpaperFit  ui.Fit
	wallpaperBlur float32
	glassLevel    float32
	reduceTrans   bool
}

type cachedBackdropCanvas struct {
	cv    *ui.Canvas
	key   backdropCacheKey
	valid bool
}

func makeBackdropCacheKey(p palette, theme string, pixW, pixH int, scale float32, reduceTrans bool) backdropCacheKey {
	return backdropCacheKey{
		theme:         theme,
		dark:          p.Dark,
		mono:          p.Mono,
		spring:        p.Spring,
		nebula:        p.Nebula,
		canvas:        p.Canvas,
		accent:        p.Accent,
		send0:         p.SendGrad[0],
		send1:         p.SendGrad[1],
		pixW:          pixW,
		pixH:          pixH,
		scale:         scale,
		wallpaper:     p.Wallpaper,
		wallpaperFit:  p.WallpaperFit,
		wallpaperBlur: p.WallpaperBlur,
		glassLevel:    p.GlassLevel,
		reduceTrans:   reduceTrans,
	}
}

func ensureBackdropCanvas(slot *cachedBackdropCanvas, pt *ui.Painter, p palette, theme string, r ui.Rect, scale float32) *ui.Bitmap {
	if scale <= 0 {
		scale = 1
	}
	pixW := max(1, int(math.Round(float64(r.W*scale))))
	pixH := max(1, int(math.Round(float64(r.H*scale))))
	key := makeBackdropCacheKey(p, theme, pixW, pixH, scale, pt.Preferences().ReduceTransparency)
	if slot.valid && slot.cv != nil && slot.key == key {
		return slot.cv.Bitmap()
	}
	if slot.cv == nil {
		slot.cv = ui.NewCanvas(pixW, pixH)
	} else if cw, ch := slot.cv.Size(); cw != pixW || ch != pixH {
		slot.cv = ui.NewCanvas(pixW, pixH)
	}
	pDraw := p
	pDraw.wallpaperBlurScale = scale
	slot.cv.Draw(pt, func(cp *ui.Painter) {
		drawThemeBackdropRounded(cp, ui.Rect{W: float32(pixW), H: float32(pixH)}, pDraw, 0)
	})
	slot.key = key
	slot.valid = true
	return slot.cv.Bitmap()
}

type themeWaveState struct {
	active      bool
	gen         uint64
	startedAt   time.Time
	originX     float32
	originY     float32
	fromPalette palette
	fromTheme   string
	toDark      bool
	values      *shader.Values
}

func (w *themeWaveState) clear() {
	gen, vals := w.gen, w.values
	*w = themeWaveState{gen: gen, values: vals}
}

// toggleAppearanceFrom flips Light <-> Dark immediately with an outward circular GPU
// reveal wave radiating from btnRect's center (instant snap when ReduceMotion is on).
func (a *App) toggleAppearanceFrom(c *ui.Context, p palette, btnRect ui.Rect) {
	nextDark := !p.Dark
	nextAppearance := "dark"
	if !nextDark {
		nextAppearance = "light"
	}
	a.setAppearanceFrom(c, p, nextAppearance, btnRect)
}

func (a *App) setAppearanceFrom(c *ui.Context, p palette, nextAppearance string, btnRect ui.Rect) {
	nextAppearance = normalizeAppearanceMode(nextAppearance)
	prevDark := p.Dark
	a.settings.Appearance = nextAppearance
	nextDark := a.isDark(c)
	a.saveSettingsDraft("")
	if nextDark == prevDark {
		return
	}

	winW, _ := c.Size()
	ox, oy := max(float32(28), winW-140), float32(30)
	if btnRect.W > 0 && btnRect.H > 0 {
		ox = btnRect.X + btnRect.W/2
		oy = btnRect.Y + btnRect.H/2
	} else if winW > 0 {
		ox = clampF32(ox, 1, winW-1)
	}

	reduceMotion := a.reduceMotion(c)
	nextGen := a.themeWave.gen + 1
	vals := a.themeWave.values
	a.themeWave.clear()
	a.backdropOld, a.backdropCur = a.backdropCur, a.backdropOld
	if reduceMotion {
		return
	}
	a.themeWave = themeWaveState{
		active:      true,
		gen:         nextGen,
		originX:     ox,
		originY:     oy,
		fromPalette: p,
		fromTheme:   normalizeThemePreset(a.settings.Theme),
		toDark:      nextDark,
		values:      vals,
	}
}

func maxCornerDist(ox, oy, w, h float32) float32 {
	dx := max(ox, w-ox)
	dy := max(oy, h-oy)
	return float32(math.Hypot(float64(dx), float64(dy)))
}

func (a *App) renderWorkbenchBackdrop(c *ui.Context, p palette, winW, winH float32) {
	waveActive := false
	var (
		ox, oy, curR, ringAlpha float32
		ringCol, sheenCol       ui.Color
		fromPal                 palette
		fromTheme               string
	)
	if a.themeWave.active && winW > 0 && winH > 0 {
		now := c.Now()
		if a.themeWave.startedAt.IsZero() {
			a.themeWave.startedAt = now
		}
		elapsed := now.Sub(a.themeWave.startedAt)
		if elapsed >= themeWaveDuration {
			a.themeWave.clear()
		} else {
			waveActive = true
			if rem := themeWaveDuration - elapsed; rem < themeWaveStep {
				c.After(rem)
			} else {
				c.After(themeWaveStep)
			}
			raw := clampF32(float32(elapsed)/float32(themeWaveDuration), 0, 1)
			e := clampF32(themeWaveEase(raw), 0, 1)

			ox = clampF32(a.themeWave.originX, 1, winW-1)
			oy = clampF32(a.themeWave.originY, 1, winH-1)
			rMax := maxCornerDist(ox, oy, winW, winH) + 28
			curR = e * rMax

			fade := 1 - raw
			ringAlpha = fade * fade * clampF32(raw*8, 0, 1)
			ringCol = p.Accent.Alpha(0.34 * ringAlpha)
			if !p.Dark {
				ringCol = p.Accent.Alpha(0.30 * ringAlpha)
			}
			sheenCol = p.Accent.Alpha(0.09 * ringAlpha)
			fromPal = a.themeWave.fromPalette
			fromTheme = a.themeWave.fromTheme
			if fromTheme == "" {
				fromTheme = "graphite"
			}
		}
	}

	curTheme := "graphite"
	if !waveActive && glassIsSolid(p.GlassLevel) && !p.hasWallpaper() {
		ui.Box(c.Key("workbench-backdrop")).Absolute().Top(0).Bottom(0).Left(0).Right(0).
			ZIndex(-2).IgnoreInput(true).Background(p.Bg2)
		return
	}
	ui.Box(c.Key("workbench-backdrop")).Absolute().Top(0).Bottom(0).Left(0).Right(0).
		ZIndex(-2).IgnoreInput(true).Draw(func(pt *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		scale := pt.Scale()
		newBmp := ensureBackdropCanvas(&a.backdropCur, pt, p, curTheme, r, scale)
		if !waveActive {
			pt.Image(newBmp, r, ui.FillBox)
			return
		}
		oldBmp := ensureBackdropCanvas(&a.backdropOld, pt, fromPal, fromTheme, r, scale)
		sh := getThemeWaveShader()
		if a.themeWave.values == nil {
			a.themeWave.values = sh.NewValues()
		}
		rr, rg, rb, ra := premulVec4(ringCol)
		sr, sg, sb, sa := premulVec4(sheenCol)
		a.themeWave.values.
			Vec2(themeWaveUOrigin, ox, oy).
			Float(themeWaveUCurR, curR).
			Float(themeWaveURingAlpha, ringAlpha).
			Vec4(themeWaveURingCol, rr, rg, rb, ra).
			Vec4(themeWaveUSheenCol, sr, sg, sb, sa)
		sh.Draw(pt, r, shader.Options{
			Values: a.themeWave.values,
			Images: [4]*ui.Bitmap{newBmp, oldBmp},
		})
	})
}
