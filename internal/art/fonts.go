package art

import (
	"bytes"
	"fmt"
	"io/fs"
	"log"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// FontSmallFile is the embedded 8 px CJK pixel font (Fusion Pixel 8px,
// proportional, Traditional Chinese, SIL OFL 1.1; see CREDITS.md) used for
// roster names and tags [spec 15.1]. Its glyphs are designed for 8 px.
const (
	FontSmallFile = "fonts/fusion-pixel-8px-proportional-zh_hant.ttf"
	FontSmallSize = 8
)

// fontSpec is one embedded pixel font and the only size it is drawn at:
// pixel fonts stay crisp only at their design size (or integer multiples).
type fontSpec struct {
	file string
	size int
}

var (
	fontLarge = fontSpec{FontFile, FontSize}
	fontSmall = fontSpec{FontSmallFile, FontSmallSize}
)

// loadFonts returns Art.Font (12 px) and Art.FontSmall (8 px). If the 8 px
// font is missing or unreadable the small face falls back to the large one,
// so text still renders (just bigger).
func loadFonts(fsys fs.FS) (large, small text.Face) {
	large = loadFont(fsys)
	raw, err := fs.ReadFile(fsys, fontSmall.file)
	if err != nil {
		log.Printf("art: %s missing, FontSmall falls back to Font: %v", fontSmall.file, err)
		return large, large
	}
	face, err := parseFace(raw, fontSmall.size)
	if err != nil {
		log.Printf("art: FontSmall falls back to Font: %v", err)
		return large, large
	}
	return large, face
}

// parseFace parses a TTF into a face at size px.
func parseFace(raw []byte, size int) (*text.GoTextFace, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("parse font: %w", err)
	}
	return &text.GoTextFace{Source: src, Size: float64(size)}, nil
}
