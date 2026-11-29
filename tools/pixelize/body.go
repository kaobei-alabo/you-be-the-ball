package main

import (
	"image"
	"image/color"

	"you-be-the-ball-cpn/internal/art/sheet"
)

// Direction indices match art.Facing4 and the sheet package.
const (
	dirDown = iota
	dirUp
	dirLeft
	dirRight
)

var (
	pantsCol  = color.RGBA{0x3b, 0x3f, 0x5c, 0xff}
	shoeCol   = color.RGBA{0x24, 0x20, 0x2c, 0xff}
	tieCol    = color.RGBA{0xb8, 0x28, 0x3a, 0xff}
	collarCol = color.RGBA{0x2c, 0x2a, 0x36, 0xff}
)

// Outfit says how to dress the shared body template.
type Outfit struct {
	Shirt color.RGBA
	Boss  bool // white suit, red tie, black shoes
}

type part struct {
	r image.Rectangle
	c color.RGBA
}

func rc(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

// paint draws every part's 1px outline first, then every fill, so the whole
// body gets one clean silhouette while parts stay separate by fill shade.
func paint(img *image.RGBA, parts []part) {
	for _, p := range parts {
		Fill(img, image.Rect(p.r.Min.X-1, p.r.Min.Y-1, p.r.Max.X+1, p.r.Max.Y+1), inkColor)
	}
	for _, p := range parts {
		Fill(img, p.r, p.c)
	}
}

// pose is a walk-cycle state: leg lift / stride and an upper-body bob.
type pose struct {
	lLift, rLift int // front view: how many px each leg is shortened
	stride       int // side view: front leg +stride px, back leg -stride px
	bob          int // upper body raised by this many px
}

var walkPoses = [sheet.WalkFrames]pose{
	{lLift: 2, stride: 2},
	{bob: 1},
	{rLift: 2, stride: -2},
}

var idlePose = pose{}

// BuildCharacter renders one character's complete set of frames as a sheet.
func BuildCharacter(h *Head, o Outfit) *image.RGBA {
	out := newImg(sheet.CharSheetW, sheet.CharSheetH)
	put := func(r image.Rectangle, im *image.RGBA) { Composite(out, im, r.Min.X, r.Min.Y) }
	for d := 0; d < 4; d++ {
		put(sheet.Idle(d), drawFrame(h, o, d, idlePose, false))
		for i, p := range walkPoses {
			put(sheet.Walk(d, i), drawFrame(h, o, d, p, false))
		}
	}
	put(sheet.Carried(), drawCarried(h, o))
	put(sheet.Ball(), Rotate90CW(drawBall(h, o)))
	put(sheet.Portrait(), BuildPortrait(h, o))
	return out
}

// drawFrame renders one character frame, 24×32, feet on the bottom row.
func drawFrame(h *Head, o Outfit, dir int, p pose, closed bool) *image.RGBA {
	img := newImg(sheet.CharW, sheet.CharH)
	face := h.Front
	if closed {
		face = h.Closed
	}
	switch dir {
	case dirDown, dirUp:
		if dir == dirUp {
			face = h.Back
		}
		drawFrontBody(img, o, p, dir == dirUp)
		Composite(img, face, 5, 0-p.bob)
		if dir == dirUp && h.Look.Hair >= 2 {
			Fill(img, rc(6, 13-p.bob, 12, 6), h.Hair)
			Fill(img, rc(5, 13-p.bob, 1, 6), inkColor)
			Fill(img, rc(18, 13-p.bob, 1, 6), inkColor)
		}
	case dirRight, dirLeft:
		drawSideBody(img, o, p, h)
		Composite(img, h.Right, 5, 0-p.bob)
		if h.Look.Hair >= 2 {
			Fill(img, rc(6, 12-p.bob, 5, 7), h.Hair)
			Fill(img, rc(5, 12-p.bob, 1, 7), inkColor)
			Fill(img, rc(6, 19-p.bob, 5, 1), inkColor)
		}
		if dir == dirLeft {
			img = FlipH(img)
		}
	}
	return img
}

func torsoParts(o Outfit, up bool) []part {
	sh := o.Shirt
	parts := []part{{rc(8, 13, 8, 10), sh}, {rc(8, 21, 8, 2), Shade(sh, 0.82)}}
	if o.Boss && !up {
		parts = append(parts,
			part{rc(11, 13, 2, 3), collarCol}, // dark collar V
			part{rc(11, 16, 2, 5), tieCol},
			part{rc(8, 13, 2, 8), Shade(sh, 0.88)},
			part{rc(14, 13, 2, 8), Shade(sh, 0.88)})
	}
	return parts
}

func drawFrontBody(img *image.RGBA, o Outfit, p pose, up bool) {
	skin := defaultSk
	pants, shoe := pantsCol, shoeCol
	if o.Boss {
		pants = Shade(o.Shirt, 0.9)
	}
	armDy := 0
	if p.lLift > 0 {
		armDy = 1
	} else if p.rLift > 0 {
		armDy = -1
	}
	b := p.bob
	parts := []part{
		{rc(8, 23, 3, 8-p.lLift), pants},
		{rc(13, 23, 3, 8-p.rLift), pants},
		{rc(8, 29-p.lLift, 3, 2), shoe},
		{rc(13, 29-p.rLift, 3, 2), shoe},
	}
	for _, t := range torsoParts(o, up) {
		t.r = t.r.Sub(image.Pt(0, b))
		parts = append(parts, t)
	}
	arm := Shade(o.Shirt, 0.88)
	parts = append(parts,
		part{rc(6, 14+armDy-b, 2, 6), arm}, part{rc(16, 14-armDy-b, 2, 6), arm},
		part{rc(6, 20+armDy-b, 2, 2), skin}, part{rc(16, 20-armDy-b, 2, 2), skin})
	paint(img, parts)
}

func drawSideBody(img *image.RGBA, o Outfit, p pose, h *Head) {
	pants, shoe, skin := pantsCol, shoeCol, defaultSk
	if o.Boss {
		pants = Shade(o.Shirt, 0.9)
	}
	b := p.bob
	backLift, frontLift := 0, 0
	if p.stride == 0 && p.bob > 0 { // passing pose: back leg swings through
		backLift = 2
	}
	fx, bx := 10+p.stride, 10-p.stride
	parts := []part{
		{rc(bx, 23, 3, 8-backLift), Shade(pants, 0.8)},
		{rc(bx, 29-backLift, 4, 2), Shade(shoe, 0.9)},
		{rc(fx, 23, 3, 8-frontLift), pants},
		{rc(fx, 29-frontLift, 4, 2), shoe},
		{rc(9, 13-b, 6, 10), o.Shirt},
		{rc(9, 21-b, 6, 2), Shade(o.Shirt, 0.82)},
	}
	if o.Boss {
		parts = append(parts, part{rc(13, 14-b, 2, 6), tieCol})
	}
	armX := 10 + p.stride/2*-1
	arm := Shade(o.Shirt, 0.88)
	parts = append(parts, part{rc(armX, 14-b, 3, 6), arm}, part{rc(armX, 20-b, 3, 2), skin})
	paint(img, parts)
	_ = h
}

// drawCarried is the limp pose while held in a dog's mouth: eyes shut, legs
// dangling together, arms hanging out.
func drawCarried(h *Head, o Outfit) *image.RGBA {
	img := newImg(sheet.CharW, sheet.CharH)
	pants, shoe := pantsCol, shoeCol
	if o.Boss {
		pants = Shade(o.Shirt, 0.9)
	}
	arm := Shade(o.Shirt, 0.88)
	parts := []part{
		{rc(9, 23, 3, 7), pants}, {rc(12, 23, 3, 7), pants},
		{rc(9, 28, 3, 2), shoe}, {rc(12, 28, 3, 2), shoe},
		{rc(5, 14, 2, 8), arm}, {rc(17, 14, 2, 8), arm},
		{rc(5, 21, 2, 2), defaultSk}, {rc(17, 21, 2, 2), defaultSk},
	}
	parts = append(parts, torsoParts(o, false)...)
	paint(img, parts)
	Composite(img, h.Closed, 5, 0)
	return img
}

// drawBall is the upright "arms-up" pose that gets rotated into the ball
// pose; rotating clockwise points the head right.
func drawBall(h *Head, o Outfit) *image.RGBA {
	img := newImg(sheet.CharW, sheet.CharH)
	arm := Shade(o.Shirt, 0.88)
	pants, shoe := pantsCol, shoeCol
	if o.Boss {
		pants = Shade(o.Shirt, 0.9)
	}
	parts := []part{
		{rc(9, 23, 3, 8), pants}, {rc(12, 23, 3, 8), pants},
		{rc(9, 29, 3, 2), shoe}, {rc(12, 29, 3, 2), shoe},
	}
	parts = append(parts, torsoParts(o, false)...)
	parts = append(parts,
		part{rc(6, 14, 2, 7), arm}, part{rc(16, 14, 2, 7), arm},
		part{rc(6, 20, 2, 2), defaultSk}, part{rc(16, 20, 2, 2), defaultSk})
	paint(img, parts)
	Composite(img, h.Front, 5, 0)
	return img
}

// BuildPortrait is the 16×16 roster head: the front head plus a shoulder
// strip in the shirt colour, so crown/collar overlays have somewhere to sit.
func BuildPortrait(h *Head, o Outfit) *image.RGBA {
	img := newImg(sheet.PortraitW, sheet.PortraitH)
	Fill(img, rc(3, 14, 10, 2), inkColor)
	Fill(img, rc(4, 14, 8, 2), o.Shirt)
	Composite(img, h.Front, 1, 0)
	return img
}
