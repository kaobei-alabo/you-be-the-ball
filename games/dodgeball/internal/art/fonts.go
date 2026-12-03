package art

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The fonts are the app's (shell/ui) [spec Q18]: Art.Font is ui.Font and
// Art.FontSmall is ui.FontSmall.

// FontTitleScale is the integer factor titles are drawn at [spec 16.1]. At
// 768×432 the 12 px font is small for titles; drawn at exactly 2× (24 px)
// every design pixel of the pixel font becomes a crisp 2×2 block, whereas a
// non-integer size would blur or distort the glyphs.
const FontTitleScale = 2

// TitleFace returns the face for big titles: f at FontTitleScale× its size,
// e.g. TitleFace(a.Font) is the 12 px font at a crisp 24 px. Draw it at
// integer positions to keep it sharp.
func TitleFace(f text.Face) text.Face { return ScaledFace(f, FontTitleScale) }

// ScaledFace returns a copy of f at k× its size (k < 1 is treated as 1); see
// ui.Scaled.
func ScaledFace(f text.Face, k int) text.Face { return ui.Scaled(f, k) }
