package main

import (
	"image/color"
	"math"
)

// Mat is one material's shading: three lit tones (Hi, Base, Shade) shifted
// warm-to-cool, a Deep tone for creases, strand gaps and folds, and the
// dark hue-shifted Line its outline takes (never pure black) [spec 16.2].
type Mat struct {
	Hi, Base, Shade, Deep, Line color.RGBA
}

// Tone indexes a Mat.
type Tone int

const (
	ToneHi Tone = iota
	ToneBase
	ToneShade
	ToneDeep
	ToneLine
)

// At returns the colour for tone t.
func (m Mat) At(t Tone) color.RGBA {
	switch t {
	case ToneHi:
		return m.Hi
	case ToneShade:
		return m.Shade
	case ToneDeep:
		return m.Deep
	case ToneLine:
		return m.Line
	}
	return m.Base
}

func rgb(hex uint32) color.RGBA {
	return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 0xff}
}

func mat(hi, base, shade, deep, line uint32) Mat {
	return Mat{rgb(hi), rgb(base), rgb(shade), rgb(deep), rgb(line)}
}

// Hue targets for shading: highlights drift warm, shadows drift cool, the
// usual pixel-art hue shift.
const (
	warmHue  = 50.0
	coolHue  = 250.0
	sheenHue = 215.0 // blue-grey gloss on black hair
)

// MatFrom derives a hue-shifted material whose Base is base. Near-white
// bases keep white as the highlight; near-black bases (black hair, black
// clothes) get a cool sheen above them so they still read as shaded.
func MatFrom(base color.RGBA) Mat {
	h, s, l := toHSL(base)
	switch {
	case l > 0.86:
		return Mat{
			Hi:    fromHSL(h, s, math.Min(1, l+0.06)),
			Base:  base,
			Shade: fromHSL(towards(h, coolHue, 0.1), s*0.55+0.03, l-0.11),
			Deep:  fromHSL(towards(h, coolHue, 0.15), s*0.5+0.05, l-0.24),
			Line:  fromHSL(towards(h, coolHue, 0.2), s+0.08, 0.34),
		}
	case l < 0.2:
		sheen := 0.6
		if s > 0.25 { // a coloured dark (brown hair): keep its own hue
			sheen = 0.05
		}
		s = math.Max(s, 0.12)
		return Mat{
			Hi:    fromHSL(towards(h, sheenHue, sheen), s+0.04, l+0.24),
			Base:  fromHSL(towards(h, sheenHue, sheen/2), s, l+0.10),
			Shade: base,
			Deep:  fromHSL(towards(h, coolHue, 0.2), s+0.05, l*0.7),
			Line:  fromHSL(towards(h, coolHue, 0.2), math.Min(1, s+0.1), l*0.42),
		}
	}
	return Mat{
		Hi:    fromHSL(towards(h, warmHue, 0.12), s+0.04, l+math.Min(0.13, (1-l)*0.5)),
		Base:  base,
		Shade: fromHSL(towards(h, coolHue, 0.10), s+0.05, l-math.Min(0.11, l*0.3)),
		Deep:  fromHSL(towards(h, coolHue, 0.18), s+0.08, l-math.Min(0.22, l*0.5)),
		Line:  fromHSL(towards(h, coolHue, 0.22), math.Min(1, s+0.1), math.Max(0.06, l*0.3)),
	}
}

// towards moves hue h (degrees) the fraction f of the short way to target.
func towards(h, target, f float64) float64 {
	d := math.Mod(target-h+540, 360) - 180
	return math.Mod(h+d*f+360, 360)
}

func toHSL(c color.RGBA) (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = math.Mod((g-b)/d+6, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, l
}

func fromHSL(h, s, l float64) color.RGBA {
	s, l = clamp01(s), clamp01(l)
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	to8 := func(v float64) uint8 { return uint8(math.Round(clamp01(v+m) * 255)) }
	return color.RGBA{to8(r), to8(g), to8(b), 0xff}
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func luma(c color.RGBA) int { return 299*int(c.R) + 587*int(c.G) + 114*int(c.B) }

func blend(a, b color.RGBA, f float64) color.RGBA {
	mix := func(x, y uint8) uint8 { return uint8(float64(x)*(1-f) + float64(y)*f + 0.5) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xff}
}

// Hand-picked materials for parts whose colour is not taken from the roster.
var (
	skinMats = map[string]Mat{
		"light":  mat(0xffeadb, 0xfdd5bb, 0xeeb294, 0xd18e74, 0x7c4536),
		"medium": mat(0xfbdcbc, 0xeebc92, 0xd69a6e, 0xb77a52, 0x6c3a26),
		"tan":    mat(0xf0c49a, 0xd9a173, 0xbb8054, 0x99613c, 0x55301c),
		"brown":  mat(0xd29a6c, 0xb07a4e, 0x8e5c36, 0x704426, 0x3e2214),
	}
	eyeMat     = mat(0xffffff, 0x4a3a40, 0x2a2026, 0x1c1622, 0x1c1622) // Hi = catch-light, Base = iris
	mouthMat   = mat(0xffffff, 0xc0505a, 0x9a3444, 0x6a2030, 0x4a1824) // Hi = teeth
	blushCol   = rgb(0xf6a8a0)
	whiteMat   = MatFrom(rgb(0xf8f8fc))
	tieMat     = mat(0xf0605a, 0xd0303a, 0xa8202e, 0x80182a, 0x4c0e1a)
	goldMat    = mat(0xfff2a8, 0xf8c840, 0xd89a28, 0xa86a18, 0x5a3010)
	silverMat  = mat(0xffffff, 0xd8dce8, 0xaab0c4, 0x7a8098, 0x3a3e52)
	glassFrame = rgb(0x2c2a3a)
	lensTint   = rgb(0xc4dce8)
	lensShine  = rgb(0xffffff)
	shadeLens  = mat(0x8a7058, 0x5a4434, 0x46342a, 0x2c2420, 0x1c1622) // brown aviator tint

	tongueMat  = mat(0xffb8c4, 0xf27e96, 0xd25a76, 0xa8405a, 0x6a2438)
	noseMat    = mat(0x6a6070, 0x2a2430, 0x1c1820, 0x141018, 0x14101a)
	dogTieBlue = mat(0xa8dcff, 0x3c9cf0, 0x2462c0, 0x1a4890, 0x162a60)
	dogTieRed  = mat(0xffa090, 0xe83c40, 0xa82030, 0x801828, 0x4a1018)
	collarMat  = mat(0xf87070, 0xd0303a, 0xa02030, 0x781826, 0x4a0c14)
	studMat    = silverMat
	gemMat     = mat(0xffb0bc, 0xe0304a, 0xb01c36, 0x801028, 0x5a0c1c)
)
