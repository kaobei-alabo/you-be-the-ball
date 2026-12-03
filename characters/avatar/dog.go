package avatar

import "image"

// DogLook is what tells the two Maltese apart: the hair-tie colour on the
// topknot (dog1 blue, dog2 red) and its style [spec 9, 16.1].
type DogLook struct {
	ID   string // also its sprite file's name in the games that draw it
	Tie  Mat
	Palm bool // palm-tree topknot (dog2); otherwise a ponytail (dog1)
}

// Dogs are the two shared extras' looks [spec Q15]: the boss's dog (blue
// tie, ponytail) and banwan's (red tie, palm-tree topknot). Like the other
// extras they are for games to use, not for players to pick.
var Dogs = [2]DogLook{
	{ID: "dog1_boss", Tie: DogTieBlue},
	{ID: "dog2_banwan", Tie: DogTieRed, Palm: true},
}

// Dog side-view materials.
var (
	furMat   = NewMat(0xffffff, 0xf2ece4, 0xdacdc6, 0xb8a6a8, 0x6c5a58)
	furCream = NewMat(0xfaead8, 0xecd2b4, 0xd2ae8c, 0xb08a6c, 0x6c5a58)
)

// Gait is one run frame: x of each foot (back far, back near, front far,
// front near), how high each foot is lifted, and the body's vertical bob.
type Gait struct {
	feet [4]float64
	lift [4]float64
	bob  float64
}

// RunCycle is a 4-frame gallop: stretched, gathered (airborne), landing,
// pushing off.
var RunCycle = [4]Gait{
	{feet: [4]float64{6, 10, 34, 38}, lift: [4]float64{0, 2, 2, 0}, bob: 0},
	{feet: [4]float64{12, 16, 26, 30}, lift: [4]float64{2, 3, 3, 2}, bob: -2},
	{feet: [4]float64{10, 14, 30, 34}, lift: [4]float64{2, 0, 0, 2}, bob: 0},
	{feet: [4]float64{8, 12, 32, 36}, lift: [4]float64{0, 0, 2, 2}, bob: -1},
}

const dogGround = float64(DogH - 2) // paw bottom; the outline takes the row below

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

// Frame draws one DogW×DogH side-view frame facing right. carrying raises
// the head and closes the mouth (what is carried is the game's to draw).
func (d DogLook) Frame(g Gait, carrying bool) *image.RGBA {
	p := NewPainter(DogW, DogH)
	b := g.bob
	fur := Opt{Group: dgBody, Shade: 2, Strand: true}
	for i, fx := range g.feet { // far legs, then body, then near legs
		if i == 1 || i == 3 {
			continue
		}
		dogLeg(p, fx, g.lift[i], b, dgLegFar, furMat)
	}
	p.Add(Lock(Vec{9, 17 + b}, Vec{1, 12 + b}, Vec{5, 5 + b}, 7), furMat, Opt{Group: dgTail, Shade: 2, Strand: true})
	p.Add(Lock(Vec{9, 16 + b}, Vec{4, 8 + b}, Vec{9, 4 + b}, 5), furMat, Opt{Group: dgTail, Shade: 1, Strand: true})
	p.Add(Ellipse(21, 20+b, 15, 7.6), furMat, fur)
	for i, x := range []float64{30, 24, 18, 12} { // locks flowing back off the spine
		drop := 27.5 + float64(i%2)*1.5
		p.Add(Lock(Vec{x, 14 + b}, Vec{x - 1, 21 + b}, Vec{x - 4, drop + b}, 6.5-float64(i%2)), furMat, fur)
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
	p.Add(Capsule(Vec{x + 1.5, 22 + b}, Vec{x + 1.5, foot - 1.5}, 2.2), m, Opt{Group: g, Shade: 1})
	p.Add(Ellipse(x+2.2, foot-1, 2.8, 1.8), furCream, Opt{Group: g, Shade: 1})
}

func (d DogLook) dogHead(p *Painter, b float64, carrying bool) {
	hb := b
	if carrying {
		hb -= 2
	}
	fur := Opt{Group: dgHead, Shade: 2, Strand: true}
	p.Add(Ellipse(35, 13+hb, 9.2, 8.6), furMat, fur)
	p.Add(Ellipse(42, 16.5+hb, 4.6, 3.6), furMat, fur) // muzzle
	p.Add(Lock(Vec{40, 18 + hb}, Vec{41, 21 + hb}, Vec{39, 24 + hb}, 4), furMat, fur)
	if d.Palm {
		for _, t := range []Vec{{26, 4}, {29, 1.5}, {34, 1}, {39, 2}, {42, 5}} {
			p.Add(Lock(Vec{33.5, 6.5 + hb}, Vec{33 + (t.X-33)*0.4, 3 + hb}, Vec{t.X, t.Y + hb}, 3.6), furMat, fur)
		}
	} else {
		p.Add(Lock(Vec{34, 6 + hb}, Vec{36, 0 + hb}, Vec{28, 1 + hb}, 5), furMat, fur)
		p.Add(Lock(Vec{33, 6 + hb}, Vec{30, 3 + hb}, Vec{25, 5 + hb}, 4), furMat, fur)
	}
	p.Add(RoundBox(30, int(5+hb), 36, int(8+hb), 1.4), d.Tie, Opt{Group: dgTie, Shade: 1})
	// drooping ear of layered locks with apricot tips
	p.Add(Lock(Vec{31, 9 + hb}, Vec{27, 15 + hb}, Vec{29, 25 + hb}, 7), furMat, Opt{Group: dgEar, Shade: 2, Strand: true})
	p.Add(Lock(Vec{30, 13 + hb}, Vec{28, 19 + hb}, Vec{30.5, 25 + hb}, 4), furCream, Opt{Group: dgEar, Shade: 1, Strand: true})
	c := func(x, y, rx, ry float64, m Mat, t Tone) {
		p.Add(Ellipse(x, y+hb, rx, ry), m, Opt{Group: dgHead, Flat: true, FlatT: t, NoLine: true})
	}
	c(38.5, 12.5, 1.6, 2, eyeMat, ToneDeep)
	c(38, 11.7, 0.6, 0.6, eyeMat, ToneHi)
	c(46, 14.5, 1.8, 1.5, noseMat, ToneBase)
	c(45.5, 14, 0.5, 0.5, noseMat, ToneHi)
	if carrying {
		p.Add(Capsule(Vec{41, 19.5 + hb}, Vec{45, 19 + hb}, 0.6), furCream, Opt{Group: dgHead, Flat: true, FlatT: ToneDeep, NoLine: true})
		return
	}
	p.Add(Capsule(Vec{41, 19.5 + hb}, Vec{46, 19 + hb}, 0.7), mouthMat, Opt{Group: dgHead, Flat: true, FlatT: ToneLine, NoLine: true})
	p.Add(Ellipse(43.5, 21.5+hb, 1.8, 2.3), Tongue, Opt{Group: dgHead + 10, Shade: 1})
}
