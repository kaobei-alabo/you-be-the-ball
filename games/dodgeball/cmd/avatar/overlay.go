package main

import (
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// The overlays are drawn at a portrait's origin. Avatar.Portrait is the top
// of the idle front frame: hair tops sit at rows 1..4 and the neck at rows
// 29..33, so the crown perches on the head and the collar wraps the neck.

// Overlay materials.
var (
	collarMat = avatar.NewMat(0xf87070, 0xd0303a, 0xa02030, 0x781826, 0x4a0c14)
	studMat   = avatar.Silver
	gemMat    = avatar.NewMat(0xffb0bc, 0xe0304a, 0xb01c36, 0x801028, 0x5a0c1c)
)

// crown draws a gold crown with three points, jewels and a band.
func crown() *avatar.Canvas {
	p := avatar.NewPainter(sheet.PortraitW, sheet.PortraitH)
	o := avatar.Opt{Group: 1, Shade: 1}
	body := avatar.Poly(avatar.V(11, 10), avatar.V(11, 3), avatar.V(15, 6.5), avatar.V(20, 0.5), avatar.V(25, 6.5), avatar.V(29, 3), avatar.V(29, 10))
	p.Add(body, avatar.Gold, o)
	p.Add(avatar.Box(11, 8, 28, 10), avatar.Gold, avatar.Opt{Group: 2, Shade: 1})
	for _, q := range []avatar.Vec{avatar.V(11.5, 2.5), avatar.V(20, 0.8), avatar.V(28.5, 2.5)} {
		p.Add(avatar.Ellipse(q.X, q.Y+0.5, 1.4, 1.4), avatar.Gold, avatar.Opt{Group: 3, NoHi: true})
	}
	for _, q := range []avatar.Vec{avatar.V(15, 9.5), avatar.V(25, 9.5)} {
		p.Add(avatar.Ellipse(q.X, q.Y, 1.3, 1.2), avatar.White, avatar.Opt{Group: 4, Flat: true, FlatT: avatar.ToneHi})
	}
	p.Add(avatar.Ellipse(20, 9.5, 1.8, 1.4), gemMat, avatar.Opt{Group: 4})
	p.Add(avatar.Ellipse(20, 5.5, 1.3, 1.6), gemMat, avatar.Opt{Group: 4})
	return p.Canvas()
}

// collar draws a red dog collar with studs and a gold tag.
func collar() *avatar.Canvas {
	p := avatar.NewPainter(sheet.PortraitW, sheet.PortraitH)
	p.Add(avatar.RoundBox(12, 31, 27, 34, 1.5), collarMat, avatar.Opt{Group: 1, Shade: 1})
	for _, x := range []float64{14.5, 18, 22, 25.5} {
		p.Add(avatar.Ellipse(x, 32.6, 0.9, 0.9), studMat, avatar.Opt{Group: 2, NoLine: true, Flat: true, FlatT: avatar.ToneHi})
	}
	p.Add(avatar.Ellipse(20, 36.5, 2.2, 2.2), avatar.Gold, avatar.Opt{Group: 3, Shade: 1})
	p.Add(avatar.Box(19, 34, 20, 34), avatar.Gold, avatar.Opt{Group: 3, Flat: true, FlatT: avatar.ToneDeep})
	return p.Canvas()
}

// Overlays renders the crown and collar sheet.
func Overlays() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, sheet.OverlaySheetW, sheet.OverlaySheetH))
	r := sheet.Crown()
	avatar.Blit(out, crown().Outlined().Image(), r.Min.X, r.Min.Y)
	r = sheet.Collar()
	avatar.Blit(out, collar().Outlined().Image(), r.Min.X, r.Min.Y)
	return out
}
