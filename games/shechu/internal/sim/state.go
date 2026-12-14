package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Phase is where the match is (architecture 4.2). package rules re-exports
// it and its constants for the Picture.
type Phase uint8

const (
	PhaseGather Phase = iota
	PhasePick
	PhaseLineup
	PhaseCountdown
	PhaseFight
	PhaseEnding
)

// Config is what a match is set up with.
type Config struct {
	Seats      int
	Team       []world.Team // by seat
	Seed       uint64
	PickTicks  int32
	WavePeriod kit.Sec
	StartAt    kit.Sec // tests and dev: clock at fight start
}

// Act is what a unit is doing (idle, walk, wind-up, strike …).
type Act uint8

// Core is what every unit has. Its Body is moved only through phys.
type Core struct {
	ID     UnitID
	Kind   UnitKind
	BK     world.BodyKind
	Team   world.Team
	Body   phys.Body
	HP     float64
	MaxHP  float64
	St     Statuses
	Facing uint8 // 8-way
	Act    Act
	ActT   int32
	Forced Forced
	Target UnitID
	Spawn  uint32 // mirror-paired spawn index
}

// Forced is a forced move spread over ticks (dash, charge, knockback, pull).
type Forced struct {
	Step    world.Pt
	Left    int32
	Kind    uint8
	HitPath bool
	Hit     [8]UnitID
	From    UnitID
}

// Hero is a 社畜 in play.
type Hero struct {
	Core
	Seat  int8
	Char  kit.CharID
	Level int32
	XP    int32
	CD    [3]int32
	AtkT  int32
	Combo struct {
		Target UnitID
		N      int32
	}
	Cast   *CastJob
	Recast struct {
		Marker world.Pt
		Left   int32
	}
	Free struct{ Left int32 }
	Flag struct {
		On   UnitID
		Left int32
	}
	DealtQ  [16]float32 // 帳目不符: per 0.25 s, 4 s
	Respawn int32
	Away    bool
	Meeting bool
	AwayFor int32
	Touched [6]int32 // assist windows
	Helped  [6]int32
	Hurt    int32 // 趕打卡
	Stats   Stats
	Keys    Keys
	Prev    Keys
	PrevOK  bool
}

// SK is a kind of status (SKStun, SKRoot …); the list comes with M3.
type SK uint8

// Status is one status on a unit.
type Status struct {
	Kind  SK
	Class kit.Class
	Src   UnitID
	Abil  uint8
	Left  int32
	Mag   float64
	Aux   float64
}

// Statuses is a unit's statuses, a fixed array so that ticking allocates
// nothing.
type Statuses struct {
	N      uint8
	A      [16]Status
	ccEnd  int32
	ccLog  [8][2]int32
	immune int32
}

// Minion is a 派遣人員 or 工讀生.
type Minion struct {
	Core
	Lane int8
	Grow float64
}

// Creature is a camp creature.
type Creature struct {
	Core
	Camp     int8
	Awake    bool
	Fade     int32
	Shots    int32
	Jam      int32
	LastHurt int32
	LastHit  int32
	Hitters  [6]int32
}

// Building is a building's state; its box is in world.
type Building struct {
	ID     uint8
	HP     float64
	MaxHP  float64
	Locked bool
	Fallen bool
	Dark   int32
	ShotT  int32
	Target UnitID
	Aggro  [6]int32
}

// Decoy is the 董事長立牌.
type Decoy struct {
	Core
	Owner UnitID
	Left  int32
}

// The parts of the state that later milestones fill in.
type (
	CastJob  struct{} // a wind-up in progress (M3)
	Missile  struct{} // a shot in flight (M2)
	Zone     struct{} // a lasting area (M3)
	Hit      struct{} // a hit queued for resolveHits (M2)
	PickSlot struct{} // a seat's pick cursor (M2)
	Stats    struct{} // a seat's counts for the result (M2)
)

// Act is what a unit is doing, for its animation.
const (
	ActIdle Act = iota
	ActWalk
)

// EndReason is why the match ended (architecture 4.13).
type EndReason uint8

const (
	EndNone    EndReason = iota // still playing
	EndHQ                       // a 總公司 fell
	EndLights                   // 20:00 大樓熄燈, decided on building HP or kills
	EndForfeit                  // a whole team was away 15 s
	EndDraw                     // 20:00 with nothing to tell the teams apart
)

// EndInfo is how the match ended: the reason, the losing team
// (world.TeamNeutral on a draw) and the fight clock then. The Picture
// carries Reason<<2 | Loser so every camera takes the same final shot.
type EndInfo struct {
	Reason EndReason
	Loser  world.Team
	Clock  int32
}

// State is the whole match on the host. It is never sent; the Picture is.
type State struct {
	Tick      uint32
	Phase     Phase
	PhaseT    int32
	Clock     int32 // fight ticks
	Space     *phys.Space
	RNG       RNG
	Cfg       Config
	Heroes    [6]Hero
	NHeroes   int
	Bldg      [14]Building
	Creatures [16]Creature
	Decoy     Decoy
	Minions   []Minion
	Missiles  []Missile
	Zones     []Zone
	Hits      []Hit
	Pick      [6]PickSlot
	Kills     [2]int
	End       EndInfo
	ev        []Event // events of the tick so far, and of Away and Back since the last Step
	over      bool    // the Ending has run out: Over reports true
}
