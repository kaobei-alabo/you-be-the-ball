package sim

import (
	"errors"
	"fmt"
)

// MaxActors is the roster limit the UI is laid out for [spec 8.2].
const MaxActors = 20

// Court is the fixed layout every State plays on.
var Court = DefaultLayout()

// Setup describes a new game. Roles[i] is the role of ActorID(i); exactly one
// actor must be the boss and at least one an employee.
type Setup struct {
	Seed  uint64
	Roles []Role
	P1    ActorID // the local human's actor; must be an employee
	Rules Rules   // the zero value means DefaultRules()
}

func (s Setup) validate() error {
	if len(s.Roles) > MaxActors {
		return fmt.Errorf("sim: %d actors exceeds the limit of %d", len(s.Roles), MaxActors)
	}
	bosses, employees := 0, 0
	for _, r := range s.Roles {
		switch r {
		case RoleBoss:
			bosses++
		case RoleEmployee:
			employees++
		default:
			return fmt.Errorf("sim: unknown role %d", r)
		}
	}
	if bosses != 1 {
		return fmt.Errorf("sim: need exactly 1 boss, got %d", bosses)
	}
	if employees == 0 {
		return errors.New("sim: need at least 1 employee")
	}
	if s.P1 < 0 || int(s.P1) >= len(s.Roles) || s.Roles[s.P1] != RoleEmployee {
		return fmt.Errorf("sim: P1 %d is not an employee", s.P1)
	}
	return s.rules().Validate()
}

// rules is the setup's Rules with the zero value meaning the defaults.
func (s Setup) rules() Rules {
	if s.Rules == (Rules{}) {
		return DefaultRules()
	}
	return s.Rules
}

// New builds the opening state [spec 3.1]: the boss on a random outfield,
// employees at random inner positions, P1 and the rules from the setup, and the
// countdown running.
func New(setup Setup) (State, error) {
	if err := setup.validate(); err != nil {
		return State{}, err
	}
	s := State{
		Phase:      PhaseCountdown,
		PhaseTicks: CountdownTicks,
		Actors:     make([]Actor, len(setup.Roles)),
		RNG:        NewRNG(setup.Seed),
		P1:         setup.P1,
		Rules:      setup.rules(),
	}
	var placed []Vec
	for i, role := range setup.Roles {
		a := Actor{Role: role, OutDay: -1}
		if role == RoleBoss {
			a = placeOuter(a, Side(s.RNG.IntN(2)), &s.RNG)
		} else {
			a.Zone, a.Facing = ZoneInner, DirDown
			a.Pos = spawnInner(placed, &s.RNG)
			placed = append(placed, a.Pos)
		}
		s.Actors[i] = a
	}
	return s, nil
}

// placeOuter puts a on a random point of the given outfield path, facing in.
func placeOuter(a Actor, side Side, rng *RNG) Actor {
	path := Court.Out[side].Path
	a.Zone, a.Side = ZoneOuter, side
	a.PathS = rng.Range(0, path.Len())
	a.Pos = path.At(a.PathS)
	a.Facing = facingOf(path.Normal(a.PathS))
	a.Act, a.ActTicks, a.Vel, a.Entered, a.Moving = ActIdle, 0, Vec{}, false, false
	return a
}

// spawnInner picks a random inner point at least SpawnMinGap from placed.
// After a bounded number of tries it accepts the best candidate seen.
func spawnInner(placed []Vec, rng *RNG) Vec {
	const tries = 64
	margin := BodyRadius + 2
	var best Vec
	bestGap := -1.0
	for i := 0; i < tries; i++ {
		p := Vec{
			rng.Range(Court.Inner.X+margin, Court.Inner.Right()-margin),
			rng.Range(Court.Inner.Y+margin, Court.Inner.Bottom()-margin),
		}
		gap := minDist(p, placed)
		if gap >= SpawnMinGap {
			return p
		}
		if gap > bestGap {
			best, bestGap = p, gap
		}
	}
	return best
}

func minDist(p Vec, others []Vec) float64 {
	d := 1e18
	for _, o := range others {
		d = min(d, p.Dist(o))
	}
	return d
}

// facingOf returns the Dir8 closest to v.
func facingOf(v Vec) Dir8 {
	best, bestDot := DirDown, -2.0
	for d := Dir8(0); d < 8; d++ {
		if dot := d.Vec().Dot(v); dot > bestDot {
			best, bestDot = d, dot
		}
	}
	return best
}
