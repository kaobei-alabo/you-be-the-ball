package main

import "fmt"

// View is which way a head or body faces. Left is drawn as Side and
// mirrored, so parts only exist for three views.
type View int

const (
	ViewFront View = iota
	ViewBack
	ViewSide // facing right
)

// Eyes is how the eyes are drawn.
type Eyes int

const (
	EyesOpen Eyes = iota
	EyesClosed
)

// Head geometry at rest, in frame pixels. The face is a rounded square
// (Gather-style chibi), 22 px wide, rows 9..31; eyes are 4×4 at rows
// 21..24, brows at 18..19, the nose hint at 26 and the mouth at 28..30.
const (
	EyeRow   = 21
	EyeLX    = 13 // left eye's first column; the right eye mirrors it
	EyeSideX = 25
	BrowRow  = 18
	MouthRow = 28
)

func faceShape(v View) Shape {
	if v == ViewSide {
		return or(roundRectS(11, 9, 31, 31, 8), ellipseS(31.6, 25.6, 1.4, 1.5))
	}
	return roundRectS(9, 9, 30, 31, 8)
}

// earShapes are the ears visible in view v.
func earShapes(v View) []Shape {
	if v == ViewSide {
		return []Shape{ellipseS(16.5, 22.5, 2.3, 3.1)}
	}
	return []Shape{ellipseS(8.7, 22.5, 2.3, 3.1), ellipseS(31.3, 22.5, 2.3, 3.1)}
}

// drawFaceBase paints the ears and face shapes.
func (f figure) drawFaceBase() {
	a := f.a
	v := f.pos.View
	if v != ViewSide {
		for _, e := range earShapes(v) {
			f.p.Add(e, a.Skin, Opt{Group: gEar, Shade: 1})
		}
	}
	f.p.Add(faceShape(v), a.Skin, Opt{Group: gFace, Shade: 2})
}

// drawEarSide paints the side-view ear over the hair, unless hair covers it.
func (f figure) drawEarSide() {
	f.p.Add(earShapes(ViewSide)[0], f.a.Skin, Opt{Group: gEar, Shade: 1})
	f.line(16, 22, 16, 23, f.a.Skin, ToneDeep, gEar)
}

// Face detail masks. k lash/pupil, w catch-light, i iris, b brow,
// n nose shade, m mouth, M mouth corner, t teeth, T tongue, c blush.
var (
	eyeOpen = []string{
		".kk.",
		"kwkk",
		"kkik",
		".kk.",
	}
	eyeLashL   = []string{"k...", "....", "....", "...."} // outer lash for long-haired looks
	eyeClosed  = []string{"....", "....", "kkkk", "...."}
	eyeSide    = []string{".kk", "wkk", "kik", ".kk"}
	eyeSideCl  = []string{"...", "...", "kkk", "..."}
	browFront  = []string{".bbb", "b..."}
	browSide   = []string{"bbb"}
	noseFront  = []string{"n", "n"}
	mouthFlat  = []string{"MmmM"}
	mouthSmile = []string{"M....M", ".mmmm."}
	mouthGrin  = []string{"MMMMMM", "MttttM", ".MTTM."}
	mouthSideN = []string{"mM"}
	mouthSideS = []string{"M.", "mm"}
	mouthSideG = []string{"MMM", "ttM", "MM."}
	blush      = []string{"cc"}
)

// drawFaceDetails stamps eyes, brows, nose, mouth and blush onto the
// rendered canvas, only over face pixels (so bangs stay on top).
func (f figure) drawFaceDetails(c *Canvas, headDY int) {
	a := f.a
	v := f.pos.View
	if v == ViewBack {
		return
	}
	onFace := func(x, y int) bool { return f.p.GroupAt(x, y) == gFace || f.p.GroupAt(x, y) == gBeard }
	lg := Legend{
		'k': {eyeMat.Deep, eyeMat.Line}, 'w': {eyeMat.Hi, eyeMat.Line}, 'i': {eyeMat.Base, eyeMat.Line},
		'b': {a.Hair.Deep, a.Hair.Line}, 'n': InkOf(a.Skin, ToneShade),
		'm': InkOf(mouthMat, ToneDeep), 'M': InkOf(a.Skin, ToneDeep),
		't': InkOf(mouthMat, ToneHi), 'T': InkOf(tongueMat, ToneBase), 'c': {blushCol, a.Skin.Line},
	}
	y := headDY
	closed := f.pos.Eyes == EyesClosed
	expr := a.Look.Expression
	if v == ViewSide {
		eye := eyeSide
		if closed {
			eye = eyeSideCl
		}
		c.Mask(EyeSideX, EyeRow+y, eye, lg, onFace)
		c.Mask(EyeSideX, BrowRow+1+y, browSide, lg, onFace)
		mouth := map[string][]string{"neutral": mouthSideN, "smile": mouthSideS, "grin": mouthSideG}[expr]
		c.Mask(28, MouthRow+y, mouth, lg, onFace)
		if expr != "neutral" {
			c.Mask(23, 26+y, blush, lg, onFace)
		}
		return
	}
	eye := eyeOpen
	if closed {
		eye = eyeClosed
	}
	c.Mask(EyeLX, EyeRow+y, eye, lg, onFace)
	c.Mask(39-EyeLX-3, EyeRow+y, mirrorRows(eye), lg, onFace)
	if a.Lashes && !closed {
		c.Mask(EyeLX-1, EyeRow+y, eyeLashL, lg, onFace)
		c.Mask(39-EyeLX-3+1, EyeRow+y, mirrorRows(eyeLashL), lg, onFace)
	}
	c.Mask(EyeLX, BrowRow+y, browFront, lg, onFace)
	c.Mask(39-EyeLX-3, BrowRow+y, mirrorRows(browFront), lg, onFace)
	c.Mask(20, 25+y, noseFront, lg, onFace)
	switch expr {
	case "smile":
		c.Mask(17, MouthRow+y, mouthSmile, lg, onFace)
	case "grin":
		c.Mask(17, MouthRow+y, mouthGrin, lg, onFace)
	default:
		c.Mask(18, MouthRow+1+y, mouthFlat, lg, onFace)
	}
	if expr != "neutral" {
		c.Mask(11, 26+y, blush, lg, onFace)
		c.Mask(27, 26+y, blush, lg, onFace)
	}
}

// mirrorRows flips a mask left to right.
func mirrorRows(rows []string) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		b := []rune(r)
		for l, h := 0, len(b)-1; l < h; l, h = l+1, h-1 {
			b[l], b[h] = b[h], b[l]
		}
		out[i] = string(b)
	}
	return out
}

// Beards use the hair material. Coordinates are the rest head.
func (f figure) drawBeard() {
	a := f.a
	style := a.Look.Beard
	if style == "none" || f.pos.View == ViewBack {
		return
	}
	shapes, ok := beardShapes(style, f.pos.View)
	if !ok {
		panic(fmt.Sprintf("beard: no part for %q", style))
	}
	for _, s := range shapes {
		f.p.Add(and(s, faceOrChin(f.pos.View)), a.Hair, Opt{Group: gBeard, Shade: 1, NoLine: true, Strand: true})
	}
	if style == "moustache" || style == "stubble" {
		stub := and(faceShape(f.pos.View), jaw(f.pos.View), func(v vec) bool { return (int(v.X)+2*int(v.Y))%3 == 0 })
		f.p.Add(stub, a.Stubble, Opt{Group: gFace, Flat: true, NoLine: true})
	}
}

// faceOrChin lets a beard hang a little below the chin.
func faceOrChin(v View) Shape {
	if v == ViewSide {
		return or(faceShape(v), ellipseS(27, 31, 4, 3))
	}
	return or(faceShape(v), ellipseS(20, 31, 5, 3.5))
}

// jaw is the lower face where stubble grows.
func jaw(v View) Shape {
	if v == ViewSide {
		return and(below(25.5), rightOf(18), minus(rightOf(0), ellipseS(27, 25, 3, 2.5)))
	}
	return and(below(25.5), minus(rightOf(0), ellipseS(20, 25, 5, 2.5)))
}

func beardShapes(style string, v View) ([]Shape, bool) {
	side := v == ViewSide
	moustache := capsuleS(vec{17.2, 27.4}, vec{22.8, 27.4}, 0.85)
	if side {
		moustache = capsuleS(vec{27, 27.5}, vec{31, 27.3}, 1.1)
	}
	switch style {
	case "goatee":
		if side {
			return []Shape{moustache, ellipseS(28.5, 31, 2.8, 2.6), capsuleS(vec{27.5, 28}, vec{28, 30.5}, 0.8)}, true
		}
		return []Shape{
			moustache, ellipseS(20, 31.5, 2.5, 2.4),
			capsuleS(vec{17.2, 28}, vec{17.8, 30}, 0.5), capsuleS(vec{22.8, 28}, vec{22.2, 30}, 0.5),
		}, true
	case "full":
		if side {
			return []Shape{and(below(21), rightOf(17.5), minus(rightOf(0), ellipseS(27.5, 25, 4.5, 3.5))), moustache}, true
		}
		return []Shape{minus(and(faceShape(v), below(21)), ellipseS(20, 24.5, 8, 4.2)), moustache}, true
	case "moustache":
		return []Shape{moustache}, true
	case "stubble":
		return nil, true
	}
	return nil, false
}

// Glasses are stamped over the eyes. f frame, l lens tint, s shine,
// L/D/H tinted lens tones.
var (
	glassesFront = map[string][]string{
		"rect": {
			"fffffff",
			"f.....f",
			"f.....f",
			"f.....f",
			"fs....f",
			"fffffff",
		},
		"round": {
			".fffff.",
			"f.....f",
			"f.....f",
			"f.....f",
			"fs....f",
			".fffff.",
		},
		"shades": {
			"fffffff",
			"fHLLLLf",
			"fLLLLLf",
			"fLLLLDf",
			".fLLDf.",
			"..fff..",
		},
	}
	glassesSide = map[string][]string{
		"rect":   {"ffffff", "f....f", "f....f", "f....f", "fs...f", "ffffff"},
		"round":  {".ffff.", "f....f", "f....f", "f....f", "fs...f", ".ffff."},
		"shades": {"ffffff", "fHLLLf", "fLLLLf", "fLLLDf", ".fLDf.", "..ff.."},
	}
)

func (f figure) drawGlasses(c *Canvas, headDY int) {
	style := f.a.Look.Glasses
	if style == "none" || f.pos.View == ViewBack {
		return
	}
	lg := Legend{
		'f': {glassFrame, glassFrame}, 's': {lensShine, glassFrame}, 'l': {lensTint, glassFrame},
		'H': InkOf(shadeLens, ToneHi), 'L': InkOf(shadeLens, ToneBase), 'D': InkOf(shadeLens, ToneDeep),
	}
	frame := Ink{glassFrame, glassFrame}
	y := EyeRow - 1 + headDY
	if f.pos.View == ViewSide {
		c.Mask(EyeSideX-1, y, glassesSide[style], lg, nil)
		for x := 18; x < EyeSideX-1; x++ {
			c.Put(x, y+1, frame)
		}
		return
	}
	m := glassesFront[style]
	c.Mask(EyeLX-2, y, m, lg, nil)
	c.Mask(39-EyeLX-3-1, y, mirrorRows(m), lg, nil)
	for _, x := range []int{18, 19, 20, 21, 9, 10, 29, 30} {
		c.Put(x, y+1, frame)
	}
}
