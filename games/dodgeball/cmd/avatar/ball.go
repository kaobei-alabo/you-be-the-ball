package main

import (
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// Ball paints the character curled up into a dodgeball [spec 17.1]: back
// (shirt) as the round shell, hugged knees (pants) in front, the head tucked
// on top with eyes squeezed shut. Hair, skin, shirt and pants colours keep
// the person recognisable at dodgeball size. The renderer spins it in flight.
func (a Avatar) Ball() *image.RGBA {
	const c = float64(sheet.BallW) / 2 // centre of the 20×20 frame
	p := NewPainter(sheet.BallW, sheet.BallH)
	p.Add(ellipseS(c, c, 9, 9), a.Top, Opt{Group: 1, Shade: 2})
	p.Add(ellipseS(c+3.5, c+4, 3.5, 3), a.Pants, Opt{Group: 2, Shadow: 1})
	p.Add(capsuleS(vec{c - 1, c + 5.5}, vec{c + 5.5, c + 6.5}, 1.2), a.Skin, Opt{Group: 3})
	p.Add(ellipseS(c-2.5, c-3, 4.5, 4), a.Hair, Opt{Group: 4, Shadow: 1})
	p.Add(ellipseS(c-2, c-1, 3, 2), a.Skin, Opt{Group: 4, NoLine: true})
	cv := p.Canvas()
	shut := InkOf(a.Hair, ToneLine)
	for _, x := range []int{6, 9} { // two squeezed-shut eyes
		cv.Put(x, 9, shut)
	}
	return cv.Outlined().Image()
}
