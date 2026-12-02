// Package ui is what every screen of the app draws with [spec Q18]: the
// pixel fonts (with Chinese), the palette, text, panels, lists and text
// fields, and the keys every game shares [spec Q19]. The app's own screens
// use it; a game's screen may too, so that it looks like the rest of the app
// and needs no font of its own. Nothing here is required.
package ui

import (
	"bytes"
	"embed"
	"log"
	"sync"

	"github.com/hajimehoshi/bitmapfont/v3"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// The screen every screen of the app draws to, in pixels; the window scales
// it.
const (
	ScreenW = 768
	ScreenH = 432
)

// Fonts holds the embedded pixel fonts: Fusion Pixel, Traditional Chinese,
// SIL OFL 1.1 (fonts/OFL.txt; the fonts it derives from in fonts/LICENSES).
//
//go:embed fonts
var Fonts embed.FS

// Font files and the size each is designed for: pixel fonts stay crisp only
// at that size or whole multiples of it.
const (
	FontFile      = "fonts/fusion-pixel-12px-proportional-zh_hant.ttf"
	FontSize      = 12
	FontSmallFile = "fonts/fusion-pixel-8px-proportional-zh_hant.ttf"
	FontSmallSize = 8
)

var (
	fontsOnce   sync.Once
	font, small text.Face
)

// Font is the 12 px font: text, menus, headings (scaled; see Scaled).
func Font() text.Face {
	fontsOnce.Do(loadFonts)
	return font
}

// FontSmall is the 8 px font: names under portraits, tags.
func FontSmall() text.Face {
	fontsOnce.Do(loadFonts)
	return small
}

// Title is Font at twice its size, for headings: every design pixel becomes
// a crisp 2×2 block.
func Title() text.Face { return Scaled(Font(), 2) }

// loadFonts parses the embedded fonts. A font that cannot be read falls back
// (8 px to 12 px, 12 px to Ebitengine's bitmap font), so text still shows.
func loadFonts() {
	font = parse(FontFile, FontSize)
	if font == nil {
		font = text.NewGoXFace(bitmapfont.Face)
	}
	small = parse(FontSmallFile, FontSmallSize)
	if small == nil {
		small = font
	}
}

func parse(file string, size int) text.Face {
	raw, err := Fonts.ReadFile(file)
	if err != nil {
		log.Printf("ui: %s: %v", file, err)
		return nil
	}
	src, err := text.NewGoTextFaceSource(bytes.NewReader(raw))
	if err != nil {
		log.Printf("ui: %s: %v", file, err)
		return nil
	}
	return &text.GoTextFace{Source: src, Size: float64(size)}
}

// Scaled is f at k times its size (k below 1 counts as 1). Only the
// embedded fonts can be scaled; another face is returned as it is.
func Scaled(f text.Face, k int) text.Face {
	g, ok := f.(*text.GoTextFace)
	if !ok || g == nil {
		return f
	}
	s := *g
	s.Size = g.Size * float64(max(k, 1))
	return &s
}
