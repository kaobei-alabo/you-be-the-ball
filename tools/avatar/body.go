package main

// Body geometry in a 20×28 character frame. The head grid covers rows
// 0..14; the body hangs below it and the shoes touch row GroundRow, leaving
// the last row for the outline.
const (
	BodyTop   = 15 // first shirt row
	GroundRow = 26 // last shoe row
	shirtRows = 7  // rows 15..21 incl. hands
)

// Outfit is the clothing palette of one character.
type Outfit struct {
	Kind  string // roster.Outfits
	Shirt Ramp   // shirt / jacket
	Skin  Ramp
	Pants Ramp
}

// Pose describes one body frame.
type Pose struct {
	View         View
	Bob          int  // whole upper body shifted down (contact frames)
	LiftL, LiftR int  // front/back: raise that foot
	ArmL, ArmR   int  // front/back: hand dy (+ lower, swung toward camera)
	Stride       int  // side: -1, 0, +1 leg spread
	Limp         bool // carried: legs together, toes down
	HeadDY       int  // extra head drop
	Eyes         Eyes
}

func drawBody(c *Canvas, p Pose, o Outfit) {
	by := BodyTop + p.Bob
	switch p.View {
	case ViewSide:
		drawLegsSide(c, by, p, o)
		drawTorsoSide(c, by, p, o)
	default:
		drawLegsFront(c, by, p, o)
		drawTorsoFront(c, by, p, o)
	}
}

func drawLegsFront(c *Canvas, by int, p Pose, o Outfit) {
	top := by + shirtRows
	leg := func(x0, lift int, toeX int) {
		foot := GroundRow - lift
		if p.Limp {
			foot = GroundRow
		}
		for y := top; y <= foot-2; y++ {
			c.Set(x0, y, o.Pants, ToneMid)
			c.Set(x0+1, y, o.Pants, ToneMid)
			c.Set(x0+2, y, o.Pants, ToneMid)
			c.Set(x0+3, y, o.Pants, ToneDark)
		}
		c.Set(x0, top, o.Pants, ToneLight)
		// shoes: 2 rows, the toe pokes 1 px outward on the ground row
		c.Rect(x0, foot-1, x0+3, foot-1, InkOf(shoeRamp, ToneMid))
		c.Set(x0, foot-1, shoeRamp, ToneLight)
		if p.Limp {
			c.Rect(x0+1, foot, x0+2, foot, InkOf(shoeRamp, ToneDark))
			return
		}
		c.Rect(x0, foot, x0+3, foot, InkOf(shoeRamp, ToneDark))
		c.Set(toeX, foot, shoeRamp, ToneDark)
	}
	leg(6, p.LiftL, 5)
	leg(10, p.LiftR, 14)
	if p.View == ViewBack { // the back view has no toes
		c.Erase(5, GroundRow-p.LiftL)
		c.Erase(14, GroundRow-p.LiftR)
	}
}

func drawTorsoFront(c *Canvas, by int, p Pose, o Outfit) {
	sh := o.Shirt
	// torso
	for y := by; y < by+shirtRows; y++ {
		c.Set(6, y, sh, ToneDark)
		c.Set(7, y, sh, ToneLight)
		for x := 8; x <= 12; x++ {
			c.Set(x, y, sh, ToneMid)
		}
		c.Set(13, y, sh, ToneDark)
	}
	c.Rect(6, by, 13, by, InkOf(sh, ToneLight))
	c.Rect(7, by+shirtRows-1, 12, by+shirtRows-1, InkOf(sh, ToneDark))
	// arms: 2 px wide, hand at the bottom
	arm := func(x0, dy int, left bool) {
		end := by + shirtRows - 2 + dy
		for y := by + 1; y <= end; y++ {
			if left {
				c.Set(x0, y, sh, ToneLight)
				c.Set(x0+1, y, sh, ToneMid)
			} else {
				c.Set(x0, y, sh, ToneMid)
				c.Set(x0+1, y, sh, ToneDark)
			}
		}
		c.Set(x0, end+1, o.Skin, ToneMid)
		c.Set(x0+1, end+1, o.Skin, ToneDark)
	}
	arm(4, p.ArmL, true)
	arm(14, p.ArmR, false)
	c.Set(5, by, sh, ToneLight)
	c.Set(14, by, sh, ToneMid)
	if p.View == ViewFront {
		drawOutfitFront(c, by, o)
	} else {
		drawOutfitBack(c, by, o)
	}
}

func drawOutfitFront(c *Canvas, by int, o Outfit) {
	sh := o.Shirt
	switch o.Kind {
	case "tee":
		c.Rect(8, by, 11, by, InkOf(o.Skin, ToneDark))
		c.Rect(9, by+1, 10, by+1, InkOf(o.Skin, ToneDark))
	case "shirt":
		c.Rect(9, by, 10, by, InkOf(o.Skin, ToneDark))
		c.Set(7, by, whiteRamp, ToneLight)
		c.Set(8, by, whiteRamp, ToneMid)
		c.Set(11, by, whiteRamp, ToneMid)
		c.Set(12, by, whiteRamp, ToneDark)
		for y := by + 2; y < by+shirtRows-1; y += 2 {
			c.Set(10, y, sh, ToneDark)
		}
	case "hoodie":
		c.Rect(7, by, 12, by, InkOf(sh, ToneDark))
		c.Rect(9, by, 10, by, InkOf(o.Skin, ToneDark))
		c.Set(8, by+1, whiteRamp, ToneLight)
		c.Set(8, by+2, whiteRamp, ToneMid)
		c.Set(11, by+1, whiteRamp, ToneLight)
		c.Set(11, by+2, whiteRamp, ToneMid)
		c.Rect(8, by+4, 11, by+4, InkOf(sh, ToneDark))
	case "suit", "blazer":
		// white shirt V between dark lapels
		c.Rect(8, by, 11, by, InkOf(whiteRamp, ToneLight))
		c.Rect(9, by+1, 10, by+2, InkOf(whiteRamp, ToneLight))
		c.Set(8, by+1, sh, ToneDark)
		c.Set(11, by+1, sh, ToneDark)
		c.Set(8, by+2, sh, ToneDark)
		c.Set(11, by+2, sh, ToneDark)
		c.Rect(9, by+3, 10, by+3, InkOf(sh, ToneDark))
		if o.Kind == "suit" {
			c.Set(9, by, tieRamp, ToneLight)
			c.Set(10, by, tieRamp, ToneMid)
			c.Set(9, by+1, tieRamp, ToneMid)
			c.Set(10, by+1, tieRamp, ToneDark)
			c.Set(9, by+2, tieRamp, ToneMid)
			c.Set(10, by+2, tieRamp, ToneDark)
			c.Set(9, by+3, tieRamp, ToneDark)
			c.Set(10, by+3, tieRamp, ToneDark)
		}
		c.Set(10, by+5, sh, ToneDark) // button
	}
}

func drawOutfitBack(c *Canvas, by int, o Outfit) {
	sh := o.Shirt
	switch o.Kind {
	case "hoodie":
		c.Rect(7, by, 12, by+1, InkOf(sh, ToneDark))
		c.Rect(8, by, 11, by, InkOf(sh, ToneMid))
	case "suit", "blazer":
		for y := by + 3; y < by+shirtRows-1; y++ {
			c.Set(9, y, sh, ToneDark)
		}
	case "shirt":
		c.Rect(8, by, 11, by, InkOf(sh, ToneDark))
	}
}

func drawLegsSide(c *Canvas, by int, p Pose, o Outfit) {
	top := by + shirtRows
	leg := func(x0 int, near bool) {
		t := ToneDark
		if near {
			t = ToneMid
		}
		for y := top; y <= GroundRow-2; y++ {
			c.Set(x0, y, o.Pants, t)
			c.Set(x0+1, y, o.Pants, t)
			c.Set(x0+2, y, o.Pants, ToneDark)
		}
		if near {
			c.Set(x0, top, o.Pants, ToneLight)
		}
		st := ToneMid
		if !near {
			st = ToneDark
		}
		c.Rect(x0, GroundRow-1, x0+2, GroundRow-1, InkOf(shoeRamp, st))
		c.Rect(x0, GroundRow, x0+3, GroundRow, InkOf(shoeRamp, ToneDark))
		if near {
			c.Set(x0, GroundRow-1, shoeRamp, ToneLight)
		}
	}
	switch p.Stride {
	case 1:
		leg(6, false)
		leg(11, true)
	case -1:
		leg(11, false)
		leg(6, true)
	default:
		if p.Limp {
			leg(9, true)
			return
		}
		leg(8, false)
		leg(10, true)
	}
}

func drawTorsoSide(c *Canvas, by int, p Pose, o Outfit) {
	sh := o.Shirt
	for y := by; y < by+shirtRows; y++ {
		c.Set(7, y, sh, ToneLight)
		for x := 8; x <= 11; x++ {
			c.Set(x, y, sh, ToneMid)
		}
		c.Set(12, y, sh, ToneDark)
	}
	c.Rect(8, by, 12, by, InkOf(sh, ToneLight))
	c.Erase(7, by)
	c.Rect(8, by+shirtRows-1, 12, by+shirtRows-1, InkOf(sh, ToneDark))
	switch o.Kind {
	case "suit", "blazer":
		c.Rect(11, by, 12, by+2, InkOf(whiteRamp, ToneLight))
		if o.Kind == "suit" {
			c.Set(12, by+1, tieRamp, ToneMid)
			c.Set(12, by+2, tieRamp, ToneDark)
		}
	case "hoodie":
		c.Rect(7, by, 8, by+1, InkOf(sh, ToneDark))
		c.Set(12, by+1, whiteRamp, ToneLight)
	case "shirt":
		c.Set(11, by, whiteRamp, ToneLight)
		c.Set(12, by, whiteRamp, ToneMid)
	case "tee":
		c.Set(12, by, o.Skin, ToneDark)
	}
	// near arm swings opposite to the near leg
	ax := 9 - p.Stride
	end := by + shirtRows - 2
	for y := by + 1; y <= end; y++ {
		c.Set(ax, y, sh, ToneLight)
		c.Set(ax+1, y, sh, ToneMid)
		c.Set(ax+2, y, sh, ToneDark)
	}
	c.Set(ax, end+1, o.Skin, ToneMid)
	c.Set(ax+1, end+1, o.Skin, ToneDark)
}
