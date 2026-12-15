package rules

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The values of a creature record's Act past AnimAttack (map.md section
// 11: idle, walk, attack, wind-up, copier jammed, clock ringing).
const (
	AnimJam  = uint8(sim.ActJam)  // 卡紙: the copier's red light, 「卡紙 請洽總務」
	AnimRing = uint8(sim.ActRing) // the clock's 0.6 s telegraph before 「嗶！」
)

// The camp event kinds (Event.T of an EvCamp; Event.N is the camp in
// world.Camps order).
const (
	CampUp      = sim.CampUp
	CampWake    = sim.CampWake
	CampReset   = sim.CampReset
	CampSleep   = sim.CampSleep
	CampCleared = sim.CampCleared
)

// HitCreature and ShotCreature are a creature's blow (or a clock's ring)
// and shot as Event.T of an EvHit and an EvShot.
const (
	HitCreature  = uint8(sim.HitCreature)
	ShotCreature = uint8(sim.ShotCreature)
)

// The camp numbers a screen draws by (sim's config), exported here so the
// view's warning ring, telegraph, jam and fade can never drift from the
// rules (the view does not import sim).
const (
	FirstCreatureID = uint16(sim.IDCreature)      // the first creature's unit id
	LastCreatureID  = uint16(sim.IDCreature) + 15 // the last (16 creatures)
	ClockRingPx     = sim.ClockRingR              // the clock's ring hurts every 社畜 this close
	ClockTellSecs   = float64(sim.ClockTelegraph) // its ring is shown this long ahead
	CopierJamSecs   = float64(sim.CopierJam)      // 「卡紙」 lasts this long
	CopierJamShots  = sim.CopierJamEvery          // … after every this many shots
	CampFadeSecs    = float64(sim.CampFade)       // a reset creature is out of play this long
)

// CampOf is the camp (world.Camps order) and member a creature record's
// id names, for the minimap's dots, the big map and devdrive.
func CampOf(id uint16) (camp, member int, ok bool) { return sim.CampOf(sim.UnitID(id)) }

// creaturePics is one packed record per creature on the map (a fading one
// included, with Fade set), in id order; nil when there is none. Status
// carries UnitAwake while its camp fights (for the clock: while it is
// awake), as well as stun, root, slow and taunt (很高興為您服務's aggro
// counts as taunted).
func creaturePics(s *sim.State) []byte {
	var out []byte
	for i := range s.Creatures {
		cr := &s.Creatures[i]
		if !cr.Body.Live() || cr.HP <= 0 {
			continue
		}
		if out == nil {
			out = make([]byte, 0, len(s.Creatures)*unitRecBytes)
		}
		x, y := pixel(cr.Body.Pos())
		r := UnitRec{ID: uint16(cr.ID), X: x, Y: y, HPFrac: hpFrac(cr.HP, cr.MaxHP), Team: world.TeamNeutral,
			Kind: cr.BK, Warp: cr.Body.WarpN() & 3, Fade: cr.Fade > 0, Act: uint8(cr.Act), Status: unitStatus(&cr.Core)}
		if s.Camps[cr.Camp].Awake {
			r.Status |= UnitAwake
		}
		out = AppendUnit(out, r)
	}
	return out
}

// unitStatus is a minion's or creature's statuses as a record's Status
// bits (5 bits: stunned, rooted, slowed, taunted; UnitAwake is the
// caller's).
func unitStatus(c *sim.Core) uint8 {
	st := StatusOf(c)
	var out uint8
	for _, b := range [...]struct {
		hero uint32
		unit uint8
	}{{StatusStun, UnitStunned}, {StatusRoot, UnitRooted}, {StatusSlow | StatusBurnout, UnitSlowed}, {StatusTaunt | statusAggro, UnitTaunted}} {
		if st&b.hero != 0 {
			out |= b.unit
		}
	}
	return out
}
