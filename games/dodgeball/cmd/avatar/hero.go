package main

import (
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// Hero materials: white Maltese fur shaded cream to cool mauve-grey with a
// dark warm-grey outline, apricot tear stains, and the hair tie.
var (
	heroFur     = avatar.NewMat(0xfffdf6, 0xf1ebe4, 0xd9ccc8, 0xb4a0a6, 0x5c4846)
	heroApricot = avatar.NewMat(0xf8e4cc, 0xecc8a4, 0xd0a282, 0xac7e64, 0x5c4846)
	heroFurBack = avatar.NewMat(0xd9ccc8, 0xd9ccc8, 0xd9ccc8, 0xd9ccc8, 0x5c4846)
	heroTieBlue = avatar.DogTieBlue
	heroTieRed  = avatar.DogTieRed
	eyeDark     = avatar.RGB(0x1c1622)

	// Flat face materials (only Base is painted); their Line is the fur's.
	heroEyeBlack = avatar.Mat{Base: eyeDark, Line: heroFur.Line}
	heroEyeBrown = avatar.Mat{Base: avatar.RGB(0x4a3236), Line: heroFur.Line}
	heroShine    = avatar.Mat{Base: avatar.RGB(0xffffff), Line: heroFur.Line}
	heroRim      = avatar.Mat{Base: avatar.RGB(0x8a6a62), Line: heroFur.Line} // pigmented eye rim
	heroNoseHi   = avatar.Mat{Base: avatar.RGB(0x6a6070), Line: heroFur.Line}
	heroMouth    = avatar.Mat{Base: avatar.RGB(0x4a2030), Line: heroFur.Line}
	heroTongue   = avatar.Mat{Base: avatar.Tongue.Base, Line: heroFur.Line}
	heroTongueHi = avatar.Mat{Base: avatar.Tongue.Hi, Line: heroFur.Line}
	heroTongueDk = avatar.Mat{Base: avatar.Tongue.Shade, Line: heroFur.Line}
)

// topknot styles: how the hair above the tie falls.
type topknot int

const (
	topknotPony topknot = iota // a ponytail flopping to the viewer's left
	topknotPalm                // a palm-tree spray of locks
)

// heroStyle is a dog's personality in the cinematic portrait.
type heroStyle struct {
	Tie     avatar.Mat
	Tilt    float64 // head tilt in degrees, clockwise (towards the other dog)
	Topknot topknot
	Tail    bool    // plume of a tail showing beside the body
	Tongue  float64 // extra tongue length, design px
	Blush   bool    // strong apricot tear stains and cheeks
	EarDrop float64 // extra ear length, design px
	Socks   bool    // apricot-stained paws
}

// Shapes are authored in a 64×64 design space (centre line x=32, paws
// resting on y=63) and scaled onto the HeroW×HeroH frame, leaving a few
// pixels of margin either side so two heroes can sit side by side.
const heroDesignW = 64

var (
	heroDesign = heroView{
		Anchor: avatar.V(heroDesignW/2, 63),
		Origin: avatar.V(float64(sheet.HeroW)/2, float64(sheet.HeroH)-2),
		Scale:  avatar.V(1.5, 1.82),
	}
	heroPivot = avatar.V(32, 40) // the neck: the head, ears and topknot tilt about it
)

// mirror reflects a design-space point about the vertical centre line.
func mirror(v avatar.Vec) avatar.Vec { return avatar.V(heroDesignW-v.X, v.Y) }

// lockPair paints a lock and its mirror image.
func (p *painter) lockPair(root, ctrl, tip avatar.Vec, w float64, m avatar.Mat) {
	p.lock(root, ctrl, tip, w, m)
	p.lock(mirror(root), mirror(ctrl), mirror(tip), w, m)
}

// hero draws the HeroW×HeroH front-facing, sitting Maltese for the
// cinematic, where both dogs sit side by side in the gold ring.
func hero(s heroStyle) *image.RGBA {
	p := newPainter(sheet.HeroW, sheet.HeroH, heroDesign)
	if s.Tail {
		heroTail(p)
	}
	heroBody(p, s)
	p.tilt(s.Tilt, heroPivot)
	p.fill(heroFurBack, true, func(v avatar.Vec) bool { // shadowy fur behind the locks
		dx, dy := (v.X-32)/17, (v.Y-33)/12
		return dx*dx+dy*dy <= 1
	})
	heroEars(p, s)
	heroHead(p, s)
	heroTopknot(p, s)
	heroFace(p, s)
	c := p.canvas()
	return c.Outlined().Image()
}

func heroTail(p *painter) {
	p.lock(avatar.V(44, 52), avatar.V(59, 52), avatar.V(59, 37), 9, heroFur)
	p.lock(avatar.V(46, 54), avatar.V(58, 58), avatar.V(61, 46), 6, heroFur)
	p.lock(avatar.V(45, 50), avatar.V(55, 46), avatar.V(56, 36), 5, heroFur)
}

// heroBody is the sitting body: haunches either side, a chest, two front
// legs standing straight down to the paws, and a layered bib over them.
func heroBody(p *painter, s heroStyle) {
	paw := heroFur
	if s.Socks {
		paw = heroApricot
	}
	p.ellipse(avatar.V(17, 56), 9, 7.5, heroFur)
	p.ellipse(avatar.V(47, 56), 9, 7.5, heroFur)
	for _, x := range []float64{12, 17, 22} { // haunch fur
		p.lock(avatar.V(x, 50), avatar.V(x-1.5, 56), avatar.V(x-0.5, 62), 4, heroFur)
		p.lock(mirror(avatar.V(x, 50)), mirror(avatar.V(x-1.5, 56)), mirror(avatar.V(x-0.5, 62)), 4, heroFur)
	}
	p.ellipse(avatar.V(32, 47), 13, 12, heroFur)
	for _, x := range []float64{25.5, 38.5} {
		p.ellipse(avatar.V(x, 54), 4.2, 8, heroFur)
		p.lock(avatar.V(x-1, 49), avatar.V(x-2, 54), avatar.V(x-1, 59), 3, heroFur)
		p.ellipse(avatar.V(x, 60.5), 5, 2.6, paw)
		for _, dx := range []float64{-1.7, 1.7} { // toes
			p.lock(avatar.V(x+dx, 59.6), avatar.V(x+dx, 60.6), avatar.V(x+dx, 62.2), 1.1, avatar.Mat{Base: paw.Deep, Line: heroFur.Line})
		}
	}
	p.lockPair(avatar.V(27, 40), avatar.V(25, 47), avatar.V(26, 54), 7, heroFur)
	p.lockPair(avatar.V(29.5, 41), avatar.V(29, 48), avatar.V(29.5, 56), 5, heroFur)
	p.lock(avatar.V(32, 40), avatar.V(32, 48), avatar.V(32, 56), 8, heroFur)
}

// heroEars are drapes of layered locks hanging to the shoulders.
func heroEars(p *painter, s heroStyle) {
	drop := s.EarDrop
	inner := heroFur
	if s.Blush {
		inner = heroApricot
	}
	p.lockPair(avatar.V(15, 26), avatar.V(6, 36), avatar.V(5, 46+drop), 6, heroFur)
	p.lockPair(avatar.V(18, 18), avatar.V(8, 30), avatar.V(9, 48+drop), 10, heroFur)
	p.lockPair(avatar.V(17, 22), avatar.V(11, 33), avatar.V(11.5, 47+drop), 5, inner)
	p.lockPair(avatar.V(20, 24), avatar.V(14, 36), avatar.V(15, 50+drop), 9, heroFur)
	p.lockPair(avatar.V(19, 30), avatar.V(17, 40), avatar.V(18.5, 49+drop), 4, heroFur)
}

func heroHead(p *painter, s heroStyle) {
	p.ellipse(avatar.V(32, 25), 16.5, 14, heroFur)
	stain := heroFur
	if s.Blush {
		stain = heroApricot
	}
	p.lockPair(avatar.V(21, 13), avatar.V(17, 18), avatar.V(15, 25), 5, heroFur)   // crown fluff
	p.lockPair(avatar.V(20, 29), avatar.V(17, 35), avatar.V(19, 43), 9, heroFur)   // cheek fluff
	p.lockPair(avatar.V(22, 31), avatar.V(20, 37), avatar.V(22.5, 44), 5, heroFur) // cheek layer
	p.lockPair(avatar.V(27, 34), avatar.V(26, 39), avatar.V(27, 46), 7, heroFur)   // beard
	p.lock(avatar.V(32, 35), avatar.V(32, 40), avatar.V(32, 47), 7, heroFur)
	p.lockPair(avatar.V(21, 19), avatar.V(24, 13), avatar.V(30, 12), 6, heroFur) // hair pulled up
	p.lockPair(avatar.V(25, 21), avatar.V(27, 15), avatar.V(31, 13), 4, heroFur)
	p.lockPair(avatar.V(23.5, 29), avatar.V(22.5, 32), avatar.V(23, 36), 3, stain) // tear stains
	p.ellipse(avatar.V(32, 33), 8, 4.5, heroFur)                                   // muzzle
	p.lockPair(avatar.V(29, 31), avatar.V(27, 33), avatar.V(25, 35), 2.4, heroFur) // whisker locks
}

// heroTopknot is the topknot and its hair tie, the dogs' tell [spec 9].
func heroTopknot(p *painter, s heroStyle) {
	switch s.Topknot {
	case topknotPalm:
		for _, t := range []avatar.Vec{avatar.V(14, 8), avatar.V(50, 8), avatar.V(19, 2.5), avatar.V(45, 2.5), avatar.V(26, 0), avatar.V(38, 0), avatar.V(32, 0)} {
			ctrl := avatar.V(32+(t.X-32)*0.3, 4)
			p.lock(avatar.V(32, 12), ctrl, t, 7, heroFur)
		}
	default:
		p.lock(avatar.V(34, 12), avatar.V(41, 0), avatar.V(29, 0), 9, heroFur)
		p.lock(avatar.V(32, 12), avatar.V(29, 1.5), avatar.V(18, 3.5), 9, heroFur)
		p.lock(avatar.V(31, 12), avatar.V(25, 6), avatar.V(14, 10), 7, heroFur)
		p.lock(avatar.V(33, 11), avatar.V(30, 4), avatar.V(22, 5), 4, heroFur)
	}
	p.ellipse(avatar.V(32, 12), 6.5, 2.6, s.Tie)
	p.ellipse(avatar.V(24.5, 11.5), 2.6, 2.6, s.Tie)
	p.ellipse(avatar.V(39.5, 11.5), 2.6, 2.6, s.Tie)
	p.ellipse(avatar.V(32, 12), 2, 2.2, s.Tie)
}

// heroFace paints eyes with catch-lights, the nose with its shine and an
// open mouth with a pink tongue, as flat layers over the fur.
func heroFace(p *painter, s heroStyle) {
	flat := func(c avatar.Vec, rx, ry float64, m avatar.Mat) {
		p.fill(m, true, func(v avatar.Vec) bool {
			dx, dy := (v.X-c.X)/rx, (v.Y-c.Y)/ry
			return dx*dx+dy*dy <= 1
		})
	}
	for _, x := range []float64{23.5, 40.5} {
		flat(avatar.V(x, 26.5), 3.9, 3.6, heroRim)
		flat(avatar.V(x, 26.5), 3.3, 3.1, heroEyeBlack)
		flat(avatar.V(x+0.6, 27.4), 1.8, 1.6, heroEyeBrown)
		flat(avatar.V(x-1.2, 25.3), 1.15, 1.0, heroShine)
		flat(avatar.V(x+1.5, 28.2), 0.5, 0.45, heroShine)
	}
	// open mouth and tongue
	flat(avatar.V(32, 37), 4.6, 2.2, heroMouth)
	ty := 39.5 + s.Tongue/2
	flat(avatar.V(32, ty), 2.9, 2.6+s.Tongue/2, heroTongue)
	flat(avatar.V(31, ty-0.8), 1.2, 1.4, heroTongueHi)
	p.fill(heroTongueDk, true, func(v avatar.Vec) bool {
		return v.X > 31.7 && v.X < 32.4 && v.Y > 37.5 && v.Y < ty+1.5
	})
	// nose
	flat(avatar.V(32, 32), 3.2, 2.2, heroEyeBlack)
	flat(avatar.V(31, 31.3), 1.1, 0.6, heroNoseHi)
}
