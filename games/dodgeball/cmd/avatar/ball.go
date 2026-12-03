package main

import (
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// ballOf paints the character curled up into a dodgeball [spec 17.1]: back
// (shirt) as the round shell, hugged knees (pants) in front, the head tucked
// on top with eyes squeezed shut. Hair, skin, shirt and pants colours keep
// the person recognisable at dodgeball size. The renderer spins it in flight.
func ballOf(a avatar.Avatar) *image.RGBA {
	const c = float64(sheet.BallW) / 2 // centre of the 20×20 frame
	p := avatar.NewPainter(sheet.BallW, sheet.BallH)
	p.Add(avatar.Ellipse(c, c, 9, 9), a.Top, avatar.Opt{Group: 1, Shade: 2})
	p.Add(avatar.Ellipse(c+3.5, c+4, 3.5, 3), a.Pants, avatar.Opt{Group: 2, Shadow: 1})
	p.Add(avatar.Capsule(avatar.V(c-1, c+5.5), avatar.V(c+5.5, c+6.5), 1.2), a.Skin, avatar.Opt{Group: 3})
	p.Add(avatar.Ellipse(c-2.5, c-3, 4.5, 4), a.Hair, avatar.Opt{Group: 4, Shadow: 1})
	p.Add(avatar.Ellipse(c-2, c-1, 3, 2), a.Skin, avatar.Opt{Group: 4, NoLine: true})
	cv := p.Canvas()
	shut := avatar.InkOf(a.Hair, avatar.ToneLine)
	for _, x := range []int{6, 9} { // two squeezed-shut eyes
		cv.Put(x, 9, shut)
	}
	return cv.Outlined().Image()
}
