package models

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// rgb is an sRGB colour, each part 0..1, as an artist picks it. It is
// written as linear (glTF's COLOR_0 is linear; Tetra3D turns it back into
// sRGB on load).
type rgb [3]float64

// hex is the colour 0xRRGGBB.
func hex(c uint32) rgb {
	return rgb{float64(c>>16&0xff) / 255, float64(c>>8&0xff) / 255, float64(c&0xff) / 255}
}

// linear is c as the linear RGBA glTF stores.
func (c rgb) linear() [4]float32 {
	var out [4]float32
	for k, x := range c {
		x = min(max(x, 0), 1)
		if x <= 0.04045 {
			out[k] = float32(x / 12.92)
		} else {
			out[k] = float32(math.Pow((x+0.055)/1.055, 2.4))
		}
	}
	out[3] = 1
	return out
}

// scale is c darker (s < 1) or lighter.
func (c rgb) scale(s float64) rgb {
	return rgb{min(c[0]*s, 1), min(c[1]*s, 1), min(c[2]*s, 1)}
}

// mix is a fraction t of the way from c to d.
func (c rgb) mix(d rgb, t float64) rgb {
	return rgb{c[0] + (d[0]-c[0])*t, c[1] + (d[1]-c[1])*t, c[2] + (d[2]-c[2])*t}
}

// The team colours always mean the teams (architecture 6.7); neutral is
// for a 社畜 shown outside a match and for creatures. Each has a darker
// partner for trims (a minion's tie, a cap's brim).
var (
	teamMain = [3]rgb{
		world.TeamBlue:    hex(0x3a72c8),
		world.TeamRed:     hex(0xd04656),
		world.TeamNeutral: hex(0xa8acb6),
	}
	teamDark = [3]rgb{
		world.TeamBlue:    hex(0x24447a),
		world.TeamRed:     hex(0x7c2834),
		world.TeamNeutral: hex(0x5c606a),
	}
)

// The two slots every palette starts with: they are the team's colours,
// filled in when the model is written. Nothing else changes with the team.
const (
	slotTeam slot = iota
	slotTeamDark
	firstFreeSlot
)

// palette is one model's colours by slot. A builder asks for a slot by
// colour (c), so the same colour is one slot and the order of first asks,
// which is fixed by the code, numbers them the same on every run.
type palette struct {
	cols []rgb
}

func newPalette() *palette {
	return &palette{cols: []rgb{teamMain[world.TeamNeutral], teamDark[world.TeamNeutral]}}
}

// c is the slot of colour x, made on first use.
func (p *palette) c(x rgb) slot {
	for k := int(firstFreeSlot); k < len(p.cols); k++ {
		if p.cols[k] == x {
			return slot(k)
		}
	}
	if len(p.cols) > math.MaxUint8 {
		panic("models: too many colours in one model")
	}
	p.cols = append(p.cols, x)
	return slot(len(p.cols) - 1)
}

// h is the slot of colour 0xRRGGBB.
func (p *palette) h(x uint32) slot { return p.c(hex(x)) }

// forTeam is the palette's colours with the team slots painted for t.
func (p *palette) forTeam(t world.Team) []rgb {
	out := append([]rgb(nil), p.cols...)
	t = min(t, world.TeamNeutral)
	out[slotTeam], out[slotTeamDark] = teamMain[t], teamDark[t]
	return out
}

// Colours many models share.
var (
	colInk   = hex(0x1a1418) // eyes, the darkest marks
	colWhite = hex(0xf6f6f2)
	colPaper = hex(0xf4f2e8)
	colGold  = hex(0xf2c240)
	colMouth = hex(0x8a3434)
)

// shade is the stand-in for the ambient light Tetra3D's per-vertex
// lighting lacks, multiplied into the written colour: lighter on what faces
// up, darker under and towards the feet (lifted from the spike's hemiAO).
func shade(p, n v3, height float64) float64 {
	up := 0.80 + 0.20*(0.5+0.5*n[1])
	h := 0.86 + 0.14*smooth(0, height*0.6, p[1])
	return up * h
}
