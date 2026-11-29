package main

import (
	"fmt"
	"image/color"
)

// View is which way a head or body faces. Left is drawn as Side and
// mirrored, so parts only exist for three views.
type View int

const (
	ViewFront View = iota
	ViewBack
	ViewSide // facing right
)

// Head geometry, in head-local pixels (the head grid is HeadW wide and is
// placed at the frame's HeadX). The face is 12 px wide (cols 2..13) plus
// 1 px ears; with hair the head is 14–16 px, the chibi proportion that
// carries the likeness.
const (
	HeadW    = 16
	HeadX    = 2  // head grid x inside a 20 px character frame
	ChinRow  = 14 // last row of the face
	EyeRow   = 9  // eyes are 1×2 at rows 9..10
	EyeLX    = 5
	EyeRX    = 10
	EyeSideX = 11
)

// Eyes is how the eyes are drawn.
type Eyes int

const (
	EyesOpen Eyes = iota
	EyesClosed
)

var faceFront = []string{
	"", "", "", "",
	"..ssssssssssss..",
	"..sSSSSSSSSSSk..",
	"..sSSSSSSSSSSk..",
	"..sSSSSSSSSSSk..",
	".ssSSSSSSSSSSkk.",
	".sSSSSSSSSSSSkk.",
	".kSSSSSSSSSSSkk.",
	"..sSSSSSSSSSSk..",
	"..SSSSSSSSSSSk..",
	"...SSSSSSSSSk...",
	"....kkSSSSkk....",
}

var faceSide = []string{
	"", "", "", "",
	"...sssssssss....",
	"..ssSSSSSSSSs...",
	"..sSSSSSSSSSSs..",
	"..sSSSSSSSSSSS..",
	"..sSSSSSSSSSSS..",
	"..sSSSSSSSSSSS..",
	"..sSSSSSSSSSSSS.",
	"..SSSSSSSSSSSS..",
	"..SSSSSSSSSSSk..",
	"...SSSSSSSSSk...",
	"....kkkSSSSk....",
}

// earSide is drawn over side-view hair so the ear stays visible.
var earSide = []string{
	"", "", "", "", "", "", "", "",
	"......S",
	".....Sk",
	"......S",
}

func skinLegend(skin Ramp) Legend {
	return Legend{Inks: map[rune]Ink{
		's': InkOf(skin, ToneLight), 'S': InkOf(skin, ToneMid), 'k': InkOf(skin, ToneDark),
	}}
}

// drawFace paints the bare head (skin, eyes, mouth) for view v.
func drawFace(c *Canvas, x, y int, v View, skin Ramp, eyes Eyes) {
	switch v {
	case ViewSide:
		c.Mask(x, y, faceSide, skinLegend(skin))
	default:
		c.Mask(x, y, faceFront, skinLegend(skin))
	}
	eye := Ink{eyeDark, eyeDark}
	switch {
	case v == ViewBack:
	case eyes == EyesClosed && v == ViewFront:
		for _, ex := range []int{EyeLX, EyeRX} {
			c.Put(x+ex-1, y+EyeRow+1, eye)
			c.Put(x+ex, y+EyeRow+1, eye)
		}
	case eyes == EyesClosed:
		c.Put(x+EyeSideX, y+EyeRow+1, eye)
		c.Put(x+EyeSideX+1, y+EyeRow+1, eye)
	case v == ViewFront:
		for _, ex := range []int{EyeLX, EyeRX} {
			c.Put(x+ex, y+EyeRow, eye)
			c.Put(x+ex, y+EyeRow+1, eye)
		}
	default:
		c.Put(x+EyeSideX, y+EyeRow, eye)
		c.Put(x+EyeSideX, y+EyeRow+1, eye)
	}
	mouth := InkOf(skin, ToneDark)
	switch v {
	case ViewFront:
		c.Put(x+7, y+12, mouth)
		c.Put(x+8, y+12, mouth)
	case ViewSide:
		c.Put(x+12, y+12, mouth)
	}
}

func drawEarSide(c *Canvas, x, y int, skin Ramp) {
	c.Mask(x, y, earSide, skinLegend(skin))
}

// Glasses frames: rect and round boxes are 5×4 around each eye.
var (
	glassesFront = map[string][]string{
		"rect": {
			"", "", "", "", "", "", "", "",
			"...GGGGGGGGGG...",
			"..GGl.lGGl.lGG..",
			"...Gl.lGGl.lG...",
			"...GGGGGGGGGG...",
		},
		"round": {
			"", "", "", "", "", "", "", "",
			"....GGG..GGG....",
			"..GGl.lGGl.lGG..",
			"...Gl.lGGl.lG...",
			"....GGG..GGG....",
		},
		"shades": {
			"", "", "", "", "", "", "", "",
			"...GGGGGGGGGG...",
			"..GGwLLGGwLLGG..",
			"...GLLLGGLLLG...",
			"....GGG..GGG....",
		},
	}
	glassesSide = map[string][]string{
		"rect": {
			"", "", "", "", "", "", "", "",
			"..........GGG...",
			"......GGGG.lG...",
			"..........G.G...",
			"..........GGG...",
		},
		"round": {
			"", "", "", "", "", "", "", "",
			"...........G....",
			"......GGGG.lG...",
			"..........G.G...",
			"...........G....",
		},
		"shades": {
			"", "", "", "", "", "", "", "",
			"..........GGGG..",
			"......GGGGwLLG..",
			"..........GLLG..",
			"...........GG...",
		},
	}
	glassesLegend = Legend{Inks: map[rune]Ink{
		'G': {glassFrame, glassFrame},
		'L': {lensDark, glassFrame},
		'l': {lensTint, glassFrame},
		'w': {lensShine, glassFrame},
	}}
)

func drawGlasses(c *Canvas, x, y int, v View, style string) {
	if style == "none" || v == ViewBack {
		return
	}
	set := glassesFront
	if v == ViewSide {
		set = glassesSide
	}
	m, ok := set[style]
	if !ok {
		panic(fmt.Sprintf("glasses: no part for %q", style))
	}
	c.Mask(x, y, m, glassesLegend)
}

// Beards use the hair ramp; 'x' is stubble, a skin/hair blend.
var (
	beardFront = map[string][]string{
		"goatee": {
			"", "", "", "", "", "", "", "", "", "", "",
			".....hHHHHd.....",
			"......dmmd......",
			"......HHHd......",
			".......Hd.......",
			".......dd.......",
		},
		"full": {
			"", "", "", "", "", "", "", "",
			"..h..........d..",
			"..H..........d..",
			"..H..........d..",
			"..HHhHHHHHHHdd..",
			"..HHHHmmmmHHHd..",
			"...HHHHHHHHHd...",
			"....dHHHHHHd....",
		},
		"stubble": {
			"", "", "", "", "", "", "", "", "", "", "",
			"..x..........x..",
			"..xx.......x.x..",
			"...xxx....xxx...",
			"....xxxxxxxx....",
		},
		"moustache": {
			"", "", "", "", "", "", "", "", "", "", "",
			".....hHHHHd.....",
			".....d....d.....",
		},
	}
	beardSide = map[string][]string{
		"goatee": {
			"", "", "", "", "", "", "", "", "", "", "",
			"...........HHd..",
			"............m...",
			"..........HHd...",
			"..........Hd....",
			"..........d.....",
		},
		"full": {
			"", "", "", "", "", "", "", "",
			".......d........",
			".......H........",
			".......HH.......",
			".......HHHHHHd..",
			".......HHHHHm...",
			"........HHHHd...",
			".........dHd....",
		},
		"stubble": {
			"", "", "", "", "", "", "", "", "", "", "",
			".......x....x...",
			".......xx..xx...",
			"........xxxx....",
		},
		"moustache": {
			"", "", "", "", "", "", "", "", "", "", "",
			"...........hHd..",
			"...........d....",
		},
	}
)

func blend(a, b color.RGBA, f float64) color.RGBA {
	mix := func(x, y uint8) uint8 { return uint8(float64(x)*(1-f) + float64(y)*f + 0.5) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xff}
}

func drawBeard(c *Canvas, x, y int, v View, style string, hair, skin Ramp) {
	if style == "none" || v == ViewBack {
		return
	}
	set := beardFront
	if v == ViewSide {
		set = beardSide
	}
	m, ok := set[style]
	if !ok {
		panic(fmt.Sprintf("beard: no part for %q", style))
	}
	c.Mask(x, y, m, Legend{Inks: map[rune]Ink{
		'h': InkOf(hair, ToneLight), 'H': InkOf(hair, ToneMid), 'd': InkOf(hair, ToneDark),
		'm': InkOf(skin, ToneDark),
		'x': {blend(skin.Dark, hair.Mid, 0.45), skin.Outline},
	}})
}
