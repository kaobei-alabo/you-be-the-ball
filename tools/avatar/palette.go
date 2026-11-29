package main

import (
	"image/color"
	"math"
)

// Ramp is one material's 3-tone shading plus its outline. Light is lit from
// the top-left; Outline is a dark, hue-shifted version of the fill, never
// pure black [spec 15.2].
type Ramp struct {
	Light, Mid, Dark, Outline color.RGBA
}

// Tone indexes a Ramp.
type Tone int

const (
	ToneLight Tone = iota
	ToneMid
	ToneDark
	ToneOutline
)

// At returns the colour for tone t.
func (r Ramp) At(t Tone) color.RGBA {
	switch t {
	case ToneLight:
		return r.Light
	case ToneDark:
		return r.Dark
	case ToneOutline:
		return r.Outline
	}
	return r.Mid
}

func rgb(hex uint32) color.RGBA {
	return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 0xff}
}

func ramp(light, mid, dark, outline uint32) Ramp {
	return Ramp{rgb(light), rgb(mid), rgb(dark), rgb(outline)}
}

// Hue targets for shading: highlights drift warm, shadows drift cool, the
// usual pixel-art hue shift.
const (
	warmHue  = 50.0
	coolHue  = 250.0
	sheenHue = 215.0 // blue-grey gloss on black hair
)

// RampFrom derives a hue-shifted ramp whose Mid is base (or, for near-white
// bases, whose Light is base so whites stay white).
func RampFrom(base color.RGBA) Ramp {
	h, s, l := toHSL(base)
	if l > 0.88 {
		return Ramp{
			Light:   base,
			Mid:     fromHSL(towards(h, coolHue, 0.3), s+0.06, l-0.10),
			Dark:    fromHSL(towards(h, coolHue, 0.5), s+0.10, l-0.24),
			Outline: fromHSL(towards(h, coolHue, 0.6), s+0.12, 0.36),
		}
	}
	if l < 0.2 { // black hair: base is the shadow; mid and a cool sheen sit above it
		s = math.Max(s, 0.12)
		return Ramp{
			Light:   fromHSL(towards(h, sheenHue, 0.6), s+0.04, l+0.26),
			Mid:     fromHSL(towards(h, sheenHue, 0.3), s, l+0.09),
			Dark:    base,
			Outline: fromHSL(towards(h, coolHue, 0.2), math.Min(1, s+0.1), l*0.45),
		}
	}
	lift, lightHue := 0.14, towards(h, warmHue, 0.12)
	return Ramp{
		Light:   fromHSL(lightHue, s+0.04, l+lift),
		Mid:     base,
		Dark:    fromHSL(towards(h, coolHue, 0.12), s+0.06, l-math.Min(0.12, l*0.45)),
		Outline: fromHSL(towards(h, coolHue, 0.2), math.Min(1, s+0.1), math.Max(0.05, l*0.35)),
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

// Hand-picked ramps for parts whose colour is not taken from the roster.
var (
	skinRamps = map[string]Ramp{
		"light":  ramp(0xffe4cc, 0xf6c7a2, 0xdc9a78, 0x8a4c3c),
		"medium": ramp(0xf6cfa4, 0xe2a878, 0xbf7d56, 0x7a412e),
		"tan":    ramp(0xe6b386, 0xc98d5e, 0xa0663f, 0x5c321f),
		"brown":  ramp(0xc88c60, 0xa06940, 0x7a4a2a, 0x46261a),
	}
	pantsRamp  = ramp(0x40465f, 0x40465f, 0x2e3248, 0x1c1622) // 2 tones; outline shared with eyes
	shoeRamp   = ramp(0x3c2c28, 0x3c2c28, 0x1c1622, 0x1c1622)
	whiteRamp  = ramp(0xffffff, 0xdcdeea, 0xdcdeea, 0x5a5a72)
	tieRamp    = ramp(0xd0303a, 0xd0303a, 0x8a1a2e, 0x50101c)
	eyeDark    = rgb(0x1c1622)
	glassFrame = rgb(0x2c2a3a)
	lensTint   = rgb(0xa8c4d4)
	lensDark   = eyeDark
	lensShine  = rgb(0xffffff) // shared with whiteRamp.Light

	furRamp     = ramp(0xffffff, 0xf2ece2, 0xd8c8b0, 0x7c6a5c)
	furCream    = ramp(0xf8ead8, 0xead2b4, 0xcaa884, 0x7c6a5c) // apricot ear tips
	noseRamp    = ramp(0x4a4250, 0x1c1820, 0x1c1820, 0x14101a)
	tongueRamp  = ramp(0xffa8b8, 0xf07890, 0xc04a68, 0x7a2a3c)
	dogTieBlue  = ramp(0x9cd4ff, 0x4aa0f0, 0x2c6cc0, 0x183a70)
	dogTieRed   = ramp(0xff8a7a, 0xe8403c, 0xa82430, 0x5a1420)
	goldRamp    = ramp(0xfff0a0, 0xf8c840, 0xc88a20, 0x6a3a10)
	collarRamp  = ramp(0xf06060, 0xc8282e, 0x8a1824, 0x4a0c14)
	studRamp    = ramp(0xffffff, 0xd8dce8, 0x9aa0b8, 0x4a4c60)
	gemRamp     = ramp(0xff9aa8, 0xe0304a, 0xa01830, 0x5a0c1c)
	floorColour = rgb(0xb8a890)
)
