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
	CD                                            [3]uint8 // 0.1 s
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
)

// The values of HeroPic.Anim: what the 社畜 is doing, for its clip.
const (
	AnimIdle = uint8(sim.ActIdle)
	AnimWalk = uint8(sim.ActWalk)
)

// PictureV is Picture.V, the layout of the picture; it changes with
// Info.Version.
const PictureV = 1

// The end reasons of Picture.End (End>>2; End&3 is the losing team, or
// world.TeamNeutral on a draw), sim's EndReason values.
const (
	EndNone    = uint8(sim.EndNone)
	EndHQ      = uint8(sim.EndHQ)
	EndLights  = uint8(sim.EndLights)
	EndForfeit = uint8(sim.EndForfeit)
	EndDraw    = uint8(sim.EndDraw)
)

// ZonePic is a zone or marker on the ground.
type ZonePic struct {
	Kind  uint8 // char*3+slot, or decoy/marker/flag
	Owner uint8
	X, Y  int16
	R     uint8
	Left  uint8
	HP    int16
}

// PickPic is one seat's pick cursor.
type PickPic struct {
	Cursor int8
	Locked bool
	Char   int8
}

// UnitRec is an unpacked minion or creature record.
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
// It is built fresh: the Heroes slice is new, and nothing in it points into
// s, so the framework may encode it later on another goroutine while the
// host steps on (TestPictureDoesNotAlias).
func pictureOf(s *sim.State) Picture {
	p := Picture{
		V: PictureV, Tick: s.Tick, Phase: s.Phase,
		PhaseLeft: uint16(max(0, min(s.PhaseT, 1<<16-1))),
		Clock:     uint16(max(0, min(s.Clock*10/sim.TPS, 1<<16-1))),
		WaveIn:    waveIn(s),
		End:       uint8(s.End.Reason)<<2 | uint8(s.End.Loser&3),
		Heroes:    make([]HeroPic, s.NHeroes),
	}
	for i := range s.NHeroes {
		p.Heroes[i] = heroPic(&s.Heroes[i], s.Phase)
	}
	return p
}

// heroPic is one 社畜 as the picture shows it.
func heroPic(h *sim.Hero, ph Phase) HeroPic {
	hp := HeroPic{Char: -1, Facing: h.Facing, Anim: uint8(h.Act), Lvl: uint8(h.Level)}
	if ph < PhaseCountdown {
		return hp // not in play yet
	}
	x, y := pixel(h.Body.Pos())
	hp.Char, hp.X, hp.Y = int8(h.Char), x, y
	hp.HP, hp.MaxHP = clamp16(h.HP), clamp16(h.MaxHP)
	hp.Warp = h.Body.WarpN()
	hp.Speed = uint8(min(kit.Get(h.Char).Speed, 255))
	if h.Away || h.Meeting {
		hp.Flags |= HeroAway
	}
	return hp
}

// waveIn is the time to the next wave in 0.1 s, capped at a byte; 0
// outside the fight.
func waveIn(s *sim.State) uint8 {
	if s.Phase != PhaseFight {
		return 0
	}
	first, period := sim.Ticks(sim.FirstWave), sim.Ticks(s.Cfg.WavePeriod)
	left := first - s.Clock
	if left <= 0 && period > 0 {
		left = period - (s.Clock-first)%period
	}
	return uint8(max(0, min(left*10/sim.TPS, 255)))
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
