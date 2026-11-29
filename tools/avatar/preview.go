package main

import (
	"fmt"
	"image"
	"image/draw"
	"path/filepath"

	"you-be-the-ball-cpn/internal/art/sheet"
	"you-be-the-ball-cpn/internal/roster"
)

// Preview layout, in art pixels before scaling.
const (
	previewScale = 4 // sprite contact sheet
	sceneScale   = 3 // mock game screen
	sceneW       = 384
	sceneH       = 216
	cellPad      = 2
)

var (
	previewBG = rgb(0x6c7088)
	sceneWall = rgb(0x8a7a68)
)

// writePreview renders the sheets on disk (so it shows exactly what the
// game embeds): every character's frames, portraits with crown and collar,
// the dogs and heroes, then a 384×216 mock scene of the whole roster.
func writePreview(chars []roster.Character, spritesDir, outPath string) error {
	sheets := map[string]*image.RGBA{}
	names := []string{sheet.OverlayFile}
	for _, c := range chars {
		names = append(names, c.ID+".png")
	}
	for _, id := range sheet.DogIDs {
		names = append(names, id+".png")
	}
	for _, n := range names {
		img, err := readPNG(filepath.Join(spritesDir, n))
		if err != nil {
			return err
		}
		sheets[n] = img
	}
	charRows := charContact(chars, sheets)
	dogRows := dogContact(sheets)
	scene := scaled(mockScene(chars, sheets), sceneScale)
	w := max(charRows.Bounds().Dx(), dogRows.Bounds().Dx(), scene.Bounds().Dx())
	h := charRows.Bounds().Dy() + dogRows.Bounds().Dy() + scene.Bounds().Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.NewUniform(previewBG), image.Point{}, draw.Src)
	y := 0
	for _, part := range []*image.RGBA{charRows, dogRows, scene} {
		Blit(out, part, 0, y)
		y += part.Bounds().Dy()
	}
	if err := writePNG(outPath, out); err != nil {
		return fmt.Errorf("preview: %w", err)
	}
	return nil
}

func sub(img *image.RGBA, r image.Rectangle) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), img, r.Min, draw.Src)
	return out
}

func scaled(src *image.RGBA, k int) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()*k, b.Dy()*k))
	for y := 0; y < b.Dy()*k; y++ {
		for x := 0; x < b.Dx()*k; x++ {
			out.SetRGBA(x, y, src.RGBAAt(b.Min.X+x/k, b.Min.Y+y/k))
		}
	}
	return out
}

func layered(base *image.RGBA, over *image.RGBA) *image.RGBA {
	out := sub(base, base.Bounds())
	Blit(out, over, 0, 0)
	return out
}

// charContact is one row per character: idle ×4, walk 4×3, carried, ball,
// portrait, portrait+crown, portrait+collar.
func charContact(chars []roster.Character, sheets map[string]*image.RGBA) *image.RGBA {
	ov := sheets[sheet.OverlayFile]
	crown, collar := sub(ov, sheet.Crown()), sub(ov, sheet.Collar())
	cellW := sheet.CharW + cellPad
	cols := 4 + 4*sheet.WalkFrames + 1
	rowW := cols*cellW + sheet.BallW + cellPad + 3*(sheet.PortraitW+cellPad)
	rowH := sheet.CharH + cellPad
	canvas := image.NewRGBA(image.Rect(0, 0, rowW, rowH*len(chars)))
	for i, c := range chars {
		sh := sheets[c.ID+".png"]
		y := i * rowH
		x := 0
		add := func(img *image.RGBA, w int) {
			Blit(canvas, img, x, y)
			x += w + cellPad
		}
		for d := 0; d < 4; d++ {
			add(sub(sh, sheet.Idle(d)), sheet.CharW)
		}
		for d := 0; d < 4; d++ {
			for f := 0; f < sheet.WalkFrames; f++ {
				add(sub(sh, sheet.Walk(d, f)), sheet.CharW)
			}
		}
		add(sub(sh, sheet.Carried()), sheet.CharW)
		add(sub(sh, sheet.Ball()), sheet.BallW)
		p := sub(sh, sheet.Portrait())
		add(p, sheet.PortraitW)
		add(layered(p, crown), sheet.PortraitW)
		add(layered(p, collar), sheet.PortraitW)
	}
	return scaled(canvas, previewScale)
}

// dogContact shows each dog's run and carry frames and its hero pose.
func dogContact(sheets map[string]*image.RGBA) *image.RGBA {
	cellW := sheet.DogW + cellPad
	rowH := sheet.HeroH + cellPad
	w := 2*sheet.DogFrames*cellW + sheet.HeroW + cellPad
	canvas := image.NewRGBA(image.Rect(0, 0, w, rowH*len(sheet.DogIDs)))
	for i, id := range sheet.DogIDs {
		sh := sheets[id+".png"]
		y := i * rowH
		for f := 0; f < sheet.DogFrames; f++ {
			Blit(canvas, sub(sh, sheet.DogRun(f)), f*cellW, y)
			Blit(canvas, sub(sh, sheet.DogCarry(f)), (f+sheet.DogFrames)*cellW, y)
		}
		Blit(canvas, sub(sh, sheet.DogHero()), 2*sheet.DogFrames*cellW, y)
	}
	return scaled(canvas, previewScale)
}

// mockScene stands the roster on a plain floor at game resolution, facing
// different ways, with both dogs and one flying "ball", to judge scale.
func mockScene(chars []roster.Character, sheets map[string]*image.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, sceneW, sceneH))
	draw.Draw(img, img.Bounds(), image.NewUniform(floorColour), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(0, 0, sceneW, 24), image.NewUniform(sceneWall), image.Point{}, draw.Src)
	perRow := (len(chars) + 1) / 2
	gap := sceneW / (perRow + 1)
	for i, c := range chars {
		sh := sheets[c.ID+".png"]
		row, col := i/perRow, i%perRow
		frame := sheet.Idle(0)
		switch {
		case row == 1 && col%3 == 1:
			frame = sheet.Idle(3)
		case row == 1 && col%3 == 2:
			frame = sheet.Walk(2, 0)
		}
		x := gap*(col+1) - sheet.CharW/2
		y := 48 + row*60
		Blit(img, sub(sh, frame), x, y)
	}
	dogY := 170
	Blit(img, sub(sheets[sheet.DogIDs[0]+".png"], sheet.DogRun(0)), 60, dogY)
	Blit(img, sub(sheets[sheet.DogIDs[1]+".png"], sheet.DogCarry(1)), 120, dogY)
	Blit(img, sub(sheets[chars[1].ID+".png"], sheet.Carried()), 140, dogY-14)
	Blit(img, sub(sheets[chars[2].ID+".png"], sheet.Ball()), 240, dogY+4)
	return img
}
