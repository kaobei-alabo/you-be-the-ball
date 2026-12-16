package rules

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Phase is sim's phase, sent as it is.
type Phase = sim.Phase

// The phases (architecture 4.2).
const (
	PhaseGather    = sim.PhaseGather
	PhasePick      = sim.PhasePick
	PhaseLineup    = sim.PhaseLineup
	PhaseCountdown = sim.PhaseCountdown
	PhaseFight     = sim.PhaseFight
	PhaseEnding    = sim.PhaseEnding
)

// Picture is everything every player is shown, built fresh every Step
// (architecture 5.2). Minions, creatures and buildings are packed records
// to keep the frame small; static map data is never sent.
type Picture struct {
	V         uint8
	Tick      uint32
	Phase     Phase
	PhaseLeft uint16 // ticks
	Clock     uint16 // 0.1 s
	WaveIn    uint8  // 0.1 s, capped
	Kills     [2]uint8
	End       uint8     // reason<<2 | loser
	Heroes    []HeroPic // one per seat, seat order
	Minions   []byte    // packed 8 B records
	Creatures []byte    // packed 8 B records
	Bldg      []byte    // packed 4 B records, world.Buildings order
	Zones     []ZonePic // zones, puddle, ledger mat, decoy, 限時動態 markers, flags
	Pick      []PickPic // only during Pick and Lineup
	// Score is each seat's line of the result card, only during the
	// Ending, so the card drawn inside the Ending (architecture 4.2) is
	// the result's; levels are in Heroes.
	Score []ScorePic
}

// ScorePic is one seat's counts for the result card (Picture.Score): kills,
// deaths and assists capped at 255, and whether it is 本月最佳員工.
type ScorePic struct {
	Kills, Deaths, Assists uint8
	MVP                    bool
}

// HeroPic is one seat's 社畜 in the picture. X and Y are whole map pixels,
// rounded from the host's exact point, which keeps them free (architecture
// 3.3). Char is -1 until the 社畜 is in play. Speed is whole px/s, the
// speed the guest predicts with (WalkStep); Facing is 0..7 from east
// counter-clockwise, as view.Dir8; Warp counts warps mod 256, and a guest
// never lerps across a change of it.
type HeroPic struct {
	Char                                          int8
	X, Y                                          int16
	HP, MaxHP, Shield                             int16
	Lvl, XPPct, Anim, AnimT, Warp, Respawn, Speed uint8
	CD                                            [3]uint8 // CDPic: 0.1 s to 20 s, whole seconds above, CDLocked
	Status                                        uint32
	Flags                                         uint8 // away, dead, free cast, recast ready …
	Facing                                        uint8
}

// The bits of HeroPic.Flags, in the order of architecture 5.2.
const (
	HeroAway     uint8 = 1 << iota // 去開會: hidden, out of play
	HeroDead                       // waiting to respawn
	HeroFreeCast                   // a free cast is waiting (M4)
	HeroRecast                     // a 限時動態 return is ready (M4)
	HeroCasting                    // an ability is winding up (its EvCast came with the press)
	HeroForced                     // on a forced move: its own dash, or a knockback, pull or swap (no prediction)
)

// CDLocked is HeroPic.CD of an ability 3 below level 3: it cannot be used
// yet and ignores every cooldown change.
const CDLocked = 255

// CDPic is a cooldown of n ticks as HeroPic.CD sends it: tenths of a
// second, rounded up, up to 20 s (0..200), then whole seconds, rounded
// up (201..254 are 21..74 s), so the 38-45 s of every ability 3 fit a
// byte and a slot never shows ready early. CDSecs reads it back.
func CDPic(n int32) uint8 {
	tenths := (n*10 + sim.TPS - 1) / sim.TPS
	if tenths <= 200 {
		return uint8(max(tenths, 0))
	}
	secs := (n + sim.TPS - 1) / sim.TPS
	return uint8(min(200+secs-20, CDLocked-1))
}

// CDSecs is how many seconds a HeroPic.CD value says are left (at most;
// never less than the host's), or −1 for CDLocked.
func CDSecs(v uint8) float64 {
	switch {
	case v == CDLocked:
		return -1
	case v <= 200:
		return float64(v) / 10
	}
	return float64(v) - 200 + 20
}

// The values of HeroPic.Anim and of a unit record's Act: what the unit is
// doing, for its clip. AnimT is the ticks left of an attack's pose.
const (
	AnimIdle   = uint8(sim.ActIdle)
	AnimWalk   = uint8(sim.ActWalk)
	AnimAttack = uint8(sim.ActAttack)
)

// The bits of HeroPic.Status: bit k is sim's status kind k (StatusOf),
// and StatusRush is 趕打卡 (+50% on the own half, not hurt for 3 s).
const (
	StatusStun        = uint32(1) << sim.SKStun
	StatusRoot        = uint32(1) << sim.SKRoot
	StatusSilence     = uint32(1) << sim.SKSilence
	StatusTaunt       = uint32(1) << sim.SKTaunt
	StatusSeize       = uint32(1) << sim.SKSeize
	StatusSlow        = uint32(1) << sim.SKSlow
	StatusHaste       = uint32(1) << sim.SKHaste
	StatusAtkInterval = uint32(1) << sim.SKAtkInterval
	StatusDmgTaken    = uint32(1) << sim.SKDmgTaken // 甩鍋, 臨時開會, 很高興為您服務 (less) …
	StatusDmgDealt    = uint32(1) << sim.SKDmgDealt // 本通電話將會錄音 (less) …
	StatusShield      = uint32(1) << sim.SKShield
	StatusLifesteal   = uint32(1) << sim.SKLifesteal
	StatusReflect     = uint32(1) << sim.SKReflect
	StatusFlag        = uint32(1) << sim.SKFlag // unused: the flag is a ZoneKindFlag record
	StatusMark        = uint32(1) << sim.SKMark // 查帳: +25% damage taken
	StatusFreeCast    = uint32(1) << sim.SKFreeCast
	StatusImmune      = uint32(1) << sim.SKImmune
	StatusChainImmune = uint32(1) << sim.SKChainImmune // the coffee cup of the chain limit
	StatusDoT         = uint32(1) << sim.SKDoT
	StatusNextAttack  = uint32(1) << sim.SKNextAttack
	StatusCDOverride  = uint32(1) << sim.SKCDOverride
	StatusBurnout     = uint32(1) << sim.SKBurnout // 爆肝: a slow by every rule, shown as itself
	StatusRush        = uint32(1) << 31
)

// The bits of a minion or creature record's Status (5 bits, map.md
// section 11).
const (
	UnitStunned uint8 = 1 << iota
	UnitRooted
	UnitSlowed
	UnitTaunted
	UnitAwake // a camp creature that is fighting
)

// PictureV is Picture.V, the layout of the picture; it changes with
// Info.Version. 4: cooldowns, shields, zones, flags and wind-ups (M3);
// 5: decoys, 限時動態 markers and areas waiting to land among the zones,
// and the free-cast and recast flags (M4); 6: the creature records, their
// AnimJam and AnimRing, and EvCamp, HitCreature and ShotCreature (M5).
const PictureV = 6

// The end reasons of Picture.End (End>>2; End&3 is the losing team, or
// world.TeamNeutral on a draw), sim's EndReason values.
const (
	EndNone    = uint8(sim.EndNone)
	EndHQ      = uint8(sim.EndHQ)
	EndLights  = uint8(sim.EndLights)
	EndForfeit = uint8(sim.EndForfeit)
	EndDraw    = uint8(sim.EndDraw)
)

// ZonePic is a zone or marker on the ground (zonePics): Kind is the
// ability (char*3+slot) whose zone or wind-up it is, or ZoneKindDecoy,
// ZoneKindMarker or ZoneKindFlag; Owner the caster's seat; X/Y where (a
// flag: the flagged 社畜); R its radius in px (0 for a flag); Left the
// time it has left in 0.1 s, capped at 255; HP the decoy's health, or a
// flag's flagged unit id.
type ZonePic struct {
	Kind  uint8 // char*3+slot, or decoy/marker/flag
	Owner uint8
	X, Y  int16
	R     uint8
	Left  uint8
	HP    int16
}

// PickPic is one seat's pick (Picture.Pick, during Pick and Lineup):
// Cursor is the card it hovers, 0..13 (kit.CharID order on the 7x2 grid)
// or -1 before its first press; Char is the 社畜 it locked, or -1.
type PickPic struct {
	Cursor int8
	Locked bool
	Char   int8
}

// UnitRec is an unpacked minion or creature record. Fade is the record's
// out-of-play bit: a creature fading home after its camp's reset, or a
// minion still on its way out of its 總公司 (map.md section 5), which
// nothing can aim at or hit yet; Leaving names the second.
type UnitRec struct {
	ID     uint16
	X, Y   int16
	HPFrac uint8
	Team   world.Team
	Kind   world.BodyKind
	Warp   uint8
	Fade   bool
	Act    uint8
	Status uint8
}

// BldRec is an unpacked building record.
type BldRec struct {
	HP                                         uint16
	Locked, Fallen, Dark, Protected, HitRecent bool
	ShotT                                      uint8
}

// pictureOf is what every player is shown after the tick s has just run.
// It is built fresh: the Heroes slice and the packed records are new, and
// nothing in it points into s, so the framework may encode it later on
// another goroutine while the host steps on (TestPictureDoesNotAlias).
func pictureOf(s *sim.State) Picture {
	p := Picture{
		V: PictureV, Tick: s.Tick, Phase: s.Phase,
		PhaseLeft: uint16(max(0, min(s.PhaseT, 1<<16-1))),
		Clock:     uint16(max(0, min(s.Clock*10/sim.TPS, 1<<16-1))),
		WaveIn:    waveIn(s),
		Kills:     [2]uint8{uint8(min(s.Kills[0], 255)), uint8(min(s.Kills[1], 255))},
		End:       uint8(s.End.Reason)<<2 | uint8(s.End.Loser&3),
		Heroes:    make([]HeroPic, s.NHeroes),
	}
	for i := range s.NHeroes {
		p.Heroes[i] = heroPic(s, i)
	}
	if len(s.Minions) > 0 {
		p.Minions = make([]byte, 0, len(s.Minions)*unitRecBytes)
		for i := range s.Minions {
			p.Minions = AppendUnit(p.Minions, minionRec(&s.Minions[i]))
		}
	}
	p.Creatures = creaturePics(s)
	p.Bldg = make([]byte, 0, len(s.Bldg)*bldRecBytes)
	for i := range s.Bldg {
		p.Bldg = AppendBldg(p.Bldg, bldgRec(s, i))
	}
	if s.Phase == PhaseEnding {
		p.Score = scoreOf(s)
	}
	if s.Phase == PhaseFight {
		p.Zones = zonePics(s)
	}
	if s.Phase == PhasePick || s.Phase == PhaseLineup {
		p.Pick = make([]PickPic, s.NHeroes)
		for i := range p.Pick {
			p.Pick[i] = pickPic(&s.Pick[i])
		}
	}
	return p
}

// scoreOf is every seat's line of the result card as it stands.
func scoreOf(s *sim.State) []ScorePic {
	out := make([]ScorePic, s.NHeroes)
	mvp := s.MVP()
	c := func(n int32) uint8 { return uint8(max(0, min(n, 255))) }
	for i := range out {
		st := &s.Heroes[i].Stats
		out[i] = ScorePic{Kills: c(st.Kills), Deaths: c(st.Deaths), Assists: c(st.Assists), MVP: i == mvp}
	}
	return out
}

// pickPic is one seat's pick as every screen shows it: the card under its
// cursor (-1 before its first press) and, once locked, its 社畜 (-1 until
// then). Every seat sees every cursor; the pick screen hides the enemy's.
func pickPic(ps *sim.PickSlot) PickPic {
	pp := PickPic{Cursor: ps.Cursor, Locked: ps.Locked, Char: -1}
	if ps.Locked {
		pp.Char = int8(ps.Char)
	}
	return pp
}

// heroPic is one 社畜 as the picture shows it.
func heroPic(s *sim.State, seat int) HeroPic {
	h := &s.Heroes[seat]
	hp := HeroPic{Char: -1, Facing: h.Facing, Anim: uint8(h.Act), Lvl: uint8(h.Level)}
	if s.Phase < PhaseCountdown {
		return hp // not in play yet
	}
	x, y := pixel(h.Body.Pos())
	hp.Char, hp.X, hp.Y = int8(h.Char), x, y
	hp.HP, hp.MaxHP = clamp16(h.HP), clamp16(h.MaxHP)
	hp.AnimT = uint8(min(max(h.ActT, 0), 255))
	hp.Warp = h.Body.WarpN()
	hp.Speed = uint8(min(s.Speed(seat), 255))
	hp.XPPct = xpPct(h)
	hp.Status = StatusOf(&h.Core)
	if s.Rushing(seat) {
		hp.Status |= StatusRush
	}
	if h.Away || h.Meeting {
		hp.Flags |= HeroAway
	}
	if h.Dead {
		hp.Flags |= HeroDead
		hp.Respawn = uint8(min((h.Respawn+sim.TPS-1)/sim.TPS, 255))
	}
	if h.Cast.On {
		hp.Flags |= HeroCasting
	}
	if h.Forced.Left > 0 {
		hp.Flags |= HeroForced
	}
	if hp.Status&StatusFreeCast != 0 {
		hp.Flags |= HeroFreeCast
	}
	if h.Recast.Left > 0 {
		hp.Flags |= HeroRecast
	}
	hp.Shield = clamp16(h.St.Shield())
	for k := range hp.CD {
		hp.CD[k] = CDPic(h.CD[k])
	}
	if h.Level < 3 {
		hp.CD[2] = CDLocked
	}
	return hp
}

// xpPct is how far the 社畜 is from its level to the next, 0..100 (100 at
// the top level).
func xpPct(h *sim.Hero) uint8 {
	lvl := int(h.Level)
	if lvl >= len(kit.XPCum) {
		return 100
	}
	lo, hi := float64(kit.XPCum[lvl-1]), float64(kit.XPCum[lvl])
	return uint8(max(0, min(math.Floor((h.XP-lo)*100/(hi-lo)), 100)))
}

// StatusOf is a unit's statuses as HeroPic.Status bits: bit k for sim's
// status kind k. The rules' own bookkeeping (SKOnce, 改需求's once per
// 4 s) is not shown.
func StatusOf(c *sim.Core) uint32 {
	var b uint32
	for i := range int(c.St.N) {
		if k := c.St.A[i].Kind; k != sim.SKOnce {
			b |= 1 << k
		}
	}
	return b
}

// minionRec is one minion as its packed record shows it; one on its way
// out has Fade set (Leaving), in the bit a fading creature uses, so the
// record stays 8 bytes.
func minionRec(m *sim.Minion) UnitRec {
	x, y := pixel(m.Body.Pos())
	return UnitRec{ID: uint16(m.ID), X: x, Y: y, HPFrac: hpFrac(m.HP, m.MaxHP), Team: m.Team, Kind: m.BK,
		Warp: m.Body.WarpN() & 3, Fade: m.Leaving(), Act: uint8(m.Act), Status: unitStatus(&m.Core)}
}

// Leaving is whether r is a minion on its way out of its 總公司: drawn
// as it likes, but not a target for anyone (a computer player included)
// until the bit clears.
func (r UnitRec) Leaving() bool {
	return r.Fade && (r.Kind == world.KindDispatch || r.Kind == world.KindTemp)
}

// statusAggro is a minion's 很高興為您服務 aggro, pictured as taunted.
const statusAggro = uint32(1) << sim.SKAggro

// bldgRec is building i as its packed record shows it.
func bldgRec(s *sim.State, i int) BldRec {
	b := &s.Bldg[i]
	return BldRec{
		HP: uint16(max(0, min(math.Ceil(b.HP), 1<<16-1))), Locked: b.Locked, Fallen: b.Fallen,
		Dark: b.Dark > 0, Protected: b.Protected,
		HitRecent: b.HitAt > 0 && s.Clock-b.HitAt < sim.Ticks(sim.HitRecent),
		ShotT:     uint8(min(max(b.ShotT, 0), 255)),
	}
}

// hpFrac is hp over max as 0..255, rounded up so a living unit never
// shows 0.
func hpFrac(hp, maxHP float64) uint8 {
	if maxHP <= 0 || hp <= 0 {
		return 0
	}
	return uint8(max(1, min(math.Ceil(hp*255/maxHP), 255)))
}

// waveIn is the time to the next wave in 0.1 s, capped at a byte; 0
// outside the fight.
func waveIn(s *sim.State) uint8 {
	return uint8(max(0, min(s.NextWave()*10/sim.TPS, 255)))
}

// pixel is p in whole map pixels, rounded half away from zero (so twins
// round alike). Rounding a free point keeps it free (architecture 3.3).
func pixel(p world.Pt) (x, y int16) {
	r := func(v int32) int16 {
		if v < 0 {
			return -int16((-v + world.Sub/2) / world.Sub)
		}
		return int16((v + world.Sub/2) / world.Sub)
	}
	return r(p.X), r(p.Y)
}

// clamp16 is v rounded into an int16.
func clamp16(v float64) int16 { return int16(max(-32768, min(math.Round(v), 32767))) }
