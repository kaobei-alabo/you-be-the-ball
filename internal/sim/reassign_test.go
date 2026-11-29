package sim

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestReassignBalancesSides(t *testing.T) {
	for _, nOuter := range []int{1, 2, 5, 8} {
		extra := []Actor{emp(300, 150), emp(350, 80)}
		for i := 0; i < nOuter; i++ {
			a := outerAt(RoleEmployee, SideLeft, float64(10*i))
			if i%2 == 0 {
				a.Act, a.ActTicks = ActRecover, 5
			}
			extra = append(extra, a)
		}
		extra = append(extra, ball(SideLeft, Vec{200, 60}, Vec{0, 1}, true))
		s := hitSetup(extra...)
		s, _ = Step(s, Frame{})
		innerBefore := []Vec{s.Actors[2].Pos, s.Actors[3].Pos}
		s, evs := finishCinematic(s)
		if s.Phase != PhaseCountdown || s.PhaseTicks != CountdownTicks || countType[EvReassign](evs) != 1 {
			t.Fatalf("nOuter=%d: phase %v events %v", nOuter, s.Phase, evs)
		}
		count := [2]int{}
		for i, a := range s.Actors {
			if a.Zone != ZoneOuter {
				continue
			}
			count[a.Side]++
			path := Court.Out[a.Side].Path
			if a.Act != ActIdle || a.Vel != (Vec{}) || a.Pos != path.At(a.PathS) ||
				a.Facing != facingOf(path.Normal(a.PathS)) {
				t.Errorf("nOuter=%d actor %d not reset onto its path: %+v", nOuter, i, a)
			}
		}
		if d := count[0] - count[1]; d < -1 || d > 1 {
			t.Errorf("nOuter=%d: sides %v not balanced", nOuter, count)
		}
		if got := []Vec{s.Actors[2].Pos, s.Actors[3].Pos}; !reflect.DeepEqual(got, innerBefore) {
			t.Errorf("inner actors moved during reassignment: %v → %v", innerBefore, got)
		}
	}
}

// scripted returns a deterministic pseudo-random frame stream: each actor
// holds a random key combination for a random number of ticks.
func scripted(seed uint64, n, ticks int) []Frame {
	r := rand.New(rand.NewPCG(seed, seed))
	frames := make([]Frame, ticks)
	cur := make([]Input, n)
	for t := range frames {
		for i := range cur {
			if r.IntN(20) == 0 {
				cur[i] = Input{Up: r.IntN(3) == 0, Down: r.IntN(3) == 0,
					Left: r.IntN(3) == 0, Right: r.IntN(3) == 0, Fire: r.IntN(2) == 0}
			}
		}
		frames[t] = Frame{Inputs: append([]Input(nil), cur...), Skip: r.IntN(30) == 0}
	}
	return frames
}

func play(t *testing.T, seed uint64, frames []Frame, check bool) (State, []Event) {
	t.Helper()
	s, err := New(Setup{Seed: seed, Roles: roles(13), P1: 1})
	if err != nil {
		t.Fatal(err)
	}
	var all []Event
	for i, f := range frames {
		before := s.Clone()
		next, evs := Step(s, f)
		if check && !reflect.DeepEqual(s, before) {
			t.Fatalf("tick %d: Step mutated its input", i)
		}
		s, all = next, append(all, evs...)
	}
	return s, all
}

func TestStepIsDeterministic(t *testing.T) {
	frames := scripted(99, 14, 3000)
	a, evA := play(t, 11, frames, false)
	b, evB := play(t, 11, frames, false)
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(evA, evB) {
		t.Fatal("same seed and inputs produced different games")
	}
	if countType[EvLaunch](evA) == 0 {
		t.Error("scripted game never launched a ball; test is too weak")
	}
	c, _ := play(t, 12, frames, false)
	if reflect.DeepEqual(a, c) {
		t.Error("different seeds produced identical games")
	}
}

func TestStepNeverMutatesInput(t *testing.T) {
	play(t, 21, scripted(5, 14, 3000), true)
}

func TestFullGameInvariants(t *testing.T) {
	s, evs := play(t, 3, scripted(8, 14, 16000), false)
	if s.Phase != PhaseOver || countType[EvGameOver](evs) != 1 {
		t.Fatalf("game not over after 16000 ticks: phase %v", s.Phase)
	}
	hits := countType[EvHit](evs)
	if hits == 0 || countType[EvReassign](evs)+1 < hits {
		t.Errorf("hits %d, reassigns %d: full game exercised too little", hits, countType[EvReassign](evs))
	}
	if s.PlayTicks > GameTicks {
		t.Errorf("PlayTicks %d ran past the deadline", s.PlayTicks)
	}
	for i, a := range s.Actors {
		if a.Role == RoleBoss && (a.Zone != ZoneOuter || a.OutDay != -1) {
			t.Errorf("boss %d was hit: %+v", i, a)
		}
		if a.Zone == ZoneOuter && a.Role == RoleEmployee && a.OutDay < 0 {
			t.Errorf("employee %d is outside without an OutDay", i)
		}
	}
}
