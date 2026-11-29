package main

import (
	"image"
	"image/color"

	"you-be-the-ball-cpn/internal/art/sheet"
)

var (
	dogInk     = color.RGBA{0x5a, 0x48, 0x44, 0xff}
	dogNose    = color.RGBA{0x1c, 0x16, 0x20, 0xff}
	dogTongue  = color.RGBA{0xf0, 0x86, 0x9c, 0xff}
	dogApricot = color.RGBA{0xe6, 0xb8, 0x88, 0xff}
	dogFurFall = color.RGBA{0xf4, 0xee, 0xe2, 0xff}
)

// DogLook is derived from a dog photo plus the tie colour that tells the
// two dogs apart.
type DogLook struct {
	Fur color.RGBA
	Tie color.RGBA
}

// SampleDogFur returns the typical fur colour of a front-view dog photo
// (centre of the body), falling back to cream if the sample is unusable.
func SampleDogFur(photo image.Image) color.RGBA {
	b := photo.Bounds()
	r := image.Rect(b.Dx()*3/10, b.Dy()*5/10, b.Dx()*7/10, b.Dy()*8/10)
	c := MedianColor(Crop(photo, r), image.Rect(0, 0, r.Dx(), r.Dy()))
	if Luma(c) < 170 {
		return dogFurFall
	}
	// keep it warm cream rather than pure white so it separates from white UI
	return Mix(c, dogFurFall, 0.5)
}

// legOffsets[frame] = x offsets of {front near, front far, back near, back far} legs.
var legOffsets = [sheet.DogFrames][4]int{
	{3, 2, -3, -2},
	{1, 0, -1, 0},
	{-2, -3, 2, 3},
	{0, 1, 0, -1},
}

// BuildDog renders the 128×48 dog sheet: run row then carry row.
func BuildDog(l DogLook) *image.RGBA {
	out := newImg(sheet.DogSheetW, sheet.DogSheetH)
	for i := 0; i < sheet.DogFrames; i++ {
		r := sheet.DogRun(i)
		Composite(out, drawDog(l, i, false), r.Min.X, r.Min.Y)
		c := sheet.DogCarry(i)
		Composite(out, drawDog(l, i, true), c.Min.X, c.Min.Y)
	}
	return out
}

func drawDog(l DogLook, frame int, carry bool) *image.RGBA {
	img := newImg(sheet.DogW, sheet.DogH)
	fur := l.Fur
	shade := Shade(fur, 0.88)
	ear := Mix(fur, dogApricot, 0.7)
	bob := 0
	if frame%2 == 0 {
		bob = -1
	}
	headLift := 0
	if carry {
		headLift = -1
	}
	// body silhouette, back to front: far legs, tail, body, near legs, head
	legs := legOffsets[frame]
	legY := 18 + bob/2
	drawLeg := func(x0 int, c color.RGBA) {
		Fill(img, rc(x0, legY, 3, 5-bob/2*0), c)
	}
	drawLeg(8+legs[3], shade)
	drawLeg(20+legs[1], shade)
	FillEllipse(img, 5.5, 10.5+float64(bob), 3, 3.5, fur) // tail
	FillEllipse(img, 14, 14+float64(bob), 10, 6, fur)     // body
	drawLeg(10+legs[2], fur)
	drawLeg(22+legs[0], fur)
	hy := 11 + float64(bob+headLift)
	FillEllipse(img, 25, hy, 5.5, 5.5, fur)     // head
	FillEllipse(img, 25, hy-7, 2.5, 3, fur)     // topknot
	FillEllipse(img, 22.5, hy+1.5, 2, 3.5, ear) // drooping ear
	Fill(img, rc(28, int(hy)+1, 3, 3), fur)     // muzzle
	OutlineSame(img, dogInk)
	// details on top of the outline
	tx, ty := 24, int(hy)-3
	Fill(img, rc(tx, ty, 3, 2), l.Tie)
	Put(img, tx+1, ty-1, Shade(l.Tie, 1.1))
	Put(img, 27, int(hy)-1, dogNose) // eye
	Put(img, 27, int(hy)-2, shade)   // brow tuft
	Put(img, 30, int(hy)+1, dogNose) // nose
	Put(img, 31, int(hy)+1, dogNose)
	if !carry {
		Put(img, 29, int(hy)+3, dogTongue) // tongue out while running
		Put(img, 29, int(hy)+4, dogTongue)
	} else {
		Put(img, 29, int(hy)+3, dogInk) // mouth clamped on a coworker
		Put(img, 30, int(hy)+3, dogInk)
	}
	for _, p := range []image.Point{{9, 14}, {13, 12}, {17, 15}} { // fluff texture
		Put(img, p.X, p.Y+bob, shade)
	}
	return img
}
