package worldgen

import (
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The colours of the blockout. Blue (慣老闆科技) is glass and LED, red
// (大餅文化傳媒) brick and neon (map.md section 1), so even the plain blocks
// tell the halves apart: cool grey-blue concrete on blue's side, warm brick
// on red's.

// rgb is an opaque colour from 0xrrggbb.
func rgb(h uint32) color.NRGBA {
	return color.NRGBA{uint8(h >> 16), uint8(h >> 8), uint8(h), 255}
}

// shadeCol multiplies c's colour (not its alpha) by s, clamped.
func shadeCol(c color.NRGBA, s float64) color.NRGBA {
	f := func(v uint8) uint8 {
		x := float64(v) * s
		if x > 255 {
			return 255
		}
		if x < 0 {
			return 0
		}
		return uint8(x + 0.5)
	}
	return color.NRGBA{f(c.R), f(c.G), f(c.B), c.A}
}

// mix is a + (b - a)·t.
func mix(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.NRGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

// The team colours of architecture 6.7: always the teams, nothing else.
var teamCol = [3]color.NRGBA{rgb(0x4a8cf0), rgb(0xe84840), rgb(0xb8bcc6)}

// Block colours per half (blue, red, neutral): walls and roofs pick one of
// four by the lot's seed.
var (
	blockWall = [3][4]color.NRGBA{
		{rgb(0x5a6478), rgb(0x4e5a70), rgb(0x667088), rgb(0x55607a)},
		{rgb(0x7a5a50), rgb(0x86625a), rgb(0x6e5248), rgb(0x8a6a5e)},
		{rgb(0x6a6670), rgb(0x6a6670), rgb(0x6a6670), rgb(0x6a6670)},
	}
	blockRoof = [3][4]color.NRGBA{
		{rgb(0x8a94a8), rgb(0x7c88a0), rgb(0x96a0b4), rgb(0x8490a6)},
		{rgb(0xa88a7c), rgb(0xb49484), rgb(0x9c8072), rgb(0xb89a8a)},
		{rgb(0x9a96a0), rgb(0x9a96a0), rgb(0x9a96a0), rgb(0x9a96a0)},
	}
	pavement = [3]color.NRGBA{rgb(0x8c909c), rgb(0x9c9088), rgb(0x949098)}
	kerbCol  = rgb(0xb4b2b8)
	skirtCol = rgb(0x24222c)
)

// Building colours per team: walls, the plinth, the damaged tint, rubble.
var (
	bldWall   = [2]color.NRGBA{rgb(0x2f5fb0), rgb(0xa8443c)}
	bldPlinth = [2]color.NRGBA{rgb(0x3a4256), rgb(0x56403c)}
	rubbleCol = rgb(0x6e665e)
)

// Props.
var (
	poleCol    = rgb(0x4a4c56)
	lampHead   = [3]color.NRGBA{rgb(0xf4f6ff), rgb(0xc890ff), rgb(0xffb050)} // 上路 white LED, 中路 violet, 下路 sodium
	poolCol    = [3]color.NRGBA{{240, 244, 255, 44}, {200, 150, 255, 44}, {255, 190, 110, 44}}
	signCol    = rgb(0x1e8a4a)
	stallCol   = rgb(0xd86a3a)
	awningCol  = rgb(0xf0d050)
	lanternCol = rgb(0xe83a30)
	neonCol    = rgb(0xffd23a)
	treeCol    = rgb(0x2e6a3a)
	trunkCol   = rgb(0x5a4030)
	binCol     = rgb(0x3a7a5a)
	shopCol    = rgb(0xe8e0c8)
	scooterCol = rgb(0xc8c8d0)
	queuerCol  = rgb(0xd8a080)
	bayCol     = color.NRGBA{230, 230, 230, 120}
	stairsCol  = rgb(0x707888)
	canopyCol  = rgb(0x3a3a4a)
	boardCol   = rgb(0x30c8e8)
)

// halfIdx is a team as an index into the per-half tables.
func halfIdx(t world.Team) int {
	if t > world.TeamNeutral {
		return int(world.TeamNeutral)
	}
	return int(t)
}
