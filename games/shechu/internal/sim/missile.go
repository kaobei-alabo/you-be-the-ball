package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// ShotKind is what flies, for the view (Event.T of an EvShot).
type ShotKind uint8

const (
	ShotHero     ShotKind = iota // a 社畜's normal attack; the shooter's char says which
	ShotBldg                     // a building's shot (drawn as an arc over the roofs)
	ShotMinion                   // a 工讀生's throw
	ShotAbility                  // an ability's flying thing (稽核's 「查」 stamp); the shooter's char and Event.N say which
	ShotPan                      // a frying pan 甩鍋 throws back; it lands next tick
	ShotCreature                 // a creature's shot: the copier's paper sheet, a sticky note (M5)
)

// Missile is a shot in flight. It homes in on its target's point and
// always arrives (map.md section 11: hits are resolved by id, so nothing
// tunnels past a small target); it vanishes if the target dies or leaves
// play first. It flies over roofs: no wall stops it, and it is not a body.
type Missile struct {
	From  UnitID
	Seat  int8 // the shooter's seat, -1 unless a 社畜
	Team  world.Team
	To    UnitID
	At    world.Pt
	Speed float64 // px/s
	Dmg   float64
	Kind  ShotKind
	Hit   HitKind
	Ride  []kit.Effect // riders that land with it
	Ab    int8         // an ability's (slot+1): its row's hits land with it; 0 for an attack
	Dist  float64      // an ability's: how far the target was at the press, px (觸及率)
}

// launch puts a missile in the air and tells every screen with an EvShot
// (shooter, target, kind, where from, and about how many ticks it flies).
func (s *State) launch(m Missile) {
	s.Missiles = append(s.Missiles, m)
	x, y := pxOf(m.At)
	n := 0.0
	if p, ok := s.pointOf(m.To, m.At); ok && m.Speed > 0 {
		n = math.Ceil(world.DistPx(m.At, p) * TPS / m.Speed)
	}
	s.emit(Event{K: EvShot, A: m.From, B: m.To, X: x, Y: y, N: int16(min(n, math.MaxInt16)), T: uint8(m.Kind)})
}

// flights is step 9 of 4.3 for shots: each missile moves its speed's worth
// toward where its target is now; one that gets there queues its hit, one
// whose target is gone vanishes. Order is kept, so hits queue in launch
// order.
func (s *State) flights() {
	keep := s.Missiles[:0]
	for _, m := range s.Missiles {
		if !s.live(m.To) {
			continue
		}
		goal, _ := s.pointOf(m.To, m.At)
		step := m.Speed / TPS
		d := world.DistPx(m.At, goal)
		if d <= step {
			if m.Ab > 0 {
				s.missileLands(&m)
			} else {
				s.queueHit(Hit{From: m.From, Seat: m.Seat, Team: m.Team, To: m.To, Dmg: m.Dmg, Kind: m.Hit, Ride: m.Ride})
			}
			continue
		}
		f := step / d
		m.At = m.At.Add(world.Pt{
			X: int32(math.Round(float64(goal.X-m.At.X) * f)),
			Y: int32(math.Round(float64(goal.Y-m.At.Y) * f)),
		})
		keep = append(keep, m)
	}
	clear(s.Missiles[len(keep):])
	s.Missiles = keep
}
