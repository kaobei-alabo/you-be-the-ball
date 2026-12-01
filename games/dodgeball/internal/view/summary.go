package view

import (
	"sort"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// GoShowTicks is how long "GO" stays on screen after the countdown.
const GoShowTicks = sim.TPS * 2 / 3

// OutEntry is one employee who was hit and the days left when it happened.
type OutEntry struct {
	ID       sim.ActorID
	DaysLeft int
}

// HitEntry is how many employees one attacker (boss or dog) hit.
type HitEntry struct {
	ID   sim.ActorID
	Hits int
}

// Summary is the data of the results screen [spec 3.4].
type Summary struct {
	Survivors []sim.ActorID
	Out       []OutEntry // earliest hit first
	Hits      []HitEntry // most hits first; boss and dogs
}

// Summarize collects survivors, the out-timeline and hits per attacker.
func Summarize(s sim.State) Summary {
	var sum Summary
	for i, a := range s.Actors {
		id := sim.ActorID(i)
		switch {
		case a.Zone == sim.ZoneInner:
			sum.Survivors = append(sum.Survivors, id)
		case a.Role == sim.RoleEmployee:
			sum.Out = append(sum.Out, OutEntry{id, a.OutDay})
			sum.Hits = append(sum.Hits, HitEntry{id, a.Hits})
		default:
			sum.Hits = append(sum.Hits, HitEntry{id, a.Hits})
		}
	}
	sort.SliceStable(sum.Out, func(i, j int) bool { return sum.Out[i].DaysLeft > sum.Out[j].DaysLeft })
	sort.SliceStable(sum.Hits, func(i, j int) bool { return sum.Hits[i].Hits > sum.Hits[j].Hits })
	return sum
}

// Fx is the transient presentation state that events feed: it is not part
// of the simulation. All methods return a new value.
type Fx struct {
	HitPos    sim.Vec // victim position when the last hit landed
	HasHitPos bool
	Skippable bool // the running cinematic may be skipped
	GoTicks   int  // ticks of "GO" still to show
}

// Observe folds one Step's events into the Fx. prev is the state before the
// Step, so positions are those at the moment of impact.
func (f Fx) Observe(prev sim.State, evs []sim.Event) Fx {
	for _, ev := range evs {
		switch e := ev.(type) {
		case sim.EvHit:
			if v := int(e.Hit.Victim); v >= 0 && v < len(prev.Actors) {
				f.HitPos, f.HasHitPos = prev.Actors[v].Pos, true
			}
		case sim.EvCinematic:
			f.Skippable = e.Skippable
		case sim.EvGo:
			f.GoTicks = GoShowTicks
		}
	}
	return f
}

// Tick advances timers by one update.
func (f Fx) Tick() Fx {
	f.GoTicks = max(0, f.GoTicks-1)
	return f
}
