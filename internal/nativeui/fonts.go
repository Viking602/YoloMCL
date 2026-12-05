package nativeui

import (
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// defaultUIFont is the proportional system UI font stack for prose, labels, and controls:
//   - macOS: SF Pro (system-ui via Core Text) + PingFang SC
//   - Windows: Segoe UI (system-ui via DirectWrite) + Microsoft YaHei UI
//   - Linux: desktop system UI sans + Noto Sans CJK SC
const defaultUIFont = "system-ui, Microsoft YaHei UI, PingFang SC, Noto Sans CJK SC"

// defaultCodeFont is the system monospace font stack for logs, commands, paths, and JVM args:
//   - macOS: SF Mono (ui-monospace via Core Text) + PingFang SC
//   - Windows: Cascadia Mono / Consolas (ui-monospace via DirectWrite) + Microsoft YaHei UI
//   - Linux: fontconfig monospace + Noto Sans CJK SC
const defaultCodeFont = "ui-monospace, monospace, Microsoft YaHei UI, PingFang SC, Noto Sans CJK SC"

// normalizeFontPref canonicalizes a user-configured font preference.
// Empty or generic system aliases map to "" (follow system default).
func normalizeFontPref(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.Trim(s, `"'`)
	s = strings.TrimSpace(s)
	switch strings.ToLower(s) {
	case "", "system", "default", "auto", "system-ui", "ui-sans-serif", "-apple-system", "monospace", "ui-monospace":
		return ""
	}
	return s
}

// resolveUIFontStack returns the active proportional UI font family list.
func resolveUIFontStack(custom string) string {
	c := normalizeFontPref(custom)
	if c == "" {
		return defaultUIFont
	}
	if strings.Contains(strings.ToLower(c), "system-ui") {
		return c
	}
	return c + ", " + defaultUIFont
}

// resolveCodeFontStack returns the active monospace/code font family list.
func resolveCodeFontStack(custom string) string {
	c := normalizeFontPref(custom)
	if c == "" {
		return defaultCodeFont
	}
	lower := strings.ToLower(c)
	if strings.Contains(lower, "ui-monospace") || strings.Contains(lower, "monospace") {
		return c
	}
	return c + ", " + defaultCodeFont
}

func (a *App) systemUIFontSubtitle() string {
	switch runtime.GOOS {
	case "darwin":
		return a.L("appearance.font_sub_macos")
	case "windows":
		return a.L("appearance.font_sub_windows")
	default:
		return a.L("appearance.font_sub_linux_ui")
	}
}

func (a *App) systemCodeFontSubtitle() string {
	switch runtime.GOOS {
	case "darwin":
		return "SF Mono"
	case "windows":
		return "Cascadia Mono / Consolas"
	default:
		return a.L("appearance.font_sub_linux_code")
	}
}

func (a *App) uiFontFamilyPref() string {
	return resolveUIFontStack(a.settings.UIFont)
}

func (a *App) codeFontFamilyPref() string {
	return resolveCodeFontStack(a.settings.CodeFont)
}

type fontPickerOption struct {
	Name       string
	Monospaced bool
	Bundled    bool
}

var (
	installedFontsOnce sync.Once
	installedFontsList []ui.FontFamily
)

// installedFontFamilies lazily loads available app + OS font families.
// Never call during startup; invoke only when opening font pickers or in tests.
func installedFontFamilies() []ui.FontFamily {
	installedFontsOnce.Do(func() {
		raw := ui.FontFamilies()
		filtered := make([]ui.FontFamily, 0, len(raw))
		for _, fam := range raw {
			if isSymbolOrHiddenFont(fam.Name) {
				continue
			}
			filtered = append(filtered, fam)
		}
		installedFontsList = filtered
	})
	return installedFontsList
}

func isSymbolOrHiddenFont(name string) bool {
	n := strings.TrimSpace(name)
	if n == "" || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "@") {
		return true
	}
	lower := strings.ToLower(n)
	switch lower {
	case "symbol", "marlett", "webdings", "wingdings", "wingdings 2", "wingdings 3",
		"ms outlook", "mt extra", "hololens mdl2 assets", "segoe mdl2 assets",
		"segoe fluent icons", "segoe ui symbol", "segoe ui emoji", "segoe ui historic",
		"apple color emoji", "apple symbols", "zapf dingbats", "noto color emoji",
		"sans serif collection", "mcl pixel":
		return true
	}
	if strings.Contains(lower, "emoji") || strings.Contains(lower, "mdl2") || strings.Contains(lower, "dingbat") {
		return true
	}
	return false
}

var curatedUIFontNames = []string{
	"SF Pro Text",
	"SF Pro Display",
	"PingFang SC",
	"Segoe UI Variable Text",
	"Segoe UI Variable",
	"Segoe UI",
	"Microsoft YaHei UI",
	"Microsoft YaHei",
	"HarmonyOS Sans SC",
	"MiSans",
	"Inter",
	"Noto Sans SC",
	"Noto Sans CJK SC",
	"Source Han Sans SC",
	"Sarasa UI SC",
	"Helvetica Neue",
	"Hiragino Sans GB",
	"Ubuntu",
	"Cantarell",
	"Arial",
}

var curatedCodeFontNames = []string{
	"SF Mono",
	"Cascadia Mono",
	"Cascadia Code",
	"JetBrains Mono",
	uiMonoFamily,
	"Menlo",
	"Consolas",
	"Fira Code",
	"Maple Mono",
	"Maple Mono NF CN",
	"Sarasa Mono SC",
	"Iosevka",
	"Source Code Pro",
	"Roboto Mono",
	"Hack",
	"Monaco",
	"Ubuntu Mono",
	"DejaVu Sans Mono",
}

// buildFontPickerOptions partitions installed fonts into curated recommendations and
// remaining installed families, filtered by query.
func buildFontPickerOptions(fams []ui.FontFamily, codeOnly bool, query string) (recommended, others []fontPickerOption) {
	q := strings.ToLower(strings.TrimSpace(query))
	byLower := make(map[string]ui.FontFamily, len(fams))
	for _, fam := range fams {
		key := strings.ToLower(fam.Name)
		if _, exists := byLower[key]; !exists {
			byLower[key] = fam
		}
	}

	curated := curatedUIFontNames
	if codeOnly {
		curated = curatedCodeFontNames
	}
	seen := make(map[string]bool, len(curated))
	for _, name := range curated {
		key := strings.ToLower(name)
		fam, ok := byLower[key]
		if !ok {
			continue
		}
		seen[key] = true
		if q != "" && !strings.Contains(key, q) {
			continue
		}
		recommended = append(recommended, fontPickerOption{
			Name:       fam.Name,
			Monospaced: fam.Monospaced,
			Bundled:    fam.Registered,
		})
	}

	for _, fam := range fams {
		key := strings.ToLower(fam.Name)
		if seen[key] {
			continue
		}
		if codeOnly {
			if !fam.Monospaced && !fam.Registered {
				if q == "" || !strings.Contains(key, q) {
					continue
				}
			}
		} else if fam.Monospaced && q == "" {
			continue
		}
		if q != "" && !strings.Contains(key, q) {
			continue
		}
		others = append(others, fontPickerOption{
			Name:       fam.Name,
			Monospaced: fam.Monospaced,
			Bundled:    fam.Registered,
		})
	}

	slices.SortFunc(others, func(a, b fontPickerOption) int {
		if a.Monospaced != b.Monospaced {
			if codeOnly {
				if a.Monospaced {
					return -1
				}
				return 1
			}
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return recommended, others
}
