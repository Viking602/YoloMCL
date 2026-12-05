// Package kubai provides MIT-licensed line icons sourced from Kubai Icons
// (https://icons.kubai.design/icons/?style=line), compiled as crisp 24x24
// vector SVGs for native MyGo rendering with automatic theme currentColor tinting.
package kubai

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

type lazyIcon struct {
	once sync.Once
	svg  *ui.SVG
	raw  string
}

func (l *lazyIcon) get() *ui.SVG {
	l.once.Do(func() {
		l.svg = ui.MustParseSVG([]byte(l.raw))
	})
	return l.svg
}

var iconActivity = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12L7 12L9.5 4L14.5 20L17 12L21 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconAlignLeft = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 5L20 5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 10L12 10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 15L20 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 20L12 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconAperture = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z"/></clipPath></defs><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.691 8L20.062 8M14.309 8L19.495 16.982M16.619 12L11.433 20.982M14.309 16L3.938 16M9.691 16L4.505 7.018M7.381 12L12.567 3.018" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconAppWindow = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 9L20 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconArchive = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M5 8V17.5A2.5 2.5 0 0 0 7.5 20H16.5A2.5 2.5 0 0 0 19 17.5V8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 13L14 13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 6C4 5.321 4 4.732 4.366 4.366C4.732 4 5.321 4 6 4L18 4C18.679 4 19.268 4 19.634 4.366C20 4.732 20 5.321 20 6L20 6C20 6.679 20 7.268 19.634 7.634C19.268 8 18.679 8 18 8L6 8C5.321 8 4.732 8 4.366 7.634C4 7.268 4 6.679 4 6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconArrowLeft = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M20.7 12L4.7 12M9.7 17L4.7 12L9.7 7" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconArrowRight = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3.3 12L19.3 12M14.3 7L19.3 12L14.3 17" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconArrowUp = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M12 20.7L12 4.7M7 9.7L12 4.7L17 9.7" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconArrowUpCircle = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 19.7L12 5.7M7 10.7L12 5.7L17 10.7" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" transform="translate(12 12) scale(0.5) translate(-12 -12)"/></svg>`}
var iconAudioWaveform = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 13L4 10A2 2 0 0 1 6 8L6 8A2 2 0 0 1 8 10L8 18A2 2 0 0 0 10 20L10 20A2 2 0 0 0 12 18L12 6A2 2 0 0 1 14 4L14 4A2 2 0 0 1 16 6L16 15A2 2 0 0 0 18 17L18 17A2 2 0 0 0 20 15L20 11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconBan = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.636 5.636L18.364 18.364" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconBarChart = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 20L20 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7 17L7 11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="butt" stroke-linejoin="round"/><path d="M12 17L12 3" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="butt" stroke-linejoin="round"/><path d="M17 17L17 8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="butt" stroke-linejoin="round"/></svg>`}
var iconBellRing = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 10C6 6.686 8.686 4 12 4L12 4C15.314 4 18 6.686 18 10L18 15L6 15Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 15L20 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 18.6C10 18.529 10 18.293 10.146 18.146C10.293 18 10.528 18 10.6 18L13.4 18C13.472 18 13.707 18 13.854 18.146C14 18.293 14 18.529 14 18.6L14 19C14 20.105 13.105 21 12 21L12 21C10.895 21 10 20.105 10 19Z" fill="currentColor"/><path d="M3.39 5.985A9.5 9.5 0 0 1 6.151 2.514" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M17.849 2.514A9.5 9.5 0 0 1 20.61 5.985" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconBlocks = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M4 8.9C4 8.528 4 8.293 4.146 8.146C4.293 8 4.529 8 4.9 8L8.1 8C8.472 8 8.707 8 8.854 8.146C9 8.293 9 8.528 9 8.9L9 15L15.1 15C15.472 15 15.707 15 15.854 15.146C16 15.293 16 15.528 16 15.9L16 19.1C16 19.471 16 19.707 15.854 19.854C15.707 20 15.472 20 15.1 20L4.9 20C4.529 20 4.293 20 4.146 19.854C4 19.707 4 19.471 4 19.1Z"/></clipPath></defs><path d="M4 8.9C4 8.528 4 8.293 4.146 8.146C4.293 8 4.529 8 4.9 8L8.1 8C8.472 8 8.707 8 8.854 8.146C9 8.293 9 8.528 9 8.9L9 15L15.1 15C15.472 15 15.707 15 15.854 15.146C16 15.293 16 15.528 16 15.9L16 19.1C16 19.471 16 19.707 15.854 19.854C15.707 20 15.472 20 15.1 20L4.9 20C4.529 20 4.293 20 4.146 19.854C4 19.707 4 19.471 4 19.1Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 15L9 15M9 15L9 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M15 4.9C15 4.529 15 4.293 15.146 4.146C15.293 4 15.528 4 15.9 4L19.1 4C19.471 4 19.707 4 19.854 4.146C20 4.293 20 4.529 20 4.9L20 8.1C20 8.472 20 8.707 19.854 8.854C19.707 9 19.471 9 19.1 9L15.9 9C15.528 9 15.293 9 15.146 8.854C15 8.707 15 8.472 15 8.1Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconBookOpen = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M12 9A3 3 0 0 1 15 6H19.5A1.5 1.5 0 0 1 21 7.5V15.5A1.5 1.5 0 0 1 19.5 17H15A3 3 0 0 0 12 20A3 3 0 0 0 9 17H4.5A1.5 1.5 0 0 1 3 15.5V7.5A1.5 1.5 0 0 1 4.5 6H9A3 3 0 0 1 12 9Z"/></clipPath></defs><path d="M12 9A3 3 0 0 1 15 6H19.5A1.5 1.5 0 0 1 21 7.5V15.5A1.5 1.5 0 0 1 19.5 17H15A3 3 0 0 0 12 20A3 3 0 0 0 9 17H4.5A1.5 1.5 0 0 1 3 15.5V7.5A1.5 1.5 0 0 1 4.5 6H9A3 3 0 0 1 12 9Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 9L12 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconBot = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M12 4L12 8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10.4 3.6A1.6 1.6 0 1 1 13.6 3.6A1.6 1.6 0 1 1 10.4 3.6Z" fill="currentColor"/><path d="M3 14L4 14M20 14L21 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 14C5 12.171 5 10.757 5.879 9.879C6.757 9 8.171 9 10 9L14 9C15.829 9 17.243 9 18.121 9.879C19 10.757 19 12.171 19 14L19 14C19 15.829 19 17.243 18.121 18.121C17.243 19 15.829 19 14 19L10 19C8.171 19 6.757 19 5.879 18.121C5 17.243 5 15.829 5 14Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 13L9 15M15 13L15 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconBox = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M20 15.06C20 15.703 20 16.155 19.799 16.503C19.598 16.851 19.207 17.076 18.65 17.398L13.35 20.458C12.793 20.78 12.402 21.006 12 21.006C11.598 21.006 11.207 20.78 10.65 20.458L5.35 17.398C4.793 17.076 4.402 16.851 4.201 16.503C4 16.155 4 15.703 4 15.06L4 8.94C4 8.297 4 7.845 4.201 7.497C4.402 7.149 4.793 6.924 5.35 6.602L10.65 3.542C11.207 3.22 11.598 2.994 12 2.994C12.402 2.994 12.793 3.22 13.35 3.542L18.65 6.602C19.207 6.924 19.598 7.149 19.799 7.497C20 7.845 20 8.297 20 8.94Z"/></clipPath></defs><path d="M20 15.06C20 15.703 20 16.155 19.799 16.503C19.598 16.851 19.207 17.076 18.65 17.398L13.35 20.458C12.793 20.78 12.402 21.006 12 21.006C11.598 21.006 11.207 20.78 10.65 20.458L5.35 17.398C4.793 17.076 4.402 16.851 4.201 16.503C4 16.155 4 15.703 4 15.06L4 8.94C4 8.297 4 7.845 4.201 7.497C4.402 7.149 4.793 6.924 5.35 6.602L10.65 3.542C11.207 3.22 11.598 2.994 12 2.994C12.402 2.994 12.793 3.22 13.35 3.542L18.65 6.602C19.207 6.924 19.598 7.149 19.799 7.497C20 7.845 20 8.297 20 8.94Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 7.381L12 12L20 7.381M12 12L12 21.238" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconBrain = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M12 17A3.75 3.75 0 1 1 5.028 15.081A3.75 3.75 0 0 1 5.327 8.281A3.75 3.75 0 0 1 12 4.879A3.75 3.75 0 0 1 18.673 8.281A3.75 3.75 0 0 1 18.972 15.081A3.75 3.75 0 1 1 12 17Z"/></clipPath></defs><path d="M12 17A3.75 3.75 0 1 1 5.028 15.081A3.75 3.75 0 0 1 5.327 8.281A3.75 3.75 0 0 1 12 4.879A3.75 3.75 0 0 1 18.673 8.281A3.75 3.75 0 0 1 18.972 15.081A3.75 3.75 0 1 1 12 17Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 4.879L12 17M5.028 15.081L7.778 14.331M18.972 15.081L16.222 14.331" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconCamera = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 10.008C3 9.643 3 8.464 3.732 7.732C4.464 7 5.643 7 6.008 7L6.008 7C6.08 7 6.332 7 6.519 6.877C6.707 6.754 6.807 6.522 6.836 6.456L7.289 5.41C7.541 4.828 7.715 4.427 8.04 4.213C8.365 4 8.802 4 9.436 4L14.564 4C15.198 4 15.635 4 15.96 4.213C16.285 4.427 16.459 4.828 16.711 5.41L17.164 6.456C17.193 6.522 17.293 6.754 17.481 6.877C17.668 7 17.92 7 17.992 7L17.992 7C18.357 7 19.536 7 20.268 7.732C21 8.464 21 9.643 21 10.008L21 14.5C21 16.357 21 17.536 20.268 18.268C19.536 19 18.357 19 16.5 19L7.5 19C5.643 19 4.464 19 3.732 18.268C3 17.536 3 16.357 3 14.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.5 13A2.5 2.5 0 1 1 14.5 13A2.5 2.5 0 1 1 9.5 13Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCheck = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 11.785L9.617 17.402L20 5.998" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCheckCircle2 = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.652 12.385L10.705 15.438L16.348 9.24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconChevronDown = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 9.5L12 15.5L18 9.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconChevronLeft = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M14.5 6L8.5 12L14.5 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconChevronRight = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M9.5 18L15.5 12L9.5 6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconChevronUp = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M18 14.5L12 8.5L6 14.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconChevronsDownUp = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M7 4L12 9L17 4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M17 20L12 15L7 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconChevronsUpDown = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M17 9L12 4L7 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7 15L12 20L17 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCircleAlert = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 6.5L12 12.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10.4 16.75A1.6 1.6 0 1 1 13.6 16.75A1.6 1.6 0 1 1 10.4 16.75Z" fill="currentColor"/></svg>`}
var iconCircleCheck = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.652 12.385L10.705 15.438L16.348 9.24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCircleHelp = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.585 8.453A2.5 2.5 0 1 1 12 11.6V12.8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10.4 16.9A1.6 1.6 0 1 1 13.6 16.9A1.6 1.6 0 1 1 10.4 16.9Z" fill="currentColor"/></svg>`}
var iconCirclePause = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4.8 5.6C4.8 4.164 5.964 3 7.4 3L7.4 3C8.836 3 10 4.164 10 5.6L10 18.4C10 19.836 8.836 21 7.4 21L7.4 21C5.964 21 4.8 19.836 4.8 18.4Z" fill="currentColor" transform="translate(12 12) scale(0.5) translate(-12 -12)"/><path d="M14 5.6C14 4.164 15.164 3 16.6 3L16.6 3C18.036 3 19.2 4.164 19.2 5.6L19.2 18.4C19.2 19.836 18.036 21 16.6 21L16.6 21C15.164 21 14 19.836 14 18.4Z" fill="currentColor" transform="translate(12 12) scale(0.5) translate(-12 -12)"/></svg>`}
var iconCircleSlash = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8.482 15.518L15.518 8.482" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCircleStop = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 8.7C6 7.585 6 6.879 6.439 6.439C6.879 6 7.585 6 8.7 6L15.3 6C16.415 6 17.121 6 17.561 6.439C18 6.879 18 7.585 18 8.7L18 15.3C18 16.415 18 17.121 17.561 17.561C17.121 18 16.415 18 15.3 18L8.7 18C7.585 18 6.879 18 6.439 17.561C6 17.121 6 16.415 6 15.3Z" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" transform="translate(12 12) scale(0.5) translate(-12 -12)"/></svg>`}
var iconClock = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 12L12 7" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 12L15.9 14.25" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCode = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M7.5 7L3 12L7.5 17" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M13 4L11 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M16.5 7L21 12L16.5 17" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCoins = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M9 9A6 6 0 1 1 21 9A6 6 0 1 1 9 9Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3 14.5A6.5 6.5 0 1 1 16 14.5A6.5 6.5 0 1 1 3 14.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M6.75 14.5A2.75 2.75 0 1 1 12.25 14.5A2.75 2.75 0 1 1 6.75 14.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconColumns2 = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 6L12 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconCommand = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M15 6.5V17.5A2.5 2.5 0 1 0 17.5 15H6.5A2.5 2.5 0 1 0 9 17.5V6.5A2.5 2.5 0 1 0 6.5 9H17.5A2.5 2.5 0 1 0 15 6.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconContrast = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M11.294 8.037A4.025 4.025 0 1 0 15.963 12.706A4 4 0 0 1 11.294 8.037Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M20.3 12L21 12M17.869 17.869L18.364 18.364M12 20.3L12 21M6.131 17.869L5.636 18.364M3.7 12L3 12M6.131 6.131L5.636 5.636M12 3.7L12 3M17.869 6.131L18.364 5.636" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCopy = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 8.05C4 6.378 4 5.318 4.659 4.659C5.318 4 6.378 4 8.05 4L10.95 4C12.622 4 13.682 4 14.341 4.659C15 5.318 15 6.378 15 8.05L15 10.95C15 12.622 15 13.682 14.341 14.341C13.682 15 12.622 15 10.95 15L8.05 15C6.378 15 5.318 15 4.659 14.341C4 13.682 4 12.622 4 10.95Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 13.05C9 11.378 9 10.318 9.659 9.659C10.318 9 11.378 9 13.05 9L15.95 9C17.622 9 18.682 9 19.341 9.659C20 10.318 20 11.378 20 13.05L20 15.95C20 17.622 20 18.682 19.341 19.341C18.682 20 17.622 20 15.95 20L13.05 20C11.378 20 10.318 20 9.659 19.341C9 18.682 9 17.622 9 15.95Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCornerDownRight = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 4L4 10A5 5 0 0 0 9 15L20 15M15 10L20 15L15 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCornerLeftUp = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M20 20L14 20A5 5 0 0 1 9 15L9 4M14 9L9 4L4 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconCpu = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M9 4L9 6M9 20L9 18M4 9L6 9M20 9L18 9M15 4L15 6M15 20L15 18M4 15L6 15M20 15L18 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 10.5C6 8.643 6 7.464 6.732 6.732C7.464 6 8.643 6 10.5 6L13.5 6C15.357 6 16.536 6 17.268 6.732C18 7.464 18 8.643 18 10.5L18 13.5C18 15.357 18 16.536 17.268 17.268C16.536 18 15.357 18 13.5 18L10.5 18C8.643 18 7.464 18 6.732 17.268C6 16.536 6 15.357 6 13.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 10.9C10 10.528 10 10.293 10.146 10.146C10.293 10 10.528 10 10.9 10L13.1 10C13.472 10 13.707 10 13.854 10.146C14 10.293 14 10.528 14 10.9L14 13.1C14 13.472 14 13.707 13.854 13.854C13.707 14 13.472 14 13.1 14L10.9 14C10.528 14 10.293 14 10.146 13.854C10 13.707 10 13.472 10 13.1Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconDatabase = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M5 6A7 3 0 0 1 19 6V18A7 3 0 0 1 5 18Z"/></clipPath></defs><path d="M5 6A7 3 0 0 1 19 6V18A7 3 0 0 1 5 18Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 6A7 3 0 0 0 19 6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 12A7 3 0 0 0 19 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconDownload = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 14.25V17.25A2.75 2.75 0 0 0 6.75 20H17.25A2.75 2.75 0 0 0 20 17.25V14.25" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 4L12 15.6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7 10.6L12 15.6L17 10.6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconEllipsis = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A2 2 0 1 1 7 12A2 2 0 1 1 3 12Z" fill="currentColor"/><path d="M10 12A2 2 0 1 1 14 12A2 2 0 1 1 10 12Z" fill="currentColor"/><path d="M17 12A2 2 0 1 1 21 12A2 2 0 1 1 17 12Z" fill="currentColor"/></svg>`}
var iconExternalLink = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M10 7H6.5A2.5 2.5 0 0 0 4 9.5V17.5A2.5 2.5 0 0 0 6.5 20H14.5A2.5 2.5 0 0 0 17 17.5V14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M11 13L20 4M14.343 4L20 4L20 9.657" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconEye = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9.75 9.75 0 0 1 21 12A9.75 9.75 0 0 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.5 12A2.5 2.5 0 1 1 14.5 12A2.5 2.5 0 1 1 9.5 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFile = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M5 8.4C5 6.171 5 4.757 5.879 3.879C6.757 3 8.171 3 10.4 3L13.6 3C15.829 3 17.243 3 18.121 3.879C19 4.757 19 6.171 19 8.4L19 15.6C19 17.829 19 19.243 18.121 20.121C17.243 21 15.829 21 13.6 21L10.4 21C8.171 21 6.757 21 5.879 20.121C5 19.243 5 17.829 5 15.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFileDiff = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M5 8.4C5 6.171 5 4.757 5.879 3.879C6.757 3 8.171 3 10.4 3L13.6 3C15.829 3 17.243 3 18.121 3.879C19 4.757 19 6.171 19 8.4L19 15.6C19 17.829 19 19.243 18.121 20.121C17.243 21 15.829 21 13.6 21L10.4 21C8.171 21 6.757 21 5.879 20.121C5 19.243 5 17.829 5 15.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 10L15 10M12 7L12 13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 17L15 17" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFileText = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M5 8.4C5 6.171 5 4.757 5.879 3.879C6.757 3 8.171 3 10.4 3L13.6 3C15.829 3 17.243 3 18.121 3.879C19 4.757 19 6.171 19 8.4L19 15.6C19 17.829 19 19.243 18.121 20.121C17.243 21 15.829 21 13.6 21L10.4 21C8.171 21 6.757 21 5.879 20.121C5 19.243 5 17.829 5 15.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 8L15 8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 12L15 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 16L12.3 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFlame = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 15A6 6 0 0 0 18 15A14.603 14.603 0 0 0 12 3.2A14.603 14.603 0 0 0 6 15Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 15.5A2 2 0 0 0 14 15.5A8.023 8.023 0 0 0 12 10.2A8.023 8.023 0 0 0 10 15.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFlask = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M10 3.9C10 3.529 10 3.293 10.146 3.146C10.293 3 10.528 3 10.9 3L13.1 3C13.472 3 13.707 3 13.854 3.146C14 3.293 14 3.529 14 3.9L14 8.505C14 8.71 14 8.861 14.03 8.993C14.061 9.125 14.126 9.262 14.215 9.445L17.802 16.867C18.627 18.573 19.075 19.501 18.605 20.25C18.135 21 17.104 21 15.209 21L8.791 21C6.896 21 5.865 21 5.395 20.25C4.925 19.501 5.373 18.573 6.198 16.867L9.785 9.445C9.874 9.262 9.939 9.125 9.97 8.993C10 8.861 10 8.71 10 8.505Z"/></clipPath></defs><path d="M10 3.9C10 3.529 10 3.293 10.146 3.146C10.293 3 10.528 3 10.9 3L13.1 3C13.472 3 13.707 3 13.854 3.146C14 3.293 14 3.529 14 3.9L14 8.505C14 8.71 14 8.861 14.03 8.993C14.061 9.125 14.126 9.262 14.215 9.445L17.802 16.867C18.627 18.573 19.075 19.501 18.605 20.25C18.135 21 17.104 21 15.209 21L8.791 21C6.896 21 5.865 21 5.395 20.25C4.925 19.501 5.373 18.573 6.198 16.867L9.785 9.445C9.874 9.262 9.939 9.125 9.97 8.993C10 8.861 10 8.71 10 8.505Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8 3L16 3" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.583 14L16.417 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconFlaskConical = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M10 3.9C10 3.529 10 3.293 10.146 3.146C10.293 3 10.528 3 10.9 3L13.1 3C13.472 3 13.707 3 13.854 3.146C14 3.293 14 3.529 14 3.9L14 8.505C14 8.71 14 8.861 14.03 8.993C14.061 9.125 14.126 9.262 14.215 9.445L17.802 16.867C18.627 18.573 19.075 19.501 18.605 20.25C18.135 21 17.104 21 15.209 21L8.791 21C6.896 21 5.865 21 5.395 20.25C4.925 19.501 5.373 18.573 6.198 16.867L9.785 9.445C9.874 9.262 9.939 9.125 9.97 8.993C10 8.861 10 8.71 10 8.505Z"/></clipPath></defs><path d="M10 3.9C10 3.529 10 3.293 10.146 3.146C10.293 3 10.528 3 10.9 3L13.1 3C13.472 3 13.707 3 13.854 3.146C14 3.293 14 3.529 14 3.9L14 8.505C14 8.71 14 8.861 14.03 8.993C14.061 9.125 14.126 9.262 14.215 9.445L17.802 16.867C18.627 18.573 19.075 19.501 18.605 20.25C18.135 21 17.104 21 15.209 21L8.791 21C6.896 21 5.865 21 5.395 20.25C4.925 19.501 5.373 18.573 6.198 16.867L9.785 9.445C9.874 9.262 9.939 9.125 9.97 8.993C10 8.861 10 8.71 10 8.505Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8 3L16 3" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.583 14L16.417 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconFolder = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 7.7C3 6.585 3 5.879 3.439 5.439C3.879 5 4.585 5 5.7 5L7.923 5C8.45 5 8.825 5 9.123 5.151C9.422 5.302 9.643 5.605 9.955 6.03L10.915 7.338C11.115 7.611 11.257 7.806 11.449 7.903C11.641 8 11.882 8 12.221 8L16.5 8C18.357 8 19.536 8 20.268 8.732C21 9.464 21 10.643 21 12.5L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.4 12L16.6 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFolderGit2 = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M7 7.7C7 6.585 7 5.879 7.439 5.439C7.879 5 8.585 5 9.7 5L10.317 5C10.912 5 11.331 5 11.654 5.185C11.977 5.37 12.189 5.731 12.49 6.245L13.051 7.2C13.244 7.53 13.38 7.762 13.588 7.881C13.796 8 14.065 8 14.448 8L17.684 8C18.622 8 19.682 8 20.341 8.659C21 9.318 21 10.378 21 11.316L21 11.316C21 12.357 21 13.536 20.268 14.268C19.536 15 18.357 15 17.316 15L11.5 15C9.643 15 8.464 15 7.732 14.268C7 13.536 7 12.357 7 10.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3 11.7C3 10.585 3 9.879 3.439 9.439C3.879 9 4.585 9 5.7 9L6.317 9C6.912 9 7.331 9 7.654 9.185C7.977 9.37 8.189 9.731 8.49 10.245L9.051 11.2C9.244 11.53 9.38 11.762 9.588 11.881C9.796 12 10.065 12 10.448 12L13.684 12C14.622 12 15.682 12 16.341 12.659C17 13.318 17 14.378 17 15.316L17 15.316C17 16.357 17 17.536 16.268 18.268C15.536 19 14.357 19 13.316 19L7.5 19C5.643 19 4.464 19 3.732 18.268C3 17.536 3 16.357 3 14.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFolderKanban = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7 9L7 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 9L12 11.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M17 9L17 13.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFolderOpen = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 7.7C3 6.585 3 5.879 3.439 5.439C3.879 5 4.585 5 5.7 5L7.923 5C8.45 5 8.825 5 9.123 5.151C9.422 5.302 9.643 5.605 9.955 6.03L10.915 7.338C11.115 7.611 11.257 7.806 11.449 7.903C11.641 8 11.882 8 12.221 8L15.4 8C16.886 8 17.828 8 18.414 8.586C19 9.172 19 10.114 19 11.6L19 12L19.219 12C19.954 12 20.392 12 20.633 12.297C20.873 12.594 20.781 13.023 20.627 13.742L20.034 16.51C19.813 17.538 19.667 18.222 19.185 18.611C18.704 19 18.005 19 16.953 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M19 12H7.5L6 19" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFolderPlus = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 7.7C3 6.585 3 5.879 3.439 5.439C3.879 5 4.585 5 5.7 5L7.923 5C8.45 5 8.825 5 9.123 5.151C9.422 5.302 9.643 5.605 9.955 6.03L10.915 7.338C11.115 7.611 11.257 7.806 11.449 7.903C11.641 8 11.882 8 12.221 8L16.5 8C18.357 8 19.536 8 20.268 8.732C21 9.464 21 10.643 21 12.5L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.4 12L16.6 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M18 13L18 19M15 16L21 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconFolderTree = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 4L20 4M13 12L20 12M13 20L20 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 4V10A2 2 0 0 0 7 12H9M5 10V18A2 2 0 0 0 7 20H9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconGauge = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4.628 19.162A9 9 0 1 1 19.372 19.162" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 14L8.32 9.913" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 14A2 2 0 1 1 14 14A2 2 0 1 1 10 14Z" fill="currentColor"/></svg>`}
var iconGitBranch = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 4.5L6 16.25" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8.25 18.5A9.75 9.75 0 0 0 18 8.75" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.75 6.5A2.25 2.25 0 1 1 20.25 6.5A2.25 2.25 0 1 1 15.75 6.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3.75 18.5A2.25 2.25 0 1 1 8.25 18.5A2.25 2.25 0 1 1 3.75 18.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconGitCompare = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M18 15.75V9A3 3 0 0 0 15 6H13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 8.25V15A3 3 0 0 0 9 18H11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3.75 6A2.25 2.25 0 1 1 8.25 6A2.25 2.25 0 1 1 3.75 6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.75 18A2.25 2.25 0 1 1 20.25 18A2.25 2.25 0 1 1 15.75 18Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconGitFork = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M12 16.75L12 13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 9.25V10A3 3 0 0 0 9 13H15A3 3 0 0 0 18 10V9.25" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3.75 7A2.25 2.25 0 1 1 8.25 7A2.25 2.25 0 1 1 3.75 7Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.75 7A2.25 2.25 0 1 1 20.25 7A2.25 2.25 0 1 1 15.75 7Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.75 19A2.25 2.25 0 1 1 14.25 19A2.25 2.25 0 1 1 9.75 19Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconGitPullRequest = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 8.25L6 15.75" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M18 15.75V9A3 3 0 0 0 15 6H13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3.75 6A2.25 2.25 0 1 1 8.25 6A2.25 2.25 0 1 1 3.75 6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3.75 18A2.25 2.25 0 1 1 8.25 18A2.25 2.25 0 1 1 3.75 18Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.75 18A2.25 2.25 0 1 1 20.25 18A2.25 2.25 0 1 1 15.75 18Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconGlobe = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z"/></clipPath><clipPath id="c1"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z"/></clipPath><clipPath id="c2"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z"/></clipPath></defs><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 3A4.6 9 0 0 0 12 21" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M12 3A4.6 9 0 0 1 12 21" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c1)"/><path d="M3 12L21 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c2)"/></svg>`}
var iconHammer = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M2.749 21.251L13.744 10.256" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M11.623 8.135C10.966 7.478 10.549 7.061 10.549 6.544C10.549 6.026 10.966 5.609 11.623 4.953L11.623 4.953C12.279 4.296 12.696 3.879 13.214 3.879C13.731 3.879 14.148 4.296 14.805 4.953L19.047 9.195C19.704 9.852 20.121 10.269 20.121 10.786C20.121 11.304 19.704 11.721 19.047 12.377L19.047 12.377C18.391 13.034 17.974 13.451 17.456 13.451C16.939 13.451 16.522 13.034 15.865 12.377Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconHardDrive = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 11.5C3 9.643 3 8.464 3.732 7.732C4.464 7 5.643 7 7.5 7L16.5 7C18.357 7 19.536 7 20.268 7.732C21 8.464 21 9.643 21 11.5L21 12.5C21 14.357 21 15.536 20.268 16.268C19.536 17 18.357 17 16.5 17L7.5 17C5.643 17 4.464 17 3.732 16.268C3 15.536 3 14.357 3 12.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.88 12A1.1199999999999999 1.1199999999999999 0 1 1 8.12 12A1.1199999999999999 1.1199999999999999 0 1 1 5.88 12Z" fill="currentColor"/><path d="M11 12L17 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconHistory = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4.764 10.369A7.75 7.75 0 1 1 6.77 17.855" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3.518 7.098L4.764 10.369L8.035 9.123" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 12.375L12 8.125" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 12.375L15.312 14.287" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconHourglass = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M7.5 3L16.5 3L13.581 11.083C13.444 11.461 13.345 11.737 13.345 12C13.345 12.263 13.444 12.539 13.581 12.917L16.5 21L7.5 21L10.419 12.917C10.556 12.539 10.655 12.263 10.655 12C10.655 11.737 10.556 11.461 10.419 11.083Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 21L15 21L13.198 18.297C12.704 17.555 12.428 17.142 12 17.142C11.572 17.142 11.296 17.555 10.802 18.297Z" fill="currentColor"/><path d="M6 3L18 3M6 21L18 21" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconHurricane = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M8.5 12A3.5 3.5 0 1 1 15.5 12A3.5 3.5 0 1 1 8.5 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3.993 4.81A8 8 0 0 1 15.5 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M20.007 19.19A8 8 0 0 1 8.5 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconImage = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.287 19A11.6 11.6 0 0 1 21 13.441" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M6.4 10.08A1.68 1.68 0 1 1 9.76 10.08A1.68 1.68 0 1 1 6.4 10.08Z" fill="currentColor"/></svg>`}
var iconImageOff = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.287 19A11.6 11.6 0 0 1 21 13.441" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M6.4 10.08A1.68 1.68 0 1 1 9.76 10.08A1.68 1.68 0 1 1 6.4 10.08Z" fill="currentColor"/><path d="M5.207 5.207L18.793 18.793" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconInbox = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3 12L7 12L9 15L15 15L17 12L21 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconInfo = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10.4 7.25A1.6 1.6 0 1 1 13.6 7.25A1.6 1.6 0 1 1 10.4 7.25Z" fill="currentColor"/><path d="M12 11.5L12 17.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconKeyRound = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M9.5 9A5.5 5.5 0 1 1 20.5 9A5.5 5.5 0 1 1 9.5 9Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14.15 8.25A1.6 1.6 0 1 1 17.35 8.25A1.6 1.6 0 1 1 14.15 8.25Z" fill="currentColor"/><path d="M11.111 12.889L2.272 21.728M4.747 19.253L6.338 20.844M6.868 17.132L8.459 18.723" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconKeyboard = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 10.5C3 8.643 3 7.464 3.732 6.732C4.464 6 5.643 6 7.5 6L16.5 6C18.357 6 19.536 6 20.268 6.732C21 7.464 21 8.643 21 10.5L21 13.5C21 15.357 21 16.536 20.268 17.268C19.536 18 18.357 18 16.5 18L7.5 18C5.643 18 4.464 18 3.732 17.268C3 16.536 3 15.357 3 13.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.75 10A1 1 0 1 1 7.75 10A1 1 0 1 1 5.75 10Z" fill="currentColor"/><path d="M9.25 10A1 1 0 1 1 11.25 10A1 1 0 1 1 9.25 10Z" fill="currentColor"/><path d="M12.75 10A1 1 0 1 1 14.75 10A1 1 0 1 1 12.75 10Z" fill="currentColor"/><path d="M16.25 10A1 1 0 1 1 18.25 10A1 1 0 1 1 16.25 10Z" fill="currentColor"/><path d="M8 14L16 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconLayers = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 16.66L12 20.02L20 16.66" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 12.56L12 15.92L20 12.56" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.218 9.811C5.261 8.989 4.375 8.618 4.375 7.82C4.375 7.022 5.261 6.651 7.218 5.829L10.954 4.259C11.386 4.078 11.698 3.947 12 3.947C12.302 3.947 12.614 4.078 13.046 4.259L16.782 5.829C18.739 6.651 19.625 7.022 19.625 7.82C19.625 8.618 18.739 8.989 16.782 9.811L13.046 11.381C12.614 11.562 12.302 11.693 12 11.693C11.698 11.693 11.386 11.562 10.954 11.381Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconLightbulb = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M9 18V13.11A5.5 5.5 0 1 1 15 13.11V18A3 3 0 0 1 9 18Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 16L15 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconLink2 = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M7.404 10.586L4.257 13.732A4.25 4.25 0 0 0 10.268 19.743L13.414 16.596" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10.586 7.404L13.732 4.257A4.25 4.25 0 0 1 19.743 10.268L16.596 13.414" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8.818 15.182L15.182 8.818" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconListChecks = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 7L5.7 8.7L8.4 4.8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 17L5.7 18.7L8.4 14.8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 4L20 4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 9L20 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 14L20 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 19L20 19" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconListFilter = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 6L20 6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.5 13L16.5 13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M11 20L13 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconListTodo = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 5.9C4 5.529 4 5.293 4.146 5.146C4.293 5 4.529 5 4.9 5L7.1 5C7.471 5 7.707 5 7.854 5.146C8 5.293 8 5.529 8 5.9L8 8.1C8 8.472 8 8.707 7.854 8.854C7.707 9 7.471 9 7.1 9L4.9 9C4.529 9 4.293 9 4.146 8.854C4 8.707 4 8.472 4 8.1Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 17L5.7 18.7L8.4 14.8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 4L20 4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 9L20 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 14L20 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 19L20 19" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconLoader = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M12 6.5L12 3" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.889 8.111L18.364 5.636" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M17.5 12L21 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.889 15.889L18.364 18.364" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 17.5L12 21" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8.111 15.889L5.636 18.364" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M6.5 12L3 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8.111 8.111L5.636 5.636" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconLoaderCircle = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M20.693 9.671A9 9 0 1 1 14.329 3.307" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconLocateFixed = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 12A6 6 0 1 1 18 12A6 6 0 1 1 6 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 3L12 6M12 18L12 21M3 12L6 12M18 12L21 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.92 12A2.08 2.08 0 1 1 14.08 12A2.08 2.08 0 1 1 9.92 12Z" fill="currentColor"/></svg>`}
var iconLock = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M8 11V7A4 4 0 0 1 16 7V11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 16C5 14.171 5 12.757 5.879 11.879C6.757 11 8.171 11 10 11L14 11C15.829 11 17.243 11 18.121 11.879C19 12.757 19 14.171 19 16L19 16C19 17.829 19 19.243 18.121 20.121C17.243 21 15.829 21 14 21L10 21C8.171 21 6.757 21 5.879 20.121C5 19.243 5 17.829 5 16Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 14.9L12 17.175" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconMaximize2 = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M10 4L4 4L4 10M4 4L10.25 10.25" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14 20L20 20L20 14M20 20L13.75 13.75" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconMessageSquare = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 11.3C3 8.7 3 7.05 4.025 6.025C5.05 5 6.7 5 9.3 5L14.7 5C17.3 5 18.95 5 19.975 6.025C21 7.05 21 8.7 21 11.3L21 12.7C21 15.3 21 16.95 19.975 17.975C18.95 19 17.3 19 14.7 19L3 19Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.84 12A1.46 1.46 0 1 1 8.76 12A1.46 1.46 0 1 1 5.84 12Z" fill="currentColor"/><path d="M10.54 12A1.46 1.46 0 1 1 13.46 12A1.46 1.46 0 1 1 10.54 12Z" fill="currentColor"/><path d="M15.24 12A1.46 1.46 0 1 1 18.16 12A1.46 1.46 0 1 1 15.24 12Z" fill="currentColor"/></svg>`}
var iconMinimize2 = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 4L10 10M10 4.343L10 10L4.343 10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M20 20L14 14M14 19.657L14 14L19.657 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconMonitor = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 7.6C3 6.114 3 5.172 3.586 4.586C4.172 4 5.114 4 6.6 4L17.4 4C18.886 4 19.828 4 20.414 4.586C21 5.172 21 6.114 21 7.6L21 11.4C21 12.886 21 13.828 20.414 14.414C19.828 15 18.886 15 17.4 15L6.6 15C5.114 15 4.172 15 3.586 14.414C3 13.828 3 12.886 3 11.4Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 15L12 20M8 20L16 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconMoon = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M11.56 2.272A9.05 9.05 0 1 0 21.678 12.39A8 8 0 0 1 11.56 2.272Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconMousePointerClick = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M12.216 14.79C11.508 13.019 11.184 12.21 11.697 11.697C12.21 11.184 13.019 11.508 14.79 12.216L17.859 13.444C20.049 14.32 20.982 14.693 20.922 15.497C20.861 16.301 19.883 16.531 17.587 17.071L17.587 17.071C17.424 17.109 17.3 17.139 17.219 17.219C17.139 17.3 17.109 17.424 17.071 17.587L17.071 17.587C16.531 19.883 16.301 20.861 15.497 20.922C14.693 20.982 14.32 20.049 13.444 17.859Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 5L10 2.75M6.464 6.464L4.873 4.873M5 10L2.75 10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconOrbit = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M20.703 9.707A9 9 0 0 1 9.707 20.703M3.297 14.293A9 9 0 0 1 14.293 3.297" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M17.114 5.636A1.25 1.25 0 1 1 19.614 5.636A1.25 1.25 0 1 1 17.114 5.636Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4.386 18.364A1.25 1.25 0 1 1 6.886 18.364A1.25 1.25 0 1 1 4.386 18.364Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.5 12A2.5 2.5 0 1 1 14.5 12A2.5 2.5 0 1 1 9.5 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPalette = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M14.177 20.733A9 9 0 1 1 20.733 14.177A4.91 4.91 0 0 0 14.177 20.733Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M6.058 12.401A1.36 1.36 0 1 1 8.778 12.401A1.36 1.36 0 1 1 6.058 12.401Z" fill="currentColor"/><path d="M8.002 8.232A1.36 1.36 0 1 1 10.722 8.232A1.36 1.36 0 1 1 8.002 8.232Z" fill="currentColor"/><path d="M12.584 7.831A1.36 1.36 0 1 1 15.304 7.831A1.36 1.36 0 1 1 12.584 7.831Z" fill="currentColor"/></svg>`}
var iconPanelBottom = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 15L20 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconPanelLeft = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 6L9 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconPanelLeftClose = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 6L9 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M16.5 9L13.5 12L16.5 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPanelRight = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15 6L15 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconPanelRightOpen = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15 6L15 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M10.5 9L7.5 12L10.5 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPanelsTopLeft = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath><clipPath id="c1"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z"/></clipPath></defs><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 9L20 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M9 9L9 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c1)"/></svg>`}
var iconPaperclip = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M14 8V15A2 2 0 0 1 10 15V7A4 4 0 0 1 18 7V15A6 6 0 0 1 6 15V6.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPenLine = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6.049 20.061C4.584 20.655 3.919 20.925 3.497 20.503C3.075 20.081 3.345 19.416 3.939 17.951L4.621 16.267L16.996 3.893C17.206 3.683 17.806 3.083 18.551 3.083C19.297 3.083 19.897 3.683 20.107 3.893L20.107 3.893C20.317 4.103 20.917 4.703 20.917 5.449C20.917 6.194 20.317 6.794 20.107 7.004L7.733 19.379Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.794 5.095L18.905 8.206" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M13 20L20 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPencil = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M6.049 20.061C4.584 20.655 3.919 20.925 3.497 20.503C3.075 20.081 3.345 19.416 3.939 17.951L4.621 16.267L16.996 3.893C17.206 3.683 17.806 3.083 18.551 3.083C19.297 3.083 19.897 3.683 20.107 3.893L20.107 3.893C20.317 4.103 20.917 4.703 20.917 5.449C20.917 6.194 20.317 6.794 20.107 7.004L7.733 19.379Z"/></clipPath></defs><path d="M6.049 20.061C4.584 20.655 3.919 20.925 3.497 20.503C3.075 20.081 3.345 19.416 3.939 17.951L4.621 16.267L16.996 3.893C17.206 3.683 17.806 3.083 18.551 3.083C19.297 3.083 19.897 3.683 20.107 3.893L20.107 3.893C20.317 4.103 20.917 4.703 20.917 5.449C20.917 6.194 20.317 6.794 20.107 7.004L7.733 19.379Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.794 5.095L18.905 8.206" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconPencilLine = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6.049 20.061C4.584 20.655 3.919 20.925 3.497 20.503C3.075 20.081 3.345 19.416 3.939 17.951L4.621 16.267L16.996 3.893C17.206 3.683 17.806 3.083 18.551 3.083C19.297 3.083 19.897 3.683 20.107 3.893L20.107 3.893C20.317 4.103 20.917 4.703 20.917 5.449C20.917 6.194 20.317 6.794 20.107 7.004L7.733 19.379Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.794 5.095L18.905 8.206" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M13 20L20 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPin = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M12 17L12 21" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8 5.25C8 4.321 8 3.732 8.366 3.366C8.732 3 9.321 3 10.25 3L13.75 3C14.679 3 15.268 3 15.634 3.366C16 3.732 16 4.321 16 5.25L16 6C16 6.207 16 6.561 15.78 6.78C15.561 7 15.207 7 15 7L15 7L15 11L18.53 14.53C18.628 14.628 18.817 14.817 18.909 15.038C19 15.258 19 15.525 19 15.664L19 15.664C19 15.943 19 16.414 18.707 16.707C18.414 17 17.943 17 17.664 17L6.336 17C6.057 17 5.586 17 5.293 16.707C5 16.414 5 15.943 5 15.664L5 15.664C5 15.525 5 15.258 5.091 15.038C5.183 14.817 5.372 14.628 5.47 14.53L9 11L9 7L9 7C8.793 7 8.439 7 8.22 6.78C8 6.561 8 6.207 8 6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPlay = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 10.453C6 7.129 6 5.407 7.28 4.692C8.561 3.976 10.027 4.878 12.858 6.621L15.372 8.168C17.943 9.749 19.33 10.603 19.33 12C19.33 13.397 17.943 14.251 15.372 15.832L12.858 17.379C10.027 19.122 8.561 20.024 7.28 19.308C6 18.593 6 16.871 6 13.547Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPlug = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M9 3L9 9M15 3L15 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 9.889C6 9.528 6 9.293 6.146 9.146C6.293 9 6.529 9 6.889 9L17.111 9C17.471 9 17.707 9 17.854 9.146C18 9.293 18 9.528 18 9.889L18 11C18 12.772 18 14.657 16.828 15.828C15.657 17 13.772 17 12 17L12 17C10.228 17 8.343 17 7.172 15.828C6 14.657 6 12.772 6 11Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 17L12 21" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPlus = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M12 4L12 20M4 12L20 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPower = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M17.162 4.628A9 9 0 1 1 6.838 4.628" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 3L12 10.4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconPuzzle = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M5 9.5A2.5 2.5 0 0 1 7.5 7H9A2.5 2.5 0 1 1 13 7H14.5A2.5 2.5 0 0 1 17 9.5V11A2.5 2.5 0 1 1 17 15V16.5A2.5 2.5 0 0 1 14.5 19H13A2.5 2.5 0 1 0 9 19H7.5A2.5 2.5 0 0 1 5 16.5V15A2.5 2.5 0 1 0 5 11Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconRadar = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z"/></clipPath></defs><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7 12A5 5 0 1 1 17 12A5 5 0 1 1 7 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 12L18.364 5.636" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M10.4 12A1.6 1.6 0 1 1 13.6 12A1.6 1.6 0 1 1 10.4 12Z" fill="currentColor"/></svg>`}
var iconRefreshCw = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M19.471 13.05A7.75 7.75 0 1 1 16.195 6.027" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.047 2.72L16.195 6.027L12.889 7.175" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconRocket = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6.469 17.531L4.772 19.228" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M16.397 13.034L14.191 21.01L11.306 18.125L12.578 16.852M10.966 7.603L2.99 9.809L5.875 12.694L7.148 11.422" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.392 3.858C17.713 3.069 19.39 2.498 20.446 3.554C21.502 4.61 20.931 6.287 20.142 8.608L20.142 8.608C20.029 8.941 19.905 9.305 19.723 9.597C19.541 9.89 19.269 10.162 19.02 10.41L13.851 15.579C13.326 16.105 12.993 16.438 12.578 16.438C12.164 16.438 11.831 16.105 11.306 15.579L8.421 12.694C7.895 12.169 7.562 11.836 7.562 11.422C7.562 11.007 7.895 10.674 8.421 10.149L13.59 4.98C13.838 4.731 14.11 4.459 14.403 4.277C14.695 4.095 15.059 3.971 15.392 3.858Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconRotateCcw = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4.529 13.05A7.75 7.75 0 1 0 7.805 6.027" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M11.111 7.175L7.805 6.027L8.953 2.72" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconRotateCw = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M19.471 13.05A7.75 7.75 0 1 1 16.195 6.027" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.047 2.72L16.195 6.027L12.889 7.175" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSave = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M4 9.4C4 7.171 4 5.757 4.879 4.879C5.757 4 7.171 4 9.4 4L15.605 4C15.975 4 16.242 4 16.462 4.091C16.683 4.183 16.872 4.372 17.133 4.633L19.367 6.867C19.628 7.128 19.817 7.317 19.909 7.538C20 7.758 20 8.025 20 8.395L20 14.6C20 16.829 20 18.243 19.121 19.121C18.243 20 16.829 20 14.6 20L9.4 20C7.171 20 5.757 20 4.879 19.121C4 18.243 4 16.829 4 14.6Z"/></clipPath><clipPath id="c1"><path d="M4 9.4C4 7.171 4 5.757 4.879 4.879C5.757 4 7.171 4 9.4 4L15.605 4C15.975 4 16.242 4 16.462 4.091C16.683 4.183 16.872 4.372 17.133 4.633L19.367 6.867C19.628 7.128 19.817 7.317 19.909 7.538C20 7.758 20 8.025 20 8.395L20 14.6C20 16.829 20 18.243 19.121 19.121C18.243 20 16.829 20 14.6 20L9.4 20C7.171 20 5.757 20 4.879 19.121C4 18.243 4 16.829 4 14.6Z"/></clipPath></defs><path d="M4 9.4C4 7.171 4 5.757 4.879 4.879C5.757 4 7.171 4 9.4 4L15.605 4C15.975 4 16.242 4 16.462 4.091C16.683 4.183 16.872 4.372 17.133 4.633L19.367 6.867C19.628 7.128 19.817 7.317 19.909 7.538C20 7.758 20 8.025 20 8.395L20 14.6C20 16.829 20 18.243 19.121 19.121C18.243 20 16.829 20 14.6 20L9.4 20C7.171 20 5.757 20 4.879 19.121C4 18.243 4 16.829 4 14.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8 4V7A1 1 0 0 0 9 8H14A1 1 0 0 0 15 7V4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/><path d="M8 20V15A1 1 0 0 1 9 14H15A1 1 0 0 1 16 15V20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c1)"/></svg>`}
var iconScrollText = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 8L6 16M18 8L18 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.5 12L14.5 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 6C4 4.895 4.895 4 6 4L18 4C19.105 4 20 4.895 20 6L20 6C20 7.105 19.105 8 18 8L6 8C4.895 8 4 7.105 4 6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 18C4 16.895 4.895 16 6 16L18 16C19.105 16 20 16.895 20 18L20 18C20 19.105 19.105 20 18 20L6 20C4.895 20 4 19.105 4 18Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSearch = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 10A6 6 0 1 1 16 10A6 6 0 1 1 4 10Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14.243 14.243L20 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSendHorizontal = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M5.244 9.067C3.905 6.831 3.361 5.924 3.915 5.268C4.469 4.613 5.454 4.998 7.882 5.945L18.243 9.988C20.372 10.818 21.299 11.18 21.299 12C21.299 12.82 20.372 13.182 18.243 14.012L7.882 18.055C5.454 19.002 4.469 19.387 3.915 18.732C3.361 18.076 3.905 17.169 5.244 14.933L6.723 12.462C6.837 12.272 6.917 12.138 6.917 12C6.917 11.862 6.837 11.728 6.723 11.538Z"/></clipPath></defs><path d="M5.244 9.067C3.905 6.831 3.361 5.924 3.915 5.268C4.469 4.613 5.454 4.998 7.882 5.945L18.243 9.988C20.372 10.818 21.299 11.18 21.299 12C21.299 12.82 20.372 13.182 18.243 14.012L7.882 18.055C5.454 19.002 4.469 19.387 3.915 18.732C3.361 18.076 3.905 17.169 5.244 14.933L6.723 12.462C6.837 12.272 6.917 12.138 6.917 12C6.917 11.862 6.837 11.728 6.723 11.538Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7 12L16.02 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconSettings = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M9.479 5.914C9.336 5.973 9.191 5.833 9.245 5.688L9.898 3.942C9.968 3.756 10.103 3.392 10.386 3.196C10.669 3 11.057 3 11.255 3L12.745 3C12.943 3 13.331 3 13.614 3.196C13.897 3.392 14.032 3.756 14.102 3.942L14.755 5.688C14.809 5.833 14.664 5.973 14.521 5.914L14.521 5.914C14.378 5.855 14.374 5.653 14.515 5.589L16.212 4.816C16.393 4.733 16.745 4.572 17.084 4.634C17.423 4.695 17.697 4.969 17.837 5.11L18.89 6.163C19.031 6.303 19.305 6.577 19.366 6.916C19.428 7.255 19.267 7.607 19.184 7.788L18.411 9.485C18.347 9.626 18.145 9.622 18.086 9.479L18.086 9.479C18.027 9.336 18.167 9.191 18.312 9.245L20.058 9.898C20.244 9.968 20.608 10.103 20.804 10.386C21 10.669 21 11.057 21 11.255L21 12.745C21 12.943 21 13.331 20.804 13.614C20.608 13.897 20.244 14.032 20.058 14.102L18.312 14.755C18.167 14.809 18.027 14.664 18.086 14.521L18.086 14.521C18.145 14.378 18.347 14.374 18.411 14.515L19.184 16.212C19.267 16.393 19.428 16.745 19.366 17.084C19.305 17.423 19.031 17.697 18.89 17.837L17.837 18.89C17.697 19.031 17.423 19.305 17.084 19.366C16.745 19.428 16.393 19.267 16.212 19.184L14.515 18.411C14.374 18.347 14.378 18.145 14.521 18.086L14.521 18.086C14.664 18.027 14.809 18.167 14.755 18.312L14.102 20.058C14.032 20.244 13.897 20.608 13.614 20.804C13.331 21 12.943 21 12.745 21L11.255 21C11.057 21 10.669 21 10.386 20.804C10.103 20.608 9.968 20.244 9.898 20.058L9.245 18.312C9.191 18.167 9.336 18.027 9.479 18.086L9.479 18.086C9.622 18.145 9.626 18.347 9.485 18.411L7.788 19.184C7.607 19.267 7.255 19.428 6.916 19.366C6.577 19.305 6.303 19.031 6.163 18.89L5.11 17.837C4.969 17.697 4.695 17.423 4.634 17.084C4.572 16.745 4.733 16.393 4.816 16.212L5.589 14.515C5.653 14.374 5.855 14.378 5.914 14.521L5.914 14.521C5.973 14.664 5.833 14.809 5.688 14.755L3.942 14.102C3.756 14.032 3.392 13.897 3.196 13.614C3 13.331 3 12.943 3 12.745L3 11.255C3 11.057 3 10.669 3.196 10.386C3.392 10.103 3.756 9.968 3.942 9.898L5.688 9.245C5.833 9.191 5.973 9.336 5.914 9.479L5.914 9.479C5.855 9.622 5.653 9.626 5.589 9.485L4.816 7.788C4.733 7.607 4.572 7.255 4.634 6.916C4.695 6.577 4.969 6.303 5.11 6.163L6.163 5.11C6.303 4.969 6.577 4.695 6.916 4.634C7.255 4.572 7.607 4.733 7.788 4.816L9.485 5.589C9.626 5.653 9.622 5.855 9.479 5.914Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9.375 12A2.625 2.625 0 1 1 14.625 12A2.625 2.625 0 1 1 9.375 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconShieldAlert = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M5 6A3 3 0 0 1 8 3H16A3 3 0 0 1 19 6V11.5A9.946 9.946 0 0 1 12 21A9.946 9.946 0 0 1 5 11.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 7.5L12 10.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10.64 14.75A1.36 1.36 0 1 1 13.36 14.75A1.36 1.36 0 1 1 10.64 14.75Z" fill="currentColor"/></svg>`}
var iconShieldCheck = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M5 6A3 3 0 0 1 8 3H16A3 3 0 0 1 19 6V11.5A9.946 9.946 0 0 1 12 21A9.946 9.946 0 0 1 5 11.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8.75 11.5L11 13.75L15.25 9.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconShieldOff = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M5 6A3 3 0 0 1 8 3H16A3 3 0 0 1 19 6V11.5A9.946 9.946 0 0 1 12 21A9.946 9.946 0 0 1 5 11.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.207 5.207L18.793 18.793" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconShuffle = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3.5 7L6.231 7A1.6 1.6 0 0 1 7.48 7.6L14.52 16.4A1.6 1.6 0 0 0 15.769 17L19.5 17M16.5 14L19.5 17L16.5 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3.5 17L6.231 17A1.6 1.6 0 0 0 7.48 16.4L14.52 7.6A1.6 1.6 0 0 1 15.769 7L19.5 7M16.5 4L19.5 7L16.5 10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSkipForward = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 11.272C4 7.948 4 6.227 5.28 5.511C6.561 4.796 8.027 5.698 10.858 7.44L12.041 8.167C14.612 9.749 15.999 10.603 15.999 12C15.999 13.397 14.612 14.251 12.041 15.833L10.858 16.56C8.027 18.302 6.561 19.204 5.28 18.489C4 17.773 4 16.052 4 12.728Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M20 5L20 19" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSlash = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 12A9 9 0 1 1 21 12A9 9 0 1 1 3 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8.482 15.518L15.518 8.482" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSliders = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 7L20 7" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 17L20 17" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M13.25 7A2.75 2.75 0 1 1 18.75 7A2.75 2.75 0 1 1 13.25 7Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.25 17A2.75 2.75 0 1 1 10.75 17A2.75 2.75 0 1 1 5.25 17Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSlidersHorizontal = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 7L20 7" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 17L20 17" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M13.25 7A2.75 2.75 0 1 1 18.75 7A2.75 2.75 0 1 1 13.25 7Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.25 17A2.75 2.75 0 1 1 10.75 17A2.75 2.75 0 1 1 5.25 17Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSparkle = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M10.444 6.038C11.086 3.82 11.324 3 12 3C12.676 3 12.914 3.82 13.556 6.038L14.408 8.978C14.465 9.175 14.505 9.313 14.596 9.404C14.687 9.495 14.825 9.535 15.022 9.592L17.962 10.444C20.18 11.086 21 11.324 21 12C21 12.676 20.18 12.914 17.962 13.556L15.022 14.408C14.825 14.465 14.687 14.505 14.596 14.596C14.505 14.687 14.465 14.825 14.408 15.022L13.556 17.962C12.914 20.18 12.676 21 12 21C11.324 21 11.086 20.18 10.444 17.962L9.592 15.022C9.535 14.825 9.495 14.687 9.404 14.596C9.313 14.505 9.175 14.465 8.978 14.408L6.038 13.556C3.82 12.914 3 12.676 3 12C3 11.324 3.82 11.086 6.038 10.444L8.978 9.592C9.175 9.535 9.313 9.495 9.404 9.404C9.495 9.313 9.535 9.175 9.592 8.978Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSparkles = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M9.441 8.114C10.084 5.831 10.319 5 11 5C11.681 5 11.916 5.831 12.559 8.114L13.154 10.224C13.211 10.424 13.25 10.565 13.343 10.657C13.435 10.75 13.576 10.789 13.776 10.846L15.886 11.441C18.169 12.084 19 12.319 19 13C19 13.681 18.169 13.916 15.886 14.559L13.776 15.154C13.576 15.211 13.435 15.25 13.343 15.343C13.25 15.435 13.211 15.576 13.154 15.776L12.559 17.886C11.916 20.169 11.681 21 11 21C10.319 21 10.084 20.169 9.441 17.886L8.846 15.776C8.789 15.576 8.75 15.435 8.657 15.343C8.565 15.25 8.424 15.211 8.224 15.154L6.114 14.559C3.831 13.916 3 13.681 3 13C3 12.319 3.831 12.084 6.114 11.441L8.224 10.846C8.424 10.789 8.565 10.75 8.657 10.657C8.75 10.565 8.789 10.424 8.846 10.224Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M18.396 3.148C18.646 2.314 18.739 2 19 2C19.261 2 19.354 2.314 19.604 3.148L19.835 3.923C19.858 4 19.875 4.054 19.91 4.09C19.946 4.125 20 4.142 20.077 4.165L20.852 4.396C21.686 4.646 22 4.739 22 5C22 5.261 21.686 5.354 20.852 5.604L20.077 5.835C20 5.858 19.946 5.875 19.91 5.91C19.875 5.946 19.858 6 19.835 6.077L19.604 6.852C19.354 7.686 19.261 8 19 8C18.739 8 18.646 7.686 18.396 6.852L18.165 6.077C18.142 6 18.125 5.946 18.09 5.91C18.054 5.875 18 5.858 17.923 5.835L17.148 5.604C16.314 5.354 16 5.261 16 5C16 4.739 16.314 4.646 17.148 4.396L17.923 4.165C18 4.142 18.054 4.125 18.09 4.09C18.125 4.054 18.142 4 18.165 3.923Z" fill="currentColor"/></svg>`}
var iconSquare = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 10.3C4 7.7 4 6.05 5.025 5.025C6.05 4 7.7 4 10.3 4L13.7 4C16.3 4 17.95 4 18.975 5.025C20 6.05 20 7.7 20 10.3L20 13.7C20 16.3 20 17.95 18.975 18.975C17.95 20 16.3 20 13.7 20L10.3 20C7.7 20 6.05 20 5.025 18.975C4 17.95 4 16.3 4 13.7Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSquarePen = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><defs><clipPath id="c0"><path d="M13.723 12.405C12.186 13.063 11.508 13.354 11.077 12.923C10.646 12.492 10.937 11.814 11.595 10.277L11.697 10.04L16.647 5.09C17.272 4.466 18.285 4.466 18.91 5.09L18.91 5.09C19.534 5.715 19.534 6.728 18.91 7.353L13.96 12.303Z"/></clipPath></defs><path d="M4 10.3C4 7.7 4 6.05 5.025 5.025C6.05 4 7.7 4 10.3 4L13.7 4C16.3 4 17.95 4 18.975 5.025C20 6.05 20 7.7 20 10.3L20 13.7C20 16.3 20 17.95 18.975 18.975C17.95 20 16.3 20 13.7 20L10.3 20C7.7 20 6.05 20 5.025 18.975C4 17.95 4 16.3 4 13.7Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M13.723 12.405C12.186 13.063 11.508 13.354 11.077 12.923C10.646 12.492 10.937 11.814 11.595 10.277L11.697 10.04L16.647 5.09C17.272 4.466 18.285 4.466 18.91 5.09L18.91 5.09C19.534 5.715 19.534 6.728 18.91 7.353L13.96 12.303Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M16.223 5.515L18.485 7.777" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#c0)"/></svg>`}
var iconSquareTerminal = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 9.85C4 7.435 4 5.904 4.952 4.952C5.904 4 7.435 4 9.85 4L14.15 4C16.565 4 18.096 4 19.048 4.952C20 5.904 20 7.435 20 9.85L20 14.15C20 16.565 20 18.096 19.048 19.048C18.096 20 16.565 20 14.15 20L9.85 20C7.435 20 5.904 20 4.952 19.048C4 18.096 4 16.565 4 14.15Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M8 9L11 12L8 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M13.5 15L16 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconStar = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M10.224 4.988C10.957 3.503 11.316 2.776 12 2.776C12.684 2.776 13.043 3.503 13.776 4.988L14.815 7.093C14.97 7.409 15.08 7.632 15.26 7.763C15.44 7.893 15.687 7.929 16.034 7.98L18.358 8.317C19.997 8.555 20.799 8.672 21.01 9.322C21.222 9.973 20.641 10.539 19.455 11.695L17.774 13.333C17.522 13.579 17.344 13.753 17.275 13.964C17.207 14.175 17.249 14.421 17.308 14.767L17.705 17.081C17.985 18.714 18.122 19.513 17.569 19.915C17.016 20.317 16.298 19.939 14.832 19.169L12.754 18.076C12.443 17.913 12.222 17.797 12 17.797C11.778 17.797 11.557 17.913 11.246 18.076L9.168 19.169C7.702 19.939 6.984 20.317 6.431 19.915C5.878 19.513 6.015 18.714 6.295 17.081L6.692 14.767C6.751 14.421 6.793 14.175 6.725 13.964C6.656 13.753 6.478 13.579 6.226 13.333L4.545 11.695C3.359 10.539 2.778 9.973 2.99 9.322C3.201 8.672 4.003 8.555 5.642 8.317L7.966 7.98C8.313 7.929 8.56 7.893 8.74 7.763C8.92 7.632 9.03 7.409 9.185 7.093Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconSun = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M8.25 12A3.75 3.75 0 1 1 15.75 12A3.75 3.75 0 1 1 8.25 12Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M20.3 12L21 12M17.869 17.869L18.364 18.364M12 20.3L12 21M6.131 17.869L5.636 18.364M3.7 12L3 12M6.131 6.131L5.636 5.636M12 3.7L12 3M17.869 6.131L18.364 5.636" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconTerminal = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3 10.4C3 8.171 3 6.757 3.879 5.879C4.757 5 6.171 5 8.4 5L15.6 5C17.829 5 19.243 5 20.121 5.879C21 6.757 21 8.171 21 10.4L21 13.6C21 15.829 21 17.243 20.121 18.121C19.243 19 17.829 19 15.6 19L8.4 19C6.171 19 4.757 19 3.879 18.121C3 17.243 3 15.829 3 13.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7 9L10 12L7 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12.5 15L16.5 15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconTrash2 = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 10V18.75A2.25 2.25 0 0 0 8.25 21H15.75A2.25 2.25 0 0 0 18 18.75V10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 12.9L10 17.3" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14 12.9L14 17.3" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M9 6V4A1 1 0 0 1 10 3H14A1 1 0 0 1 15 4V6M5 6L19 6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconTriangleAlert = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M8.126 7.142C9.725 4.436 10.573 3 12 3C13.427 3 14.275 4.436 15.874 7.142L18.869 12.211C20.525 15.013 21.391 16.478 20.671 17.739C19.952 19 18.25 19 14.995 19L9.005 19C5.75 19 4.048 19 3.329 17.739C2.609 16.478 3.475 15.013 5.131 12.211Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 7.5L12 10.8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10.4 14.9A1.6 1.6 0 1 1 13.6 14.9A1.6 1.6 0 1 1 10.4 14.9Z" fill="currentColor"/></svg>`}
var iconUndo2 = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 9L14.5 9A5.5 5.5 0 0 1 14.5 20L10 20M9 14L4 9L9 4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconUnlock = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M8 11V7A4 4 0 0 1 16 7V8.3" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 16C5 14.171 5 12.757 5.879 11.879C6.757 11 8.171 11 10 11L14 11C15.829 11 17.243 11 18.121 11.879C19 12.757 19 14.171 19 16L19 16C19 17.829 19 19.243 18.121 20.121C17.243 21 15.829 21 14 21L10 21C8.171 21 6.757 21 5.879 20.121C5 19.243 5 17.829 5 16Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 14.9L12 17.175" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconUpload = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 14.25V17.25A2.75 2.75 0 0 0 6.75 20H17.25A2.75 2.75 0 0 0 20 17.25V14.25" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 15.6L12 4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7 9L12 4L17 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconUserCheck = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M8.125 7.5A3.875 3.875 0 1 1 15.875 7.5A3.875 3.875 0 1 1 8.125 7.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 18.889C5 16.741 6.741 15 8.889 15L15.111 15C17.259 15 19 16.741 19 18.889L19 18.889C19 19.503 18.503 20 17.889 20L6.111 20C5.497 20 5 19.503 5 18.889Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14 17.15L15.95 19.1L20 15.1" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconUserX = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M8.125 7.5A3.875 3.875 0 1 1 15.875 7.5A3.875 3.875 0 1 1 8.125 7.5Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 18.889C5 16.741 6.741 15 8.889 15L15.111 15C17.259 15 19 16.741 19 18.889L19 18.889C19 19.503 18.503 20 17.889 20L6.111 20C5.497 20 5 19.503 5 18.889Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14.58 14.58L19.42 19.42M19.42 14.58L14.58 19.42" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconUsers = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M14.15 7.6A2.6 2.6 0 1 1 19.35 7.6A2.6 2.6 0 1 1 14.15 7.6Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14 18C14 16.343 15.343 15 17 15L18 15C19.657 15 21 16.343 21 18L21 18C21 18.552 20.552 19 20 19L15 19C14.448 19 14 18.552 14 18Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.25 8.25A3.25 3.25 0 1 1 11.75 8.25A3.25 3.25 0 1 1 5.25 8.25Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M3 18.2C3 16.433 4.433 15 6.2 15L10.8 15C12.567 15 14 16.433 14 18.2L14 18.2C14 18.642 13.642 19 13.2 19L3.8 19C3.358 19 3 18.642 3 18.2Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconWandSparkles = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M3.3 20.7L11.6 12.4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M15.227 5.738C15.794 3.947 16.014 3.251 16.6 3.251C17.186 3.251 17.406 3.947 17.973 5.738L18.042 5.958L18.262 6.027C20.053 6.594 20.749 6.814 20.749 7.4C20.749 7.986 20.053 8.206 18.262 8.773L18.042 8.842L17.973 9.062C17.406 10.853 17.186 11.549 16.6 11.549C16.014 11.549 15.794 10.853 15.227 9.062L15.158 8.842L14.938 8.773C13.147 8.206 12.451 7.986 12.451 7.4C12.451 6.814 13.147 6.594 14.938 6.027L15.158 5.958Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4.92 6.6A1.28 1.28 0 1 1 7.48 6.6A1.28 1.28 0 1 1 4.92 6.6Z" fill="currentColor"/><path d="M18.32 18A1.28 1.28 0 1 1 20.88 18A1.28 1.28 0 1 1 18.32 18Z" fill="currentColor"/></svg>`}
var iconWebhook = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6.5 16L8.57 5.804L8.57 5.804A3.5 3.5 0 1 1 14.985 8.327" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 6.5L19.812 13.372L19.812 13.372A3.5 3.5 0 1 1 14.429 17.679" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M17.5 16L7.614 19.318L7.614 19.318A3.5 3.5 0 1 1 6.588 12.501" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconWifi = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M10.24 19.85A1.76 1.76 0 1 1 13.76 19.85A1.76 1.76 0 1 1 10.24 19.85Z" fill="currentColor"/><path d="M8.86 15.831A5.1 5.1 0 0 1 15.14 15.831" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.843 11.97A10 10 0 0 1 18.157 11.97" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M2.827 8.109A14.9 14.9 0 0 1 21.173 8.109" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconWifiOff = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M10.24 19.85A1.76 1.76 0 1 1 13.76 19.85A1.76 1.76 0 1 1 10.24 19.85Z" fill="currentColor"/><path d="M8.86 15.831A5.1 5.1 0 0 1 15.14 15.831" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.843 11.97A10 10 0 0 1 18.157 11.97" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M2.827 8.109A14.9 14.9 0 0 1 21.173 8.109" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.207 5.207L18.793 18.793" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconWrench = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M10.474 10.698L3.207 17.964A2 2 0 0 0 6.036 20.793L13.302 13.526" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M20.97 9.16A5.5 5.5 0 1 1 14.84 3.03" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconX = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M6 6L18 18M18 6L6 18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconZap = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M13.25 6.905C13.452 4.405 13.528 3.469 12.832 3.2C12.135 2.931 11.562 3.675 10.031 5.66L5.836 11.101C4.913 12.298 4.462 12.882 4.736 13.441C5.011 14 5.75 14 7.261 14L11 14L10.75 17.095C10.548 19.595 10.472 20.531 11.168 20.8C11.865 21.069 12.438 20.325 13.969 18.34L18.164 12.899C19.087 11.702 19.538 11.118 19.264 10.559C18.989 10 18.25 10 16.739 10L13 10Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconZoomIn = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 10A6 6 0 1 1 16 10A6 6 0 1 1 4 10Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14.243 14.243L20 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 7.5L10 12.5M7.5 10L12.5 10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
var iconZoomOut = lazyIcon{raw: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none"><path d="M4 10A6 6 0 1 1 16 10A6 6 0 1 1 4 10Z" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M14.243 14.243L20 20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M7.5 10L12.5 10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`}

var allIcons = []struct {
	name string
	icon *lazyIcon
}{
	{"activity", &iconActivity},
	{"align-left", &iconAlignLeft},
	{"aperture", &iconAperture},
	{"app-window", &iconAppWindow},
	{"archive", &iconArchive},
	{"arrow-left", &iconArrowLeft},
	{"arrow-right", &iconArrowRight},
	{"arrow-up", &iconArrowUp},
	{"circle-arrow-up", &iconArrowUpCircle},
	{"audio-waveform", &iconAudioWaveform},
	{"ban", &iconBan},
	{"chart-bar", &iconBarChart},
	{"bell-ring", &iconBellRing},
	{"blocks", &iconBlocks},
	{"book-open", &iconBookOpen},
	{"bot", &iconBot},
	{"cube", &iconBox},
	{"brain", &iconBrain},
	{"camera", &iconCamera},
	{"check", &iconCheck},
	{"circle-check", &iconCheckCircle2},
	{"chevron-down", &iconChevronDown},
	{"chevron-left", &iconChevronLeft},
	{"chevron-right", &iconChevronRight},
	{"chevron-up", &iconChevronUp},
	{"chevrons-down-up", &iconChevronsDownUp},
	{"chevrons-up-down", &iconChevronsUpDown},
	{"circle-alert", &iconCircleAlert},
	{"circle-check", &iconCircleCheck},
	{"circle-help", &iconCircleHelp},
	{"circle-pause", &iconCirclePause},
	{"circle-slash", &iconCircleSlash},
	{"circle-stop", &iconCircleStop},
	{"clock", &iconClock},
	{"code", &iconCode},
	{"coins", &iconCoins},
	{"columns-2", &iconColumns2},
	{"command", &iconCommand},
	{"sun-moon", &iconContrast},
	{"copy", &iconCopy},
	{"corner-down-right", &iconCornerDownRight},
	{"corner-left-up", &iconCornerLeftUp},
	{"cpu", &iconCpu},
	{"database", &iconDatabase},
	{"download", &iconDownload},
	{"more-horizontal", &iconEllipsis},
	{"external-link", &iconExternalLink},
	{"eye", &iconEye},
	{"file", &iconFile},
	{"file-diff", &iconFileDiff},
	{"file-text", &iconFileText},
	{"flame", &iconFlame},
	{"flask", &iconFlask},
	{"flask", &iconFlaskConical},
	{"folder", &iconFolder},
	{"folders", &iconFolderGit2},
	{"kanban", &iconFolderKanban},
	{"folder-open", &iconFolderOpen},
	{"folder-plus", &iconFolderPlus},
	{"list-tree", &iconFolderTree},
	{"gauge", &iconGauge},
	{"git-branch", &iconGitBranch},
	{"git-compare", &iconGitCompare},
	{"git-fork", &iconGitFork},
	{"git-pull-request", &iconGitPullRequest},
	{"globe", &iconGlobe},
	{"hammer", &iconHammer},
	{"hard-drive", &iconHardDrive},
	{"history", &iconHistory},
	{"hourglass", &iconHourglass},
	{"hurricane", &iconHurricane},
	{"image", &iconImage},
	{"image-off", &iconImageOff},
	{"inbox", &iconInbox},
	{"info", &iconInfo},
	{"key-round", &iconKeyRound},
	{"keyboard", &iconKeyboard},
	{"layers", &iconLayers},
	{"lightbulb", &iconLightbulb},
	{"link-2", &iconLink2},
	{"list-checks", &iconListChecks},
	{"filter", &iconListFilter},
	{"list-todo", &iconListTodo},
	{"loader", &iconLoader},
	{"loader-circle", &iconLoaderCircle},
	{"locate-fixed", &iconLocateFixed},
	{"lock", &iconLock},
	{"maximize", &iconMaximize2},
	{"message-square", &iconMessageSquare},
	{"shrink", &iconMinimize2},
	{"monitor", &iconMonitor},
	{"moon", &iconMoon},
	{"mouse-pointer-click", &iconMousePointerClick},
	{"orbit", &iconOrbit},
	{"palette", &iconPalette},
	{"panel-bottom", &iconPanelBottom},
	{"sidebar", &iconPanelLeft},
	{"panel-left-close", &iconPanelLeftClose},
	{"panel-right", &iconPanelRight},
	{"panel-right-open", &iconPanelRightOpen},
	{"panels-top-left", &iconPanelsTopLeft},
	{"paperclip", &iconPaperclip},
	{"pencil-line", &iconPenLine},
	{"pencil", &iconPencil},
	{"pencil-line", &iconPencilLine},
	{"pin", &iconPin},
	{"play", &iconPlay},
	{"plug", &iconPlug},
	{"plus", &iconPlus},
	{"power", &iconPower},
	{"puzzle", &iconPuzzle},
	{"radar", &iconRadar},
	{"rotate-cw", &iconRefreshCw},
	{"rocket", &iconRocket},
	{"rotate-ccw", &iconRotateCcw},
	{"rotate-cw", &iconRotateCw},
	{"save", &iconSave},
	{"scroll", &iconScrollText},
	{"search", &iconSearch},
	{"send-horizontal", &iconSendHorizontal},
	{"settings", &iconSettings},
	{"shield-alert", &iconShieldAlert},
	{"shield-check", &iconShieldCheck},
	{"shield-off", &iconShieldOff},
	{"shuffle", &iconShuffle},
	{"skip-forward", &iconSkipForward},
	{"circle-slash", &iconSlash},
	{"sliders", &iconSliders},
	{"sliders", &iconSlidersHorizontal},
	{"sparkle", &iconSparkle},
	{"sparkles", &iconSparkles},
	{"square", &iconSquare},
	{"square-pen", &iconSquarePen},
	{"square-terminal", &iconSquareTerminal},
	{"star", &iconStar},
	{"sun", &iconSun},
	{"terminal", &iconTerminal},
	{"trash", &iconTrash2},
	{"triangle-alert", &iconTriangleAlert},
	{"undo-2", &iconUndo2},
	{"lock-open", &iconUnlock},
	{"upload", &iconUpload},
	{"user-check", &iconUserCheck},
	{"user-x", &iconUserX},
	{"users", &iconUsers},
	{"wand", &iconWandSparkles},
	{"webhook", &iconWebhook},
	{"wifi", &iconWifi},
	{"wifi-off", &iconWifiOff},
	{"wrench", &iconWrench},
	{"x", &iconX},
	{"zap", &iconZap},
	{"zoom-in", &iconZoomIn},
	{"zoom-out", &iconZoomOut},
}

// Activity returns the Kubai Line "activity" icon.
func Activity() *ui.SVG { return iconActivity.get() }

// AlignLeft returns the Kubai Line "align-left" icon.
func AlignLeft() *ui.SVG { return iconAlignLeft.get() }

// Aperture returns the Kubai Line "aperture" icon.
func Aperture() *ui.SVG { return iconAperture.get() }

// AppWindow returns the Kubai Line "app-window" icon.
func AppWindow() *ui.SVG { return iconAppWindow.get() }

// Archive returns the Kubai Line "archive" icon.
func Archive() *ui.SVG { return iconArchive.get() }

// ArrowLeft returns the Kubai Line "arrow-left" icon.
func ArrowLeft() *ui.SVG { return iconArrowLeft.get() }

// ArrowRight returns the Kubai Line "arrow-right" icon.
func ArrowRight() *ui.SVG { return iconArrowRight.get() }

// ArrowUp returns the Kubai Line "arrow-up" icon.
func ArrowUp() *ui.SVG { return iconArrowUp.get() }

// ArrowUpCircle returns the Kubai Line "circle-arrow-up" icon.
func ArrowUpCircle() *ui.SVG { return iconArrowUpCircle.get() }

// AudioWaveform returns the Kubai Line "audio-waveform" icon.
func AudioWaveform() *ui.SVG { return iconAudioWaveform.get() }

// Ban returns the Kubai Line "ban" icon.
func Ban() *ui.SVG { return iconBan.get() }

// BarChart returns the Kubai Line "chart-bar" icon.
func BarChart() *ui.SVG { return iconBarChart.get() }

// BellRing returns the Kubai Line "bell-ring" icon.
func BellRing() *ui.SVG { return iconBellRing.get() }

// Blocks returns the Kubai Line "blocks" icon.
func Blocks() *ui.SVG { return iconBlocks.get() }

// BookOpen returns the Kubai Line "book-open" icon.
func BookOpen() *ui.SVG { return iconBookOpen.get() }

// Bot returns the Kubai Line "bot" icon.
func Bot() *ui.SVG { return iconBot.get() }

// Box returns the Kubai Line "cube" icon.
func Box() *ui.SVG { return iconBox.get() }

// Brain returns the Kubai Line "brain" icon.
func Brain() *ui.SVG { return iconBrain.get() }

// Camera returns the Kubai Line "camera" icon.
func Camera() *ui.SVG { return iconCamera.get() }

// Check returns the Kubai Line "check" icon.
func Check() *ui.SVG { return iconCheck.get() }

// CheckCircle2 returns the Kubai Line "circle-check" icon.
func CheckCircle2() *ui.SVG { return iconCheckCircle2.get() }

// ChevronDown returns the Kubai Line "chevron-down" icon.
func ChevronDown() *ui.SVG { return iconChevronDown.get() }

// ChevronLeft returns the Kubai Line "chevron-left" icon.
func ChevronLeft() *ui.SVG { return iconChevronLeft.get() }

// ChevronRight returns the Kubai Line "chevron-right" icon.
func ChevronRight() *ui.SVG { return iconChevronRight.get() }

// ChevronUp returns the Kubai Line "chevron-up" icon.
func ChevronUp() *ui.SVG { return iconChevronUp.get() }

// ChevronsDownUp returns the Kubai Line "chevrons-down-up" icon.
func ChevronsDownUp() *ui.SVG { return iconChevronsDownUp.get() }

// ChevronsUpDown returns the Kubai Line "chevrons-up-down" icon.
func ChevronsUpDown() *ui.SVG { return iconChevronsUpDown.get() }

// CircleAlert returns the Kubai Line "circle-alert" icon.
func CircleAlert() *ui.SVG { return iconCircleAlert.get() }

// CircleCheck returns the Kubai Line "circle-check" icon.
func CircleCheck() *ui.SVG { return iconCircleCheck.get() }

// CircleHelp returns the Kubai Line "circle-help" icon.
func CircleHelp() *ui.SVG { return iconCircleHelp.get() }

// CirclePause returns the Kubai Line "circle-pause" icon.
func CirclePause() *ui.SVG { return iconCirclePause.get() }

// CircleSlash returns the Kubai Line "circle-slash" icon.
func CircleSlash() *ui.SVG { return iconCircleSlash.get() }

// CircleStop returns the Kubai Line "circle-stop" icon.
func CircleStop() *ui.SVG { return iconCircleStop.get() }

// Clock returns the Kubai Line "clock" icon.
func Clock() *ui.SVG { return iconClock.get() }

// Code returns the Kubai Line "code" icon.
func Code() *ui.SVG { return iconCode.get() }

// Coins returns the Kubai Line "coins" icon.
func Coins() *ui.SVG { return iconCoins.get() }

// Columns2 returns the Kubai Line "columns-2" icon.
func Columns2() *ui.SVG { return iconColumns2.get() }

// Command returns the Kubai Line "command" icon.
func Command() *ui.SVG { return iconCommand.get() }

// Contrast returns the Kubai Line "sun-moon" icon.
func Contrast() *ui.SVG { return iconContrast.get() }

// Copy returns the Kubai Line "copy" icon.
func Copy() *ui.SVG { return iconCopy.get() }

// CornerDownRight returns the Kubai Line "corner-down-right" icon.
func CornerDownRight() *ui.SVG { return iconCornerDownRight.get() }

// CornerLeftUp returns the Kubai Line "corner-left-up" icon.
func CornerLeftUp() *ui.SVG { return iconCornerLeftUp.get() }

// Cpu returns the Kubai Line "cpu" icon.
func Cpu() *ui.SVG { return iconCpu.get() }

// Database returns the Kubai Line "database" icon.
func Database() *ui.SVG { return iconDatabase.get() }

// Download returns the Kubai Line "download" icon.
func Download() *ui.SVG { return iconDownload.get() }

// Ellipsis returns the Kubai Line "more-horizontal" icon.
func Ellipsis() *ui.SVG { return iconEllipsis.get() }

// ExternalLink returns the Kubai Line "external-link" icon.
func ExternalLink() *ui.SVG { return iconExternalLink.get() }

// Eye returns the Kubai Line "eye" icon.
func Eye() *ui.SVG { return iconEye.get() }

// File returns the Kubai Line "file" icon.
func File() *ui.SVG { return iconFile.get() }

// FileDiff returns the Kubai Line "file-diff" icon.
func FileDiff() *ui.SVG { return iconFileDiff.get() }

// FileText returns the Kubai Line "file-text" icon.
func FileText() *ui.SVG { return iconFileText.get() }

// Flame returns the Kubai Line "flame" icon.
func Flame() *ui.SVG { return iconFlame.get() }

// Flask returns the Kubai Line "flask" icon.
func Flask() *ui.SVG { return iconFlask.get() }

// FlaskConical returns the Kubai Line "flask" icon.
func FlaskConical() *ui.SVG { return iconFlaskConical.get() }

// Folder returns the Kubai Line "folder" icon.
func Folder() *ui.SVG { return iconFolder.get() }

// FolderGit2 returns the Kubai Line "folders" icon.
func FolderGit2() *ui.SVG { return iconFolderGit2.get() }

// FolderKanban returns the Kubai Line "kanban" icon.
func FolderKanban() *ui.SVG { return iconFolderKanban.get() }

// FolderOpen returns the Kubai Line "folder-open" icon.
func FolderOpen() *ui.SVG { return iconFolderOpen.get() }

// FolderPlus returns the Kubai Line "folder-plus" icon.
func FolderPlus() *ui.SVG { return iconFolderPlus.get() }

// FolderTree returns the Kubai Line "list-tree" icon.
func FolderTree() *ui.SVG { return iconFolderTree.get() }

// Gauge returns the Kubai Line "gauge" icon.
func Gauge() *ui.SVG { return iconGauge.get() }

// GitBranch returns the Kubai Line "git-branch" icon.
func GitBranch() *ui.SVG { return iconGitBranch.get() }

// GitCompare returns the Kubai Line "git-compare" icon.
func GitCompare() *ui.SVG { return iconGitCompare.get() }

// GitFork returns the Kubai Line "git-fork" icon.
func GitFork() *ui.SVG { return iconGitFork.get() }

// GitPullRequest returns the Kubai Line "git-pull-request" icon.
func GitPullRequest() *ui.SVG { return iconGitPullRequest.get() }

// Globe returns the Kubai Line "globe" icon.
func Globe() *ui.SVG { return iconGlobe.get() }

// Hammer returns the Kubai Line "hammer" icon.
func Hammer() *ui.SVG { return iconHammer.get() }

// HardDrive returns the Kubai Line "hard-drive" icon.
func HardDrive() *ui.SVG { return iconHardDrive.get() }

// History returns the Kubai Line "history" icon.
func History() *ui.SVG { return iconHistory.get() }

// Hourglass returns the Kubai Line "hourglass" icon.
func Hourglass() *ui.SVG { return iconHourglass.get() }

// Hurricane returns the Kubai Line "hurricane" icon.
func Hurricane() *ui.SVG { return iconHurricane.get() }

// Image returns the Kubai Line "image" icon.
func Image() *ui.SVG { return iconImage.get() }

// ImageOff returns the Kubai Line "image-off" icon.
func ImageOff() *ui.SVG { return iconImageOff.get() }

// Inbox returns the Kubai Line "inbox" icon.
func Inbox() *ui.SVG { return iconInbox.get() }

// Info returns the Kubai Line "info" icon.
func Info() *ui.SVG { return iconInfo.get() }

// KeyRound returns the Kubai Line "key-round" icon.
func KeyRound() *ui.SVG { return iconKeyRound.get() }

// Keyboard returns the Kubai Line "keyboard" icon.
func Keyboard() *ui.SVG { return iconKeyboard.get() }

// Layers returns the Kubai Line "layers" icon.
func Layers() *ui.SVG { return iconLayers.get() }

// Lightbulb returns the Kubai Line "lightbulb" icon.
func Lightbulb() *ui.SVG { return iconLightbulb.get() }

// Link2 returns the Kubai Line "link-2" icon.
func Link2() *ui.SVG { return iconLink2.get() }

// ListChecks returns the Kubai Line "list-checks" icon.
func ListChecks() *ui.SVG { return iconListChecks.get() }

// ListFilter returns the Kubai Line "filter" icon.
func ListFilter() *ui.SVG { return iconListFilter.get() }

// ListTodo returns the Kubai Line "list-todo" icon.
func ListTodo() *ui.SVG { return iconListTodo.get() }

// Loader returns the Kubai Line "loader" icon.
func Loader() *ui.SVG { return iconLoader.get() }

// LoaderCircle returns the Kubai Line "loader-circle" icon.
func LoaderCircle() *ui.SVG { return iconLoaderCircle.get() }

// LocateFixed returns the Kubai Line "locate-fixed" icon.
func LocateFixed() *ui.SVG { return iconLocateFixed.get() }

// Lock returns the Kubai Line "lock" icon.
func Lock() *ui.SVG { return iconLock.get() }

// Maximize2 returns the Kubai Line "maximize" icon.
func Maximize2() *ui.SVG { return iconMaximize2.get() }

// MessageSquare returns the Kubai Line "message-square" icon.
func MessageSquare() *ui.SVG { return iconMessageSquare.get() }

// Minimize2 returns the Kubai Line "shrink" icon.
func Minimize2() *ui.SVG { return iconMinimize2.get() }

// Monitor returns the Kubai Line "monitor" icon.
func Monitor() *ui.SVG { return iconMonitor.get() }

// Moon returns the Kubai Line "moon" icon.
func Moon() *ui.SVG { return iconMoon.get() }

// MousePointerClick returns the Kubai Line "mouse-pointer-click" icon.
func MousePointerClick() *ui.SVG { return iconMousePointerClick.get() }

// Orbit returns the Kubai Line "orbit" icon.
func Orbit() *ui.SVG { return iconOrbit.get() }

// Palette returns the Kubai Line "palette" icon.
func Palette() *ui.SVG { return iconPalette.get() }

// PanelBottom returns the Kubai Line "panel-bottom" icon.
func PanelBottom() *ui.SVG { return iconPanelBottom.get() }

// PanelLeft returns the Kubai Line "sidebar" icon.
func PanelLeft() *ui.SVG { return iconPanelLeft.get() }

// PanelLeftClose returns the Kubai Line "panel-left-close" icon.
func PanelLeftClose() *ui.SVG { return iconPanelLeftClose.get() }

// PanelRight returns the Kubai Line "panel-right" icon.
func PanelRight() *ui.SVG { return iconPanelRight.get() }

// PanelRightOpen returns the Kubai Line "panel-right-open" icon.
func PanelRightOpen() *ui.SVG { return iconPanelRightOpen.get() }

// PanelsTopLeft returns the Kubai Line "panels-top-left" icon.
func PanelsTopLeft() *ui.SVG { return iconPanelsTopLeft.get() }

// Paperclip returns the Kubai Line "paperclip" icon.
func Paperclip() *ui.SVG { return iconPaperclip.get() }

// PenLine returns the Kubai Line "pencil-line" icon.
func PenLine() *ui.SVG { return iconPenLine.get() }

// Pencil returns the Kubai Line "pencil" icon.
func Pencil() *ui.SVG { return iconPencil.get() }

// PencilLine returns the Kubai Line "pencil-line" icon.
func PencilLine() *ui.SVG { return iconPencilLine.get() }

// Pin returns the Kubai Line "pin" icon.
func Pin() *ui.SVG { return iconPin.get() }

// Play returns the Kubai Line "play" icon.
func Play() *ui.SVG { return iconPlay.get() }

// Plug returns the Kubai Line "plug" icon.
func Plug() *ui.SVG { return iconPlug.get() }

// Plus returns the Kubai Line "plus" icon.
func Plus() *ui.SVG { return iconPlus.get() }

// Power returns the Kubai Line "power" icon.
func Power() *ui.SVG { return iconPower.get() }

// Puzzle returns the Kubai Line "puzzle" icon.
func Puzzle() *ui.SVG { return iconPuzzle.get() }

// Radar returns the Kubai Line "radar" icon.
func Radar() *ui.SVG { return iconRadar.get() }

// RefreshCw returns the Kubai Line "rotate-cw" icon.
func RefreshCw() *ui.SVG { return iconRefreshCw.get() }

// Rocket returns the Kubai Line "rocket" icon.
func Rocket() *ui.SVG { return iconRocket.get() }

// RotateCcw returns the Kubai Line "rotate-ccw" icon.
func RotateCcw() *ui.SVG { return iconRotateCcw.get() }

// RotateCw returns the Kubai Line "rotate-cw" icon.
func RotateCw() *ui.SVG { return iconRotateCw.get() }

// Save returns the Kubai Line "save" icon.
func Save() *ui.SVG { return iconSave.get() }

// ScrollText returns the Kubai Line "scroll" icon.
func ScrollText() *ui.SVG { return iconScrollText.get() }

// Search returns the Kubai Line "search" icon.
func Search() *ui.SVG { return iconSearch.get() }

// SendHorizontal returns the Kubai Line "send-horizontal" icon.
func SendHorizontal() *ui.SVG { return iconSendHorizontal.get() }

// Settings returns the Kubai Line "settings" icon.
func Settings() *ui.SVG { return iconSettings.get() }

// ShieldAlert returns the Kubai Line "shield-alert" icon.
func ShieldAlert() *ui.SVG { return iconShieldAlert.get() }

// ShieldCheck returns the Kubai Line "shield-check" icon.
func ShieldCheck() *ui.SVG { return iconShieldCheck.get() }

// ShieldOff returns the Kubai Line "shield-off" icon.
func ShieldOff() *ui.SVG { return iconShieldOff.get() }

// Shuffle returns the Kubai Line "shuffle" icon.
func Shuffle() *ui.SVG { return iconShuffle.get() }

// SkipForward returns the Kubai Line "skip-forward" icon.
func SkipForward() *ui.SVG { return iconSkipForward.get() }

// Slash returns the Kubai Line "circle-slash" icon.
func Slash() *ui.SVG { return iconSlash.get() }

// Sliders returns the Kubai Line "sliders" icon.
func Sliders() *ui.SVG { return iconSliders.get() }

// SlidersHorizontal returns the Kubai Line "sliders" icon.
func SlidersHorizontal() *ui.SVG { return iconSlidersHorizontal.get() }

// Sparkle returns the Kubai Line "sparkle" icon.
func Sparkle() *ui.SVG { return iconSparkle.get() }

// Sparkles returns the Kubai Line "sparkles" icon.
func Sparkles() *ui.SVG { return iconSparkles.get() }

// Square returns the Kubai Line "square" icon.
func Square() *ui.SVG { return iconSquare.get() }

// SquarePen returns the Kubai Line "square-pen" icon.
func SquarePen() *ui.SVG { return iconSquarePen.get() }

// SquareTerminal returns the Kubai Line "square-terminal" icon.
func SquareTerminal() *ui.SVG { return iconSquareTerminal.get() }

// Star returns the Kubai Line "star" icon.
func Star() *ui.SVG { return iconStar.get() }

// Sun returns the Kubai Line "sun" icon.
func Sun() *ui.SVG { return iconSun.get() }

// Terminal returns the Kubai Line "terminal" icon.
func Terminal() *ui.SVG { return iconTerminal.get() }

// Trash2 returns the Kubai Line "trash" icon.
func Trash2() *ui.SVG { return iconTrash2.get() }

// TriangleAlert returns the Kubai Line "triangle-alert" icon.
func TriangleAlert() *ui.SVG { return iconTriangleAlert.get() }

// Undo2 returns the Kubai Line "undo-2" icon.
func Undo2() *ui.SVG { return iconUndo2.get() }

// Unlock returns the Kubai Line "lock-open" icon.
func Unlock() *ui.SVG { return iconUnlock.get() }

// Upload returns the Kubai Line "upload" icon.
func Upload() *ui.SVG { return iconUpload.get() }

// UserCheck returns the Kubai Line "user-check" icon.
func UserCheck() *ui.SVG { return iconUserCheck.get() }

// UserX returns the Kubai Line "user-x" icon.
func UserX() *ui.SVG { return iconUserX.get() }

// Users returns the Kubai Line "users" icon.
func Users() *ui.SVG { return iconUsers.get() }

// WandSparkles returns the Kubai Line "wand" icon.
func WandSparkles() *ui.SVG { return iconWandSparkles.get() }

// Webhook returns the Kubai Line "webhook" icon.
func Webhook() *ui.SVG { return iconWebhook.get() }

// Wifi returns the Kubai Line "wifi" icon.
func Wifi() *ui.SVG { return iconWifi.get() }

// WifiOff returns the Kubai Line "wifi-off" icon.
func WifiOff() *ui.SVG { return iconWifiOff.get() }

// Wrench returns the Kubai Line "wrench" icon.
func Wrench() *ui.SVG { return iconWrench.get() }

// X returns the Kubai Line "x" icon.
func X() *ui.SVG { return iconX.get() }

// Zap returns the Kubai Line "zap" icon.
func Zap() *ui.SVG { return iconZap.get() }

// ZoomIn returns the Kubai Line "zoom-in" icon.
func ZoomIn() *ui.SVG { return iconZoomIn.get() }

// ZoomOut returns the Kubai Line "zoom-out" icon.
func ZoomOut() *ui.SVG { return iconZoomOut.get() }
