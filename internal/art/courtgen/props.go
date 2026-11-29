package courtgen

import (
	"image"
	"image/color"

	"you-be-the-ball-cpn/internal/sim"
)

// Office props that stand on the floor around the court. Each is 6 px wide
// before its outline, so it fits the 8 px margin beside the desk bands.
var (
	sprFloorPlant = newSprite(propEdge, map[byte]color.RGBA{
		'L': leafLight, 'M': leafMid, 'D': leafDark, 't': potMid, 'T': potDark,
	},
		".LL.L.",
		"LMMLML",
		"MDMLDM",
		"DMDMMD",
		"LMDDML",
		".DMMD.",
		"..DD..",
		"tttttt",
		".tTTt.",
		".tTTt.",
	)

	sprCooler = newSprite(propEdge, map[byte]color.RGBA{
		'a': rgb(0xbfe8ff), 'A': rgb(0x6ab8f0), 'c': rgb(0xe4e6ee), 'C': rgb(0xb4b8c8),
		'r': rgb(0xe0504a), 'b': rgb(0x4a7ae0),
	},
		".aaaa.",
		"aAAAAa",
		"aAaAAA",
		".AAAA.",
		"cccccc",
		"crcbcC",
		"cCCCCC",
		"cCCCCC",
		"cCCCCC",
		"CCCCCC",
	)

	sprPrinter = newSprite(propEdge, map[byte]color.RGBA{
		'p': paper, 'g': rgb(0xd8dae4), 'G': rgb(0xa4a8ba), 'd': rgb(0x3a3848), 'l': rgb(0x6af08a),
	},
		".pppp.",
		"gggggg",
		"gddddG",
		"gGGGGG",
		"glGGGG",
		"GGGGGG",
	)

	sprShelf = newSprite(propEdge, map[byte]color.RGBA{
		'f': WoodFace.Dark, 'F': WoodFace.Mid,
		'r': rgb(0xd0504a), 'b': rgb(0x4a7ae0), 'g': rgb(0x5ab05a), 'y': rgb(0xf0c040), 'w': paper,
	},
		"FFFFFF",
		"frbgyf",
		"frbgyf",
		"ffffff",
		"fywbrf",
		"fywbrf",
		"ffffff",
		"fbrygf",
		"fbrygf",
		"ffffff",
		"fgybwf",
		"fgybwf",
		"ffffff",
	)
)

// paintMargins dresses the floor strips left and right of the court. The
// strips are whatever lies outside the outfield bands, so props can never
// sit on a play area.
func (c *canvas) paintMargins(l sim.Layout) {
	top := int(l.Out[0].Desks[0].Y)
	bot := int(l.Out[0].Desks[2].Bottom())
	left := image.Rect(0, top, int(l.Out[0].Desks[1].X), bot)
	right := image.Rect(int(l.Out[1].Desks[1].Right()), top, sim.ScreenW, bot)
	layouts := [2][]struct {
		spr sprite
		at  float64 // fraction of the strip's height
	}{
		{{sprFloorPlant, 0.02}, {sprShelf, 0.22}, {sprCooler, 0.52}, {sprFloorPlant, 0.88}},
		{{sprPrinter, 0.04}, {sprFloorPlant, 0.24}, {sprShelf, 0.52}, {sprFloorPlant, 0.88}},
	}
	for i, m := range []image.Rectangle{left, right} {
		if m.Dx() < 6 {
			continue
		}
		for _, p := range layouts[i] {
			b := p.spr.Bounds()
			x := m.Min.X + (m.Dx()-b.Dx())/2
			y := m.Min.Y + int(p.at*float64(m.Dy()-b.Dy()))
			c.blit(p.spr, x, y, true)
		}
	}
}
