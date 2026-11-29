package main

import (
	"image"

	"you-be-the-ball-cpn/internal/art/sheet"
)

// DogLook is what tells the two Maltese apart: the hair-tie colour on the
// topknot (dog1 blue, dog2 red) [spec 9].
type DogLook struct {
	Tie   Ramp
	Style heroStyle // the cinematic portrait
}

// Dogs in sheet.DogIDs order.
var dogLooks = [2]DogLook{
	// dog1 (boss, sits on the left): head cocked towards dog2, ponytail
	// flopping over, apricot tear stains and a big tongue.
	{Tie: dogTieBlue, Style: heroStyle{Tie: heroTieBlue, Tilt: 6, Topknot: topknotFlop, Tongue: 2, Blush: true}},
	// dog2 (banwan, sits on the right): leans towards dog1, a palm-tree
	// topknot and a plumed tail.
	{Tie: dogTieRed, Style: heroStyle{Tie: heroTieRed, Tilt: -4, Topknot: topknotFan, Tail: true, Tongue: 1, EarDrop: 6, Socks: true}},
}

// gait is one run frame: x of each foot (back far, back near, front far,
// front near), how high each foot is lifted, and the body's vertical bob.
type gait struct {
	feet [4]int
	lift [4]int
	bob  int
}

// runCycle is a 4-frame gallop: stretched, gathered (airborne), landing,
// pushing off.
var runCycle = [sheet.DogFrames]gait{
	{feet: [4]int{3, 5, 17, 19}, lift: [4]int{0, 1, 1, 0}, bob: 0},
	{feet: [4]int{6, 8, 13, 15}, lift: [4]int{1, 1, 1, 1}, bob: -1},
	{feet: [4]int{5, 7, 15, 17}, lift: [4]int{1, 0, 0, 1}, bob: 0},
	{feet: [4]int{4, 6, 16, 18}, lift: [4]int{0, 0, 1, 1}, bob: 0},
}

const dogGround = sheet.DogH - 2 // last paw row; the outline takes the row below

// DogFrame draws one 24×18 side-view frame facing right. carrying raises
// the head and closes the mouth (the victim is drawn by the renderer).
func (d DogLook) DogFrame(g gait, carrying bool) *image.RGBA {
	c := NewCanvas(sheet.DogW, sheet.DogH)
	b := float64(g.bob)
	hy := 0.0
	if carrying {
		hy = -1
	}
	// far legs first, darker
	for i, fx := range g.feet {
		near := i == 1 || i == 3
		t := ToneDark
		if near {
			t = ToneMid
		}
		top := 11 + g.bob
		foot := dogGround - g.lift[i]
		for y := top; y <= foot; y++ {
			c.Set(fx, y, furRamp, t)
			c.Set(fx+1, y, furRamp, ToneDark)
		}
		if near {
			c.Set(fx, foot, furCream, ToneMid)
		}
	}
	// tail plume, curled up over the back
	c.Ellipse(3.5, 6.5+b, 2.6, 2.4, furRamp)
	c.Set(1, 8+g.bob, furRamp, ToneMid)
	// body with a fluffy, tufted belly
	c.Ellipse(10.5, 10+b, 7.5, 3.8, furRamp)
	for x := 5; x <= 15; x += 3 {
		c.Set(x, 14+g.bob, furRamp, ToneDark)
	}
	// head
	hb := b + hy
	c.Ellipse(17.5, 6.5+hb, 4.6, 4.4, furRamp)
	c.Ellipse(21, 8.2+hb, 2.3, 1.8, furRamp) // muzzle
	// topknot and hair tie
	c.Ellipse(16.8, 1.6+hb, 1.6, 1.6, furRamp)
	ty := int(3 + hb)
	c.Set(16, ty, d.Tie, ToneLight)
	c.Set(17, ty, d.Tie, ToneMid)
	// drooping ear with apricot tips
	c.Ellipse(15.2, 8+hb, 1.6, 3.2, furCream)
	// face
	iy := int(6 + hb)
	c.Put(19, iy, Ink{eyeDark, eyeDark})
	c.Put(19, iy+1, Ink{eyeDark, eyeDark})
	c.Put(23, iy+1, InkOf(noseRamp, ToneMid))
	if carrying {
		c.Put(21, iy+3, InkOf(furCream, ToneDark))
		c.Put(22, iy+3, InkOf(furCream, ToneDark))
	} else {
		c.Put(21, iy+3, InkOf(tongueRamp, ToneMid))
		c.Put(22, iy+3, InkOf(tongueRamp, ToneMid))
		c.Put(21, iy+4, InkOf(tongueRamp, ToneDark))
	}
	return c.Outlined().Image()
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
