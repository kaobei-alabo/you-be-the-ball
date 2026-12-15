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

// Building colours per team: walls, roof, the plinth, windows, signs,
// rubble.
var (
	bldWall      = [2]color.NRGBA{rgb(0x2a4a86), rgb(0x7a3a30)}
	bldRoof      = [2]color.NRGBA{rgb(0x3a4a66), rgb(0x5a403a)}
	bldPlinth    = [2]color.NRGBA{rgb(0x4a5470), rgb(0x6a5048)}
	bldDark      = [2]color.NRGBA{rgb(0x18243e), rgb(0x241a1c)}
	bldLit       = [2][]color.NRGBA{{rgb(0xe8f2ff), rgb(0xb8dcff), rgb(0x8cc8ff)}, {rgb(0xffe0a0), rgb(0xffc870), rgb(0xfff0d0)}}
	bldSignInk   = [2]color.NRGBA{rgb(0xffffff), rgb(0xfff4c0)}
	bldSignBoard = [2]color.NRGBA{rgb(0x2a6cf0), rgb(0xd8281e)}
	onAirCol     = rgb(0xff2a20)
	sootCol      = rgb(0x22201e)
	scaffoldCol  = rgb(0xb0b4bc)
	plankCol     = rgb(0x8a6a40)
	pieCrust     = rgb(0xe0a040)
	pieSide      = rgb(0xb87428)
	pieFill      = [2]color.NRGBA{rgb(0xf4d070), rgb(0xe8b850)}
	pieGap       = rgb(0x7a4a20)
	ruinInk      = rgb(0xffffff)
	ruinBoard    = rgb(0xc82020)
	rubbleCol    = rgb(0x6e665e)
)

// Props. Poles and posts are pale (a dark pole drawn across a street
// reads as a wall); what lights the night is bright.
var (
	poleCol        = rgb(0x4a4c56)
	poleLight      = rgb(0xa4a8b4)
	lampHead       = [3]color.NRGBA{rgb(0xf4f6ff), rgb(0xd0a0ff), rgb(0xffb050)} // 上路 white LED, 中路 violet, 下路 sodium
	signCol        = rgb(0x1e7a46)
	signInk        = rgb(0xffffff)
	signBack       = rgb(0x5a6460)
	lanternCol     = rgb(0xe83a30)
	lanternPostCol = rgb(0xb83a30)
	lanternCols    = []color.NRGBA{rgb(0xff4a36), rgb(0xff7a3a), rgb(0xffd04a)}
	goldCol        = rgb(0xf0c040)
	wireCol        = rgb(0xd8c8a0)
	neonCol        = rgb(0xffd23a)
	neonInk        = rgb(0xd8201c)
	neonBoard      = rgb(0xfff27a)
	neonFrame      = rgb(0xff8a1c)
	archCol        = rgb(0xc8322a)
	archNeon       = rgb(0xffd860)
	archInk        = rgb(0xfff0a0)
	archBoard      = rgb(0xb0241e)
	ledInk         = rgb(0x50f0ff)
	ledBoard       = rgb(0x101828)
	trunkCol       = rgb(0x5a4030)
	treeCols       = []color.NRGBA{rgb(0x2e5e38), rgb(0x386a3a), rgb(0x2a5640)}
	binCol         = rgb(0x3a7a5a)
	scooterCols    = []color.NRGBA{rgb(0xd8d8e0), rgb(0x3a62b0), rgb(0xc83a3a), rgb(0x2a2a30), rgb(0xe8c040), rgb(0x60a878)}
	helmetCols     = [2]color.NRGBA{rgb(0xf0f0f0), rgb(0xe0402a)}
	tyreCol        = rgb(0x202024)
	seatCol        = rgb(0x26262c)
	queueCols      = []color.NRGBA{rgb(0xe8e0d0), rgb(0x4a7ac8), rgb(0xd86a8a), rgb(0x6ab06a), rgb(0xe8b040)}
	jeansCol       = rgb(0x34406a)
	skinCol        = rgb(0xe8c0a0)
	stallCols      = []color.NRGBA{rgb(0x8a5a3a), rgb(0xb8b8c0), rgb(0x6a3a2a), rgb(0x3a5a8a)}
	counterCol     = rgb(0xffe0a0)
	stallInk       = rgb(0xc01810)
	stallSignCol   = rgb(0xfff0b0)
	stairMouth     = rgb(0x101018)
	shelterGlass   = rgb(0x5a7080)
	shelterRoof    = rgb(0xb8bcc4)
	benchCol       = rgb(0x8a6a48)
	canopyGlass    = rgb(0x9ab8d0)
	canopyFrame    = rgb(0xc8d0d8)
	canopyPostCol  = rgb(0xc8d0d8)
)

// landmarkLook is how one landmark's shop or exit looks.
type landmarkLook struct{ wall, roof, glass, stripe, ink, sign color.NRGBA }

// landmarkLooks by Variant: 便利商店, 紀念館, 早餐店, then the 捷運 exit and
// the studio door.
var landmarkLooks = []landmarkLook{
	{rgb(0xe8ecf0), rgb(0xc8ccd0), rgb(0xf8fcff), rgb(0x2aa860), rgb(0x1a7a40), rgb(0xffffff)},
	{rgb(0x3a3840), rgb(0x2a2830), rgb(0x22222a), rgb(0x3a3840), rgb(0xfff0c0), rgb(0x6a2a24)},
	{rgb(0x8a8478), rgb(0x6a665e), rgb(0x8c9098), rgb(0xd88a2a), rgb(0x1a1a1a), rgb(0xffe08a)},
	{rgb(0x8a90a0), rgb(0x6a7080), rgb(0xa8c0e0), rgb(0x8a90a0), rgb(0xffffff), rgb(0x2a5cb8)},
	{rgb(0x4a4048), rgb(0x3a3038), rgb(0x6a5a60), rgb(0x4a4048), rgb(0xffffff), rgb(0xc82a2a)},
}

// billboardText is what the LED billboard says.
var billboardText = []string{"明年一定分紅", "大餅 人人有份"}

// halfIdx is a team as an index into the per-half tables.
func halfIdx(t world.Team) int {
	if t > world.TeamNeutral {
		return int(world.TeamNeutral)
	}
	return int(t)
}

// stylePal is how one lot style looks: its wall, roof and parapet, its
// windows (lit colours, how many are lit, how far apart, how wide) and
// whether its lit windows run in bands along a floor (glass) or are punched
// one by one (brick, concrete, houses).
type stylePal struct {
	wall, rim, roof, dark color.NRGBA
	lit                   []color.NRGBA
	litPct                int
	pitch, winW           float64
	bands                 bool
}

// Window light: cold white office light on blue's half, warm tungsten on
// red's (map.md section 2), a few of each in the other.
var (
	litCold = rgb(0xdfe9ff)
	litWarm = rgb(0xffd890)
	coldLit = []color.NRGBA{litCold, rgb(0xc6d8fa), rgb(0xf0f4ff), rgb(0xb8cef4), litWarm}
	warmLit = []color.NRGBA{litWarm, rgb(0xf6bc68), rgb(0xffe8bc), rgb(0xffc878), litCold}
	mixLit  = []color.NRGBA{litWarm, litCold, rgb(0xf0e0c0), rgb(0xc6d8fa)}
)

// paletteOf is the look of a lot of style s on half h (0 blue, 1 red, 2
// neutral), varied by its seed.
func paletteOf(s lotStyle, h int, seed uint32) stylePal {
	lit := [3][]color.NRGBA{coldLit, warmLit, mixLit}[min(h, 2)]
	v := 0.92 + float64(seed>>20%5)*0.04
	switch s {
	case styleGlass:
		return stylePal{wall: shadeCol(rgb(0x22304c), v), rim: rgb(0x7a8498), roof: shadeCol(rgb(0x3e4656), v), dark: rgb(0x182030),
			lit: lit, litPct: 42, pitch: 10, winW: 9, bands: true}
	case styleBrick:
		return stylePal{wall: shadeCol(brickCols[seed>>9%3], v), rim: rgb(0x9c8474), roof: shadeCol(rgb(0x564640), v), dark: rgb(0x1c1a20),
			lit: lit, litPct: 36, pitch: 12, winW: 6}
	case styleHouse:
		return stylePal{wall: shadeCol(houseCols[h%2][seed>>9%4], v), rim: rgb(0x9a9a96), roof: shadeCol(roofCols[seed>>14%4], v), dark: rgb(0x202028),
			lit: lit, litPct: 46, pitch: 14, winW: 7}
	case styleBorder:
		p := stylePal{wall: shadeCol(concCols[min(h, 2)], 0.8*v), rim: rgb(0x6c6c74), roof: shadeCol(rgb(0x383a42), v), dark: rgb(0x1a1c24),
			lit: lit, litPct: 26, pitch: 12, winW: 6}
		p.bands = h == 0
		return p
	}
	return stylePal{wall: shadeCol(concCols[min(h, 2)], v), rim: rgb(0x8c8c94), roof: shadeCol(roofCols[seed>>14%4], v), dark: rgb(0x1e2028),
		lit: lit, litPct: 32, pitch: 11, winW: 6}
}

var (
	brickCols = [3]color.NRGBA{rgb(0x5e3028), rgb(0x6a3a2c), rgb(0x523026)}
	concCols  = [3]color.NRGBA{rgb(0x48505e), rgb(0x5a504a), rgb(0x504e54)}
	houseCols = [2][4]color.NRGBA{
		{rgb(0x5c6470), rgb(0x66686a), rgb(0x56606a), rgb(0x6c6a62)},
		{rgb(0x6e5c50), rgb(0x725e4c), rgb(0x66564e), rgb(0x6a6458)},
	}
	roofCols   = [4]color.NRGBA{rgb(0x4a4c54), rgb(0x52504c), rgb(0x3e4a4c), rgb(0x56524e)}
	planterCol = rgb(0x6a6660)
	hedgeCol   = [3]color.NRGBA{rgb(0x2c5034), rgb(0x345a38), rgb(0x284a32)}
	curbCol    = [3]color.NRGBA{rgb(0x3c5c9c), rgb(0x9c4038), rgb(0x8a8a90)}
	curbTop    = [3]color.NRGBA{rgb(0x5a78b8), rgb(0xb85a4c), rgb(0xa8a8ac)}
	shutterCol = rgb(0x5a5e68)
	steelCol   = rgb(0x4a4c54)
	acCol      = rgb(0xa8acb0)
	tankCols   = []color.NRGBA{rgb(0xd8d4c8), rgb(0x4a78b8), rgb(0xc8c0a8)}
	tinCols    = []color.NRGBA{rgb(0x4a6c94), rgb(0x8a5a44), rgb(0x7a8288), rgb(0x5a7a6a)}
	fasciaInk  = rgb(0x201818)
	fasciaCols = []color.NRGBA{rgb(0xfff0c0), rgb(0xffe060), rgb(0xf8f8f0), rgb(0xffc8a0), rgb(0xc8f0ff), rgb(0xd8ffc0), rgb(0xffb0b8)}
	awningCols = []color.NRGBA{rgb(0xb83a30), rgb(0x2e6a48), rgb(0x2a4c8a), rgb(0xd88a2a)}
	// shopLit is the light inside a shop window per half.
	shopLit = [3][]color.NRGBA{
		{rgb(0xf4f8ff), rgb(0xd8ecff), rgb(0xfff4dc), rgb(0xc8fff0)},
		{rgb(0xfff0d0), rgb(0xffd8a8), rgb(0xffc0d0), rgb(0xfff8e8)},
		{rgb(0xfff4dc), rgb(0xf4f8ff), rgb(0xffd8a8), rgb(0xd8ecff)},
	}
)

// shopNames are what the shop signs say: the ordinary shops of a Taiwanese
// street at night.
var shopNames = []string{
	"便當", "自助餐", "牛肉麵", "早午餐", "飲料", "藥局", "眼鏡", "通訊行", "影印", "洗衣",
	"牙醫", "診所", "髮廊", "當舖", "彩券", "五金", "文具", "書局", "麵包", "火鍋",
	"拉麵", "咖啡", "滷肉飯", "水餃", "租車", "房屋仲介", "補習班", "按摩", "網咖", "便利店",
}
