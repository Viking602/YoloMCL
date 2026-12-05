package nativeui

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	mygoglass "github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	defaultWallpaperBlur        = 25 // 0..100: 0 = sharp original, 25 = gentle soft focus, 100 = deep bokeh
	defaultWallpaperTextClarity = 50 // 0..100: 0 = original ink, 50 = deeper ink, 100 = deepest ink (no backing plates)
	maxWallpaperBytes           = 32 << 20
	maxWallpaperDimension       = 2560
	maxWallpaperThumbDim        = 320
	maxCustomWallpapers         = 24
	wallpaperPresetPrefix       = "preset:"
)

func clampWallpaperBlur(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func clampWallpaperTextClarity(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func normalizeWallpaperFit(fit string) string {
	switch strings.ToLower(strings.TrimSpace(fit)) {
	case "contain":
		return "contain"
	default:
		return "cover"
	}
}

func uiFitForWallpaper(fit string) ui.Fit {
	if normalizeWallpaperFit(fit) == "contain" {
		return ui.Contain
	}
	return ui.Cover
}

// ─── Built-in Curated Procedural Artistic Wallpapers (Akivili parity) ───

type wallpaperPreset struct {
	ID      string
	NameKey string
}

var wallpaperPresets = []wallpaperPreset{
	{ID: "alpine-dusk", NameKey: "appearance.wallpaper_preset.alpine_dusk"},
	{ID: "prism-waves", NameKey: "appearance.wallpaper_preset.prism_waves"},
	{ID: "celestial-bloom", NameKey: "appearance.wallpaper_preset.celestial_bloom"},
}

func wallpaperPresetRef(id string) string {
	return wallpaperPresetPrefix + id
}

func parseWallpaperPresetRef(ref string) (string, bool) {
	id, ok := strings.CutPrefix(strings.TrimSpace(ref), wallpaperPresetPrefix)
	if !ok || id == "" {
		return "", false
	}
	for _, pr := range wallpaperPresets {
		if pr.ID == id {
			return id, true
		}
	}
	return "", false
}

var (
	presetWallpapersMu    sync.RWMutex
	presetWallpapersFull  = map[string]*ui.Bitmap{}
	presetWallpapersThumb = map[string]*ui.Bitmap{}
)

func presetWallpaperBitmap(id string, thumb bool) *ui.Bitmap {
	if bmp := cachedPresetWallpaperBitmap(id, thumb); bmp != nil {
		return bmp
	}
	w, h := 1280, 800
	if thumb {
		w, h = 224, 140
	}
	img := renderPresetWallpaperImage(id, w, h)
	if img == nil {
		return nil
	}
	bmp := ui.NewBitmap(img)
	presetWallpapersMu.Lock()
	if thumb {
		presetWallpapersThumb[id] = bmp
	} else {
		presetWallpapersFull[id] = bmp
	}
	presetWallpapersMu.Unlock()
	return bmp
}

func cachedPresetWallpaperBitmap(id string, thumb bool) *ui.Bitmap {
	presetWallpapersMu.RLock()
	defer presetWallpapersMu.RUnlock()
	if thumb {
		return presetWallpapersThumb[id]
	}
	return presetWallpapersFull[id]
}

func smoothstepF64(edge0, edge1, x float64) float64 {
	if edge1 == edge0 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := clamp01F64((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

func mixRGB(a, b [3]float64, t float64) [3]float64 {
	t = clamp01F64(t)
	return [3]float64{
		a[0] + (b[0]-a[0])*t,
		a[1] + (b[1]-a[1])*t,
		a[2] + (b[2]-a[2])*t,
	}
}

func addGlowRGB(base, glow [3]float64, alpha float64) [3]float64 {
	a := clamp01F64(alpha)
	return [3]float64{
		clamp01F64(base[0] + glow[0]*a),
		clamp01F64(base[1] + glow[1]*a),
		clamp01F64(base[2] + glow[2]*a),
	}
}

func renderPresetWallpaperImage(id string, w, h int) *image.NRGBA {
	if w <= 0 || h <= 0 {
		return nil
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	fw, fh := float64(w), float64(h)

	switch id {
	case "alpine-dusk":
		skyTop := [3]float64{0.10, 0.16, 0.30}
		skyMid := [3]float64{0.34, 0.42, 0.62}
		skyHor := [3]float64{0.89, 0.72, 0.62}
		sunCol := [3]float64{1.00, 0.90, 0.72}
		ridge1 := [3]float64{0.25, 0.33, 0.50}
		ridge2 := [3]float64{0.17, 0.24, 0.40}
		ridge3 := [3]float64{0.10, 0.16, 0.29}
		ridge4 := [3]float64{0.06, 0.10, 0.19}
		mistCol := [3]float64{0.76, 0.84, 0.92}

		for y := 0; y < h; y++ {
			v := float64(y) / fh
			rowOff := y * img.Stride
			for x := 0; x < w; x++ {
				u := float64(x) / fw
				var col [3]float64
				if v < 0.48 {
					col = mixRGB(skyTop, skyMid, v/0.48)
				} else {
					col = mixRGB(skyMid, skyHor, (v-0.48)/0.52)
				}
				dx := (u - 0.72) * 1.45
				dy := v - 0.34
				d := math.Hypot(dx, dy)
				halo := math.Exp(-d * d * 10.5)
				core := smoothstepF64(0.085, 0.045, d)
				col = addGlowRGB(col, sunCol, halo*0.42+core*0.55)

				r1 := 0.52 + 0.075*math.Sin(u*5.4+0.6) + 0.032*math.Sin(u*11.7+1.9) - 0.04*math.Cos(u*2.8)
				r2 := 0.62 + 0.065*math.Sin(u*4.6+2.2) + 0.038*math.Cos(u*9.8+0.4)
				r3 := 0.73 + 0.055*math.Cos(u*5.1+1.1) + 0.028*math.Sin(u*13.2+2.7)
				r4 := 0.84 + 0.045*math.Sin(u*3.9+3.0) + 0.020*math.Cos(u*10.5+0.9)

				px := 1.6 / fh
				if m := smoothstepF64(r1-px, r1+px, v); m > 0 {
					mist := math.Exp(-math.Pow((v-r1)*8.5, 2)) * 0.24
					col = mixRGB(col, mixRGB(ridge1, mistCol, mist), m)
				}
				if m := smoothstepF64(r2-px, r2+px, v); m > 0 {
					mist := math.Exp(-math.Pow((v-r2)*9.0, 2)) * 0.22
					col = mixRGB(col, mixRGB(ridge2, mistCol, mist), m)
				}
				if m := smoothstepF64(r3-px, r3+px, v); m > 0 {
					mist := math.Exp(-math.Pow((v-r3)*10.0, 2)) * 0.18
					col = mixRGB(col, mixRGB(ridge3, mistCol, mist), m)
				}
				if m := smoothstepF64(r4-px, r4+px, v); m > 0 {
					col = mixRGB(col, ridge4, m)
				}

				o := rowOff + x*4
				img.Pix[o] = uint8(clamp01F64(col[0]) * 255)
				img.Pix[o+1] = uint8(clamp01F64(col[1]) * 255)
				img.Pix[o+2] = uint8(clamp01F64(col[2]) * 255)
				img.Pix[o+3] = 255
			}
		}
		return img

	case "prism-waves":
		baseA := [3]float64{0.10, 0.14, 0.28}
		baseB := [3]float64{0.16, 0.29, 0.42}
		teal := [3]float64{0.24, 0.82, 0.78}
		violet := [3]float64{0.58, 0.44, 0.96}
		gold := [3]float64{0.94, 0.78, 0.48}
		rose := [3]float64{0.92, 0.48, 0.68}

		for y := 0; y < h; y++ {
			v := float64(y) / fh
			rowOff := y * img.Stride
			for x := 0; x < w; x++ {
				u := float64(x) / fw
				col := mixRGB(baseA, baseB, clamp01F64(u*0.65+v*0.35))

				w1 := 0.30 + 0.13*math.Sin(u*4.2+0.5) + 0.05*math.Cos(u*8.4)
				w2 := 0.50 + 0.15*math.Sin(u*3.4+1.9) + 0.04*math.Sin(u*7.1+0.6)
				w3 := 0.68 + 0.12*math.Cos(u*3.9+0.8) + 0.04*math.Sin(u*9.0+2.1)
				w4 := 0.82 + 0.09*math.Sin(u*4.8+2.6)

				band1 := math.Exp(-math.Pow((v-w1)*7.2, 2))
				band2 := math.Exp(-math.Pow((v-w2)*6.2, 2))
				band3 := math.Exp(-math.Pow((v-w3)*6.8, 2))
				band4 := math.Exp(-math.Pow((v-w4)*8.5, 2))

				crest1 := math.Exp(-math.Pow((v-w1)*42.0, 2)) * 0.38
				crest2 := math.Exp(-math.Pow((v-w2)*38.0, 2)) * 0.34
				crest3 := math.Exp(-math.Pow((v-w3)*40.0, 2)) * 0.30

				col = addGlowRGB(col, teal, band1*0.58+crest1)
				col = addGlowRGB(col, violet, band2*0.56+crest2)
				col = addGlowRGB(col, rose, band3*0.46+crest3)
				col = addGlowRGB(col, gold, band4*0.42)

				o := rowOff + x*4
				img.Pix[o] = uint8(clamp01F64(col[0]) * 255)
				img.Pix[o+1] = uint8(clamp01F64(col[1]) * 255)
				img.Pix[o+2] = uint8(clamp01F64(col[2]) * 255)
				img.Pix[o+3] = 255
			}
		}
		return img

	case "celestial-bloom":
		bgTop := [3]float64{0.08, 0.10, 0.22}
		bgBot := [3]float64{0.18, 0.14, 0.32}
		type orb struct {
			cx, cy, r, a float64
			col          [3]float64
		}
		orbs := []orb{
			{0.20, 0.24, 0.26, 0.62, [3]float64{0.26, 0.80, 0.76}},
			{0.78, 0.22, 0.24, 0.56, [3]float64{0.94, 0.74, 0.46}},
			{0.52, 0.56, 0.32, 0.52, [3]float64{0.54, 0.40, 0.96}},
			{0.82, 0.76, 0.28, 0.50, [3]float64{0.92, 0.45, 0.68}},
			{0.18, 0.78, 0.22, 0.45, [3]float64{0.34, 0.64, 0.98}},
			{0.38, 0.36, 0.11, 0.42, [3]float64{0.98, 0.92, 0.78}},
			{0.66, 0.44, 0.09, 0.38, [3]float64{0.68, 0.96, 0.92}},
		}
		aspect := fw / fh
		for y := 0; y < h; y++ {
			v := float64(y) / fh
			rowOff := y * img.Stride
			for x := 0; x < w; x++ {
				u := float64(x) / fw
				col := mixRGB(bgTop, bgBot, clamp01F64(0.3*u+0.7*v))
				for _, ob := range orbs {
					dx := (u - ob.cx) * aspect
					dy := v - ob.cy
					dist := math.Hypot(dx, dy) / ob.r
					if dist < 2.2 {
						glow := math.Exp(-dist * dist * 1.8)
						disc := smoothstepF64(1.06, 0.82, dist) * 0.26
						col = addGlowRGB(col, ob.col, (glow*0.75+disc)*ob.a)
					}
				}
				od := math.Hypot((u-0.52)*aspect, v-0.52)
				ring1 := math.Exp(-math.Pow((od-0.34)*160, 2)) * 0.28
				ring2 := math.Exp(-math.Pow((od-0.58)*150, 2)) * 0.20
				ring3 := math.Exp(-math.Pow((od-0.84)*140, 2)) * 0.14
				col = addGlowRGB(col, [3]float64{0.92, 0.94, 1.0}, ring1+ring2+ring3)

				o := rowOff + x*4
				img.Pix[o] = uint8(clamp01F64(col[0]) * 255)
				img.Pix[o+1] = uint8(clamp01F64(col[1]) * 255)
				img.Pix[o+2] = uint8(clamp01F64(col[2]) * 255)
				img.Pix[o+3] = 255
			}
		}
		return img
	default:
		return nil
	}
}

// ─── Custom Wallpaper Storage, Caching & Async Decode ───

type cachedWallpaper struct {
	full    ui.ImageSource
	thumb   ui.ImageSource
	size    int64
	modTime int64
	failed  bool
}

var (
	wallpaperCacheMu sync.RWMutex
	wallpaperCache   = map[string]cachedWallpaper{}
	wallpaperLoading = map[string]bool{}
)

func (a *App) wallpapersDir() string {
	dir := strings.TrimSpace(a.snapshot.DataDir)
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "wallpapers")
}

func isPathUnderDir(path, dir string) bool {
	if strings.TrimSpace(path) == "" || strings.TrimSpace(dir) == "" {
		return false
	}
	absPath, err1 := filepath.Abs(path)
	absDir, err2 := filepath.Abs(dir)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(absDir, absPath)
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

func downscaleWallpaperImage(src image.Image, maxDim int) image.Image {
	if src == nil || maxDim <= 0 {
		return src
	}
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 || (sw <= maxDim && sh <= maxDim) {
		return src
	}
	var dw, dh int
	if sw >= sh {
		dw = maxDim
		dh = max(1, int(math.Round(float64(sh)*float64(maxDim)/float64(sw))))
	} else {
		dh = maxDim
		dw = max(1, int(math.Round(float64(sw)*float64(maxDim)/float64(sh))))
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	xdraw.BiLinear.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	return dst
}

func extForImageMIME(mime string) string {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "image/svg+xml":
		return ".svg"
	default:
		return ".png"
	}
}

func isPreviewableImagePath(p string) bool {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(p))) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp", ".svg":
		return true
	}
	return false
}

func extractAllFiles(data transfer.Data) []string {
	var out []string
	seen := map[string]struct{}{}
	add := func(paths []string) {
		for _, p := range paths {
			if _, dup := seen[p]; !dup {
				seen[p] = struct{}{}
				out = append(out, p)
			}
		}
	}
	if files, err := data.Files(); err == nil {
		add(files)
	}
	for _, item := range data.Items() {
		if files, err := transfer.New(item).Files(); err == nil {
			add(files)
		}
	}
	return out
}

func firstClipboardImageFormat(formats []transfer.Format) (transfer.Format, bool) {
	preferred := []transfer.Format{
		transfer.PNG,
		transfer.Format("image/jpeg"),
		transfer.Format("image/webp"),
		transfer.Format("image/gif"),
	}
	for _, pf := range preferred {
		if slices.Contains(formats, pf) {
			return pf, true
		}
	}
	for _, f := range formats {
		if strings.HasPrefix(strings.ToLower(string(f)), "image/") {
			return f, true
		}
	}
	return "", false
}

func decodeWallpaperSources(raw []byte, ext string) (full ui.ImageSource, thumb ui.ImageSource, err error) {
	if len(raw) == 0 {
		return nil, nil, fmt.Errorf("empty wallpaper image")
	}
	if strings.EqualFold(strings.TrimSpace(ext), ".svg") {
		svg, serr := ui.ParseSVG(raw)
		if serr != nil {
			return nil, nil, serr
		}
		return svg, svg, nil
	}
	if img, _, derr := image.Decode(bytes.NewReader(raw)); derr == nil && img != nil {
		fullImg := downscaleWallpaperImage(img, maxWallpaperDimension)
		thumbImg := downscaleWallpaperImage(fullImg, maxWallpaperThumbDim)
		return ui.NewBitmap(fullImg), ui.NewBitmap(thumbImg), nil
	}
	if bmp, berr := ui.DecodeBitmap(raw); berr == nil && bmp != nil {
		return bmp, bmp, nil
	} else if berr != nil {
		return nil, nil, berr
	}
	return nil, nil, fmt.Errorf("unsupported wallpaper image format")
}

func loadWallpaperFileSources(filePath string) (ui.ImageSource, ui.ImageSource, error) {
	p := strings.TrimSpace(filePath)
	if p == "" {
		return nil, nil, fmt.Errorf("empty wallpaper path")
	}
	st, err := os.Stat(p)
	if err != nil {
		return nil, nil, err
	}
	if st.IsDir() {
		return nil, nil, fmt.Errorf("wallpaper path is a directory")
	}
	if st.Size() <= 0 {
		return nil, nil, fmt.Errorf("wallpaper file is empty")
	}
	if st.Size() > maxWallpaperBytes {
		return nil, nil, fmt.Errorf("wallpaper exceeds 32 MiB limit")
	}

	mtime := st.ModTime().UnixNano()
	wallpaperCacheMu.RLock()
	if entry, ok := wallpaperCache[p]; ok && entry.size == st.Size() && entry.modTime == mtime && !entry.failed && entry.full != nil {
		wallpaperCacheMu.RUnlock()
		return entry.full, entry.thumb, nil
	}
	wallpaperCacheMu.RUnlock()

	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, nil, err
	}
	full, thumb, err := decodeWallpaperSources(raw, filepath.Ext(p))
	if err != nil {
		wallpaperCacheMu.Lock()
		wallpaperCache[p] = cachedWallpaper{size: st.Size(), modTime: mtime, failed: true}
		wallpaperCacheMu.Unlock()
		return nil, nil, err
	}
	wallpaperCacheMu.Lock()
	if len(wallpaperCache) > 48 {
		clear(wallpaperCache)
	}
	wallpaperCache[p] = cachedWallpaper{full: full, thumb: thumb, size: st.Size(), modTime: mtime}
	wallpaperCacheMu.Unlock()
	return full, thumb, nil
}

func evictWallpaperCache(filePath string) {
	wallpaperCacheMu.Lock()
	delete(wallpaperCache, strings.TrimSpace(filePath))
	delete(wallpaperLoading, strings.TrimSpace(filePath))
	wallpaperCacheMu.Unlock()
}

func (a *App) resolveWallpaperSource(ref string, thumb bool) ui.ImageSource {
	clean := strings.TrimSpace(ref)
	if clean == "" {
		return nil
	}
	if presetID, ok := parseWallpaperPresetRef(clean); ok {
		if bmp := cachedPresetWallpaperBitmap(presetID, thumb); bmp != nil {
			return bmp
		}
		if a.win == nil {
			return presetWallpaperBitmap(presetID, thumb)
		}
		key := clean
		if thumb {
			key += "/thumb"
		}
		a.loadWallpaperAsync(key, func() {
			presetWallpaperBitmap(presetID, thumb)
		})
		if !thumb {
			if preview := cachedPresetWallpaperBitmap(presetID, true); preview != nil {
				return preview
			}
		}
		return nil
	}

	wallpaperCacheMu.RLock()
	entry, cached := wallpaperCache[clean]
	wallpaperCacheMu.RUnlock()
	if cached {
		if entry.failed {
			return nil
		}
		if thumb && entry.thumb != nil {
			return entry.thumb
		}
		if entry.full != nil {
			return entry.full
		}
	}
	if a.win == nil {
		full, th, err := loadWallpaperFileSources(clean)
		if err != nil {
			return nil
		}
		if thumb && th != nil {
			return th
		}
		return full
	}
	a.loadWallpaperAsync(clean, func() {
		if _, _, err := loadWallpaperFileSources(clean); err != nil {
			wallpaperCacheMu.Lock()
			if _, exists := wallpaperCache[clean]; !exists {
				wallpaperCache[clean] = cachedWallpaper{failed: true}
			}
			wallpaperCacheMu.Unlock()
		}
	})
	return nil
}

func (a *App) loadWallpaperAsync(key string, load func()) {
	wallpaperCacheMu.Lock()
	if wallpaperLoading[key] {
		wallpaperCacheMu.Unlock()
		return
	}
	wallpaperLoading[key] = true
	wallpaperCacheMu.Unlock()
	go func() {
		load()
		wallpaperCacheMu.Lock()
		delete(wallpaperLoading, key)
		wallpaperCacheMu.Unlock()
		a.post(func() {
			// The frame theme may still contain the preview (or no image)
			// from the first frame that requested this wallpaper.
			if a.themeCache.key.wallpaper == key {
				a.themeCache.valid = false
			}
		})
	}()
}

func (a *App) resolveActiveWallpaper() (ui.ImageSource, ui.Fit) {
	ref := strings.TrimSpace(a.settings.Wallpaper)
	if ref == "" {
		return nil, ui.Cover
	}
	src := a.resolveWallpaperSource(ref, false)
	if src == nil {
		return nil, ui.Cover
	}
	return src, uiFitForWallpaper(a.settings.WallpaperFit)
}

func (a *App) wallpaperDisplayName(ref string) string {
	clean := strings.TrimSpace(ref)
	if clean == "" {
		return a.L("appearance.wallpaper_default")
	}
	if presetID, ok := parseWallpaperPresetRef(clean); ok {
		for _, pr := range wallpaperPresets {
			if pr.ID == presetID {
				return a.L(pr.NameKey)
			}
		}
	}
	base := filepath.Base(clean)
	if base == "" || base == "." {
		return a.L("appearance.wallpaper_custom")
	}
	return base
}

func sanitizeWallpaperStem(name string) string {
	base := strings.TrimSuffix(filepath.Base(strings.TrimSpace(name)), filepath.Ext(strings.TrimSpace(name)))
	var b strings.Builder
	for _, r := range base {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
		if b.Len() >= 28 {
			break
		}
	}
	out := strings.Trim(b.String(), "-_")
	if out == "" {
		return "wallpaper"
	}
	return out
}

func (a *App) importCustomWallpaperBytes(raw []byte, origName string) (string, error) {
	if len(raw) == 0 {
		return "", fmt.Errorf("empty wallpaper image")
	}
	if len(raw) > maxWallpaperBytes {
		return "", errors.New("wallpaper exceeds 32 MiB limit")
	}
	origExt := strings.ToLower(filepath.Ext(strings.TrimSpace(origName)))
	detected := http.DetectContentType(raw)
	outBytes := raw
	ext := ""

	isSVG := origExt == ".svg" || strings.Contains(detected, "svg") ||
		(strings.HasPrefix(detected, "text/") && bytes.Contains(bytes.ToLower(raw[:min(len(raw), 512)]), []byte("<svg")))

	switch {
	case isSVG:
		if _, err := ui.ParseSVG(raw); err != nil {
			return "", fmt.Errorf("invalid SVG wallpaper: %w", err)
		}
		ext = ".svg"
	case detected == "image/png" || detected == "image/jpeg" || detected == "image/gif" || detected == "image/webp":
		ext = extForImageMIME(detected)
	default:
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return "", fmt.Errorf("unsupported wallpaper image format (%s)", detected)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return "", err
		}
		outBytes = buf.Bytes()
		ext = ".png"
	}

	full, thumb, err := decodeWallpaperSources(outBytes, ext)
	if err != nil {
		return "", err
	}
	dir := a.wallpapersDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	sum := sha256.Sum256(outBytes)
	shortHash := hex.EncodeToString(sum[:8])
	stem := sanitizeWallpaperStem(origName)
	dest := filepath.Join(dir, fmt.Sprintf("%s-%s%s", stem, shortHash, ext))
	if err := os.WriteFile(dest, outBytes, 0o600); err != nil {
		return "", err
	}
	if st, serr := os.Stat(dest); serr == nil {
		wallpaperCacheMu.Lock()
		wallpaperCache[dest] = cachedWallpaper{
			full:    full,
			thumb:   thumb,
			size:    st.Size(),
			modTime: st.ModTime().UnixNano(),
		}
		wallpaperCacheMu.Unlock()
	}
	return dest, nil
}

func (a *App) importCustomWallpaperFile(srcPath string) (string, error) {
	p := strings.TrimSpace(srcPath)
	if p == "" {
		return "", fmt.Errorf("empty wallpaper path")
	}
	st, err := os.Stat(p)
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("only regular image files can be used as wallpaper")
	}
	if st.Size() > maxWallpaperBytes {
		return "", errors.New("wallpaper exceeds 32 MiB limit")
	}
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxWallpaperBytes+1))
	if err != nil {
		return "", err
	}
	if len(raw) > maxWallpaperBytes {
		return "", errors.New("wallpaper exceeds 32 MiB limit")
	}
	return a.importCustomWallpaperBytes(raw, filepath.Base(p))
}

func (a *App) applyCustomWallpaperPath(dest string) {
	clean := strings.TrimSpace(dest)
	if clean == "" {
		return
	}
	next := make([]string, 0, min(len(a.settings.CustomWallpapers)+1, maxCustomWallpapers))
	next = append(next, clean)
	for _, existing := range a.settings.CustomWallpapers {
		if existing == "" || existing == clean {
			continue
		}
		if len(next) >= maxCustomWallpapers {
			break
		}
		next = append(next, existing)
	}
	a.settings.CustomWallpapers = next
	a.settings.Wallpaper = clean
	a.saveSettingsDraft(fmt.Sprintf(a.L("appearance.updated"), a.L("appearance.wallpaper"), a.wallpaperDisplayName(clean)))
}

func (a *App) removeCustomWallpaper(path string) {
	clean := strings.TrimSpace(path)
	if clean == "" {
		return
	}
	a.settings.CustomWallpapers = slices.DeleteFunc(slices.Clone(a.settings.CustomWallpapers), func(p string) bool {
		return p == clean
	})
	if a.settings.Wallpaper == clean {
		a.settings.Wallpaper = ""
	}
	evictWallpaperCache(clean)
	if isPathUnderDir(clean, a.wallpapersDir()) {
		_ = os.Remove(clean)
	}
	a.saveSettingsDraft("")
}

func (a *App) openWallpaperPicker() {
	if a.win == nil {
		return
	}
	opts := mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  a.L("appearance.wallpaper_choose_title"),
		Filters: []mygo.FileFilter{
			{
				Name:       a.L("appearance.wallpaper_images"),
				Extensions: []string{"png", "jpg", "jpeg", "webp", "gif", "bmp", "svg"},
				MIMETypes:  []string{"image/*"},
			},
		},
	}
	go func() {
		paths, err := mygo.Dialog.Open(opts)
		if err != nil {
			a.post(func() {
				a.message, a.noticeKind, a.errorMessage = err.Error(), "error", true
			})
			return
		}
		if len(paths) == 0 {
			return
		}
		dest, err := a.importCustomWallpaperFile(paths[0])
		a.post(func() {
			if err != nil {
				a.message, a.noticeKind, a.errorMessage = err.Error(), "error", true
				return
			}
			a.applyCustomWallpaperPath(dest)
		})
	}()
}

func (a *App) pasteWallpaperFromClipboard(c *ui.Context) {
	if c == nil {
		return
	}
	svc := c.Services()
	formats := svc.ClipboardFormats()
	if slices.Contains(formats, transfer.FileList) {
		if paths := extractAllFiles(svc.ReadClipboardData(transfer.FileList)); len(paths) > 0 {
			for _, p := range paths {
				if isPreviewableImagePath(p) {
					dest, err := a.importCustomWallpaperFile(p)
					if err != nil {
						a.message, a.noticeKind, a.errorMessage = err.Error(), "error", true
						return
					}
					a.applyCustomWallpaperPath(dest)
					return
				}
			}
		}
	}
	if imgFmt, ok := firstClipboardImageFormat(formats); ok {
		data := svc.ReadClipboardData(imgFmt)
		if raw, err := data.Read(imgFmt); err == nil && len(raw) > 0 {
			dest, err := a.importCustomWallpaperBytes(raw, "clipboard"+extForImageMIME(string(imgFmt)))
			if err != nil {
				a.message, a.noticeKind, a.errorMessage = err.Error(), "error", true
				return
			}
			a.applyCustomWallpaperPath(dest)
			return
		}
	}
	a.message, a.noticeKind, a.errorMessage = a.L("appearance.wallpaper_no_clipboard"), "warning", false
}

var wallpaperDropOptions = transfer.DropOptions{
	Formats: []transfer.Format{
		transfer.FileList,
		transfer.PNG,
		transfer.Format("image/jpeg"),
		transfer.Format("image/webp"),
		transfer.Format("image/gif"),
	},
}

func (a *App) handleWallpaperDrop(target ui.Element) bool {
	_, over := ui.DataDragOver(target, wallpaperDropOptions)
	fileOver := target.FileDragOver()
	paths := target.DroppedFiles()
	if drop, dropped := ui.DropData(target, wallpaperDropOptions); dropped {
		paths = append(paths, extractAllFiles(drop.Data)...)
		if len(paths) == 0 {
			if imgFmt, ok := firstClipboardImageFormat(drop.Data.Formats()); ok {
				if raw, err := drop.Data.Read(imgFmt); err == nil && len(raw) > 0 {
					dest, err := a.importCustomWallpaperBytes(raw, "dropped"+extForImageMIME(string(imgFmt)))
					if err != nil {
						a.message, a.noticeKind, a.errorMessage = err.Error(), "error", true
					} else {
						a.applyCustomWallpaperPath(dest)
					}
				}
			}
		}
	}
	for _, p := range paths {
		if !isPreviewableImagePath(p) {
			continue
		}
		dest, err := a.importCustomWallpaperFile(p)
		if err != nil {
			a.message, a.noticeKind, a.errorMessage = err.Error(), "error", true
		} else {
			a.applyCustomWallpaperPath(dest)
		}
		break
	}
	return over || fileOver
}

// ─── Three Orthogonal Optical Axes (GlassLevel / WallpaperBlur / WallpaperTextClarity) ───

func wallpaperBackdropBlur(blurLevel, glassLevel float32) float32 {
	if glassIsSolid(glassLevel) {
		return 0
	}
	b := clampF32(blurLevel, 0, 1)
	if b <= 0.005 {
		return 0
	}
	r := float32(26.0 * math.Pow(float64(b), 1.15))
	if r < 0.35 {
		return 0
	}
	return r
}

func wallpaperThemeWashAlpha(dark bool, glassLevel float32) float32 {
	g := clampF32(glassLevel, 0, 1)
	if glassIsSolid(g) {
		return 1.0
	}
	minWash := float32(0.18)
	midWash := float32(0.40)
	if dark {
		minWash = 0.24
		midWash = 0.46
	}
	if g <= defaultGlassLevel {
		t := float32(math.Pow(float64(g/defaultGlassLevel), 0.85))
		return clampF32(1.0+(midWash-1.0)*t, midWash, 1.0)
	}
	t := (g - defaultGlassLevel) / (1.0 - defaultGlassLevel)
	return clampF32(midWash+(minWash-midWash)*t, minWash, 1.0)
}

func wallpaperIslandTintAlpha(p palette, glassLevel float32) float32 {
	g := clampF32(glassLevel, 0, 1)
	if glassIsSolid(g) {
		return 1.0
	}
	midA := float32(0.58)
	minA := float32(0.18)
	if p.Dark {
		midA = 0.60
		minA = 0.22
	}
	if p.Nebula && !p.Spring {
		midA = 0.52
		minA = 0.16
		if p.Dark {
			midA = 0.54
			minA = 0.20
		}
	}
	if g <= defaultGlassLevel {
		t := float32(math.Pow(float64(g/defaultGlassLevel), 0.88))
		return clampF32(1.0+(midA-1.0)*t, midA, 1.0)
	}
	t := (g - defaultGlassLevel) / (1.0 - defaultGlassLevel)
	return clampF32(midA+(minA-midA)*t, minA, 1.0)
}

func wallpaperIslandBlur(blurLevel, glassLevel float32) float32 {
	if glassIsSolid(glassLevel) {
		return 0
	}
	b := clampF32(blurLevel, 0, 1)
	if b <= 0.005 {
		return 0
	}
	r := 10.0 * b
	if r < 0.4 {
		return 0
	}
	return r
}

// wallpaperCachedBackdropBlur folds L0 backdrop blur and L1 island diffusion into a single
// equivalent Gaussian standard deviation sqrt(sigma0^2 + sigma1^2).
func wallpaperCachedBackdropBlur(blurLevel, glassLevel float32) float32 {
	base := wallpaperBackdropBlur(blurLevel, glassLevel)
	island := wallpaperIslandBlur(blurLevel, glassLevel)
	if base <= 0 && island <= 0 {
		return 0
	}
	return float32(math.Hypot(float64(base), float64(island)))
}

func drawWallpaperLayer(pt *ui.Painter, r ui.Rect, p palette, radius float32) bool {
	if p.Wallpaper == nil || r.W <= 0 || r.H <= 0 || pt.Preferences().ReduceTransparency || glassIsSolid(p.GlassLevel) {
		return false
	}
	fit := p.WallpaperFit
	if radius > 0 {
		pt.Clip(r, radius, func() {
			pt.Image(p.Wallpaper, r, fit)
		})
	} else {
		pt.Image(p.Wallpaper, r, fit)
	}
	blurScale := p.wallpaperBlurScale
	if blurScale <= 0 {
		blurScale = 1
	}
	if blurR := wallpaperCachedBackdropBlur(p.WallpaperBlur, p.GlassLevel) * blurScale; blurR > 0 {
		radii := [4]float32{radius, radius, radius, radius}
		mygoglass.Blur{Radius: blurR}.PaintMaterial(pt, r, radii)
	}
	return true
}

func wallpaperTextClarityActive(p palette) bool {
	return p.hasWallpaper() && !glassIsSolid(p.GlassLevel) && p.WallpaperTextClarity > 0.005
}

func wallpaperTextContrastFactor(clarity float32) float32 {
	c := clampF32(clarity, 0, 1)
	if c <= 0.005 {
		return 0
	}
	return float32(math.Pow(float64(c), 0.72))
}

func wallpaperTextInkTargets(spring, dark bool) (primary, muted, subtle ui.Color) {
	if dark {
		if spring {
			return ui.Hex("#F0EFE8"), ui.Hex("#CDD5E4"), ui.Hex("#BAC5DB")
		}
		return ui.Hex("#F1EDF9"), ui.Hex("#D9D0EE"), ui.Hex("#C8BFDF")
	}
	if spring {
		return ui.Hex("#20252E"), ui.Hex("#364052"), ui.Hex("#444F62")
	}
	return ui.Hex("#211C35"), ui.Hex("#3C3453"), ui.Hex("#483F61")
}

func applyWallpaperTextContrast(p palette) palette {
	if !wallpaperTextClarityActive(p) {
		return p
	}
	k := wallpaperTextContrastFactor(p.WallpaperTextClarity)
	primary, muted, subtle := wallpaperTextInkTargets(p.Spring, p.Dark)

	p.Text = p.Text.Mix(primary, k)
	p.TextMuted = p.TextMuted.Mix(muted, k*0.96)
	p.TextSubtle = p.TextSubtle.Mix(subtle, k*0.94)
	p.IconMuted = p.IconMuted.Mix(subtle, k*0.58)
	p.MultiplierText = p.MultiplierText.Mix(subtle, k*0.88)

	accentK := k * 0.34
	p.Accent = p.Accent.Mix(primary, accentK)
	p.RunAccent = p.RunAccent.Mix(primary, accentK)
	p.OkText = p.OkText.Mix(primary, accentK)
	p.FailAccent = p.FailAccent.Mix(primary, accentK)
	p.WaitAccent = p.WaitAccent.Mix(primary, accentK)
	p.DiffAdd = p.DiffAdd.Mix(primary, accentK)
	p.DiffDel = p.DiffDel.Mix(primary, accentK)
	p.Info = p.Info.Mix(primary, accentK)
	p.Success = p.Success.Mix(primary, accentK)
	p.Warning = p.Warning.Mix(primary, accentK)
	p.Danger = p.Danger.Mix(primary, accentK)
	return p
}
