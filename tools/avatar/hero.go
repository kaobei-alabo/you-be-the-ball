package main

import (
	"image"
	"math"

	"you-be-the-ball-cpn/internal/art/sheet"
)

// Hero materials: white Maltese fur shaded cream to cool mauve-grey with a
// dark warm-grey outline, apricot tear stains, and the hair tie.
var (
	heroFur     = heroMat{rgb(0xfffdf6), rgb(0xf1ebe4), rgb(0xd6c8c6), rgb(0xb09ca2), rgb(0x5c4846)}
	heroApricot = heroMat{rgb(0xf6e0c6), rgb(0xeac6a2), rgb(0xcc9e7e), rgb(0xa87a62), rgb(0x5c4846)}
	heroTieBlue = heroMat{rgb(0x9cd8ff), rgb(0x3c9cf0), rgb(0x2462c0), rgb(0x162a60), rgb(0x162a60)}
	heroFurBack = heroMat{rgb(0xd6c8c6), rgb(0xd6c8c6), rgb(0xd6c8c6), rgb(0xd6c8c6), rgb(0x5c4846)}
	heroTieRed  = heroMat{rgb(0xffa090), rgb(0xe83c40), rgb(0xa82030), rgb(0x4a1018), rgb(0x4a1018)}
)

// topknot styles: how the ponytail above the tie falls.
type topknot int

const (
	topknotFlop topknot = iota // one ponytail flopping to the viewer's left
	topknotFan                 // a palm-tree spray of locks
)

// heroStyle is a dog's personality in the cinematic portrait.
type heroStyle struct {
	Tie     heroMat
	Tilt    float64 // head tilt in degrees, clockwise
	Topknot topknot
	Tail    bool    // plume of a tail showing beside the body
	Tongue  int     // extra rows of tongue hanging out
	Blush   bool    // strong apricot tear stains and cheeks
	EarDrop float64 // extra ear length, design px
	Socks   bool    // apricot-stained paws
}

// Shapes are authored in a 64×64 design space (centre line x=32, paws
// resting on y=63) and squeezed onto the HeroW×HeroH frame, leaving a few
// pixels of margin either side so two heroes can sit side by side.
const heroDesignW = 64

var (
	heroDesign = heroView{
		Anchor: vec{heroDesignW / 2, 63},
		Origin: vec{float64(sheet.HeroW) / 2, float64(sheet.HeroH) - 1.5},
		Scale:  vec{0.74, 0.92},
	}
	heroPivot = vec{32, 40} // the neck: the head, ears and topknot tilt about it
)

// mirror reflects a design-space point about the vertical centre line.
func mirror(v vec) vec { return vec{heroDesignW - v.X, v.Y} }

// pair paints a lock and its mirror image.
func (p *painter) lockPair(root, ctrl, tip vec, w float64, m heroMat) {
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
	heroEars(p, s.EarDrop)
	heroHead(p, s)
	heroTopknot(p, s)
	c := p.canvas()
	heroFace(c, p, s)
	heroToes(c, p)
	return c.Outlined().Image()
}

func heroTail(p *painter) {
	p.lock(vec{44, 52}, vec{59, 52}, vec{59, 38}, 9, heroFur)
	p.lock(vec{46, 54}, vec{58, 58}, vec{61, 47}, 6, heroFur)
}

// heroBody is the sitting body: haunches either side, a chest, two front
// legs standing straight down to the paws, and a bib of fur over them.
func heroBody(p *painter, s heroStyle) {
	paw := heroFur
	if s.Socks {
		paw = heroApricot
	}
	p.ellipse(vec{17, 56}, 9, 7.5, heroFur)
	p.ellipse(vec{47, 56}, 9, 7.5, heroFur)
	p.ellipse(vec{32, 47}, 13, 12, heroFur)
	for _, x := range []float64{25.5, 38.5} {
		p.ellipse(vec{x, 54}, 4.2, 8, heroFur)
		p.ellipse(vec{x, 60.5}, 5, 2.6, paw)
	}
	p.lockPair(vec{27, 40}, vec{25, 47}, vec{26, 53}, 7, heroFur)
	p.lock(vec{32, 40}, vec{32, 48}, vec{32, 55}, 9, heroFur)
}

// heroEars are drapes of layered locks hanging to the shoulders; drop
// lengthens them.
func heroEars(p *painter, drop float64) {
	p.lockPair(vec{15, 26}, vec{6, 36}, vec{5, 46 + drop}, 6, heroFur)
	p.lockPair(vec{18, 18}, vec{8, 30}, vec{9, 48 + drop}, 10, heroFur)
	p.lockPair(vec{20, 24}, vec{14, 36}, vec{15, 50 + drop}, 9, heroFur)
}

// heroToes marks the toes on both front paws.
func heroToes(c *Canvas, p *painter) {
	p.tilt(0, heroPivot) // the body does not tilt
	toe := Ink{heroFur.Deep, heroFur.Line}
	for _, x := range []float64{25.5, 38.5} {
		for _, dx := range []float64{-1.6, 1.6} {
			q := p.at(vec{x + dx, 61.5})
			c.Put(int(math.Floor(q.X)), int(math.Floor(q.Y)), toe)
		}
	}
}

func heroHead(p *painter, s heroStyle) {
	p.ellipse(vec{32, 25}, 16.5, 14, heroFur)
	stain := heroFur
	if s.Blush {
		stain = heroApricot
	}
	p.lockPair(vec{20, 29}, vec{17, 35}, vec{19, 43}, 9, heroFur) // cheek fluff
	p.lockPair(vec{27, 34}, vec{26, 39}, vec{27, 45}, 7, heroFur) // beard
	p.lock(vec{32, 35}, vec{32, 40}, vec{32, 46}, 7, heroFur)
	p.lockPair(vec{21, 19}, vec{24, 13}, vec{30, 12}, 6, heroFur)   // hair pulled up
	p.lockPair(vec{23.5, 29}, vec{22.5, 32}, vec{23, 35}, 3, stain) // tear stains
	p.ellipse(vec{32, 33}, 8, 4.5, heroFur)                         // muzzle
}

// heroTopknot is the ponytail and its hair tie, the dogs' tell [spec 9].
func heroTopknot(p *painter, s heroStyle) {
	switch s.Topknot {
	case topknotFan:
		for _, t := range []vec{{15, 7}, {49, 7}, {21, 2}, {43, 2}, {32, 1}} {
			ctrl := vec{32 + (t.X-32)*0.3, 5}
			p.lock(vec{32, 12}, ctrl, t, 8, heroFur)
		}
	default:
		p.lock(vec{34, 12}, vec{40, 1}, vec{29, 1}, 9, heroFur)
		p.lock(vec{32, 12}, vec{29, 2}, vec{18, 4}, 9, heroFur)
		p.lock(vec{31, 12}, vec{25, 7}, vec{15, 11}, 7, heroFur)
	}
	p.ellipse(vec{32, 12}, 6.5, 2.6, s.Tie)
	p.ellipse(vec{24.5, 11.5}, 2.6, 2.6, s.Tie)
	p.ellipse(vec{39.5, 11.5}, 2.6, 2.6, s.Tie)
}

// Face masks. k eye, w catch-light, g second sparkle, n nose, N nose
// shine, m mouth, t/T/u tongue light/mid/dark.
var (
	heroEye = []string{
		"..kkk..",
		".kwwkkk",
		"kwwkkkk",
		"kwkkkkk",
		"kkkkkgk",
		".kkkkk.",
		"..kkk..",
	}
	heroNose = []string{
		".nnnn.",
		"nNNnnn",
		"nnnnnn",
		".nnnn.",
	}
	heroMouth = []string{
		"m......m",
		".mmmmmm.",
		".mtTTtm.",
		"..TTuT..",
	}
	heroTongueRow = "..TTuT.."
	heroTongueTip = "...TT..."
)

func heroFace(c *Canvas, p *painter, s heroStyle) {
	lg := Legend{Inks: map[rune]Ink{
		'k': {eyeDark, eyeDark},
		'w': {heroFur.Hi, heroFur.Line},
		'g': {heroFur.Shade, heroFur.Line},
		'n': {eyeDark, eyeDark},
		'N': InkOf(noseRamp, ToneLight),
		'm': {eyeDark, eyeDark},
		't': InkOf(tongueRamp, ToneLight),
		'T': InkOf(tongueRamp, ToneMid),
		'u': InkOf(tongueRamp, ToneDark),
	}}
	stamp := func(centre vec, rows []string) {
		q := p.at(centre)
		x0 := int(math.Round(q.X - float64(len(rows[0]))/2))
		y0 := int(math.Round(q.Y - float64(len(rows))/2))
		c.Mask(x0, y0, rows, lg)
	}
	stamp(vec{23.5, 26.5}, heroEye)
	stamp(vec{40.5, 26.5}, heroEye)
	stamp(vec{32, 32}, heroNose)
	mouth := append([]string{}, heroMouth...)
	for i := 0; i < s.Tongue; i++ {
		mouth = append(mouth, heroTongueRow)
	}
	mouth = append(mouth, heroTongueTip)
	stamp(vec{32, 35 + float64(len(mouth))/2}, mouth)
}
