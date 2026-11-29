package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strconv"

	"you-be-the-ball-cpn/internal/art/courtgen"
	"you-be-the-ball-cpn/internal/art/sheet"
	"you-be-the-ball-cpn/internal/sim"
)

func parseHex(s string) (color.RGBA, error) {
	if len(s) != 7 || s[0] != '#' {
		return color.RGBA{}, fmt.Errorf("colour %q is not #rrggbb", s)
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("colour %q: %w", s, err)
	}
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}, nil
}

func scaled(src image.Image, k int) *image.RGBA {
	b := src.Bounds()
	out := newImg(b.Dx()*k, b.Dy()*k)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			Fill(out, image.Rect(x*k, y*k, x*k+k, y*k+k), color.RGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.RGBA))
		}
	}
	return out
}

func sub(src *image.RGBA, r image.Rectangle) *image.RGBA { return Crop(src, r) }

// writePreview renders every sprite sheet in spritesDir, the overlays and
// the generated court into one PNG for visual review.
func writePreview(charsPath, spritesDir, outPath string) error {
	es, err := loadRoster(charsPath)
	if err != nil {
		return err
	}
	const k = 3
	const cellW, cellH = 30, 36 // padded frame cell
	cols := 4 + 12 + 2 + 3      // idle, walk, carried+ball, portraits
	width := cols * cellW * k
	rowH := cellH * k
	height := len(es)*rowH + 2*rowH + sim.ScreenH*2 + 20
	out := newImg(width, height)
	draw.Draw(out, out.Bounds(), image.NewUniform(color.RGBA{0x8a, 0x8a, 0x98, 0xff}), image.Point{}, draw.Src)

	ov, err := readImage(spritesDir + "/" + sheet.OverlayFile)
	if err != nil {
		return err
	}
	overlays := Crop(ov, ov.Bounds())
	place := func(row, col int, im *image.RGBA) {
		Composite(out, scaled(im, k), (col*cellW+2)*k, row*rowH+2*k)
	}
	for i, e := range es {
		img, err := readImage(spritesDir + "/" + e.ID + ".png")
		if err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
		sh := Crop(img, img.Bounds())
		c := 0
		for d := 0; d < 4; d++ {
			place(i, c, sub(sh, sheet.Idle(d)))
			c++
		}
		for d := 0; d < 4; d++ {
			for f := 0; f < sheet.WalkFrames; f++ {
				place(i, c, sub(sh, sheet.Walk(d, f)))
				c++
			}
		}
		place(i, c, sub(sh, sheet.Carried()))
		place(i, c+1, sub(sh, sheet.Ball()))
		portrait := sub(sh, sheet.Portrait())
		withCrown := Crop(portrait, portrait.Bounds())
		Composite(withCrown, sub(overlays, sheet.Crown()), 0, 0)
		withCollar := Crop(portrait, portrait.Bounds())
		Composite(withCollar, sub(overlays, sheet.Collar()), 0, 0)
		place(i, c+2, portrait)
		place(i, c+3, withCrown)
		place(i, c+4, withCollar)
	}
	for di, id := range sheet.DogIDs {
		img, err := readImage(spritesDir + "/" + id + ".png")
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		sh := Crop(img, img.Bounds())
		row := len(es) + di
		for f := 0; f < sheet.DogFrames; f++ {
			Composite(out, scaled(sub(sh, sheet.DogRun(f)), k), (f*34+2)*k, row*rowH+2*k)
			Composite(out, scaled(sub(sh, sheet.DogCarry(f)), k), ((f+4)*34+2)*k, row*rowH+2*k)
		}
	}
	court := courtgen.Generate(sim.Court)
	Composite(out, scaled(court, 2), 0, (len(es)+2)*rowH+10)
	return writePNG(outPath, out)
}
