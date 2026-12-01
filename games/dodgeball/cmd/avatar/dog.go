package main

import (
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// DogLook is what tells the two Maltese apart: the hair-tie colour on the
// topknot (dog1 blue, dog2 red) and its style [spec 9, 16.1].
type DogLook struct {
	Tie   Mat
	Palm  bool      // palm-tree topknot (dog2); otherwise a ponytail (dog1)
	Style heroStyle // the cinematic portrait
}

// Dogs in sheet.DogIDs order.
var dogLooks = [2]DogLook{
	// dog1 (boss, sits on the left): head cocked towards dog2, ponytail
	// flopping over, apricot tear stains and a big tongue.
	{Tie: dogTieBlue, Style: heroStyle{Tie: heroTieBlue, Tilt: 7, Topknot: topknotPony, Tongue: 2, Blush: true}},
	// dog2 (banwan, sits on the right): leans towards dog1, a palm-tree
	// topknot and a plumed tail.
	{Tie: dogTieRed, Palm: true, Style: heroStyle{Tie: heroTieRed, Tilt: -6, Topknot: topknotPalm, Tail: true, Tongue: 1, EarDrop: 6, Socks: true}},
}

// Dog side-view materials.
var (
	furMat   = mat(0xffffff, 0xf2ece4, 0xdacdc6, 0xb8a6a8, 0x6c5a58)
	furCream = mat(0xfaead8, 0xecd2b4, 0xd2ae8c, 0xb08a6c, 0x6c5a58)
)

// gait is one run frame: x of each foot (back far, back near, front far,
// front near), how high each foot is lifted, and the body's vertical bob.
type gait struct {
	feet [4]float64
	lift [4]float64
	bob  float64
}

// runCycle is a 4-frame gallop: stretched, gathered (airborne), landing,
// pushing off.
var runCycle = [sheet.DogFrames]gait{
	{feet: [4]float64{6, 10, 34, 38}, lift: [4]float64{0, 2, 2, 0}, bob: 0},
	{feet: [4]float64{12, 16, 26, 30}, lift: [4]float64{2, 3, 3, 2}, bob: -2},
	{feet: [4]float64{10, 14, 30, 34}, lift: [4]float64{2, 0, 0, 2}, bob: 0},
	{feet: [4]float64{8, 12, 32, 36}, lift: [4]float64{0, 0, 2, 2}, bob: -1},
}

const dogGround = float64(sheet.DogH - 2) // paw bottom; the outline takes the row below

// Dog side-view groups.
const (
	dgLegFar = iota + 1
	dgTail
	dgBody
	dgLegNear
	dgEar
	dgHead
	dgTie
)

// DogFrame draws one 48×36 side-view frame facing right. carrying raises
// the head and closes the mouth (the victim is drawn by the renderer).
func (d DogLook) DogFrame(g gait, carrying bool) *image.RGBA {
	p := NewPainter(sheet.DogW, sheet.DogH)
	b := g.bob
	fur := Opt{Group: dgBody, Shade: 2, Strand: true}
	for i, fx := range g.feet { // far legs, then body, then near legs
		if i == 1 || i == 3 {
			continue
		}
		dogLeg(p, fx, g.lift[i], b, dgLegFar, furMat)
	}
	p.Add(lockS(vec{9, 17 + b}, vec{1, 12 + b}, vec{5, 5 + b}, 7), furMat, Opt{Group: dgTail, Shade: 2, Strand: true})
	p.Add(lockS(vec{9, 16 + b}, vec{4, 8 + b}, vec{9, 4 + b}, 5), furMat, Opt{Group: dgTail, Shade: 1, Strand: true})
	p.Add(ellipseS(21, 20+b, 15, 7.6), furMat, fur)
	for i, x := range []float64{30, 24, 18, 12} { // locks flowing back off the spine
		drop := 27.5 + float64(i%2)*1.5
		p.Add(lockS(vec{x, 14 + b}, vec{x - 1, 21 + b}, vec{x - 4, drop + b}, 6.5-float64(i%2)), furMat, fur)
	}
	for i, fx := range g.feet {
		if i == 1 || i == 3 {
			dogLeg(p, fx, g.lift[i], b, dgLegNear, furMat)
		}
	}
	d.dogHead(p, b, carrying)
	return p.Canvas().Outlined().Image()
}

func dogLeg(p *Painter, x, lift, b float64, g int, m Mat) {
	foot := dogGround - lift
	p.Add(capsuleS(vec{x + 1.5, 22 + b}, vec{x + 1.5, foot - 1.5}, 2.2), m, Opt{Group: g, Shade: 1})
	p.Add(ellipseS(x+2.2, foot-1, 2.8, 1.8), furCream, Opt{Group: g, Shade: 1})
}

func (d DogLook) dogHead(p *Painter, b float64, carrying bool) {
	hb := b
	if carrying {
		hb -= 2
	}
	fur := Opt{Group: dgHead, Shade: 2, Strand: true}
	p.Add(ellipseS(35, 13+hb, 9.2, 8.6), furMat, fur)
	p.Add(ellipseS(42, 16.5+hb, 4.6, 3.6), furMat, fur) // muzzle
	p.Add(lockS(vec{40, 18 + hb}, vec{41, 21 + hb}, vec{39, 24 + hb}, 4), furMat, fur)
	if d.Palm {
		for _, t := range []vec{{26, 4}, {29, 1.5}, {34, 1}, {39, 2}, {42, 5}} {
			p.Add(lockS(vec{33.5, 6.5 + hb}, vec{33 + (t.X-33)*0.4, 3 + hb}, vec{t.X, t.Y + hb}, 3.6), furMat, fur)
		}
	} else {
		p.Add(lockS(vec{34, 6 + hb}, vec{36, 0 + hb}, vec{28, 1 + hb}, 5), furMat, fur)
		p.Add(lockS(vec{33, 6 + hb}, vec{30, 3 + hb}, vec{25, 5 + hb}, 4), furMat, fur)
	}
	p.Add(roundRectS(30, int(5+hb), 36, int(8+hb), 1.4), d.Tie, Opt{Group: dgTie, Shade: 1})
	// drooping ear of layered locks with apricot tips
	p.Add(lockS(vec{31, 9 + hb}, vec{27, 15 + hb}, vec{29, 25 + hb}, 7), furMat, Opt{Group: dgEar, Shade: 2, Strand: true})
	p.Add(lockS(vec{30, 13 + hb}, vec{28, 19 + hb}, vec{30.5, 25 + hb}, 4), furCream, Opt{Group: dgEar, Shade: 1, Strand: true})
	c := func(x, y, rx, ry float64, m Mat, t Tone) {
		p.Add(ellipseS(x, y+hb, rx, ry), m, Opt{Group: dgHead, Flat: true, FlatT: t, NoLine: true})
	}
	c(38.5, 12.5, 1.6, 2, eyeMat, ToneDeep)
	c(38, 11.7, 0.6, 0.6, eyeMat, ToneHi)
	c(46, 14.5, 1.8, 1.5, noseMat, ToneBase)
	c(45.5, 14, 0.5, 0.5, noseMat, ToneHi)
	if carrying {
		p.Add(capsuleS(vec{41, 19.5 + hb}, vec{45, 19 + hb}, 0.6), furCream, Opt{Group: dgHead, Flat: true, FlatT: ToneDeep, NoLine: true})
		return
	}
	p.Add(capsuleS(vec{41, 19.5 + hb}, vec{46, 19 + hb}, 0.7), mouthMat, Opt{Group: dgHead, Flat: true, FlatT: ToneLine, NoLine: true})
	p.Add(ellipseS(43.5, 21.5+hb, 1.8, 2.3), tongueMat, Opt{Group: dgHead + 10, Shade: 1})
}

// DogSheet renders a dog in the internal/art/sheet layout.
func (d DogLook) DogSheet() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, sheet.DogSheetW, sheet.DogSheetH))
	for i, g := range runCycle {
		r := sheet.DogRun(i)
		Blit(out, d.DogFrame(g, false), r.Min.X, r.Min.Y)
		r = sheet.DogCarry(i)
		Blit(out, d.DogFrame(g, true), r.Min.X, r.Min.Y)
	}
	r := sheet.DogHero()
	Blit(out, d.Hero(), r.Min.X, r.Min.Y)
	return out
}
