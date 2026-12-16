package view

import (
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// The recipes of the eight ranged 社畜 (M4), in the style of the melee
// ones: each ability's own pieces in its own colour, a shout at the
// caster, and the lasting looks of the statuses only it gives. Areas
// laid on a target stay where they were laid (AtLocked), lasting as long
// as design.md says; things the picture says end early (the 限時動態
// marker, the 董事長立牌) are drawn from Picture.Zones.

// The ranged 社畜's colours.
var (
	colCode     = color.NRGBA{0x5c, 0xff, 0x8a, 0xff}
	colGreyFx   = color.NRGBA{0xc4, 0xc8, 0xd0, 0xff}
	colOvertime = color.NRGBA{0x9c, 0xff, 0xd0, 0xff} // a mint screen glow: pale blue read as the blue team
	colLedgerFx = color.NRGBA{0x1e, 0x6a, 0x44, 0xff}
	colPaperFx  = color.NRGBA{0xf6, 0xee, 0xd2, 0xff}
	colPaint    = color.NRGBA{0xff, 0x4c, 0xd0, 0xff}
	colWarm     = color.NRGBA{0xff, 0xd8, 0x40, 0xff}
	colWarmer   = color.NRGBA{0xff, 0xa0, 0x30, 0xff}
	colHot      = color.NRGBA{0xe0, 0x40, 0xe0, 0xff} // the heat ends magenta, never the red team's hue
	colHealFx   = color.NRGBA{0x7c, 0xf5, 0x9c, 0xff}
	colOffice   = color.NRGBA{0xff, 0xb0, 0x84, 0xff}
	colNoteFx   = color.NRGBA{0xff, 0xe4, 0x4c, 0xff}
	colNoteInk  = color.NRGBA{0x3a, 0x30, 0x10, 0xff}
	colStandup  = color.NRGBA{0xb4, 0xf0, 0x50, 0xff} // a lime kanban: not the blue team's ring
	colDeadline = color.NRGBA{0xff, 0x7a, 0x2a, 0xff}
	colLaw      = color.NRGBA{0xd8, 0xc0, 0x90, 0xff} // parchment: pale blue round a red 社畜 read as a blue ring
	colContract = color.NRGBA{0xf0, 0xcc, 0x6c, 0xff}
	colSealRed  = color.NRGBA{0xb0, 0x70, 0x20, 0xff} // gold-brown wax seals: a red seal read as the red team
	colShareFx  = color.NRGBA{0xff, 0x7a, 0xd8, 0xff} // 行銷's pink: cyan read as the blue team
	colCoffee   = color.NRGBA{0xe0, 0xa4, 0x68, 0xff}
)

// ChainGapSecs is how far apart 爆紅's jumps are drawn: the sim resolves
// them in one tick, but a player must see the icon go from one to the
// next.
const ChainGapSecs = 0.12

var rangedList = []ability{
	// 工程師
	{c: kit.CharEngineer, slot: 0, goes: []FxPart{
		{Mesh: MeshCode, At: AtAim, Col: colCode, Life: 0.6, Fade: 0.35, R0: 30, R1: 200, Grow: 0.12, W: 22},
		{Mesh: MeshStreak, At: AtAim, Col: colWhiteFx, Life: 0.22, Fade: 0.15, R0: 30, R1: 200, Grow: 0.12, W: 12},
		{Stamp: "緊急上線！", At: AtCaster, Col: colCode, Life: 0.9, Fade: 0.3},
	}},
	{c: kit.CharEngineer, slot: 1, goes: []FxPart{
		{Mesh: MeshBubble, At: AtTarget, Life: 0.3, R0: 1.5, R1: 1.5, H: 1.5, Arc: 0.6, Tilt: FaceCam},
		{Mesh: MeshBurst, At: AtTarget, Col: colGreyFx, Start: 0.28, Life: 0.3, Fade: 0.2, R0: 8, R1: 26},
		{Stamp: "已讀", At: AtTarget, Col: colGreyFx, Big: true, Start: 0.28, Life: 0.9, Fade: 0.3},
	}},
	{c: kit.CharEngineer, slot: 2, goes: []FxPart{
		{Mesh: MeshBurst, At: AtCaster, Col: colOvertime, Life: 0.4, Fade: 0.25, R0: 10, R1: 36},
		{Mesh: MeshRingS, At: AtCaster, Col: colOvertime, Life: 0.5, Fade: 0.3, R0: 14, R1: 42},
		{Stamp: "通宵加班！", At: AtCaster, Col: colOvertime, Big: true, Life: 1.2, Fade: 0.4},
	}},
	// 會計
	{c: kit.CharAccount, slot: 0, goes: []FxPart{
		{Mesh: MeshSeal, At: AtTarget, Life: 0.25, R0: 2.4, R1: 2.4, H: 1.6, Arc: 0.5},
		{Mesh: MeshBurst, At: AtTarget, Col: colRec, Start: 0.22, Life: 0.3, Fade: 0.2, R0: 10, R1: 32},
		{Mesh: MeshStreak, At: AtShove, Col: colRec, Life: 0.7, Fade: 0.35, W: 26},
		{Stamp: "退", At: AtTarget, Col: colRec, Big: true, Start: 0.22, Life: 1.0, Fade: 0.35},
	}},
	{c: kit.CharAccount, slot: 1, unique: true, goes: []FxPart{
		{Mesh: MeshLedger, At: AtCaster, Pin: true, Life: 5, Fade: 0.4, R0: 30, R1: 70, Grow: 0.25},
		{Mesh: MeshBurst, At: AtCaster, Pin: true, Col: colPaperFx, Life: 0.3, Fade: 0.2, R0: 20, R1: 60},
		{Stamp: "對帳中．勿擾", At: AtCaster, Pin: true, Off: [2]float32{0, 36}, H: 0.05, Col: colLedgerFx, Small: true, Life: 5, Fade: 0.4},
	}},
	{c: kit.CharAccount, slot: 2, goes: []FxPart{
		{Mesh: MeshRing, At: AtCaster, Pin: true, Col: colAmber, Life: 0.45, Fade: 0.25, R0: 20, R1: 180},
		{Mesh: MeshZone, At: AtCaster, Pin: true, Col: colAmber, Life: 0.6, Fade: 0.45, R0: 180, R1: 180, Alpha: 0.45},
		{Stamp: "查帳！", At: AtCaster, Col: colAmber, Big: true, Life: 1.2, Fade: 0.4},
	}},
	// 設計師
	{c: kit.CharDesigner, slot: 0, goes: []FxPart{
		{Mesh: MeshSplat, At: AtTarget, Pin: true, Life: 0.9, Fade: 0.45, R0: 14, R1: 44, Grow: 0.15},
		{Mesh: MeshBurst, At: AtTarget, Pin: true, Col: colPaint, Life: 0.3, Fade: 0.2, R0: 10, R1: 46},
		// Low and brief: dabs rising to head height sat on the 社畜's name.
		{Mesh: MeshDabs, At: AtTarget, Pin: true, Off: [2]float32{-10, 0}, Life: 0.45, R0: 1.6, R1: 0.8, H: 0.8, Rise: 0.5, Spin: 1, Tumble: 1.5},
		{Mesh: MeshDabs, At: AtTarget, Pin: true, Off: [2]float32{12, -8}, Start: 0.05, Life: 0.45, R0: 1.4, R1: 0.7, H: 0.8, Rise: 0.4, Spin: -1, Tumble: 1.2},
		{Stamp: "可以再跳一點嗎？", At: AtCaster, Col: colPaint, Life: 1.0, Fade: 0.3},
	}},
	{c: kit.CharDesigner, slot: 1, goes: []FxPart{
		{Mesh: MeshZone, At: AtLocked, Col: colWarm, Col2: colHot, Life: 4, Fade: 0.3, R0: 40, R1: 70, Grow: 0.25, Alpha: 0.9},
		{Mesh: MeshCrop, At: AtLocked, Col: colWhiteFx, Life: 4, Fade: 0.3, R0: 70, R1: 70},
		{Mesh: MeshRingS, At: AtLocked, Col: colHot, Life: 4, Fade: 0.3, R0: 66, R1: 66, Blink: 1},
		{Stamp: "第 27 版", At: AtLocked, Col: colWarm, Life: 1, Fade: 0.25, H: 1.0, Rise: 0.3},
		{Stamp: "第 28 版", At: AtLocked, Col: colWarmer, Start: 1, Life: 1, Fade: 0.25, H: 1.0, Rise: 0.3},
		{Stamp: "第 29 版", At: AtLocked, Col: colOrange, Start: 2, Life: 1, Fade: 0.25, H: 1.0, Rise: 0.3},
		{Stamp: "最終版？", At: AtLocked, Col: colHot, Start: 3, Life: 1, Fade: 0.3, H: 1.0, Rise: 0.3},
	}},
	{c: kit.CharDesigner, slot: 2, goes: []FxPart{ // it grows for 1 s, then lands (EvLand)
		{Mesh: MeshDashRing, At: AtLocked, Col: colPaint, Life: 1, R0: 40, R1: 120, Grow: 1, Spin: 0.3},
		{Mesh: MeshLogo, At: AtLocked, Life: 1, R0: 1.4, R1: 3.2, Grow: 1, H: 3.5, Rise: -1.3, Spin: 0.4, Tilt: FaceCam},
		{Stamp: "Logo 再大一點！", At: AtCaster, Col: colPaint, Big: true, Life: 1.2, Fade: 0.4},
	}, land: []FxPart{
		// Faint and short, so the crowd it lands on stays in sight (the
		// look review of M4: a full-strength splat hid every unit under it).
		{Mesh: MeshSplat, At: AtLocked, Life: 0.7, Fade: 0.45, R0: 50, R1: 110, Grow: 0.12, Alpha: 0.45},
		{Mesh: MeshBurst, At: AtLocked, Col: colWhiteFx, Life: 0.3, Fade: 0.2, R0: 30, R1: 90, Alpha: 0.5},
		{Stamp: "大！", At: AtLocked, Col: colYellow, Big: true, Life: 0.8, Fade: 0.3},
	}},
	// 人資
	{c: kit.CharHR, slot: 0, goes: []FxPart{
		{Mesh: MeshDash, At: AtLink, Col: colHealFx, Life: 0.35, Fade: 0.25, W: 8},
		{Mesh: MeshRingS, At: AtTarget, Col: colHealFx, Life: 0.6, Fade: 0.35, R0: 10, R1: 34},
		{Mesh: MeshPlus, At: AtTarget, Off: [2]float32{-22, 2}, Life: 0.9, R0: 2.4, R1: 1.4, H: 1.0, Rise: 0.9, Spin: 0.5},
		{Mesh: MeshPlus, At: AtTarget, Off: [2]float32{22, -4}, Start: 0.12, Life: 0.8, R0: 2.0, R1: 1.2, H: 0.9, Rise: 1.1, Spin: -0.5},
		{Stamp: "員工關懷", At: AtCaster, Col: colHealFx, Life: 0.9, Fade: 0.3},
	}},
	{c: kit.CharHR, slot: 1, wind: []FxPart{
		{Mesh: MeshDash, At: AtLink, Col: colOffice, Life: 0.25, W: 8, Alpha: 0.7},
		{Stamp: "來我辦公室一下", At: AtCaster, Col: colOffice, Life: 1.0, Fade: 0.3},
	}, goes: []FxPart{
		{Mesh: MeshPull, At: AtTarget, Col: colOffice, Life: 0.3, Fade: 0.15, R0: 44, R1: 18},
		{Mesh: MeshStrap, At: AtTarget, Col: colOffice, Start: 0.3, Life: 1.2, Fade: 0.3, R0: 20, R1: 20},
		{Mesh: MeshDoor, At: AtTarget, Off: [2]float32{-28, 0}, Life: 1.5, Fade: 0.3, R0: 1.7, R1: 1.7, H: 1.4, Bob: 0.03},
	}},
	{c: kit.CharHR, slot: 2, allies: 160, goes: []FxPart{
		{Mesh: MeshRing, At: AtCaster, Pin: true, Col: colGoldFx, Life: 0.45, Fade: 0.25, R0: 20, R1: 160},
		{Mesh: MeshZone, At: AtCaster, Pin: true, Col: colGoldFx, Life: 0.45, Fade: 0.3, R0: 160, R1: 160, Alpha: 0.35},
		{Mesh: MeshEnvelope, At: AtCaster, Pin: true, Off: [2]float32{-36, 8}, Life: 0.9, R0: 1.6, R1: 1.2, H: 1.2, Rise: 1.2, Spin: 1},
		{Mesh: MeshEnvelope, At: AtCaster, Pin: true, Off: [2]float32{30, -12}, Start: 0.08, Life: 0.9, R0: 1.5, R1: 1.1, H: 1.3, Rise: 1.0, Spin: -1},
		{Mesh: MeshEnvelope, At: AtCaster, Pin: true, Off: [2]float32{4, 26}, Start: 0.15, Life: 0.9, R0: 1.4, R1: 1.0, H: 1.1, Rise: 1.3, Spin: 1.3},
		{Stamp: "發紅包囉！", At: AtCaster, Col: colGoldFx, Big: true, Life: 1.2, Fade: 0.4},
	}, each: []FxPart{
		{Mesh: MeshEnvelope, At: AtTarget, Life: 0.5, R0: 1.5, R1: 1.5, H: 1.4, Arc: 0.7, Spin: 1.5},
		{Mesh: MeshRingS, At: AtTarget, Col: colHealFx, Start: 0.45, Life: 0.5, Fade: 0.3, R0: 10, R1: 30},
	}},
	// 專案經理
	{c: kit.CharPM, slot: 0, goes: []FxPart{
		{Mesh: MeshNote, At: AtTarget, Life: 0.3, R0: 1.7, R1: 1.7, H: 1.4, Arc: 0.6, Spin: 1.5, Tumble: 1},
		{Mesh: MeshNote, At: AtTarget, Off: [2]float32{24, 0}, Start: 0.3, Life: 1.4, Fade: 0.3, R0: 2.4, R1: 2.4, H: 1.5, Bob: 0.03, Tilt: FaceCam},
		{Mesh: MeshBurst, At: AtTarget, Col: colNoteFx, Start: 0.28, Life: 0.3, Fade: 0.2, R0: 8, R1: 26},
		{Stamp: "改需求！", At: AtTarget, Col: colNoteFx, Big: true, Start: 0.3, Life: 1.0, Fade: 0.3},
		{Stamp: "延後", At: AtTarget, Off: [2]float32{24, 0}, Col: colNoteInk, Small: true, Start: 0.3, Life: 1.4, Fade: 0.3, H: 1.5},
	}},
	{c: kit.CharPM, slot: 1, goes: []FxPart{
		{Mesh: MeshDash, At: AtLink, Col: colStandup, Life: 0.35, Fade: 0.25, W: 8},
		{Mesh: MeshDashRing, At: AtTarget, Col: colStandup, Life: 4, Fade: 0.4, R0: 14, R1: 24, Grow: 0.25, Spin: 0.6},
		{Mesh: MeshBoard, At: AtTarget, Off: [2]float32{-30, 0}, Life: 1.6, Fade: 0.3, R0: 1.8, R1: 1.8, H: 1.4, Bob: 0.03},
		{Stamp: "站立會議！", At: AtTarget, Col: colStandup, Life: 1.0, Fade: 0.3},
	}},
	{c: kit.CharPM, slot: 2, allies: math.Inf(1), goes: []FxPart{
		{Mesh: MeshBurst, At: AtCaster, Col: colDeadline, Life: 0.25, Fade: 0.15, R0: 10, R1: 40},
		{Stamp: "死線提前！", At: AtCaster, Col: colDeadline, Big: true, Life: 1.4, Fade: 0.4},
	}, each: []FxPart{
		{Mesh: MeshBanner, At: AtTarget, Life: 1.8, Fade: 0.4, R0: 1.8, R1: 1.8, H: 3.45, Bob: 0.05},
		{Stamp: "死線", At: AtTarget, Off: [2]float32{5, 0}, Col: colWhiteFx, Small: true, Life: 1.8, Fade: 0.4, H: 3.45},
		{Mesh: MeshRingS, At: AtTarget, Col: colDeadline, Start: 0.25, Life: 0.6, Fade: 0.35, R0: 12, R1: 36},
	}},
	// 法務
	{c: kit.CharLegal, slot: 0, goes: []FxPart{ // the circle lands 0.8 s later (EvLand)
		{Mesh: MeshSummons, At: AtLocked, Col: colLaw, Life: 0.8, R0: 55, R1: 55, Spin: 0.2},
		{Mesh: MeshDot, At: AtLocked, Col: colLaw, Life: 0.8, R0: 6, R1: 50, Grow: 0.8, Alpha: 0.32},
		{Mesh: MeshGavel, At: AtLocked, Off: [2]float32{30, -4}, Life: 0.8, R0: 1.8, R1: 1.8, H: 2.3, Rise: -1.0, Tilt: 0.4},
		{Stamp: "法院傳票！", At: AtCaster, Col: colLaw, Life: 1.0, Fade: 0.3},
	}, land: []FxPart{
		{Mesh: MeshBurst, At: AtLocked, Col: colWhiteFx, Life: 0.35, Fade: 0.2, R0: 20, R1: 64},
		{Mesh: MeshRing, At: AtLocked, Col: colLaw, Life: 0.5, Fade: 0.3, R0: 55, R1: 72},
		{Mesh: MeshGavel, At: AtLocked, Off: [2]float32{30, -4}, Life: 0.2, R0: 1.8, R1: 1.8, H: 1.5, Tilt: 0.4},
		{Stamp: "傳票送達", At: AtLocked, Col: colLaw, Big: true, Life: 1.0, Fade: 0.3},
	}},
	{c: kit.CharLegal, slot: 1, goes: []FxPart{
		{Mesh: MeshTape, At: AtTarget, Life: 0.35, R0: 2.4, R1: 1, Grow: 0.35, H: 1.0, Spin: 1.5},
		{Mesh: MeshBurst, At: AtTarget, Col: colYellow, Start: 0.3, Life: 0.3, Fade: 0.2, R0: 10, R1: 30},
		{Stamp: "假扣押！", At: AtTarget, Col: colYellow, Big: true, Start: 0.3, Life: 1.0, Fade: 0.3},
	}},
	{c: kit.CharLegal, slot: 2, goes: []FxPart{
		{Mesh: MeshContract, At: AtLocked, Life: 4, Fade: 0.3, R0: 40, R1: 90, Grow: 0.25},
		{Mesh: MeshNoCast, At: AtLocked, Col: colSealRed, Life: 4, Fade: 0.3, R0: 34, R1: 34, Alpha: 0.75},
		{Stamp: "競業禁止", At: AtLocked, Off: [2]float32{0, 66}, H: 0.05, Col: colContract, Small: true, Life: 4, Fade: 0.3},
		{Stamp: "競業禁止！", At: AtCaster, Col: colContract, Big: true, Life: 1.2, Fade: 0.4},
	}},
	// 行銷
	{c: kit.CharMarketing, slot: 0, missile: true, goes: []FxPart{
		{Mesh: MeshBurst, At: AtCaster, Col: colPink, Life: 0.25, Fade: 0.15, R0: 6, R1: 20},
		{Stamp: "觸及率", At: AtCaster, Col: colPink, Life: 0.8, Fade: 0.3},
	}, land: []FxPart{
		{Mesh: MeshBurst, At: AtTarget, Pin: true, Col: colPink, Life: 0.35, Fade: 0.2, R0: 10, R1: 32, Far: 0.6},
		{Mesh: MeshRingS, At: AtTarget, Pin: true, Col: colPink, Life: 0.5, Fade: 0.3, R0: 10, R1: 42, Far: 0.6},
		{Mesh: MeshHeart, At: AtTarget, Pin: true, Off: [2]float32{-10, 0}, Life: 0.7, R0: 1.6, R1: 1.0, H: 1.2, Rise: 1.2, Spin: 0.6, Far: 0.4},
		{Mesh: MeshHeart, At: AtTarget, Pin: true, Off: [2]float32{12, -6}, Start: 0.06, Life: 0.7, R0: 1.3, R1: 0.8, H: 1.0, Rise: 1.4, Spin: -0.6, Far: 0.4},
		{Stamp: "讚！", At: AtTarget, Col: colPink, Big: true, Life: 0.8, Fade: 0.3},
	}},
	{c: kit.CharMarketing, slot: 1, lastKind: rules.ZoneKindMarker, goes: []FxPart{
		{Mesh: MeshRingS, At: AtCaster, Col: colPink, Life: 3, Fade: 0.3, R0: 16, R1: 22, Grow: 0.2, Alpha: 0.75},
		{Mesh: MeshBurst, At: AtPoint, Col: colPink, Life: 0.3, Fade: 0.2, R0: 8, R1: 26},
		{Stamp: "限時動態", At: AtCaster, Col: colPink, Life: 0.9, Fade: 0.3},
	}, lasting: []FxPart{
		{Mesh: MeshStory, At: AtCaster, R0: 22, R1: 22, Spin: 0.25},
		{Mesh: MeshPin, At: AtCaster, R0: 2.0, R1: 2.0, H: 1.1, Bob: 0.08, Spin: 0.4},
	}, back: []FxPart{
		{Mesh: MeshStreak, At: AtPath, Col: colPink, Life: 0.45, Fade: 0.3, W: 26},
		{Mesh: MeshBurst, At: AtPoint, Col: colPink, Life: 0.3, Fade: 0.2, R0: 8, R1: 26},
		{Mesh: MeshBurst, At: AtCaster, Pin: true, Col: colWhiteFx, Life: 0.35, Fade: 0.2, R0: 10, R1: 30},
		{Stamp: "回到標記！", At: AtCaster, Col: colPink, Life: 0.8, Fade: 0.3},
	}},
	{c: kit.CharMarketing, slot: 2, chain: true, goes: []FxPart{ // the first hit; each jump is an EvChain
		{Mesh: MeshBurst, At: AtCaster, Col: colShareFx, Life: 0.3, Fade: 0.2, R0: 8, R1: 30},
		{Mesh: MeshShare, At: AtTarget, Pin: true, Life: 0.18, R0: 1.7, R1: 1.7, H: 1.4, Arc: 0.5, Spin: 1},
		{Mesh: MeshDash, At: AtLink, Pin: true, Col: colShareFx, Life: 0.35, Fade: 0.2, W: 7},
		{Mesh: MeshDot, At: AtTarget, Col: colShareFx, Start: 0.16, Life: 0.3, Fade: 0.2, R0: 6, R1: 16},
		{Stamp: "爆紅！", At: AtCaster, Col: colShareFx, Big: true, Life: 1.2, Fade: 0.4},
	}, extra: []FxPart{
		{Mesh: MeshShare, At: AtTarget, Pin: true, Life: 0.18, R0: 1.7, R1: 1.7, H: 1.4, Arc: 0.5, Spin: 1},
		{Mesh: MeshDash, At: AtHop, Pin: true, Col: colShareFx, Life: 0.35, Fade: 0.2, W: 7},
		{Mesh: MeshDot, At: AtTarget, Col: colShareFx, Start: 0.16, Life: 0.3, Fade: 0.2, R0: 6, R1: 16},
	}},
	// 秘書
	{c: kit.CharSecretary, slot: 0, goes: []FxPart{
		{Mesh: MeshCup, At: AtTarget, Life: 0.35, R0: 1.6, R1: 1.6, H: 1.3, Arc: 0.6},
		{Mesh: MeshRingS, At: AtTarget, Col: colCoffee, Start: 0.3, Life: 0.5, Fade: 0.3, R0: 10, R1: 34},
		{Mesh: MeshBurst, At: AtTarget, Col: colWhiteFx, Start: 0.3, Life: 0.3, Fade: 0.2, R0: 8, R1: 28},
		{Stamp: "老闆的咖啡", At: AtCaster, Col: colCoffee, Life: 0.9, Fade: 0.3},
	}},
	{c: kit.CharSecretary, slot: 1, goes: []FxPart{
		{Mesh: MeshCalendar, At: AtTarget, Life: 0.35, R0: 2.0, R1: 2.0, H: 1.4, Arc: 0.6, Tilt: FaceCam},
		{Mesh: MeshBurst, At: AtTarget, Col: colWhiteFx, Start: 0.3, Life: 0.3, Fade: 0.2, R0: 8, R1: 26},
		{Stamp: "行程幫您排開了", At: AtTarget, Col: colWhiteFx, Start: 0.3, Life: 1.0, Fade: 0.3},
	}},
	{c: kit.CharSecretary, slot: 2, lastKind: rules.ZoneKindDecoy, goes: []FxPart{
		{Mesh: MeshBurst, At: AtCaster, Col: colGoldFx, Life: 0.3, Fade: 0.2, R0: 8, R1: 28},
		// One shout for the decoy, 「董事長駕到」 at the standee as it lands
		// (a second, 「董事長來了！」 over her, said the same thing twice).
	}, land: []FxPart{
		{Mesh: MeshBurst, At: AtPoint, Col: colGoldFx, Life: 0.4, Fade: 0.25, R0: 10, R1: 40},
		{Mesh: MeshRingS, At: AtPoint, Col: colGoldFx, Life: 0.5, Fade: 0.3, R0: 10, R1: 34},
		{Stamp: "董事長駕到", At: AtPoint, Col: colGoldFx, Life: 1.1, Fade: 0.3, H: 2.4},
	}, lasting: []FxPart{
		{Mesh: MeshCarpet, At: AtCaster, R0: 24, R1: 24},
	}, back: []FxPart{
		{Mesh: MeshCardboard, At: AtPoint, Life: 1.6, Fade: 0.5, R0: 24, R1: 24},
		{Mesh: MeshBurst, At: AtPoint, Col: colWhiteFx, Life: 0.3, Fade: 0.2, R0: 10, R1: 34},
		{Stamp: "董事長倒了", At: AtPoint, Col: colGreyFx, Life: 1.0, Fade: 0.3, H: 1.6},
	}},
}

// rangedStatus is the lasting looks of the statuses only one ranged
// ability gives.
var rangedStatus = []StatusFx{
	{StatusSilence, []FxPart{ // 已讀不回: the grey 「已讀」 tag beside the head
		{Mesh: MeshBubble, At: AtCaster, Off: [2]float32{22, 0}, R0: 1.3, R1: 1.3, H: 1.75, Bob: 0.03, Tilt: FaceCam},
		{Stamp: "已讀", At: AtCaster, Off: [2]float32{22, 0}, Col: colInkFx, Small: true, H: 1.78},
	}},
	{StatusReach, []FxPart{ // 通宵加班: the monitor's glow on a 社畜 working all night
		{Mesh: MeshGlow, At: AtCaster, Col: colOvertime, R0: 30, R1: 30, Alpha: 0.75},
		{Mesh: MeshMonitor, At: AtCaster, Off: [2]float32{-28, 4}, R0: 1.5, R1: 1.5, H: 1.4, Bob: 0.04},
	}},
	{StatusBurnout, []FxPart{ // 爆肝: a grey cloud and a slump's dark ground
		{Mesh: MeshGlow, At: AtCaster, Col: colNightFx, R0: 22, R1: 22},
		{Mesh: MeshCloud, At: AtCaster, Off: [2]float32{-24, 0}, R0: 1.7, R1: 1.7, H: 1.55, Bob: 0.03, Spin: 0.15},
		{Stamp: "爆肝…", At: AtCaster, Off: [2]float32{-24, 0}, Col: colInkFx, Small: true, H: 1.56},
	}},
	{StatusMark, []FxPart{ // 查帳: the audit reticle and a receipt circling
		{Mesh: MeshReticle, At: AtCaster, Col: colAmber, R0: 22, R1: 22, Spin: 0.25},
		{Mesh: MeshPaper, At: AtCaster, R0: 1.3, R1: 1.3, H: 1.5, Orbit: 20, Rate: 0.6, Tilt: 0.4},
	}},
	{StatusSeize, []FxPart{ // 假扣押: wrapped in seizure tape
		{Mesh: MeshTape, At: AtCaster, R0: 1, R1: 1, H: 0.95, Spin: 0.15},
		{Mesh: MeshTape, At: AtCaster, R0: 0.95, R1: 0.95, H: 1.3, Spin: -0.15, Tilt: 0.35},
	}},
	{StatusImmune, []FxPart{ // 老闆的咖啡: the coffee in hand
		{Mesh: MeshCup, At: AtCaster, Off: [2]float32{20, 0}, R0: 1.3, R1: 1.3, H: 1.6, Bob: 0.04, Spin: 0.2},
		{Mesh: MeshRingS, At: AtCaster, Col: colCoffee, R0: 20, R1: 20, Alpha: 0.5},
	}},
	{StatusFreeCast, []FxPart{ // 幫您排開行程: the cleared calendar page, until it is used
		{Mesh: MeshCalendar, At: AtCaster, Off: [2]float32{-26, 0}, R0: 1.8, R1: 1.8, H: 1.45, Bob: 0.04, Tilt: FaceCam},
	}},
}

// colInkFx is dark ink, for words printed on a light piece; colNightFx a
// shadow's dark.
var (
	colInkFx   = color.NRGBA{0x20, 0x22, 0x28, 0xff}
	colNightFx = color.NRGBA{0x04, 0x05, 0x0c, 0xff}
)
