package nativeui

import "github.com/egoist/mygo/ui"

// Design tokens shared by every screen. Spacing and type scale from the
// 1536×1024 reference canvas via uiScale, while corner radii follow Akivili's
// fixed 4-tier DIP ladder (14 / 12 / 8 / 6, floor 4) so shells, cards,
// buttons, inputs, and badges stay visually uniform at every window size.
// uiDensity scales the reference canvas; 1.0 keeps full breathing room.
const uiDensity float32 = 1.0

const (
	// Spacing follows a 4-DIP grid with generous room between groups.
	space1 float32 = 4
	space2 float32 = 8
	space3 float32 = 12
	space4 float32 = 16
	space5 float32 = 20
	space6 float32 = 24
	space8 float32 = 32

	// 4-tier concentric corner radii + full-pill buttons (unscaled DIPs):
	//   L0 Shell Islands / Topbar / Modals: 14px (inner clip 13px)
	//   L1 Cards / Popovers / Drawers:      12px
	//   L2 Form Controls / Inputs / Rows:    8px
	//   L3 Compact Icon Tiles:               6px
	//   Floor (checkboxes, tiny swatches):   4px
	//   Full Pill (ALL buttons, icon buttons, segmented tracks/pills, chips, badges): 999px (H/2)
	// Nest with nestedRadius(outer, pad) floored at radiusMin.
	radiusMin        float32 = 4   // floor: checkboxes, tiny swatches (<= 20px)
	radiusBadge      float32 = 6   // L3: compact icon tiles (20–28px)
	radiusChip       float32 = 6   // L3 alias: compact nested frames
	radiusControl    float32 = 8   // L2: text inputs, select boxes, list rows, tooltips, preview tiles
	radiusRow        float32 = 8   // L2 alias: list / selectable rows
	radiusTrack      float32 = 10  // L2 track token
	radiusPanel      float32 = 12  // L1: popovers, dropdown menus, raised inner panels
	radiusCard       float32 = 12  // L1: cards, section groups, hero/discover/addon cards
	radiusShellInner float32 = 13  // L0 inner clip inside 1px shell island border
	radiusShell      float32 = 14  // L0: floating islands & top command bar
	radiusChrome     float32 = 14  // L0 alias: inset content panels / workspaces
	radiusDialog     float32 = 14  // L0 alias: modal dialogs & drawers
	shellBorderInset float32 = 1   // 1px crystalline shell rim
	previewPad       float32 = 8   // preview frame: radiusShell - 8 = radiusBadge (6)
	radiusPill       float32 = 999 // full-round pill / circle; renderer clamps to H/2
	radiusButton     float32 = radiusPill

	// Scrollbar geometry tokens synced with Akivili.
	scrollbarThumbWidth    float32 = 4
	scrollbarTrackWidth    float32 = 8
	scrollbarGutter        float32 = 12
	scrollbarCompactGutter float32 = 10

	// Type scale: crisp desktop hierarchy that leaves room around controls.
	typeHero     float32 = 26
	typeDisplay  float32 = 24
	typeTitle1   float32 = 20
	typeTitle2   float32 = 17.5
	typeTitle    float32 = 16
	typeHeadline float32 = 15.5
	typeSubhead  float32 = 15
	typeBody     float32 = 14.5
	typeCallout  float32 = 14
	typeFootnote float32 = 13
	typeCaption  float32 = 12
	typeCaption2 float32 = 11

	// Page chrome: generous outer gutter and vertical rhythm.
	pageGutter    float32 = 32 // horizontal page padding
	pageTop       float32 = 28 // bar → page title
	pageHeaderGap float32 = 24 // page header → first content & between sections
	barHeight     float32 = 40 // floating top command bar capsule
)

// nestedRadius returns outer−padding for concentric corners (R−p),
// snapped onto the unified corner-radius ladder (4 / 6 / 8 / 12 / 13)
// and floored at radiusMin.
func nestedRadius(outer, pad float32) float32 {
	r := outer - pad
	switch {
	case r <= 5:
		return radiusMin
	case r <= 7:
		return radiusBadge
	case r <= 10:
		return radiusControl
	case r <= 12:
		return radiusCard
	default:
		return radiusShellInner
	}
}

// MyGo 0.7.4 enables native continuous corners on macOS. Its Windows D3D11
// and Linux GL shaders do not support them, so ordinary radii remain the
// progressive fallback there. Forcing ui/paint.go's private switch would send
// unsupported negative radii to those shaders; it is not a safe enhancement.
// Keep fills, borders, shadows and clips on the same native geometry path.

// iconRadius snaps square artwork and icon tiles onto the shared 4-tier DIP
// corner-radius ladder (4 / 6 / 8 / 12), matching buttons and cards.
func iconRadius(size, s float32) float32 {
	if s > 0 {
		size /= s
	}
	switch {
	case size <= 20:
		return radiusMin
	case size <= 28:
		return radiusBadge
	case size <= 52:
		return radiusControl
	default:
		return radiusCard
	}
}

func elevate2(e ui.Element, s float32) ui.Element {
	return e.Shadow(0, 2*s, 8*s, 0, ui.RGBA(15, 23, 42, .06))
}

// Button size tokens (unscaled px; multiply by uiScale). Heights sit on the
// 4 px grid and icon buttons are squares of the same height:
//
//	small  28: toolbars, secondary/row actions, icon close buttons
//	medium 32: primary actions in cards and dialogs, text fields beside them
//	large  36: the hero launch row only
//
// Every button size keeps the unified full-pill radiusButton (radiusPill = H/2).
const (
	btnSm  float32 = 28
	btnMd  float32 = 32
	btnLg  float32 = 36
	btnPad float32 = 16 // medium horizontal padding, for hand-built buttons
	btnGap float32 = 8
)

// buttonSize is the label font, horizontal padding, icon size, gap and
// minimum width that go with one button height.
type buttonSize struct {
	height, font, pad, icon, gap, minWidth float32
}

var buttonSizes = [...]buttonSize{
	{height: btnSm, font: 12, pad: 12, icon: 14, gap: 4, minWidth: 56},
	{height: btnMd, font: 13, pad: 16, icon: 16, gap: 8, minWidth: 64},
	{height: btnLg, font: 14, pad: 16, icon: 16, gap: 8, minWidth: 80},
}

// buttonSizeFor snaps an unscaled height to the nearest size token, so a
// stray literal still renders with a token's font and padding.
func buttonSizeFor(height float32) buttonSize {
	best := buttonSizes[0]
	for _, b := range buttonSizes[1:] {
		if abs32(height-b.height) < abs32(height-best.height) {
			best = b
		}
	}
	return best
}
