package avatar

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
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

// For resolves a character's look into parts. It errors (naming the
// character) if a trait has no part, so a vocabulary added to the cast
// without art fails loudly.
func For(c characters.Character) (Avatar, error) {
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
	watch := Silver
	if l.Has("gold_watch") {
		watch = Gold
	}
	return Avatar{
		Look: l, HairSpec: hs, Hair: hair, Skin: skin,
		Stubble: Mat{
			Hi: Blend(skin.Shade, hair.Base, 0.3), Base: Blend(skin.Shade, hair.Base, 0.3),
			Shade: Blend(skin.Deep, hair.Base, 0.3), Deep: Blend(skin.Deep, hair.Base, 0.3), Line: skin.Line,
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
		"headphones", "earrings", "hoops", "watch", "gold_watch", "lanyard", "scarf",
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
	pt := NewPainter(FrameW, FrameH)
	f := figure{p: pt, a: a, pos: p}
	headOff := Vec{0, float64(p.Bob + p.HeadDY)}
	pt.Off = headOff
	f.drawBackHair()
	pt.Off = Vec{}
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
	pt.Off = Vec{}
	c := pt.Canvas()
	f.drawFaceDetails(c, p.Bob+p.HeadDY)
	f.drawGlasses(c, p.Bob+p.HeadDY)
	return pt, c
}

// Frame renders one FrameW×FrameH pose facing down, up or right (left is
// right mirrored: see Idle).
func (a Avatar) Frame(p Pose) *image.RGBA {
	_, c := a.paint(p)
	return c.Outlined().Image()
}

// Portrait renders the PortraitW×PortraitH head and shoulders: the top of
// the idle front pose, so an overlay drawn for one portrait (a crown, a
// collar) fits everyone.
func (a Avatar) Portrait() *image.RGBA {
	_, c := a.paint(Pose{View: ViewFront})
	crop := NewCanvas(PortraitW, PortraitH)
	for y := 0; y < PortraitH; y++ {
		for x := 0; x < PortraitW; x++ {
			if c.Opaque(x, y) {
				crop.Put(x, y, Ink{c.At(x, y), c.ol[y*c.W+x]})
			}
		}
	}
	return crop.Outlined().Image()
}

// Idle renders the standing pose facing d.
func (a Avatar) Idle(d Dir) *image.RGBA {
	v, flip := d.View()
	img := a.Frame(Pose{View: v})
	if flip {
		img = FlipH(img)
	}
	return img
}
