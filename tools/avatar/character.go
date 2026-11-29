package main

import (
	"fmt"
	"image"

	"you-be-the-ball-cpn/internal/art/sheet"
	"you-be-the-ball-cpn/internal/roster"
)

// Avatar is one character's resolved parts.
type Avatar struct {
	Hair    HairStyle
	HairCol Ramp
	Skin    Ramp
	Glasses string
	Beard   string
	Outfit  Outfit
}

// AvatarFor resolves a roster entry's look into parts. It errors (naming
// the character) if a trait has no part, so a vocabulary added to the
// roster without art fails loudly.
func AvatarFor(c roster.Character) (Avatar, error) {
	l := c.Look
	if _, ok := hairStyles[l.Hair]; !ok {
		return Avatar{}, fmt.Errorf("%s: no hair part %q", c.ID, l.Hair)
	}
	skin, ok := skinRamps[l.Skin]
	if !ok {
		return Avatar{}, fmt.Errorf("%s: no skin tone %q", c.ID, l.Skin)
	}
	if _, ok := glassesFront[l.Glasses]; !ok && l.Glasses != "none" {
		return Avatar{}, fmt.Errorf("%s: no glasses part %q", c.ID, l.Glasses)
	}
	if _, ok := beardFront[l.Beard]; !ok && l.Beard != "none" {
		return Avatar{}, fmt.Errorf("%s: no beard part %q", c.ID, l.Beard)
	}
	if !knownOutfit(l.Outfit) {
		return Avatar{}, fmt.Errorf("%s: no outfit part %q", c.ID, l.Outfit)
	}
	shirt := RampFrom(c.Shirt)
	pants := pantsRamp
	if l.Outfit == "suit" {
		pants = shirt
	}
	return Avatar{
		Hair: hairOf(l.Hair), HairCol: RampFrom(l.HairColor), Skin: skin,
		Glasses: l.Glasses, Beard: l.Beard,
		Outfit: Outfit{Kind: l.Outfit, Shirt: shirt, Skin: skin, Pants: pants},
	}, nil
}

func knownOutfit(k string) bool {
	switch k {
	case "tee", "suit", "blazer", "hoodie", "shirt":
		return true
	}
	return false
}

// drawHead paints the head with its grid origin at (x, y).
func (a Avatar) drawHead(c *Canvas, x, y int, v View, eyes Eyes) {
	drawFace(c, x, y, v, a.Skin, eyes)
	drawBeard(c, x, y, v, a.Beard, a.HairCol, a.Skin)
	drawHair(c, x, y, v, a.Hair, a.HairCol)
	if v == ViewSide && !a.Hair.CoversEar {
		drawEarSide(c, x, y, a.Skin)
	}
	drawGlasses(c, x, y, v, a.Glasses)
}

// Frame renders one 20×28 pose facing down, up or right.
func (a Avatar) Frame(p Pose) *image.RGBA {
	c := NewCanvas(sheet.CharW, sheet.CharH)
	drawBody(c, p, a.Outfit)
	a.drawHead(c, HeadX, p.Bob+p.HeadDY, p.View, p.Eyes)
	return c.Outlined().Image()
}

// Portrait renders the 20×20 roster head with a sliver of shoulders, laid
// out so the shared crown and collar overlays fit every character.
func (a Avatar) Portrait() *image.RGBA {
	const headY = 2
	c := NewCanvas(sheet.PortraitW, sheet.PortraitH)
	drawTorsoFront(c, headY+BodyTop, Pose{View: ViewFront}, a.Outfit)
	a.drawHead(c, HeadX, headY, ViewFront, EyesOpen)
	return c.Outlined().Image()
}

// walkPoses are frames 0, 1, 2 of the cycle (played 0,1,2,1): two contact
// poses around the passing pose.
func walkPoses(v View) [sheet.WalkFrames]Pose {
	if v == ViewSide {
		return [3]Pose{
			{View: v, Bob: 1, Stride: 1},
			{View: v},
			{View: v, Bob: 1, Stride: -1},
		}
	}
	return [3]Pose{
		{View: v, Bob: 1, LiftR: 1, ArmL: 1, ArmR: -1},
		{View: v},
		{View: v, Bob: 1, LiftL: 1, ArmL: -1, ArmR: 1},
	}
}

// dirViews maps sheet direction order (down, up, left, right) to a view and
// whether to mirror it.
var dirViews = [4]struct {
	View View
	Flip bool
}{{ViewFront, false}, {ViewBack, false}, {ViewSide, true}, {ViewSide, false}}

// Sheet renders the full character sheet in the internal/art/sheet layout.
func (a Avatar) Sheet() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, sheet.CharSheetW, sheet.CharSheetH))
	put := func(r image.Rectangle, img *image.RGBA, flip bool) {
		if flip {
			img = FlipH(img)
		}
		Blit(out, img, r.Min.X, r.Min.Y)
	}
	for d, dv := range dirViews {
		put(sheet.Idle(d), a.Frame(Pose{View: dv.View}), dv.Flip)
		for i, p := range walkPoses(dv.View) {
			put(sheet.Walk(d, i), a.Frame(p), dv.Flip)
		}
	}
	carried := a.Frame(Pose{View: ViewFront, Limp: true, ArmL: 1, ArmR: 1, HeadDY: 1, Eyes: EyesClosed})
	put(sheet.Carried(), carried, false)
	put(sheet.Ball(), RotateCW(a.Frame(Pose{View: ViewFront, Limp: true})), false)
	put(sheet.Portrait(), a.Portrait(), false)
	return out
}
