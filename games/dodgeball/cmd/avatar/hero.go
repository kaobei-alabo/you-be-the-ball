package main

import (
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// Hero materials: white Maltese fur shaded cream to cool mauve-grey with a
// dark warm-grey outline, apricot tear stains, and the hair tie.
var (
	heroFur     = mat(0xfffdf6, 0xf1ebe4, 0xd9ccc8, 0xb4a0a6, 0x5c4846)
	heroApricot = mat(0xf8e4cc, 0xecc8a4, 0xd0a282, 0xac7e64, 0x5c4846)
	heroFurBack = Mat{rgb(0xd9ccc8), rgb(0xd9ccc8), rgb(0xd9ccc8), rgb(0xd9ccc8), rgb(0x5c4846)}
	heroTieBlue = dogTieBlue
	heroTieRed  = dogTieRed
	eyeDark     = rgb(0x1c1622)

	// Flat face materials (only Base is painted); their Line is the fur's.
	heroEyeBlack = Mat{Base: eyeDark, Line: heroFur.Line}
	heroEyeBrown = Mat{Base: rgb(0x4a3236), Line: heroFur.Line}
	heroShine    = Mat{Base: rgb(0xffffff), Line: heroFur.Line}
	heroRim      = Mat{Base: rgb(0x8a6a62), Line: heroFur.Line} // pigmented eye rim
	heroNoseHi   = Mat{Base: rgb(0x6a6070), Line: heroFur.Line}
	heroMouth    = Mat{Base: rgb(0x4a2030), Line: heroFur.Line}
	heroTongue   = Mat{Base: tongueMat.Base, Line: heroFur.Line}
	heroTongueHi = Mat{Base: tongueMat.Hi, Line: heroFur.Line}
	heroTongueDk = Mat{Base: tongueMat.Shade, Line: heroFur.Line}
)

// topknot styles: how the hair above the tie falls.
type topknot int

const (
	topknotPony topknot = iota // a ponytail flopping to the viewer's left
	topknotPalm                // a palm-tree spray of locks
)

// heroStyle is a dog's personality in the cinematic portrait.
type heroStyle struct {
	Tie     Mat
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
		Anchor: vec{heroDesignW / 2, 63},
		Origin: vec{float64(sheet.HeroW) / 2, float64(sheet.HeroH) - 2},
		Scale:  vec{1.5, 1.82},
	}
	heroPivot = vec{32, 40} // the neck: the head, ears and topknot tilt about it
)

// mirror reflects a design-space point about the vertical centre line.
func mirror(v vec) vec { return vec{heroDesignW - v.X, v.Y} }

// lockPair paints a lock and its mirror image.
func (p *painter) lockPair(root, ctrl, tip vec, w float64, m Mat) {
	p.lock(root, ctrl, tip, w, m)
	p.lock(mirror(root), mirror(ctrl), mirror(tip), w, m)
}

// Hero draws the HeroW×HeroH front-facing, sitting Maltese for the
// cinematic, where both dogs sit side by side in the gold ring.
func (d DogLook) Hero() *image.RGBA {
	s := d.Style
	p := newPainter(sheet.HeroW, sheet.HeroH, heroDesign)
	if s.Tail {
		heroTail(p)
	}
	heroBody(p, s)
	p.tilt(s.Tilt, heroPivot)
	p.fill(heroFurBack, true, func(v vec) bool { // shadowy fur behind the locks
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
	p.lock(vec{44, 52}, vec{59, 52}, vec{59, 37}, 9, heroFur)
	p.lock(vec{46, 54}, vec{58, 58}, vec{61, 46}, 6, heroFur)
	p.lock(vec{45, 50}, vec{55, 46}, vec{56, 36}, 5, heroFur)
}

// heroBody is the sitting body: haunches either side, a chest, two front
// legs standing straight down to the paws, and a layered bib over them.
func heroBody(p *painter, s heroStyle) {
	paw := heroFur
	if s.Socks {
		paw = heroApricot
	}
	p.ellipse(vec{17, 56}, 9, 7.5, heroFur)
	p.ellipse(vec{47, 56}, 9, 7.5, heroFur)
	for _, x := range []float64{12, 17, 22} { // haunch fur
		p.lock(vec{x, 50}, vec{x - 1.5, 56}, vec{x - 0.5, 62}, 4, heroFur)
		p.lock(mirror(vec{x, 50}), mirror(vec{x - 1.5, 56}), mirror(vec{x - 0.5, 62}), 4, heroFur)
	}
	p.ellipse(vec{32, 47}, 13, 12, heroFur)
	for _, x := range []float64{25.5, 38.5} {
		p.ellipse(vec{x, 54}, 4.2, 8, heroFur)
		p.lock(vec{x - 1, 49}, vec{x - 2, 54}, vec{x - 1, 59}, 3, heroFur)
		p.ellipse(vec{x, 60.5}, 5, 2.6, paw)
		for _, dx := range []float64{-1.7, 1.7} { // toes
			p.lock(vec{x + dx, 59.6}, vec{x + dx, 60.6}, vec{x + dx, 62.2}, 1.1, Mat{Base: paw.Deep, Line: heroFur.Line})
		}
	}
	p.lockPair(vec{27, 40}, vec{25, 47}, vec{26, 54}, 7, heroFur)
	p.lockPair(vec{29.5, 41}, vec{29, 48}, vec{29.5, 56}, 5, heroFur)
	p.lock(vec{32, 40}, vec{32, 48}, vec{32, 56}, 8, heroFur)
}

// heroEars are drapes of layered locks hanging to the shoulders.
func heroEars(p *painter, s heroStyle) {
	drop := s.EarDrop
	inner := heroFur
	if s.Blush {
		inner = heroApricot
	}
	p.lockPair(vec{15, 26}, vec{6, 36}, vec{5, 46 + drop}, 6, heroFur)
	p.lockPair(vec{18, 18}, vec{8, 30}, vec{9, 48 + drop}, 10, heroFur)
	p.lockPair(vec{17, 22}, vec{11, 33}, vec{11.5, 47 + drop}, 5, inner)
	p.lockPair(vec{20, 24}, vec{14, 36}, vec{15, 50 + drop}, 9, heroFur)
	p.lockPair(vec{19, 30}, vec{17, 40}, vec{18.5, 49 + drop}, 4, heroFur)
}

func heroHead(p *painter, s heroStyle) {
	p.ellipse(vec{32, 25}, 16.5, 14, heroFur)
	stain := heroFur
	if s.Blush {
		stain = heroApricot
	}
	p.lockPair(vec{21, 13}, vec{17, 18}, vec{15, 25}, 5, heroFur)   // crown fluff
	p.lockPair(vec{20, 29}, vec{17, 35}, vec{19, 43}, 9, heroFur)   // cheek fluff
	p.lockPair(vec{22, 31}, vec{20, 37}, vec{22.5, 44}, 5, heroFur) // cheek layer
	p.lockPair(vec{27, 34}, vec{26, 39}, vec{27, 46}, 7, heroFur)   // beard
	p.lock(vec{32, 35}, vec{32, 40}, vec{32, 47}, 7, heroFur)
	p.lockPair(vec{21, 19}, vec{24, 13}, vec{30, 12}, 6, heroFur) // hair pulled up
	p.lockPair(vec{25, 21}, vec{27, 15}, vec{31, 13}, 4, heroFur)
	p.lockPair(vec{23.5, 29}, vec{22.5, 32}, vec{23, 36}, 3, stain) // tear stains
	p.ellipse(vec{32, 33}, 8, 4.5, heroFur)                         // muzzle
	p.lockPair(vec{29, 31}, vec{27, 33}, vec{25, 35}, 2.4, heroFur) // whisker locks
}

// heroTopknot is the topknot and its hair tie, the dogs' tell [spec 9].
func heroTopknot(p *painter, s heroStyle) {
	switch s.Topknot {
	case topknotPalm:
		for _, t := range []vec{{14, 8}, {50, 8}, {19, 2.5}, {45, 2.5}, {26, 0}, {38, 0}, {32, 0}} {
			ctrl := vec{32 + (t.X-32)*0.3, 4}
			p.lock(vec{32, 12}, ctrl, t, 7, heroFur)
		}
	default:
		p.lock(vec{34, 12}, vec{41, 0}, vec{29, 0}, 9, heroFur)
		p.lock(vec{32, 12}, vec{29, 1.5}, vec{18, 3.5}, 9, heroFur)
		p.lock(vec{31, 12}, vec{25, 6}, vec{14, 10}, 7, heroFur)
		p.lock(vec{33, 11}, vec{30, 4}, vec{22, 5}, 4, heroFur)
	}
	p.ellipse(vec{32, 12}, 6.5, 2.6, s.Tie)
	p.ellipse(vec{24.5, 11.5}, 2.6, 2.6, s.Tie)
	p.ellipse(vec{39.5, 11.5}, 2.6, 2.6, s.Tie)
	p.ellipse(vec{32, 12}, 2, 2.2, s.Tie)
}

// heroFace paints eyes with catch-lights, the nose with its shine and an
// open mouth with a pink tongue, as flat layers over the fur.
func heroFace(p *painter, s heroStyle) {
	flat := func(c vec, rx, ry float64, m Mat) {
		p.fill(m, true, func(v vec) bool {
			dx, dy := (v.X-c.X)/rx, (v.Y-c.Y)/ry
			return dx*dx+dy*dy <= 1
		})
	}
	for _, x := range []float64{23.5, 40.5} {
		flat(vec{x, 26.5}, 3.9, 3.6, heroRim)
		flat(vec{x, 26.5}, 3.3, 3.1, heroEyeBlack)
		flat(vec{x + 0.6, 27.4}, 1.8, 1.6, heroEyeBrown)
		flat(vec{x - 1.2, 25.3}, 1.15, 1.0, heroShine)
		flat(vec{x + 1.5, 28.2}, 0.5, 0.45, heroShine)
	}
	// open mouth and tongue
	flat(vec{32, 37}, 4.6, 2.2, heroMouth)
	ty := 39.5 + s.Tongue/2
	flat(vec{32, ty}, 2.9, 2.6+s.Tongue/2, heroTongue)
	flat(vec{31, ty - 0.8}, 1.2, 1.4, heroTongueHi)
	p.fill(heroTongueDk, true, func(v vec) bool {
		return v.X > 31.7 && v.X < 32.4 && v.Y > 37.5 && v.Y < ty+1.5
	})
	// nose
	flat(vec{32, 32}, 3.2, 2.2, heroEyeBlack)
	flat(vec{31, 31.3}, 1.1, 0.6, heroNoseHi)
}
