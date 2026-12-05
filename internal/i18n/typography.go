package i18n

import (
	"regexp"
	"strings"
	"sync"
)

var (
	unitPair = regexp.MustCompile(`([0-9])[ \t]+([\p{L}°%]+(?:/[\p{L}]+)?)`)
	dashPair = regexp.MustCompile(`—[ \t]+([\p{L}])`)

	bindCacheMu sync.RWMutex
	bindCache   = make(map[string]string, 512)
)

// BindTextPairs keeps numbers with recognized units and a dash with the next
// name. It only formats rendered prose; catalogs and stored input stay intact.
func BindTextPairs(text string) string {
	// Fast zero-allocation exit when text has no ASCII whitespace.
	if strings.IndexByte(text, ' ') < 0 && strings.IndexByte(text, '\t') < 0 {
		return text
	}
	// Fast zero-allocation exit when text has neither a digit nor an em-dash.
	hasDigit := false
	for i := 0; i < len(text); i++ {
		if text[i] >= '0' && text[i] <= '9' {
			hasDigit = true
			break
		}
	}
	hasDash := strings.Contains(text, "—")
	if !hasDigit && !hasDash {
		return text
	}
	bindCacheMu.RLock()
	if cached, ok := bindCache[text]; ok {
		bindCacheMu.RUnlock()
		return cached
	}
	bindCacheMu.RUnlock()

	orig := text
	if hasDigit {
		text = unitPair.ReplaceAllStringFunc(text, func(pair string) string {
			parts := unitPair.FindStringSubmatch(pair)
			unit := parts[2]
			known := false
			switch unit {
			case "B", "KB", "MB", "GB", "TB", "KiB", "MiB", "GiB", "TiB",
				"B/s", "KB/s", "MB/s", "GB/s", "KiB/s", "MiB/s", "GiB/s",
				"ms", "s", "min", "h", "Hz", "kHz", "MHz", "GHz", "fps", "%", "°C",
				"mm", "cm", "m", "km", "px", "DIP", "DIPs",
				"second", "seconds", "minute", "minutes", "hour", "hours",
				"file", "files", "block", "blocks", "chunk", "chunks":
				known = true
			}
			for _, prefix := range []string{"毫秒", "秒", "分钟", "小时", "字节", "格", "个", "块"} {
				known = known || strings.HasPrefix(unit, prefix)
			}
			if known {
				return parts[1] + "\u00a0" + unit
			}
			return pair
		})
	}
	if hasDash {
		text = dashPair.ReplaceAllString(text, "—\u00a0${1}")
	}
	bindCacheMu.Lock()
	if len(bindCache) >= 2048 {
		clear(bindCache)
	}
	bindCache[orig] = text
	bindCacheMu.Unlock()
	return text
}
