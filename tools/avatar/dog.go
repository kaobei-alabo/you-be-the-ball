package main

import (
	"image"

	"you-be-the-ball-cpn/internal/art/sheet"
)

// DogLook is what tells the two Maltese apart: the hair-tie colour on the
// topknot (dog1 blue, dog2 red) [spec 9].
type DogLook struct {
	Tie Ramp
}

// Dogs in sheet.DogIDs order.
var dogLooks = [2]DogLook{{Tie: dogTieBlue}, {Tie: dogTieRed}}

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

// Hero draws the 48×48 front-facing Maltese for the cinematic.
func (d DogLook) Hero() *image.RGBA {
	c := NewCanvas(sheet.HeroW, sheet.HeroH)
	c.Ellipse(24, 36, 13, 9.5, furRamp)  // body
	c.Ellipse(17.5, 44, 4, 2.6, furRamp) // paws
	c.Ellipse(30.5, 44, 4, 2.6, furRamp)
	c.Set(17, 45, furRamp, ToneDark)
	c.Set(30, 45, furRamp, ToneDark)
	c.Ellipse(12, 27, 4.6, 10, furRamp) // long drooping ears
	c.Ellipse(36, 27, 4.6, 10, furRamp)
	for x := 9; x <= 15; x += 2 { // apricot, tufted ear tips
		c.Set(x, 36, furCream, ToneMid)
		c.Set(x+1, 35, furCream, ToneDark)
		c.Set(x+24, 36, furCream, ToneMid)
		c.Set(x+23, 35, furCream, ToneDark)
	}
	c.Ellipse(24, 20, 12.5, 11.5, furRamp)        // head
	c.Ellipse(24, 6.5, 5, 5, furRamp)             // topknot
	c.Rect(21, 10, 27, 11, InkOf(d.Tie, ToneMid)) // hair tie
	c.Rect(21, 10, 23, 10, InkOf(d.Tie, ToneLight))
	c.Rect(25, 11, 27, 11, InkOf(d.Tie, ToneDark))
	c.Ellipse(24, 27, 7, 4.8, furRamp) // muzzle
	// apricot tear marks under the eyes
	for _, ex := range []int{17, 30} {
		c.Set(ex, 23, furCream, ToneMid)
		c.Set(ex+1, 23, furCream, ToneMid)
		c.Set(ex+1, 24, furCream, ToneDark)
	}
	// big round eyes with a highlight
	eye := Ink{eyeDark, eyeDark}
	for _, ex := range []int{16, 29} {
		c.Rect(ex, 18, ex+2, 21, eye)
		c.Put(ex-1, 19, eye)
		c.Put(ex+3, 19, eye)
		c.Put(ex-1, 20, eye)
		c.Put(ex+3, 20, eye)
		c.Put(ex, 18, InkOf(whiteRamp, ToneLight))
	}
	// nose
	c.Rect(22, 23, 26, 24, InkOf(noseRamp, ToneMid))
	c.Rect(23, 25, 25, 25, InkOf(noseRamp, ToneMid))
	c.Put(23, 23, InkOf(noseRamp, ToneLight))
	// open mouth and tongue
	c.Rect(22, 27, 26, 27, InkOf(noseRamp, ToneMid))
	c.Rect(23, 28, 25, 31, InkOf(tongueRamp, ToneMid))
	c.Put(23, 28, InkOf(tongueRamp, ToneLight))
	c.Rect(24, 30, 25, 31, InkOf(tongueRamp, ToneDark))
	c.Put(24, 29, InkOf(tongueRamp, ToneDark))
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
