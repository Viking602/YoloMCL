package nativeui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestLoadedWallpaperAppearsWithoutChangingTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallpaper.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 8, 8)))
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("create wallpaper: encode %v, close %v", err, closeErr)
	}
	t.Cleanup(func() { evictWallpaperCache(path) })

	a := &App{ctx: t.Context(), win: new(mygo.Window), events: make(chan func(), 1)}
	a.settings.Wallpaper = path
	tt := ui.NewTester(func(c *ui.Context) { a.applyTheme(c) }, 100, 100)
	tt.Frame()
	select {
	case apply := <-a.events:
		apply()
	case <-time.After(5 * time.Second):
		t.Fatal("wallpaper load did not complete")
	}
	tt.Frame()
	if !a.framePalette.hasWallpaper() {
		t.Fatal("the next frame still uses the empty wallpaper")
	}
}
