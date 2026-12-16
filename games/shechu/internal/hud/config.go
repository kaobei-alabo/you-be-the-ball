package hud

import (
	"image"
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The colours of the HUD. Blue and red always mean the teams (architecture
// 6.7); friend or foe is told by shape. Your own 社畜 is marked in gold and
// its health is green; neutral things (plates, alerts, the train) use
// yellow, white and grey. The panels are the app's own (shell/ui).
var (
	colTeam    = [3]color.RGBA{{0x4a, 0x8c, 0xf0, 0xff}, {0xe8, 0x48, 0x40, 0xff}, {0xb8, 0xbc, 0xc6, 0xff}}
	colTeamDim = [3]color.RGBA{{0x1c, 0x34, 0x5c, 0xff}, {0x58, 0x1e, 0x1c, 0xff}, {0x40, 0x42, 0x48, 0xff}}
	colGold    = ui.ColGold
	colBar     = color.RGBA{0x12, 0x14, 0x20, 0xf0}
	colEdge    = ui.ColBevelHi
	colWall    = color.RGBA{0xff, 0x30, 0x30, 0xff}
	colFoot    = color.RGBA{0xff, 0xe0, 0x30, 0xff}
	colHP      = color.RGBA{0x6c, 0xd8, 0x6a, 0xff}
	colHPLow   = color.RGBA{0x2a, 0x28, 0x34, 0xff}
	colXP      = color.RGBA{0xb0, 0x8c, 0xf8, 0xff}
	colFrame   = color.RGBA{0x06, 0x06, 0x0c, 0xff}
	colOrange  = color.RGBA{0xff, 0x9a, 0x3c, 0xff}
	colAlarm   = color.RGBA{0xff, 0x52, 0x48, 0xff}
	colNeutral = color.RGBA{0xf4, 0xd0, 0x4c, 0xff} // plates, the hit ring, the train's windows
	colZero    = color.RGBA{0x9a, 0xa0, 0xaa, 0xff} // the 0 on a locked building
	colHeal    = color.RGBA{0x7a, 0xe0, 0x8a, 0xff}
	colFallen  = color.RGBA{0x4a, 0x4c, 0x56, 0xff}
	colCamp    = color.RGBA{0x5c, 0xd0, 0x6a, 0xff}
	colShade   = color.RGBA{0x00, 0x00, 0x00, 0x90}
	colTick    = color.RGBA{0x06, 0x06, 0x0c, 0xa0}
	colShield  = color.RGBA{0xf4, 0xf0, 0xe0, 0xff} // a shield's end of a health bar
	colLock    = color.RGBA{0x00, 0x00, 0x00, 0xb8} // a locked slot's shade
)

// Where things are on the 1x screen (architecture 6.2, map.md section 10).
const (
	topBarH = 28
	bottomY = 364 // the bottom bar, to the foot of the screen
	worldY0 = topBarH

	miniX, miniY = 638, 359 // the minimap; its frame reaches 5 px into the world view
	miniW, miniH = 128, 72
)

// The bottom bar's parts.
var (
	portraitR = image.Rect(6, 370, 62, 426) // 56x56
	hpBarR    = image.Rect(72, 388, 304, 400)
	xpBarR    = image.Rect(72, 404, 304, 408)
	slotsR    = image.Rect(312, 366, 512, 430) // the three ability slots, slotW each, slotGap apart
	atkSlotR  = image.Rect(520, 368, 562, 410) // 42x42, its key cap under it
	statusR   = image.Rect(570, 368, 630, 428) // the status row: your status icons
)

// An ability slot: its icon box slotW x slotBoxH at the top of slotsR,
// the name under it.
const (
	slotW    = 64
	slotGap  = 4
	slotBoxH = 42
)

// The kit card (X held), centred on the world view.
var kitCardR = image.Rect(104, 52, 664, 340)

// The small framed things: key caps and the pick cards' tags.
const (
	keyCapH = 17
	tagH    = 17
)

// The top bar's parts: blue's from the left, red's mirrored from the right.
const (
	teamNameW = 76 // the widest team name is 72 px
	pipX0     = 88 // first pip
	pipStep   = 14
	pipW      = 11 // a lane building's pip
	pipH      = 14
	hqPipW    = 15
	hqPipH    = 18
	killsX0   = 196 // the kill box
	killsW    = 32
)

// How things float over the 3D picture (DrawWorld), in units above the
// ground, and the head bars' sizes in 1x px (architecture 6.7).
const (
	heroH      = 1.75 // a 社畜's height
	minionH    = 1.25
	creatureH  = 1.1
	barAbove   = 0.35 // the head bar over the head
	heroBarW   = 44   // wide, and drawn after every minion's, so a 社畜 stands out in a crowd
	heroBarH   = 5
	minionBarW = 12
	minionBarH = 2
	// A creature's bar: wider than a minion's, in the camps' green (M5),
	// short enough that three mugs' bars side by side stay apart; a bar
	// that would cross a 社畜's name or another creature's bar steps up at
	// most creatureBarDodges times.
	creatureBarW      = 18
	creatureBarH      = 3
	creatureBarDodges = 4
	// stampDodges is how many lines a shout may move up to keep clear of
	// the 社畜's names.
	stampDodges = 4
	// labelDodges is how many times a 社畜's head bar and name may step up
	// to keep clear of another 社畜's (clearOfLabels); after that it slides
	// sideways.
	labelDodges = 1
	bldBarW     = 48
	bldBarH     = 4
	bldAbove    = 0.5 // the bar and the plate over the roof
)

// roofDefault is a building's height by tier (營業所, 分公司, 總公司) when
// the view gives none: the art's tallest tier, its plinth and cap
// (worldgen tierH, PlinthH, CapH).
var roofDefault = [3]float64{3.0, 3.6, 5.6}

// Timings, in seconds.
const (
	blinkHz   = 2.0 // the own minimap dot, the hit ring
	trainCars = 6   // carriages of the 末班捷運
)
