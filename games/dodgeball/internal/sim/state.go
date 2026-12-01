package sim

import "slices"

// ActorID indexes State.Actors. It is stable for the whole game.
type ActorID int

// Role is fixed per actor for the whole game.
type Role int

const (
	RoleEmployee Role = iota // starts in the inner court
	RoleBoss                 // 魔塔斯: always outfield, never hit
)

// Zone is where an actor currently plays.
type Zone int

const (
	ZoneInner Zone = iota // employee, dodging
	ZoneOuter             // boss or 魔塔斯的狗, attacking (see Actor.Side)
)

// Act is what an actor is doing right now.
type Act int

const (
	ActIdle    Act = iota // standing or walking (see Actor.Moving)
	ActWindUp             // outfield: aim telegraph before launch [5.2]
	ActFlying             // outfield: launched as the ball [5.3]
	ActRecover            // outfield: stunned after landing/respawn [5.3]
)

// Phase is the game-level state machine [spec 3].
type Phase int

const (
	PhaseCountdown Phase = iota // 3-2-1; inner may move, outer may not fire
	PhasePlaying                // deadline clock runs only here
	PhaseHitStop                // 0.2 s freeze after a hit
	PhaseCinematic              // dog drags the victim out
	PhaseOver                   // Result is set
)

// Result of a finished game [spec 3.4].
type Result int

const (
	ResultNone     Result = iota
	ResultInnerWin        // deadline reached with employees left
	ResultOuterWin        // every employee was hit
)

// Actor is one character on the court. When Act == ActFlying the actor IS
// the ball: Pos moves by Vel each tick.
type Actor struct {
	Role     Role
	Zone     Zone
	Side     Side    // valid when Zone == ZoneOuter
	Pos      Vec     // world position (centre of the body)
	PathS    float64 // arc length on Out[Side].Path when Zone == ZoneOuter
	Facing   Dir8
	Moving   bool // walked this tick (drives walk animation)
	Act      Act
	ActTicks int  // ticks left in ActWindUp / ActRecover
	Vel      Vec  // per-tick velocity while ActFlying
	PrevFire bool // Fire held last tick, for press-edge detection
	OutDay   int  // days left on the clock when hit; -1 if never hit
	Hits     int  // employees this actor has hit as the ball
	Entered  bool // ActFlying: the ball has been inside Court.Inner
}

// HitInfo describes the most recent hit, for the cinematic and results.
type HitInfo struct {
	Victim ActorID
	By     ActorID
	Day    int // DaysLeft() at the moment of the hit
	Dog    int // which dog (0 or 1) drags the victim out [6.2]
}

// State is the complete, copyable game state. Treat it as immutable: Step
// returns a new State and never modifies its argument.
type State struct {
	Tick            int // total ticks since New
	Phase           Phase
	PhaseTicks      int // ticks left in Countdown / HitStop / Cinematic
	PlayTicks       int // ticks spent in PhasePlaying; deadline at GameTicks
	Actors          []Actor
	P1              ActorID // the human-controlled actor [3.1]
	RNG             RNG
	Rules           Rules // per-match difficulty [18]
	LastHit         HitInfo
	HasHit          bool
	CinematicsShown int // first cinematic cannot be skipped [6.2]
	Result          Result
}

// Clone returns a deep copy safe to modify.
func (s State) Clone() State {
	s.Actors = slices.Clone(s.Actors)
	return s
}

// DaysLeft is the deadline counter shown in the HUD: TotalDays → 0.
func (s State) DaysLeft() int {
	left := GameTicks - s.PlayTicks
	if left <= 0 {
		return 0
	}
	return (left + TicksPerDay - 1) / TicksPerDay
}

// InnerCount is the number of employees still in the inner court.
func (s State) InnerCount() int {
	n := 0
	for _, a := range s.Actors {
		if a.Zone == ZoneInner {
			n++
		}
	}
	return n
}
