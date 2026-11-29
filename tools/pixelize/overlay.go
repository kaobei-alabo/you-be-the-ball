package main

import (
	"image"
	"image/color"

	"you-be-the-ball-cpn/internal/art/sheet"
)

var (
	goldCol   = color.RGBA{0xff, 0xd2, 0x3e, 0xff}
	goldDark  = color.RGBA{0xc8, 0x92, 0x1a, 0xff}
	gemCol    = color.RGBA{0xe0, 0x30, 0x48, 0xff}
	collarRed = color.RGBA{0xd0, 0x30, 0x30, 0xff}
	studCol   = color.RGBA{0xd8, 0xdc, 0xe4, 0xff}
)

// BuildOverlays renders the 32×16 crown + collar sheet. The crown sits on
// the top of a portrait; the collar replaces the portrait's shoulder strip.
func BuildOverlays() *image.RGBA {
	out := newImg(sheet.OverlaySheetW, sheet.OverlaySheetH)
	Composite(out, buildCrown(), sheet.Crown().Min.X, sheet.Crown().Min.Y)
	Composite(out, buildCollar(), sheet.Collar().Min.X, sheet.Collar().Min.Y)
	return out
}

func buildCrown() *image.RGBA {
	img := newImg(sheet.PortraitW, sheet.PortraitH)
	// three-point crown, rows 0..5, 10 wide, centred
	parts := []part{
		{rc(3, 3, 10, 2), goldCol},
		{rc(3, 1, 2, 2), goldCol}, {rc(7, 0, 2, 3), goldCol}, {rc(11, 1, 2, 2), goldCol},
	}
	paint(img, parts)
	Fill(img, rc(3, 4, 10, 1), goldDark)
	Put(img, 7, 3, gemCol)
	Put(img, 8, 3, gemCol)
	return img
}

func buildCollar() *image.RGBA {
	img := newImg(sheet.PortraitW, sheet.PortraitH)
	paint(img, []part{{rc(3, 13, 10, 3), collarRed}})
	Fill(img, rc(3, 13, 10, 1), Shade(collarRed, 1.15))
	Put(img, 5, 14, studCol)
	Put(img, 10, 14, studCol)
	Fill(img, rc(7, 14, 2, 2), goldCol) // tag
	Put(img, 7, 15, goldDark)
	Put(img, 8, 15, goldDark)
	return img
}
