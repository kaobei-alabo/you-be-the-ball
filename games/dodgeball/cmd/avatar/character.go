package main

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
)

// Avatar is one character's resolved parts and materials.
type Avatar struct {
	Look       characters.Look
	HairSpec   HairSpec
	Hair       Mat
	Skin       Mat
	Stubble    Mat
	Top        Mat // the outfit (roster "shirt" colour)
	TopColour  color.RGBA
	Inner      Mat // undershirt, hood lining, fur collar
	PatternMat Mat
	Pants      Mat
	Shoes      Mat
	Accent     Mat
	WatchMat   Mat
	Lashes     bool // outer eyelashes (long hair, bob, tails, earrings)
}

// AvatarFor resolves a roster entry's look into parts. It errors (naming
// the character) if a trait has no part, so a vocabulary added to the
// roster without art fails loudly.
func AvatarFor(c roster.Character) (Avatar, error) {
	l := c.Look
	hs, ok := hairStyles[l.Hair]
	if !ok {
		return Avatar{}, fmt.Errorf("%s: no hair part %q", c.ID, l.Hair)
	}
	skin, ok := skinMats[l.Skin]
	if !ok {
		return Avatar{}, fmt.Errorf("%s: no skin tone %q", c.ID, l.Skin)
	}
	if _, ok := glassesFront[l.Glasses]; !ok && l.Glasses != "none" {
		return Avatar{}, fmt.Errorf("%s: no glasses part %q", c.ID, l.Glasses)
	}
	if _, ok := beardShapes(l.Beard, ViewFront); !ok && l.Beard != "none" {
		return Avatar{}, fmt.Errorf("%s: no beard part %q", c.ID, l.Beard)
	}
	for _, check := range []struct {
		what, v string
		known   []string
	}{
		{"outfit", l.Outfit, knownOutfits}, {"hat", l.Hat, knownHats},
		{"legwear", l.Legwear, knownLegwear}, {"pattern", l.Pattern, knownPatterns},
		{"expression", l.Expression, knownExpressions},
	} {
		if !slices.Contains(check.known, check.v) {
			return Avatar{}, fmt.Errorf("%s: no %s part %q", c.ID, check.what, check.v)
		}
	}
	for _, acc := range l.Accessories {
		if !slices.Contains(knownAccessories, acc) {
			return Avatar{}, fmt.Errorf("%s: no accessory part %q", c.ID, acc)
		}
	}
	hair := MatFrom(l.HairColor)
	watch := silverMat
	if c.Boss {
		watch = goldMat
	}
	return Avatar{
		Look: l, HairSpec: hs, Hair: hair, Skin: skin,
		Stubble: Mat{
			Hi: blend(skin.Shade, hair.Base, 0.3), Base: blend(skin.Shade, hair.Base, 0.3),
			Shade: blend(skin.Deep, hair.Base, 0.3), Deep: blend(skin.Deep, hair.Base, 0.3), Line: skin.Line,
		},
		Top: MatFrom(c.Shirt), TopColour: c.Shirt, Inner: MatFrom(l.Inner), PatternMat: MatFrom(l.PatternColor),
		Pants: MatFrom(l.Pants), Shoes: MatFrom(l.Shoes), Accent: MatFrom(l.Accent), WatchMat: watch,
		Lashes: hs.Long() || hs.SideY > 28 || hs.Tail != "" || l.Has("earrings") || l.Has("hoops"),
	}, nil
}

// Parts the generator can draw, beyond hair/skin/glasses/beard.
var (
	knownOutfits     = []string{"tee", "shirt", "polo", "hoodie", "blazer", "suit", "cardigan", "coat"}
	knownHats        = []string{"none", "beanie", "cap"}
	knownLegwear     = []string{"pants", "shorts", "skirt"}
	knownPatterns    = []string{"solid", "stripes", "plaid"}
	knownExpressions = []string{"neutral", "smile", "grin"}
	knownAccessories = []string{
		"headphones", "earrings", "hoops", "watch", "lanyard", "scarf",
		"fur_collar", "bag_strap", "hairclip", "necklace",
	}
)

func (a Avatar) shortSleeves() bool {
	return a.Look.Outfit == "tee" || a.Look.Outfit == "polo"
}

// open reports whether a shirt is worn open over a different-coloured tee.
func (a Avatar) open() bool { return a.Look.Inner != a.TopColour }

func (a Avatar) cuffMat() Mat { return a.Top }

// paint lays out every part of pose p and returns the painter and the
// rendered (not yet outlined) canvas.
func (a Avatar) paint(p Pose) (*Painter, *Canvas) {
	pt := NewPainter(sheet.CharW, sheet.CharH)
	f := figure{p: pt, a: a, pos: p}
	headOff := vec{0, float64(p.Bob + p.HeadDY)}
	pt.Off = headOff
	f.drawBackHair()
	pt.Off = vec{}
	drawBody(f)
	pt.Off = headOff
	f.drawFaceBase()
	f.drawBeard()
	f.drawHair()
	if p.View == ViewSide && !a.HairSpec.CoversEar() {
		f.drawEarSide()
	}
	f.drawHat()
	f.drawHeadAccessories()
	pt.Off = vec{}
	c := pt.Canvas()
	f.drawFaceDetails(c, p.Bob+p.HeadDY)
	f.drawGlasses(c, p.Bob+p.HeadDY)
	return pt, c
}

// Frame renders one 40×56 pose facing down, up or right.
func (a Avatar) Frame(p Pose) *image.RGBA {
	_, c := a.paint(p)
	return c.Outlined().Image()
}

// Portrait renders the 40×40 roster head and shoulders: the top of the
// idle front pose, so the shared crown and collar overlays fit everyone.
func (a Avatar) Portrait() *image.RGBA {
	_, c := a.paint(Pose{View: ViewFront})
	crop := NewCanvas(sheet.PortraitW, sheet.PortraitH)
	for y := 0; y < sheet.PortraitH; y++ {
		for x := 0; x < sheet.PortraitW; x++ {
			if c.Opaque(x, y) {
				crop.Put(x, y, Ink{c.At(x, y), c.ol[y*c.W+x]})
			}
		}
	}
	return crop.Outlined().Image()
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
		{View: v, Bob: 1, LiftR: 2, ArmL: 2, ArmR: -2},
		{View: v},
		{View: v, Bob: 1, LiftL: 2, ArmL: -2, ArmR: 2},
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
	carried := a.Frame(Pose{View: ViewFront, Limp: true, ArmL: 2, ArmR: 2, HeadDY: 1, Eyes: EyesClosed})
	put(sheet.Carried(), carried, false)
	put(sheet.Ball(), a.Ball(), false)
	put(sheet.Portrait(), a.Portrait(), false)
	return out
}
