package nativeui

import (
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// smoothSurfaceShaderSrc renders rounded rectangles and full-pill capsules on
// GPU (Direct3D 11 / Metal / GL) and CPU with:
//  1. Apple supercircle_sdf continuous G2 corner curvature (eliminates the
//     abrupt G1 tangent kink where a straight top/bottom edge meets a circular
//     arc), with DPI-adaptive continuity so 1x Windows displays stay crisp
//     without a hazy top-edge fringe while HiDPI displays get full continuity.
//  2. Single-pass fill + inset-border compositing, eliminating MyGo's native
//     border outer-fringe double-compositing artifact (2*outer - outer^2).
//  3. Perceptual gamma-compensated anti-aliasing (gamma 1.55) for dark and
//     saturated fills over the pure white launcher canvas.
//  4. Inline interior and straight-edge fast paths so ~85% of pixels execute
//     zero corner math and zero gradient taps on both GPU and CPU.
const smoothSurfaceShaderSrc = `package main

// Uniforms:
// Fill: straight RGBA fill color
// Edge: straight RGBA border color (A == 0 for no border)
// Params:
//   x = radius (DIP)
//   y = borderWidth (DIP)
//   z = base continuity at 1x DPI (scales smoothly to 1.0 at >= 2x DPI)
//   w = perceptual AA gamma (1.0 sRGB, ~1.55 balanced linear-light AA)
var Fill vec4
var Edge vec4
var Params vec4

const contExtent = 1.528665

func contCornerDist(u, v, r, e, eff, cx, cy float) float {
	dEdge := max(-u, -v)
	if u >= e || v >= e {
		return dEdge
	}
	ax := max(0, 1-u/e)
	ay := max(0, 1-v/e)
	l := length(vec2(ax, ay))
	hi := max(ax, ay)
	lo := min(ax, ay)
	rho := 0.0
	if hi > 0 {
		rho = min(lo/hi, 1)
	}
	poly := (((-0.926054*rho+3.15601)*rho-3.64122)*rho+1.26803)*rho + 0.268531
	f1 := l + 1 - 1/(1-rho*rho*min(l, 1)*poly)
	qx := max(0, ax*contExtent-(contExtent-1))
	qy := max(0, ay*contExtent-(contExtent-1))
	f2 := length(vec2(qx, qy))*0.654166 + 0.345834
	s := -1.0
	if ay > ax {
		s = 1.0
	}
	weight := clamp(0.5-s+s*rho, 0, 1)
	fx := f1 + (f2-f1)*cx
	fy := f1 + (f2-f1)*cy
	f := fx + (fy-fx)*weight
	return max(dEdge, min(max(eff-u, eff-v), 0)+e*(f-1))
}

func contCov(u, v, r, w, h, amount, px float) float {
	if r <= 0 {
		return clamp(0.5+min(u, v)/px, 0, 1)
	}
	e := contExtent * r
	if u >= e || v >= e {
		return clamp(0.5+min(u, v)/px, 0, 1)
	}
	cx := mix(1.0, clamp((contExtent-w/(2*r))/(contExtent-1), 0, 1), amount)
	cy := mix(1.0, clamp((contExtent-h/(2*r))/(contExtent-1), 0, 1), amount)
	eff := e + (r-e)*max(cx, cy)

	d := contCornerDist(u, v, r, e, eff, cx, cy)
	if d > px*1.5 {
		return 0
	}
	if d < -px*1.5 {
		return 1
	}
	eps := px * 0.125
	du := (contCornerDist(u+eps, v, r, e, eff, cx, cy) - d) / eps
	dv := (contCornerDist(u, v+eps, r, e, eff, cx, cy) - d) / eps
	g := max(length(vec2(du, dv)), 1e-4)
	return clamp(0.5-d/(g*px), 0, 1)
}

func gammaAdjust(cov float, c vec4, gamma float) float {
	if cov <= 0 || cov >= 1 || gamma <= 1.01 {
		return cov
	}
	luma := dot(c.rgb, vec3(0.2126, 0.7152, 0.0722))
	darkness := clamp((0.75-luma)/0.75, 0, 1)
	if darkness <= 0 {
		return cov
	}
	adj := 1 - pow(max(1-cov, 0), 1.0/gamma)
	return mix(cov, adj, darkness)
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	scale := max(pixelScale(), 1.0)
	px := 1.0 / scale
	bw := Params.y
	if Edge.a <= 0 {
		bw = 0
	}
	u := min(pos.x, sz.x-pos.x)
	v := min(pos.y, sz.y-pos.y)
	margin := px * 1.5
	if u < -margin || v < -margin {
		return vec4(0)
	}

	cr := min(Params.x, min(sz.x, sz.y)*0.5)
	e := contExtent * cr
	pad := bw + margin

	// Ultra-fast solid interior early-out: skips all corner and border math
	// for ~85% of pixels (exact bound: continuous curve never exceeds 0.45*cr
	// simultaneously on both u and v).
	cornerSafe := 0.46*cr + pad
	if u > pad && v > pad && (u >= e || v >= e || (u > cornerSafe && v > cornerSafe)) {
		return vec4(Fill.rgb*Fill.a, Fill.a)
	}

	fillPM := vec4(Fill.rgb*Fill.a, Fill.a)
	gamma := Params.w

	// Fast straight-edge path outside the 4 corner boxes (0 polynomial evals).
	if cr <= 0 || u >= e || v >= e {
		dEdge := min(u, v)
		outer := clamp(0.5+dEdge/px, 0, 1)
		if outer <= 0 {
			return vec4(0)
		}
		if bw <= 0 {
			return fillPM * gammaAdjust(outer, Fill, gamma)
		}
		inner := clamp(0.5+(dEdge-bw)/px, 0, 1)
		inner = min(inner, outer)
		edgePM := vec4(Edge.rgb*Edge.a, Edge.a)
		borderOverFill := edgePM + fillPM*(1-edgePM.a)
		inFrac := inner / outer
		col := mix(borderOverFill, fillPM, inFrac)
		edgeCol := Edge
		if inFrac > 0.5 {
			edgeCol = Fill
		}
		return col * gammaAdjust(outer, edgeCol, gamma)
	}

	// Corner box path: adaptive Apple continuous curvature.
	amount := clamp(Params.z+(scale-1.0)*(1.0-Params.z), 0, 1)
	outer := contCov(u, v, cr, sz.x, sz.y, amount, px)
	if outer <= 0 {
		return vec4(0)
	}
	if bw <= 0 {
		return fillPM * gammaAdjust(outer, Fill, gamma)
	}

	innerW := sz.x - 2*bw
	innerH := sz.y - 2*bw
	inner := 0.0
	if innerW > 0 && innerH > 0 {
		innerR := max(cr-bw, 0)
		inner = contCov(u-bw, v-bw, innerR, innerW, innerH, amount, px)
	}
	inner = min(inner, outer)

	edgePM := vec4(Edge.rgb*Edge.a, Edge.a)
	borderOverFill := edgePM + fillPM*(1-edgePM.a)
	inFrac := inner / outer
	col := mix(borderOverFill, fillPM, inFrac)
	edgeCol := Edge
	if inFrac > 0.5 {
		edgeCol = Fill
	}
	return col * gammaAdjust(outer, edgeCol, gamma)
}
`

const (
	smoothSurfaceContBase float32 = 0.55
	smoothSurfaceGamma    float32 = 1.55
)

var (
	smoothSurfaceOnce   sync.Once
	smoothSurfaceShader *shader.Shader
	smoothUniformFill   shader.Uniform
	smoothUniformEdge   shader.Uniform
	smoothUniformParams shader.Uniform
	smoothValuesPool    sync.Pool
)

func init() {
	// Pre-warm shader compilation at package init so Direct3D 11 compiles or
	// loads cached DXBC asynchronously before the first window frame.
	ensureSmoothSurfaceShader()
}

func ensureSmoothSurfaceShader() *shader.Shader {
	smoothSurfaceOnce.Do(func() {
		s := shader.MustCompile(smoothSurfaceShaderSrc)
		smoothSurfaceShader = s
		smoothUniformFill = s.Uniform("Fill")
		smoothUniformEdge = s.Uniform("Edge")
		smoothUniformParams = s.Uniform("Params")
		smoothValuesPool = sync.Pool{
			New: func() any { return s.NewValues() },
		}
	})
	return smoothSurfaceShader
}

// paintSmoothSurface draws a single-pass, continuous-corner, gamma-compensated
// rounded surface or full pill into r with zero per-call heap allocations.
func paintSmoothSurface(pt *ui.Painter, r ui.Rect, radius float32, fill, edge ui.Color, borderW float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if edge.A == 0 || borderW <= 0 {
		edge = ui.Transparent
		borderW = 0
	}
	if fill.A == 0 && edge.A == 0 {
		return
	}
	gamma := smoothSurfaceGamma
	if activePalette.Dark {
		// On dark surfaces, sRGB blending does not darken anti-aliased light edges.
		gamma = 1.0
	}
	drawSmoothSurface(pt, r, radius, fill, edge, borderW, smoothSurfaceContBase, gamma)
}

func drawSmoothSurface(pt *ui.Painter, r ui.Rect, radius float32, fill, edge ui.Color, borderW, continuity, gamma float32) {
	s := ensureSmoothSurfaceShader()
	vals := smoothValuesPool.Get().(*shader.Values)
	vals.Color(smoothUniformFill, fill)
	vals.Color(smoothUniformEdge, edge)
	vals.Vec4(smoothUniformParams, radius, borderW, continuity, gamma)
	s.Draw(pt, r, shader.Options{Values: vals})
	smoothValuesPool.Put(vals)
}

// applySmoothSurface attaches smooth continuous-corner rendering to element b
// while keeping native Radius metadata for focus rings, clips, and hit tests.
func applySmoothSurface(b ui.Element, radius float32, fill, edge ui.Color, borderW float32) {
	if edge.A == 0 || borderW <= 0 {
		edge = ui.Transparent
		borderW = 0
	}
	b.Radius(radius).Background(ui.Transparent).Border(0, ui.Transparent)
	if fill.A == 0 && edge.A == 0 {
		return
	}
	decoration := ui.Local(b, "smooth-decoration", func() smoothDecoration { return smoothDecoration{} })
	b.Draw(func(pt *ui.Painter, r ui.Rect) {
		decoration.paint(pt, r, radius, fill, edge, borderW)
	})
}
