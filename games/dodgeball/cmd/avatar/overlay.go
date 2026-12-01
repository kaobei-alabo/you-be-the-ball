package main

import (
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// The overlays are drawn at a portrait's origin. Avatar.Portrait is the top
// of the idle front frame: hair tops sit at rows 1..4 and the neck at rows
// 29..33, so the crown perches on the head and the collar wraps the neck.

// crown draws a gold crown with three points, jewels and a band.
func crown() *Canvas {
	p := NewPainter(sheet.PortraitW, sheet.PortraitH)
	o := Opt{Group: 1, Shade: 1}
	body := polyS(vec{11, 10}, vec{11, 3}, vec{15, 6.5}, vec{20, 0.5}, vec{25, 6.5}, vec{29, 3}, vec{29, 10})
	p.Add(body, goldMat, o)
	p.Add(rectS(11, 8, 28, 10), goldMat, Opt{Group: 2, Shade: 1})
	for _, q := range []vec{{11.5, 2.5}, {20, 0.8}, {28.5, 2.5}} {
		p.Add(ellipseS(q.X, q.Y+0.5, 1.4, 1.4), goldMat, Opt{Group: 3, NoHi: true})
	}
	for _, q := range []vec{{15, 9.5}, {25, 9.5}} {
		p.Add(ellipseS(q.X, q.Y, 1.3, 1.2), whiteMat, Opt{Group: 4, Flat: true, FlatT: ToneHi})
	}
	p.Add(ellipseS(20, 9.5, 1.8, 1.4), gemMat, Opt{Group: 4})
	p.Add(ellipseS(20, 5.5, 1.3, 1.6), gemMat, Opt{Group: 4})
	return p.Canvas()
}

// collar draws a red dog collar with studs and a gold tag.
func collar() *Canvas {
	p := NewPainter(sheet.PortraitW, sheet.PortraitH)
	p.Add(roundRectS(12, 31, 27, 34, 1.5), collarMat, Opt{Group: 1, Shade: 1})
	for _, x := range []float64{14.5, 18, 22, 25.5} {
		p.Add(ellipseS(x, 32.6, 0.9, 0.9), studMat, Opt{Group: 2, NoLine: true, Flat: true, FlatT: ToneHi})
	}
	p.Add(ellipseS(20, 36.5, 2.2, 2.2), goldMat, Opt{Group: 3, Shade: 1})
	p.Add(rectS(19, 34, 20, 34), goldMat, Opt{Group: 3, Flat: true, FlatT: ToneDeep})
	return p.Canvas()
}

// Overlays renders the crown and collar sheet.
func Overlays() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, sheet.OverlaySheetW, sheet.OverlaySheetH))
	r := sheet.Crown()
	Blit(out, crown().Outlined().Image(), r.Min.X, r.Min.Y)
	r = sheet.Collar()
	Blit(out, collar().Outlined().Image(), r.Min.X, r.Min.Y)
	return out
}
