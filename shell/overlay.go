package shell

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Overlay is where the app draws its own pictures over a larger screen.
// They are laid out for ui.ScreenW x ui.ScreenH, so on a screen k times as
// large they are drawn on a layer of that size and put on the screen k x k
// per pixel, as crisp as the window's own scaling. The zero value is ready;
// the layer is made the first time it is needed and kept.
type Overlay struct{ layer *ebiten.Image }

// Begin is the image to draw the app's pictures on: dst itself when dst is
// no larger than the app's screen (so the app draws on it exactly as it
// always has), else the cleared layer. Call End(dst) once they are drawn.
func (o *Overlay) Begin(dst *ebiten.Image) *ebiten.Image {
	if scaleOf(dst) <= 1 {
		return dst
	}
	if o.layer == nil {
		o.layer = ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	}
	o.layer.Clear()
	return o.layer
}

// End puts what was drawn since Begin(dst) on dst; it does nothing when
// Begin handed out dst itself.
func (o *Overlay) End(dst *ebiten.Image) {
	k := scaleOf(dst)
	if k <= 1 || o.layer == nil {
		return
	}
	dst.DrawImage(o.layer, scaled(k, dst.Bounds().Min))
}

// scaleOf is how many times the app's screen fits into dst each way.
func scaleOf(dst *ebiten.Image) int {
	b := dst.Bounds()
	return min(b.Dx()/ui.ScreenW, b.Dy()/ui.ScreenH)
}

// scaled draws a 1x picture k times larger at at: each pixel becomes k x k
// of the same colour (FilterNearest), so text and panel edges stay sharp.
func scaled(k int, at image.Point) *ebiten.DrawImageOptions {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(float64(k), float64(k))
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	return op
}
