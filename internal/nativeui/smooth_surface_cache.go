package nativeui

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Cache the small decorative fill on the software renderer, not the button
// subtree: text, focus and input stay live. Unmounting drops its bitmap.
// A changing hover color or size is painted directly, not into a new texture
// every frame. Only a repeated appearance earns a bitmap.
type smoothDecoration struct {
	last, saved smoothDecorationKey
	bitmap      *ui.Bitmap
}

type smoothDecorationKey struct {
	w, h                 int
	shapeW, shapeH       float32
	scale, radius, edgeW float32
	fill, edge           ui.Color
	dark                 bool
}

func (d *smoothDecoration) paint(p *ui.Painter, r ui.Rect, radius float32, fill, edge ui.Color, edgeW float32) {
	if !overlapsPaintClip(r, p.Visible()) {
		return
	}
	// On hardware the shape is already a single shader draw. Do not trade it
	// for extra resident GPU textures or uploads as controls enter the view.
	if p.Accelerated() {
		paintSmoothSurface(p, r, radius, fill, edge, edgeW)
		return
	}
	s := p.Scale()
	// Match the painter's pixel-snapped endpoints, including at fractional DPI.
	round := func(x float32) int { return int(math.Round(float64(x * s))) }
	w, h := round(r.X+r.W)-round(r.X), round(r.Y+r.H)-round(r.Y)
	if w <= 0 || h <= 0 {
		return
	}
	// At most 128 KiB per mounted control. Never cache large panels.
	if w > 1024 || h > 256 || w*h > 32*1024 || s < 1 {
		paintSmoothSurface(p, r, radius, fill, edge, edgeW)
		return
	}
	key := smoothDecorationKey{
		w: w, h: h, shapeW: r.W * s, shapeH: r.H * s, scale: s,
		radius: radius, edgeW: edgeW, fill: fill, edge: edge, dark: activePalette.Dark,
	}
	if d.bitmap == nil || d.saved != key {
		if key != d.last {
			d.last = key
			paintSmoothSurface(p, r, radius, fill, edge, edgeW)
			return
		}
		// Canvas.Draw uses device pixels, not DIPs. Preserve the shader's
		// DPI-dependent corner continuity and one-physical-pixel AA ramp.
		cv := ui.NewCanvas(w, h)
		cv.Draw(p, func(cp *ui.Painter) {
			continuity := min(float32(1), smoothSurfaceContBase+(s-1)*(1-smoothSurfaceContBase))
			gamma := smoothSurfaceGamma
			if key.dark {
				gamma = 1
			}
			// The shader uses the unrounded size for its curve, whereas the
			// painter covers the snapped texels. Keep both, even at 1.5x DPI.
			box := ui.Rect{X: (float32(w) - key.shapeW) / 2, Y: (float32(h) - key.shapeH) / 2, W: key.shapeW, H: key.shapeH}
			drawSmoothSurface(cp, box, radius*s, fill, edge, edgeW*s, continuity, gamma)
		})
		d.saved, d.bitmap = key, cv.Bitmap()
	}
	d.last = key
	p.Image(d.bitmap, r, ui.FillBox)
}
