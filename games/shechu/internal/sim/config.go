package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TPS is how many ticks the match runs a second. Every duration elsewhere is
// in seconds and converted with Ticks, so 30 is a one-line fallback
// (architecture 5.4).
const TPS = 60

// Ticks is s in ticks, rounded to the nearest: 0.15 s = 9, 0.25 s = 15.
func Ticks(s kit.Sec) int32 { return int32(math.Round(float64(s) * TPS)) }

// Every number of the rules lives here, in seconds and px (design.md and
// map.md, with map.md section 12 applied).
const (
	MaxSeats = 6 // 1v1, 2v2 or 3v3

	GatherMax      kit.Sec = 10 // Gather waits at most this long for every human
	LineupTime     kit.Sec = 3
	CountdownTime  kit.Sec = 3
	EndingTime     kit.Sec = 10 // 4 s glide + 6 s result card (architecture 4.2)
	WavePeriodStd  kit.Sec = 20
	WavePeriodFast kit.Sec = 14      // 節奏 加班
	FirstWave      kit.Sec = 10      // the first wave leaves at 0:10
	TrainSoon      kit.Sec = 14 * 60 // 14:00: the 末班捷運 countdown shows
	LastTrain      kit.Sec = 15 * 60 // 15:00 末班捷運 (map.md section 8)
	LightsSoon     kit.Sec = 19 * 60 // 19:00: the 熄燈倒數 shows
	LightsOut      kit.Sec = 20 * 60 // 20:00 大樓熄燈 ends the match

	// The pick grid: 7 columns by 2 rows, card i is kit.CharID i.
	PickCols = 7
	PickRows = 2

	// waveInCap is the most Picture.WaveIn can say, in 0.1 s.
	waveInCap = 255

	// seedSalt is mixed into setup.Seed (architecture 4.15).
	seedSalt = 0x73686563
)

// Players who drop (design.md "Flow", architecture 4.13). Away time is
// counted in fight, countdown and ending ticks (AwayFor), never in
// Gather, Pick or Lineup.
const (
	// ForfeitAfter: a team whose every player has been away this long
	// loses (EndForfeit). Both teams on one tick: a draw.
	ForfeitAfter kit.Sec = 15
	// ShortAfter: a teammate away longer than this counts as missing. The
	// framework's room holds a dropped seat about 10 s, so by then the
	// seat is usually gone for the match.
	ShortAfter kit.Sec = 10
	// ShortBonus is the short-handed bonus per missing teammate: × (1 +
	// ShortBonus × n) on most health and on every hit the 社畜 deals
	// (design.md's proposal, to be set by playtest).
	ShortBonus = 0.15
)

// Damage (design.md "Aim rules", map.md section 4).
const (
	HeroToBldg           = 0.5   // every 社畜 hit deals 50% to buildings …
	HeroToHQLate         = 1.0   // … but 100% to a 總公司 from 15:00
	ProtectCut           = 0.70  // a building with no enemy minion near takes 70% less, until 15:00
	ProtectR             = 200.0 // px from its box edge
	AssistTime   kit.Sec = 5     // damage (or heal) this recent makes an assist
	HitRecent    kit.Sec = 2     // a building hit this recent rings on the minimap
	DoTEvery     kit.Sec = 0.5
	AttackAnim   kit.Sec = 0.3 // how long a swing is pictured (Anim = AnimAttack)
)

// Buildings (map.md section 4). The tables are by world.Tier.
var (
	bldgHP  = [3]float64{world.TierOffice: 1800, world.TierBranch: 2400, world.TierHQ: 3600}
	bldgDmg = [3]float64{world.TierOffice: 70, world.TierBranch: 80, world.TierHQ: 110}
	// bldgXP is what every living enemy 社畜 gets when one falls; a
	// fallen 總公司 ends the match instead.
	bldgXP = [3]float64{world.TierOffice: 100, world.TierBranch: 150}
	// formatHP is the building HP factor by team size (map.md section 9).
	formatHP = [4]float64{1: 0.6, 2: 0.8, 3: 1.0}
)

const (
	BldgInterval  kit.Sec = 1.0
	BldgAggroTime kit.Sec = 2 // switch to an enemy 社畜 that hurt an ally in range this recently
	// BldgShotSpeed is how fast a building's shot flies, px/s. map.md
	// gives none; shots always hit, so this only sets how long one is seen.
	BldgShotSpeed = 480.0
	HQHealR       = 90.0 // px from the 總公司 box: allied 社畜 heal …
	HQHealPct     = 0.08 // … 8% of their most HP per second
)

// Deaths, experience and levels (design.md "Levels", map.md sections 7-8).
const (
	RespawnBase   kit.Sec = 6
	RespawnPerLvl kit.Sec = 2
	RespawnLate           = 1.5 // from 15:00
	KillXPBase            = 100.0
	KillXPPerLvl          = 20.0
	MinionXPR             = 220.0 // px: allied 社畜 this near a dying enemy minion share its XP
	MaxLevel              = 8

	// RushPct is 趕打卡: +50% move speed on the own half with no damage
	// taken for RushQuiet. It does not stack with other haste: the larger wins.
	RushPct           = 0.5
	RushQuiet kit.Sec = 3

	// xpEps keeps a share summed in fractions (46.67 × 3) from missing a
	// level by a rounding error.
	xpEps = 1e-6
)

// MinionStats is one minion kind's numbers at 0:00 (map.md section 5).
type MinionStats struct {
	HP, Dmg   float64
	Interval  kit.Sec
	Reach     float64 // px, centre to centre (to a building: from its box edge)
	ShotSpeed float64 // px/s; 0 for melee
	Speed     float64 // px/s
	XP        float64 // shared by the enemy 社畜 within MinionXPR when it dies
}

// minionStats is by world.BodyKind: 派遣人員 and 工讀生.
var minionStats = [3]MinionStats{
	world.KindDispatch: {HP: 300, Dmg: 18, Interval: 1.0, Reach: 30, Speed: 60, XP: 12},
	// The 工讀生's shot speed is not in map.md; it is a slow throw.
	world.KindTemp: {HP: 200, Dmg: 24, Interval: 1.2, Reach: 110, ShotSpeed: 300, Speed: 60, XP: 18},
}

const (
	// MinionGrowth is +6% HP and damage per minute of match time, fixed
	// when the minion spawns.
	MinionGrowth = 0.06
	// MinionCap is the most alive per lane per team (a safety limit).
	MinionCap = 9
	// WaveShift is how far along its lane a wave walks out of its door
	// before its minions are ordinary, px: world.WaveShift (it lives with
	// the door spots and the clear line in world).
	WaveShift = world.WaveShift

	// The minion target rule (map.md section 5): an enemy minion or 社畜
	// within MinionAggroR of the minion whose point is within MinionLaneR
	// of the lane's centreline; else the next enemy building of the lane.
	MinionAggroR = 150.0
	MinionLaneR  = 140.0
	// MinionApproachR is how near a building target must be before a
	// minion leaves its line to walk up to the box; farther away it walks
	// its lane, which runs past the building.
	MinionApproachR = 150.0
	// minionShift and minionShifts: when the steering point is not free a
	// minion tries it shifted right of travel 8 px at a time, up to 64
	// (architecture 4.4).
	minionShift  = 8.0
	minionShifts = 8
)

// minionFormation is each wave slot's kind, in world.WaveSlots order:
// the two 派遣人員 spawn first, so a wave cut by the cap loses its 工讀生
// first (map.md section 5).
var minionFormation = [3]world.BodyKind{
	world.SlotDispatchL: world.KindDispatch,
	world.SlotDispatchR: world.KindDispatch,
	world.SlotTemp:      world.KindTemp,
}

// MVP score weights (本月最佳員工, architecture 4.14): per kill, assist
// and death, and per 100 damage to units, to buildings and healed.
const (
	mvpKill, mvpAssist, mvpDeath = 3.0, 1.5, -1.0
	mvpDamage, mvpBldg, mvpHeal  = 1.0, 1.0, 1.0
)

// fixedPick is the 社畜 each seat holds from New until the Pick phase
// gives it its own, so the state is always whole: one per seat, all
// different, with a spread of walking speeds (94 to 76 px/s).
var fixedPick = [MaxSeats]kit.CharID{
	kit.CharSales, kit.CharIntern, kit.CharService,
	kit.CharGeneral, kit.CharMarketing, kit.CharLegal,
}

// homeSpread is each teammate's offset from the team's respawn point by
// its place in the team (blue's; red's are the half-turn): 28 px apart on
// each axis, more than a 24 px foot, and all three on the 總公司's side of
// the respawn point, so every one of them stands inside the 90 px heal
// zone (map.md section 8: blue's at 83, 86 and 45 px from the box). The
// third used to stand south-east of the point, 98 px away, and came back
// without healing.
var homeSpread = [3]world.Pt{
	{},
	{X: -28 * world.Sub, Y: -28 * world.Sub},
	{X: -28 * world.Sub, Y: 28 * world.Sub},
}

// homeFacing is the way a 社畜 faces when it spawns: toward the enemy
// corner (blue's base is south-west, so north-east, Dir 1; red south-west).
var homeFacing = [2]uint8{world.TeamBlue: 1, world.TeamRed: 5}

// Abilities, statuses and control (design.md "Effect vocabulary" and
// "Control rules", architecture 4.4-4.7).
const (
	// The chain limit: a control landing within ChainGap after the last one
	// ended lasts ChainCut as long; ChainMax of control inside ChainWindow
	// gives ChainImmune of immunity to control.
	ChainGap    kit.Sec = 2
	ChainCut            = 0.5
	ChainMax    kit.Sec = 3
	ChainWindow kit.Sec = 6
	ChainImmune kit.Sec = 1.5

	// AtkIntervalFloor is the shortest an attack interval can be made.
	AtkIntervalFloor kit.Sec = 0.25

	// KnockSpeed and PullSpeed are how fast a knockback or a pull carries a
	// unit, px/s (design.md gives none): 10 px a tick, so 90 px take 9.
	KnockSpeed = 600.0
	PullSpeed  = 600.0
	// StopBeside is how far from a target's point a dash to it or a pull
	// toward the caster stops: one foot's width, so the two feet meet.
	StopBeside = 24.0
	// TouchPx is how near two feet must come for a charge or a run-through
	// to touch a unit: they meet or come within this many px.
	TouchPx = 2.0
	// FacingReach is where an ability with no target and no move of its
	// own locks its point: this far along the caster's facing.
	FacingReach = 60.0

	// DealtBucket is the width of one slot of the 帳目不符 record
	// (Hero.DealtQ, 16 of them: 4 s).
	DealtBucket kit.Sec = 0.25
)

// The ability kinds of Event.N and ZonePic.Kind: a 社畜's ability is
// char*3+slot (0..41); the markers that are no ability come after.
const (
	KindDecoy  = 42 // 董事長立牌 (M4)
	KindMarker = 43 // a 限時動態 marker (M4)
	KindFlag   = 44 // 稽核's 列管 flag on a 社畜: ZonePic.HP is the flagged unit's id
)

// Neutral camps (map.md section 6, architecture 4.11). Ranges and reaches
// are centre to centre, px; damage and HP are at 0:00 and grow like the
// minions' (+6% a minute, fixed when the camp appears).
const (
	CampFirst      kit.Sec = 60 // every camp appears first at 1:00
	CampRespawn    kit.Sec = 75 // after its last creature died …
	ClockRespawn   kit.Sec = 90 // … the clocks' own
	CampQuiet      kit.Sec = 4  // a camp resets after this long with no 社畜 damage, or dealing none
	CampHitterTime kit.Sec = 4  // the aggro switch takes a 社畜 that hurt the camp this recently
	CampFade       kit.Sec = 0.5
	CampGrowth             = 0.06
	CampXPR                = 220.0 // px: the killer's team within this of a dying creature shares its XP …
	ClockXPR               = 300.0 // … the clock's
	CopierJamEvery         = 3     // 卡紙 after every third shot …
	CopierJam      kit.Sec = 2     // … for 2 s
	MugSpeedUp             = 0.25  // each broken mug gives the others +25% attack speed (stacking)
	BoardRootEvery kit.Sec = 10    // 會議延長: a slam roots once every 10 s …
	BoardRoot      kit.Sec = 0.75  // … for 0.75 s
	BoardNoteCut           = 0.5   // 待辦事項未結: 50% less damage while a note lives
	ClockAwake     kit.Sec = 6     // the clock is awake while hit this recently
	ClockRingEvery kit.Sec = 4
	ClockTelegraph kit.Sec = 0.6
	ClockRingR             = 200.0
	ClockRingDmg           = 60.0
	// CopierShotSpeed and NoteShotSpeed are how fast the paper sheet and a
	// note fly, px/s: map.md gives none; shots always hit, so this only sets
	// how long one is seen.
	CopierShotSpeed = 360.0
	NoteShotSpeed   = 300.0
)

// CreatureStats is one creature kind's numbers at 0:00 (map.md section 6).
// XP is the 3v3 value; campXP scales it to the format, whole per creature.
type CreatureStats struct {
	HP, Dmg   float64
	Interval  kit.Sec
	Reach     float64 // px, centre to centre
	ShotSpeed float64 // px/s; 0 for a blow that lands at once
	Speed     float64 // px/s; 0 for one that never moves
	XP        int
}

// creatureStats is by world.BodyKind; the clock has no attack (it rings).
var creatureStats = [world.KindClock + 1]CreatureStats{
	world.KindCopier: {HP: 1000, Dmg: 32, Interval: 1.4, Reach: 200, ShotSpeed: CopierShotSpeed, XP: 42},
	world.KindMug:    {HP: 280, Dmg: 16, Interval: 1.0, Reach: 30, Speed: 80, XP: 13},
	world.KindBoard:  {HP: 1600, Dmg: 45, Interval: 1.6, Reach: 50, XP: 72},
	world.KindNote:   {HP: 160, Dmg: 12, Interval: 1.0, Reach: 100, ShotSpeed: NoteShotSpeed, Speed: 90, XP: 12},
	world.KindClock:  {HP: 1400, XP: 90},
}
