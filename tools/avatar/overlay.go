package main

import (
	"image"

	"you-be-the-ball-cpn/internal/art/sheet"
)

// The overlays are drawn at a portrait's origin. Avatar.Portrait puts the
// top of every head at row ~3 and the chin at row 16, so the crown sits on
// the hair and the collar wraps the neck.
var crownMask = []string{
	"",
	"....h....hh....h....",
	"....Gh..hGGh..hG....",
	"....GGhhGGGGhhGG....",
	"....GGGGGGGGGGGG....",
	"....GRGGGRRGGGRG....",
	"....dddddddddddd....",
}

var collarMask = []string{
	"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
	"....CsCCsCCsCCsC....",
	"....dddddggddddd....",
	".........gg.........",
}

// Overlays renders the crown and collar sheet.
func Overlays() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, sheet.OverlaySheetW, sheet.OverlaySheetH))
	crown := NewCanvas(sheet.PortraitW, sheet.PortraitH)
	crown.Mask(0, 0, crownMask, Legend{Inks: map[rune]Ink{
		'h': InkOf(goldRamp, ToneLight), 'G': InkOf(goldRamp, ToneMid), 'd': InkOf(goldRamp, ToneDark),
		'R': InkOf(gemRamp, ToneMid),
	}})
	collar := NewCanvas(sheet.PortraitW, sheet.PortraitH)
	collar.Mask(0, 0, collarMask, Legend{Inks: map[rune]Ink{
		'C': InkOf(collarRamp, ToneMid), 'd': InkOf(collarRamp, ToneDark),
		's': InkOf(studRamp, ToneLight), 'g': InkOf(goldRamp, ToneMid),
	}})
	r := sheet.Crown()
	Blit(out, crown.Outlined().Image(), r.Min.X, r.Min.Y)
	r = sheet.Collar()
	Blit(out, collar.Outlined().Image(), r.Min.X, r.Min.Y)
	return out
}
