package main

// Body geometry in a 40×56 character frame [spec 16.1]. The frame's centre
// line is x = 20 (between columns 19 and 20), so a part at column x mirrors
// to column 39-x. The head fills rows ~2..31, the torso 32..45, legs below,
// and the shoes touch row GroundRow, leaving the last row for the outline.
const (
	frameCX   = 20.0
	TorsoTop  = 32
	HipRow    = 44
	GroundRow = 54
)

// Layer groups: parts of different groups get a line between them.
const (
	gBackHair = iota + 1
	gArmFar
	gLegL
	gLegR
	gShoeL
	gShoeR
	gSkirt
	gTorso
	gInner
	gCollar
	gTie
	gNeck
	gArmL
	gArmR
	gHandL
	gHandR
	gBodyAcc
	gEar
	gFace
	gBeard
	gHair
	gHat
	gHeadAcc
	gBodyAcc2
	gHat2
	gHeadAcc2
)

// Pose describes one body frame.
type Pose struct {
	View         View
	Bob          int  // whole upper body shifted down (contact frames)
	LiftL, LiftR int  // front/back: raise that foot
	ArmL, ArmR   int  // front/back: hand dy (+ lower, swung toward camera)
	Stride       int  // side: -1, 0, +1 leg spread
	Limp         bool // carried / ball: legs together, toes down
	HeadDY       int  // extra head drop
	Eyes         Eyes
}

// figure is everything a frame is drawn from.
type figure struct {
	p   *Painter
	a   Avatar
	pos Pose
}

// legs paints both legs and shoes for the front and back views.
func (f figure) legsFront() {
	a := f.a
	for i, side := range []struct {
		x0, x1, toe int
		lift        int
		leg, shoe   int
	}{
		{14, 19, 13, f.pos.LiftL, gLegL, gShoeL},
		{20, 25, 26, f.pos.LiftR, gLegR, gShoeR},
	} {
		lift := side.lift
		if f.pos.Limp {
			lift = 0
		}
		foot := GroundRow - lift
		f.leg(side.x0, side.x1, foot-4, side.leg, i == 0)
		x0, x1 := side.x0, side.x1
		if f.pos.View == ViewFront && !f.pos.Limp {
			x0, x1 = min(x0, side.toe), max(x1, side.toe)
		}
		shoeTop := foot - 3
		if f.pos.Limp {
			x0, x1, shoeTop = side.x0+1, side.x1-1, foot-4
		}
		f.p.Add(roundRectS(x0, shoeTop, x1, foot, 1.6), a.Shoes, Opt{Group: side.shoe})
		if f.pos.View == ViewFront {
			f.p.Add(rectS(x0+1, foot, x1-1, foot), a.Shoes, Opt{Group: side.shoe, Flat: true, FlatT: ToneDeep, NoLine: true})
			f.p.Add(rectS(x0+1, shoeTop+1, x0+2, shoeTop+1), a.Shoes, Opt{Group: side.shoe, Flat: true, FlatT: ToneHi, NoLine: true})
		}
	}
}

// leg is one leg from the hip down to footTop, in pants, shorts or a skirt.
func (f figure) leg(x0, x1, footTop, group int, left bool) {
	a := f.a
	top := HipRow
	switch a.Look.Legwear {
	case "shorts":
		f.p.Add(rectS(x0+1, top+3, x1-1, footTop), a.Skin, Opt{Group: group, Shade: 1})
		f.p.Add(rectS(x0, top, x1, top+4), a.Pants, Opt{Group: group, Shade: 1, Shadow: 1})
	case "skirt":
		f.p.Add(rectS(x0+1, top+2, x1-1, footTop), a.Skin, Opt{Group: group, Shade: 1})
	default:
		f.p.Add(rectS(x0, top, x1, footTop), a.Pants, Opt{Group: group, Shade: 1})
		fold := x1 - 1
		if left {
			fold = x0 + 2
		}
		f.p.Add(rectS(fold, footTop-2, fold, footTop-1), a.Pants, Opt{Group: group, Flat: true, FlatT: ToneDeep, NoLine: true})
	}
}

// legsSide paints the side-view legs with a stride.
func (f figure) legsSide() {
	a := f.a
	type legAt struct{ x, lift int }
	far, near := legAt{16, 0}, legAt{20, 0}
	switch {
	case f.pos.Limp:
		far, near = legAt{17, 0}, legAt{19, 0}
	case f.pos.Stride > 0:
		far, near = legAt{14, 1}, legAt{22, 0}
	case f.pos.Stride < 0:
		far, near = legAt{22, 0}, legAt{14, 1}
	}
	for i, l := range []legAt{far, near} {
		g := []int{gLegL, gLegR}[i]
		foot := GroundRow - l.lift
		f.leg(l.x, l.x+5, foot-4, g, false)
		toe := l.x + 7
		if f.pos.Limp {
			toe = l.x + 5
		}
		f.p.Add(roundRectS(l.x, foot-3, toe, foot, 1.6), a.Shoes, Opt{Group: g + 2})
		f.p.Add(rectS(l.x+1, foot, toe-1, foot), a.Shoes, Opt{Group: g + 2, Flat: true, FlatT: ToneDeep, NoLine: true})
	}
}

// torsoShape is the upper body outline for the current view, in rest
// coordinates (drawBody offsets the upper body by the bob).
func (f figure) torsoShape() Shape {
	bottom := HipRow + 1
	coat := f.a.Look.Outfit == "coat"
	if f.pos.View == ViewSide {
		if coat {
			return or(roundRectS(14, TorsoTop, 25, bottom, 3), polyS(vec{14, 40}, vec{26, 40}, vec{27, 50}, vec{13, 50}))
		}
		return roundRectS(14, TorsoTop, 25, bottom, 3)
	}
	top := roundRectS(12, TorsoTop, 27, bottom, 3.5)
	if coat { // the coat's flared skirt
		return or(top, polyS(vec{12, 40}, vec{28, 40}, vec{29.5, 50}, vec{10.5, 50}))
	}
	return top
}

// skirt is drawn under the torso, over the legs.
func (f figure) skirt() {
	if f.a.Look.Legwear != "skirt" {
		return
	}
	if f.pos.View == ViewSide {
		f.p.Add(polyS(vec{14, 43}, vec{26, 43}, vec{28, 50}, vec{12, 50}), f.a.Pants, Opt{Group: gSkirt, Shade: 2})
		return
	}
	f.p.Add(polyS(vec{13, 43}, vec{27, 43}, vec{29.5, 50}, vec{10.5, 50}), f.a.Pants, Opt{Group: gSkirt, Shade: 2})
	for _, x := range []int{15, 20, 24} {
		f.p.Add(rectS(x, 47, x, 49), f.a.Pants, Opt{Group: gSkirt, Flat: true, FlatT: ToneDeep, NoLine: true})
	}
}

// neck is the bit of skin between the collar and the chin.
func (f figure) neck() {
	x0 := 17
	if f.pos.View == ViewSide {
		x0 = 18
	}
	f.p.Add(rectS(x0, 29, x0+5, 34), f.a.Skin, Opt{Group: gNeck, Shade: 2})
}

// arm is one arm in the front/back views: shoulder x, hand centre.
type arm struct {
	sx, ex, ey  float64
	gArm, gHand int
}

// armsFront paints both arms.
func (f figure) armsFront() {
	arms := []arm{
		{sx: 11.5, ex: 10.5, ey: 42.5 + float64(f.pos.ArmL), gArm: gArmL, gHand: gHandL},
		{sx: 28.5, ex: 29.5, ey: 42.5 + float64(f.pos.ArmR), gArm: gArmR, gHand: gHandR},
	}
	if f.pos.Limp {
		arms[0].ex, arms[1].ex = 9.5, 30.5
	}
	for _, a := range arms {
		f.armAt(vec{a.sx, 34.5}, vec{a.ex, a.ey}, a.gArm, a.gHand)
	}
}

// armAt paints a sleeve from shoulder to hand with the hand at the end.
func (f figure) armAt(sh, hand vec, gArm, gHand int) {
	a := f.a
	f.p.Add(ellipseS(hand.X, hand.Y, 2.2, 2.3), a.Skin, Opt{Group: gHand, Shade: 1})
	short := a.shortSleeves()
	end := vec{sh.X + (hand.X-sh.X)*0.8, sh.Y + (hand.Y-sh.Y)*0.8}
	if short {
		mid := vec{sh.X + (hand.X-sh.X)*0.42, sh.Y + (hand.Y-sh.Y)*0.42}
		f.p.Add(capsuleS(mid, end, 1.7), a.Skin, Opt{Group: gHand, Shade: 1})
		end = mid
	}
	f.p.Add(capsuleS(sh, end, 2.2), a.Top, Opt{Group: gArm, Shade: 1})
	if a.Look.Pattern != "solid" {
		f.p.Add(and(capsuleS(sh, end, 2.2), a.patternShape()), a.PatternMat, Opt{Group: gArm, Flat: true, NoLine: true})
	}
	if !short { // cuff
		f.p.Add(capsuleS(vec{end.X, end.Y - 0.5}, end, 2.2), a.cuffMat(), Opt{Group: gArm, Flat: true, FlatT: ToneShade, NoLine: true})
	}
	if a.Look.Has("watch") && gArm == gArmL {
		w := vec{end.X, end.Y + 1.2}
		if short {
			w = vec{hand.X + (sh.X-hand.X)*0.15, hand.Y - 2}
		}
		f.p.Add(capsuleS(vec{w.X - 1.6, w.Y}, vec{w.X + 1.6, w.Y}, 0.8), a.WatchMat, Opt{Group: gBodyAcc, NoLine: true, Flat: true, FlatT: ToneShade})
		f.p.Add(rectS(int(w.X)-1, int(w.Y), int(w.X), int(w.Y)), a.WatchMat, Opt{Group: gBodyAcc, NoLine: true, Flat: true, FlatT: ToneHi})
	}
}

// armSide paints the near arm in the side view, swinging with the stride.
func (f figure) armSide(far bool) {
	swing := float64(-f.pos.Stride) * 2.5
	g, gh := gArmR, gHandR
	if far {
		swing, g, gh = -swing, gArmFar, gArmFar
	}
	if f.pos.Limp {
		swing = 0.5
	}
	f.armAt(vec{19.5, 34.5}, vec{19.5 + swing, 42.5}, g, gh)
}

// drawBody paints legs, torso, outfit, arms and body accessories. The
// upper body is shifted down by the pose's bob; the feet stay planted.
func drawBody(f figure) {
	bob := vec{0, float64(f.pos.Bob)}
	if f.pos.View == ViewSide {
		f.p.Off = bob
		f.armSide(true)
		f.p.Off = vec{}
		f.legsSide()
	} else {
		f.legsFront()
	}
	f.p.Off = bob
	f.skirt()
	f.neck()
	f.p.Add(f.torsoShape(), f.a.Top, Opt{Group: gTorso, Shade: 2})
	f.outfit()
	if f.pos.View == ViewSide {
		f.armSide(false)
	} else {
		f.armsFront()
	}
	f.bodyAccessories()
	f.p.Off = vec{}
}
