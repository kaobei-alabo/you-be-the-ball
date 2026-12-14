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
		if x <= 0.04045 {
			out[k] = float32(x / 12.92)
		} else {
			out[k] = float32(math.Pow((x+0.055)/1.055, 2.4))
		}
	}
	out[3] = 1
	return out
}

// The team colours always mean the teams (architecture 6.7); neutral is
// for a 社畜 shown outside a match and for creatures.
var teamShirt = [3]rgb{
	world.TeamBlue:    hex(0x4a8cf0),
	world.TeamRed:     hex(0xe84840),
	world.TeamNeutral: hex(0xb8bcc6),
}

// The figure's other colours. They are kept away from both team colours so
// that only the shirt says which side a unit is on.
var (
	colSkin     = hex(0xf2c6a2)
	colHair     = hex(0x2a1e18)
	colFace     = hex(0x3a2a24) // the eye band: shows which way a unit faces
	colTrousers = hex(0x30364a)
)

// kindBody is the body colour of a creature, which belongs to no team.
var kindBody = map[world.BodyKind]rgb{
	world.KindCopier: hex(0xc8c8c0),
	world.KindMug:    hex(0xf0ece0),
	world.KindBoard:  hex(0xe8ecf0),
	world.KindNote:   hex(0xf4dc50),
	world.KindClock:  hex(0x8a6040),
}

// colours is the palette of one model.
type colours struct{ shirt, trousers, skin, hair, face rgb }

// paletteOf picks the colours for a kind on a team. 社畜, minions and the
// decoy wear their team; a creature wears its own colour whatever team it
// is given. Team variants differ only in the shirt (architecture 6.5).
func paletteOf(k world.BodyKind, t world.Team) colours {
	p := colours{shirt: teamShirt[world.TeamNeutral], trousers: colTrousers, skin: colSkin, hair: colHair, face: colFace}
	if t <= world.TeamNeutral {
		p.shirt = teamShirt[t]
	}
	if c, ok := kindBody[k]; ok {
		p.shirt, p.trousers, p.skin, p.hair = c, c.scale(0.7), c, c.scale(0.55)
	}
	return p
}

// scale is c darker (s < 1) or lighter.
func (c rgb) scale(s float64) rgb {
	return rgb{min(c[0]*s, 1), min(c[1]*s, 1), min(c[2]*s, 1)}
}
