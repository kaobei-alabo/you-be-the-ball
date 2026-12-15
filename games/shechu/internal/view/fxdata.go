package view

import (
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

// fxdata maps every ability to a recipe: what is drawn when it goes off,
// as data (architecture 6.7). A recipe is a list of parts per cast stage;
// each part is one mesh (or one 2D stamp) anchored somewhere, with a life
// and a few motions. fxplay.go plays them; TestEveryAbilityHasAnFx and
// TestEffectMeshesFollowTheRule hold every part to the effect-mesh rule.

// The stages of a cast a recipe may draw. The sim tells them apart
// (architecture 5.3): an EvCast comes at the press with T its wind-up in
// ticks, so with T = 0 it goes off at once (CastGo) and with T > 0 its
// wind-up shows (CastWind) and CastGo plays T ticks later; 甩鍋's pan is
// an EvShot of kind ShotFromPan and each jump of 爆紅 an EvChain
// (CastExtra). Since M4: CastEach plays once on every allied 社畜 within
// the recipe's Allies reach when it goes off (尾牙紅包, 死線提前);
// CastLand when it lands: its own flying piece arrives (觸及率's post, an
// EvShot of kind ShotFromAbility, N ticks after it leaves), a delayed or
// growing area comes down (an EvLand: 法院傳票, Logo 再大一點), or its
// 董事長立牌 is set (Picture.Zones); CastBack when what it left behind is
// used or goes: the 限時動態 return (an EvRecast), the 董事長立牌 gone from
// the pictures.
const (
	CastGo    uint8 = iota // it goes off: A caster, B target, X/Y the point it locked
	CastWind               // its wind-up (幫您轉接 0.15 s, 全棟停電 0.5 s, 法院傳票 0.8 s)
	CastExtra              // a lasting effect acts again (甩鍋 throws a pan at B; 爆紅 jumps to B)
	CastEach               // on each ally it reaches, as B
	CastLand               // its piece lands on B, its area lands at X/Y, or its decoy stands at the point
	CastBack               // its marker is used (A warps back to X/Y) or its decoy falls
	NCastStages
)

// FxAt is where a part is anchored.
type FxAt uint8

const (
	AtCaster FxAt = iota // the caster as drawn (followed unless Pin)
	AtTarget             // the target as drawn, else the event's point
	AtPoint              // where the caster stood at the press
	AtPath               // a strip from where the caster stood at the press to the caster now (a dash's trail)
	AtLink               // a strip from the caster to the target (幫您轉接's line)

	// Since M4.
	AtLocked // the target's drawn point at the press (an aimed area stays where it was laid)
	AtAim    // a strip from where the caster pressed toward the target (else along its facing), R0..R1 px long
	AtShove  // a strip from where the target was when the part began to where it is now (a knockback)
	AtHop    // a strip from where the stage began (sx, sy) to the target (爆紅's jump)
)

// FaceCam is the lean that turns a flat piece to face the game camera
// (pitch 55°: the view ray is 35° off the vertical).
const FaceCam = 0.611

// StampH is how high a stamp floats when its part names no height: over
// the head bar, the name and the status icons; a big one higher still, and
// every stamp drifts up a little as it fades.
const (
	StampH       = 3.3
	StampBigLift = 0.35
	StampRise    = 0.3 // units a second
)

// FxPart is one piece of an effect. Sizes: a decal's R0 and R1 are its
// radius in px (its width for a strip: W); a flying piece's are its scale
// (1 is the mesh's size). Times are seconds from the stage's event.
type FxPart struct {
	Mesh  MeshID
	Stamp string      // a 2D text stamp, drawn instead of (or, with Mesh, with) the mesh
	Col   color.NRGBA // tint; zero: the mesh's own colours
	Col2  color.NRGBA // a decal's tint shifts from Col to this over its life (改稿 heating up); zero: none
	Team  bool        // tint with the caster's team colour
	Small bool        // the stamp in the small font
	Big   bool        // the stamp at twice the size

	At  FxAt
	Pin bool       // the anchor is taken when the part starts and kept
	Off [2]float32 // px from the anchor (east, south)

	Start, Life, Fade float32 // s: when it starts, how long it lasts (0: as long as its status), its fade-out
	R0, R1, Grow      float32 // size from R0 to R1 over Grow s (0: over its life), eased out
	W                 float32 // a strip's width, px
	Alpha             float32 // a decal's peak alpha (0: 1)

	H      float32 // a flying piece's or stamp's height, units
	Arc    float32 // a flying piece arcs this high from the caster to its anchor
	Rise   float32 // units a second it rises
	Bob    float32 // units it bobs up and down (1.5 Hz)
	Orbit  float32 // px it circles round its anchor …
	Rate   float32 // … at this many turns a second
	Spin   float32 // turns a second about its own up axis
	Tilt   float32 // radians it leans its top toward the camera
	Tumble float32 // turns a second it tumbles (its lean grows)
	Blink  float32 // Hz it blinks (0: steady)
	Far    float32 // its size grows with the distance cast: × (1 − Far … 1 + Far) over 0 … FarPx (觸及率)
}

// FarPx is the distance a Far part is at its largest: 觸及率's range.
const FarPx = 210

// FxRecipe is an ability's effect: its parts at each cast stage.
type FxRecipe struct {
	Char   kit.CharID
	Slot   int
	Stages [NCastStages][]FxPart
	Unique bool // a new cast ends the caster's earlier one (小心地滑: one puddle at a time)
	Made   bool // drawn for this ability (every one of the 42 since M4)
	// Blackout is the reach, px, within which an enemy building's lights
	// flicker out when it goes off (全棟停電; the sim's Dark keeps them out).
	Blackout float64
	// Allies is the reach, px, of CastEach from the caster (math.Inf(1):
	// the whole map); 0 when it has none.
	Allies float64
	// Lasting is drawn at every ZonePic of kind LastKind for as long as the
	// picture shows it (限時動態's marker, the 董事長立牌's carpet).
	Lasting  []FxPart
	LastKind uint8
	// Missile is whether the ability flies as the sim's own shot (an
	// EvShot of kind ShotFromAbility): its CastLand plays when it lands.
	Missile bool
	// Chain is whether it jumps (爆紅: an EvChain a jump plays CastExtra).
	Chain bool
}

// StatusFx is what any 社畜 under a status carries for as long as it lasts
// (the pie of a 畫大餅 shield, the pan of 甩鍋, the flag of 列管): drawn
// from the picture's status bits, so it starts and ends exactly with the
// host's status, whoever cast it.
type StatusFx struct {
	Bit   uint32
	Parts []FxPart
}

// Ability colours, each telling what it is (the teams' blue and red are
// kept for team things).
var (
	colGoldFx  = color.NRGBA{0xff, 0xd2, 0x5e, 0xff}
	colPink    = color.NRGBA{0xff, 0x6e, 0xa8, 0xff}
	colCyan    = color.NRGBA{0x5e, 0xe6, 0xf0, 0xff}
	colRec     = color.NRGBA{0xff, 0x3c, 0xa0, 0xff} // a hot-pink REC light and 「退」 ink: not the red team's hue
	colOrange  = color.NRGBA{0xff, 0x9a, 0x3c, 0xff}
	colAmber   = color.NRGBA{0xff, 0xb8, 0x40, 0xff}
	colWaterFx = color.NRGBA{0x5e, 0xf0, 0xe0, 0xff} // aqua water: sky blue read as the blue team
	colMint    = color.NRGBA{0x7a, 0xec, 0xc8, 0xff}
	colSky     = color.NRGBA{0xb4, 0xd8, 0xff, 0xff}
	colWhiteFx = color.NRGBA{0xff, 0xff, 0xff, 0xff}
	colYellow  = color.NRGBA{0xff, 0xe0, 0x40, 0xff}
	colAudit   = color.NRGBA{0xc0, 0x78, 0xff, 0xff} // audit violet: not red, which is a team's
)

// ability is a recipe's stages: go, and the others where there are any.
type ability struct {
	c                 kit.CharID
	slot              int
	goes, wind, extra []FxPart
	each, land, back  []FxPart
	lasting           []FxPart
	lastKind          uint8
	unique, missile   bool
	chain             bool
	blackout, allies  float64
}

// meleeList is the recipes of the six melee 社畜 (M3); rangedList
// (fxdata_ranged.go) has the other eight (M4).
var meleeList = []ability{
	// 主管
	{c: kit.CharManager, slot: 0, goes: []FxPart{
		{Mesh: MeshPie, At: AtTarget, Life: 0.35, R0: 1.5, R1: 1.5, H: 1.3, Arc: 0.9, Spin: 2, Tilt: FaceCam},
		{Mesh: MeshRingS, At: AtTarget, Col: colGoldFx, Start: 0.3, Life: 0.5, Fade: 0.3, R0: 14, R1: 32},
		{Stamp: "畫大餅！", At: AtCaster, Col: colGoldFx, Life: 0.9, Fade: 0.3},
	}},
	{c: kit.CharManager, slot: 1, goes: []FxPart{
		{Mesh: MeshRing, At: AtCaster, Col: colOrange, Life: 3, Fade: 0.4, R0: 26, R1: 26, Alpha: 0.8},
		{Mesh: MeshBurst, At: AtCaster, Col: colOrange, Life: 0.3, Fade: 0.2, R0: 10, R1: 30},
		{Stamp: "甩鍋！", At: AtCaster, Col: colOrange, Life: 0.9, Fade: 0.3},
	}, extra: []FxPart{
		{Mesh: MeshPan, At: AtTarget, Life: 0.3, R0: 1.6, R1: 1.6, H: 1.2, Arc: 0.6, Spin: 2, Tumble: 2.5},
		{Mesh: MeshBurst, At: AtTarget, Col: colOrange, Start: 0.28, Life: 0.25, Fade: 0.15, R0: 8, R1: 22},
	}},
	{c: kit.CharManager, slot: 2, goes: []FxPart{
		{Mesh: MeshPull, At: AtCaster, Pin: true, Team: true, Life: 0.45, Fade: 0.15, R0: 120, R1: 28},
		{Mesh: MeshZone, At: AtCaster, Pin: true, Team: true, Life: 0.6, Fade: 0.4, R0: 120, R1: 120, Alpha: 0.7},
		{Stamp: "臨時開會！", At: AtCaster, Col: colGoldFx, Big: true, Life: 1.2, Fade: 0.4},
	}},
	// 客服
	{c: kit.CharService, slot: 0, goes: []FxPart{
		{Mesh: MeshTaunt, At: AtCaster, Col: colPink, Life: 0.45, Fade: 0.2, R0: 30, R1: 90},
		{Mesh: MeshRing, At: AtCaster, Col: colPink, Start: 0.45, Life: 0.8, Fade: 0.4, R0: 90, R1: 90, Alpha: 0.6},
		{Stamp: "很高興為您服務～", At: AtCaster, Col: colPink, Life: 1.2, Fade: 0.4},
	}},
	{c: kit.CharService, slot: 1, wind: []FxPart{
		{Mesh: MeshDash, At: AtLink, Col: colCyan, Life: 0.15, W: 8, Alpha: 0.7},
	}, goes: []FxPart{
		{Mesh: MeshDash, At: AtLink, Col: colCyan, Life: 0.55, Fade: 0.35, W: 10},
		{Mesh: MeshBurst, At: AtCaster, Col: colCyan, Life: 0.35, Fade: 0.2, R0: 10, R1: 26},
		{Mesh: MeshBurst, At: AtTarget, Col: colCyan, Life: 0.35, Fade: 0.2, R0: 10, R1: 26},
		{Stamp: "幫您轉接", At: AtCaster, Col: colCyan, Life: 0.9, Fade: 0.3},
	}},
	{c: kit.CharService, slot: 2, goes: []FxPart{
		{Mesh: MeshDashRing, At: AtCaster, Team: true, Life: 4, Fade: 0.3, R0: 60, R1: 100, Grow: 0.25, Spin: 0.12},
		{Mesh: MeshDot, At: AtCaster, Col: colRec, Off: [2]float32{-60, -74}, Life: 4, Fade: 0.3, R0: 7, R1: 7, Blink: 1.5},
		{Stamp: "● 錄音中", At: AtCaster, Team: true, Off: [2]float32{-60, -84}, H: 0.3, Life: 4, Fade: 0.3},
		{Mesh: MeshRing, At: AtCaster, Col: colWhiteFx, Start: 4, Life: 0.35, Fade: 0.25, R0: 100, R1: 40}, // the call ends: stunned
		{Stamp: "錄好了", At: AtCaster, Team: true, Start: 4, Life: 0.9, Fade: 0.3},
	}},
	// 業務
	{c: kit.CharSales, slot: 0, goes: []FxPart{
		{Mesh: MeshStreak, At: AtPath, Col: colGoldFx, Life: 0.45, Fade: 0.3, W: 28},
		{Mesh: MeshCard, At: AtTarget, Start: 0.1, Life: 0.5, R0: 2.2, R1: 1.2, H: 1.4, Rise: 0.8, Spin: 2.5, Tumble: 1.5},
		{Mesh: MeshBurst, At: AtTarget, Col: colGoldFx, Start: 0.1, Life: 0.3, Fade: 0.2, R0: 8, R1: 24},
	}},
	{c: kit.CharSales, slot: 1, goes: []FxPart{
		{Mesh: MeshRingS, At: AtCaster, Col: colAmber, Life: 4, Fade: 0.4, R0: 18, R1: 22, Grow: 0.2, Alpha: 0.75},
		{Stamp: "乾杯！", At: AtCaster, Col: colAmber, Life: 1.0, Fade: 0.3},
	}},
	{c: kit.CharSales, slot: 2, goes: []FxPart{
		{Mesh: MeshBurst, At: AtCaster, Col: colGoldFx, Life: 0.4, Fade: 0.25, R0: 10, R1: 38},
		{Stamp: "衝業績！", At: AtCaster, Col: colGoldFx, Big: true, Life: 1.2, Fade: 0.4},
	}},
	// 總務
	{c: kit.CharGeneral, slot: 0, goes: []FxPart{
		{Mesh: MeshStreak, At: AtPath, Col: colWaterFx, Life: 0.6, Fade: 0.35, W: 32},
		{Mesh: MeshBurst, At: AtCaster, Pin: true, Col: colWaterFx, Start: 0.3, Life: 0.35, Fade: 0.2, R0: 10, R1: 34},
		{Mesh: MeshDrop, At: AtCaster, Pin: true, Off: [2]float32{-14, 4}, Start: 0.3, Life: 0.45, R0: 1.8, R1: 0.9, H: 0.8, Rise: 1.6},
		{Mesh: MeshDrop, At: AtCaster, Pin: true, Off: [2]float32{12, -6}, Start: 0.32, Life: 0.45, R0: 1.8, R1: 0.9, H: 0.9, Rise: 1.3},
		{Stamp: "送水來了！", At: AtCaster, Col: colWaterFx, Life: 0.9, Fade: 0.3},
	}},
	{c: kit.CharGeneral, slot: 1, unique: true, goes: []FxPart{
		{Mesh: MeshPuddle, At: AtCaster, Pin: true, Life: 4, Fade: 0.4, R0: 24, R1: 60, Grow: 0.3},
		{Stamp: "小心地滑", At: AtCaster, Pin: true, Off: [2]float32{24, 22}, H: 0.05, Col: colYellow, Small: true, Life: 4, Fade: 0.4},
	}},
	{c: kit.CharGeneral, slot: 2, blackout: 160, wind: []FxPart{
		{Mesh: MeshHazard, At: AtCaster, Pin: true, Life: 0.5, R0: 20, R1: 140},
	}, goes: []FxPart{
		{Mesh: MeshShade, At: AtPoint, Life: 0.9, Fade: 0.3, R0: 140, R1: 140},
		{Mesh: MeshRing, At: AtPoint, Col: colYellow, Life: 0.6, R0: 140, R1: 140, Blink: 9},
		{Mesh: MeshBolt, At: AtPoint, Off: [2]float32{-44, -12}, Life: 0.45, R0: 2.2, R1: 2.2, H: 1.7, Blink: 10},
		{Mesh: MeshBolt, At: AtPoint, Off: [2]float32{48, 10}, Start: 0.08, Life: 0.4, R0: 1.9, R1: 1.9, H: 1.5, Blink: 10},
		{Stamp: "停電！", At: AtPoint, Col: colYellow, Big: true, Life: 1.0, Fade: 0.3},
	}},
	// 實習生
	{c: kit.CharIntern, slot: 0, goes: []FxPart{
		{Mesh: MeshStreak, At: AtPath, Col: colMint, Life: 0.5, Fade: 0.3, W: 24},
		{Mesh: MeshBurst, At: AtTarget, Col: colWhiteFx, Start: 0.08, Life: 0.3, Fade: 0.2, R0: 8, R1: 24},
		{Stamp: "跑腿！", At: AtCaster, Col: colMint, Life: 0.8, Fade: 0.3},
	}},
	{c: kit.CharIntern, slot: 1, goes: []FxPart{
		{Mesh: MeshStreak, At: AtPath, Col: colSky, Life: 0.45, Fade: 0.3, W: 24},
		{Mesh: MeshClock, At: AtCaster, Off: [2]float32{20, -2}, Life: 2, Fade: 0.3, R0: 1.5, R1: 1.5, H: 1.9, Bob: 0.05, Tilt: FaceCam},
		{Stamp: "準時下班！", At: AtCaster, Col: colSky, Life: 1.0, Fade: 0.3},
	}},
	{c: kit.CharIntern, slot: 2, goes: []FxPart{
		{Mesh: MeshBurst, At: AtPoint, Col: colWhiteFx, Life: 0.35, Fade: 0.2, R0: 10, R1: 30},
		{Mesh: MeshBurst, At: AtTarget, Col: colGoldFx, Start: 0.06, Life: 0.35, Fade: 0.2, R0: 10, R1: 34},
		{Mesh: MeshBadge, At: AtCaster, Life: 0.9, Fade: 0.3, R0: 2.2, R1: 2.2, H: 1.9, Rise: 0.4, Spin: 1, Tilt: FaceCam},
		{Stamp: "轉正機會！", At: AtCaster, Col: colGoldFx, Big: true, Life: 1.1, Fade: 0.4},
	}},
	// 稽核
	{c: kit.CharAuditor, slot: 0, goes: []FxPart{
		{Mesh: MeshBurst, At: AtTarget, Col: colAudit, Start: 0.33, Life: 0.3, Fade: 0.2, R0: 8, R1: 26},
		{Stamp: "查", At: AtTarget, Col: colAudit, Big: true, Start: 0.33, Life: 0.8, Fade: 0.3},
	}},
	{c: kit.CharAuditor, slot: 1, goes: []FxPart{
		{Mesh: MeshDash, At: AtPath, Col: colAudit, Life: 0.4, Fade: 0.25, W: 8},
		{Mesh: MeshBurst, At: AtPoint, Col: colAudit, Life: 0.3, Fade: 0.2, R0: 8, R1: 24},
		{Mesh: MeshGlass, At: AtCaster, Life: 0.6, Fade: 0.2, R0: 1.4, R1: 2.2, H: 1.5, Spin: 1.5, Tilt: FaceCam},
		{Stamp: "突擊檢查！", At: AtTarget, Col: colAudit, Big: true, Life: 1.0, Fade: 0.3},
	}},
	{c: kit.CharAuditor, slot: 2, goes: []FxPart{
		{Mesh: MeshCross, At: AtTarget, Life: 1.0, Fade: 0.4, R0: 4, R1: 34, Grow: 0.15},
		{Mesh: MeshPaper, At: AtTarget, Pin: true, Off: [2]float32{-12, 0}, Life: 0.8, R0: 1.8, R1: 1.1, H: 1.0, Rise: 1.2, Tumble: 2},
		{Mesh: MeshPaper, At: AtTarget, Pin: true, Off: [2]float32{10, -8}, Start: 0.05, Life: 0.8, R0: 1.8, R1: 1.1, H: 1.1, Rise: 1.0, Tumble: 1.6},
		{Mesh: MeshPaper, At: AtTarget, Pin: true, Off: [2]float32{2, 10}, Start: 0.1, Life: 0.8, R0: 1.8, R1: 1.1, H: 0.9, Rise: 1.4, Tumble: 2.4},
		{Stamp: "帳目不符", At: AtTarget, Col: colAudit, Big: true, Life: 1.1, Fade: 0.4},
	}},
}

// statusList is what a 社畜 carries while a status lasts. Each of these
// statuses comes from one ability only (design.md), so its look can be
// that ability's: the melee ones here, the ranged ones in
// fxdata_ranged.go.
var statusList = append(meleeStatus, rangedStatus...)

var meleeStatus = []StatusFx{
	{StatusShield, []FxPart{ // 畫大餅: the pie held up in front like a shield
		{Mesh: MeshPie, At: AtCaster, Off: [2]float32{12, 14}, R0: 1.4, R1: 1.4, H: 1.05, Bob: 0.04, Spin: 0.25, Tilt: FaceCam},
	}},
	{StatusReflect, []FxPart{ // 甩鍋: a pan circling, ready to be thrown
		{Mesh: MeshPan, At: AtCaster, R0: 1.5, R1: 1.5, H: 1.15, Orbit: 22, Rate: 0.8, Tilt: 0.3},
	}},
	{StatusLifesteal, []FxPart{ // 應酬: two mugs clinking over the head
		{Mesh: MeshMug, At: AtCaster, Off: [2]float32{-13, 0}, R0: 1.7, R1: 1.7, H: 1.8, Bob: 0.05, Spin: 0.3},
		{Mesh: MeshMug, At: AtCaster, Off: [2]float32{13, 0}, R0: 1.7, R1: 1.7, H: 1.85, Bob: 0.05, Spin: -0.3},
	}},
	{StatusCDOverride, []FxPart{ // 年底衝業績: the sales chart rising beside the head
		{Mesh: MeshChart, At: AtCaster, Off: [2]float32{22, 0}, R0: 1.7, R1: 1.7, H: 1.8, Bob: 0.04},
		{Mesh: MeshRingS, At: AtCaster, Col: colGoldFx, R0: 20, R1: 20, Alpha: 0.55},
	}},
	{StatusFlag, []FxPart{ // 列管: the red flag on the back
		{Mesh: MeshFlag, At: AtCaster, Off: [2]float32{-9, -2}, R0: 1.3, R1: 1.3, H: 1.7, Bob: 0.02},
	}},
}

// StatusFxs is every status look.
func StatusFxs() []StatusFx { return statusList }

var recipes = func() (out [kit.NChars][3]FxRecipe) {
	for c := range out {
		for s := range out[c] {
			out[c][s] = FxRecipe{Char: kit.CharID(c), Slot: s}
		}
	}
	for _, list := range [2][]ability{meleeList, rangedList} {
		for _, a := range list {
			r := &out[a.c][a.slot]
			r.Stages = [NCastStages][]FxPart{CastGo: a.goes, CastWind: a.wind, CastExtra: a.extra,
				CastEach: a.each, CastLand: a.land, CastBack: a.back}
			r.Unique, r.Made, r.Blackout, r.Allies = a.unique, true, a.blackout, a.allies
			r.Lasting, r.LastKind, r.Missile, r.Chain = a.lasting, a.lastKind, a.missile, a.chain
		}
	}
	return out
}()

// RecipeOf is ability slot (0..2) of 社畜 c's recipe; nil for a slot or
// 社畜 that does not exist.
func RecipeOf(c kit.CharID, slot int) *FxRecipe {
	if c >= kit.NChars || slot < 0 || slot > 2 {
		return nil
	}
	return &recipes[c][slot]
}

// AbilityID is the ability as events and zones number it: char*3 + slot.
func AbilityID(c kit.CharID, slot int) int { return int(c)*3 + slot }
