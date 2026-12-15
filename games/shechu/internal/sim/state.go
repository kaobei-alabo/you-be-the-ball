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
	// Picks is each seat's 社畜, for tests and dev: given, the Pick phase
	// is skipped. A 社畜 may appear only once (the caller checks).
	Picks []kit.CharID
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
	XP    float64 // shares keep their fractions (architecture 4.11)
	CD    [3]int32
	AtkT  int32 // ticks until the next attack may start
	AtkN  int32 // attacks made, for the every-Nth riders
	Combo struct {
		Target UnitID // the target of the attacks in a row
		N      int32  // how many in a row, this one included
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
	Dead    bool        // waiting to respawn
	Respawn int32       // ticks until it respawns, while Dead
	// Regen is the regeneration not yet added to HP, in whole 1/1200 HP
	// (regenUnit): fixed point, so the fractions of each tick add up
	// exactly (design.md "Health regeneration").
	Regen   int32
	Away    bool
	Meeting bool
	AwayFor int32
	Touched [6]int32 // by seat: the clock until which that seat's damage makes an assist on this 社畜
	Helped  [6]int32 // by seat: the clock until which that seat's healing of this 社畜 makes an assist
	Hurt    int32    // the clock until which 趕打卡 is off (it was hurt)
	Stats   Stats
	Keys    Keys
	Prev    Keys
	PrevOK  bool
}

// SK is a kind of status (architecture 4.6). M2 runs SKSlow and SKDoT
// (the attack riders); the others are named now so the M3 interpreter and
// the conditions of riders (法務's +30% on a rooted target) share them.
type SK uint8

const (
	SKStun SK = iota
	SKRoot
	SKSilence
	SKTaunt
	SKSeize
	SKSlow // Mag: the share of speed taken away
	SKHaste
	SKAtkInterval
	SKReach
	SKDmgTaken
	SKDmgDealt
	SKShield
	SKLifesteal
	SKReflect
	SKMark
	SKFlag
	SKFreeCast
	SKImmune
	SKChainImmune
	SKDoT // Mag: damage per DoTEvery; Aux: ticks to the next one
	SKNextAttack
	SKExtraTarget
	SKCDOverride
	SKBurnout // 爆肝
	SKMeeting
)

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

// Minion is a 派遣人員 or 工讀生: a lane unit on the MinionLane layer.
// Grow is its HP and damage factor, fixed when it spawned; AtkT the ticks
// until its next attack may start; Off how far right of its travel it
// walks beside the lane line (its wave slot's offset, px), so a wave keeps
// its formation and walks back into it after a fight.
type Minion struct {
	Core
	Lane int8
	Grow float64
	AtkT int32
	Off  float64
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

// Building is a building's state; its box, range and tier are in world.
// Locked: it cannot be damaged yet (the unlock order). Protected: no enemy
// minion within ProtectR before 15:00, so it takes 70% less. Aggro is by
// seat: the clock until which that enemy 社畜 is its first target (it hurt
// an ally in range). HitAt is the clock of the last hit on it.
type Building struct {
	ID        uint8
	HP        float64
	MaxHP     float64
	Locked    bool
	Fallen    bool
	Protected bool
	Dark      int32
	ShotT     int32
	Target    UnitID
	Aggro     [6]int32
	HitAt     int32
}

// Decoy is the 董事長立牌.
type Decoy struct {
	Core
	Owner UnitID
	Left  int32
}

// The parts of the state that later milestones fill in.
type (
	CastJob struct{} // a wind-up in progress (M3)
	Zone    struct{} // a lasting area (M3)
)

// PickSlot is one seat in the Pick phase: the card its cursor is on (0..13
// in kit order on the 7x2 grid, or -1 before its first press), whether it
// has locked, and the 社畜 it locked.
type PickSlot struct {
	Cursor int8
	Locked bool
	Char   kit.CharID
}

// Stats is a seat's counts for the result card. Damage is to units (社畜,
// minions, creatures), BldgDamage to buildings, both as dealt (after every
// factor); Healing is health really restored to allied 社畜.
type Stats struct {
	Kills, Deaths, Assists      int32
	Damage, BldgDamage, Healing float64
}

// Act is what a unit is doing, for its animation.
const (
	ActIdle Act = iota
	ActWalk
	ActAttack // a swing or a throw; ActT counts it down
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
	Kills     [2]int // enemy 社畜 deaths credited to each team's 社畜 (the sum of its seats' kills)
	End       EndInfo
	ev        []Event        // events of the tick so far, and of Away and Back since the last Step
	over      bool           // the Ending has run out: Over reports true
	pairs     uint32         // minion id pairs handed out (ids 64+2k, 65+2k)
	dead      []death        // units brought to 0 this tick, in the order the hits did it
	press     [MaxSeats]Keys // the keys each seat pressed this tick (step 0)
	snap      []world.Pt     // scratch: the minions' points at the start of step 8 …
	walks     []world.Pt     // … and their steps, worked out before any moves
	noWaves   bool           // tests only: no wave leaves (scripted scenes place their own minions)
	noRegen   bool           // tests only: no 社畜 regenerates (scenes that count one rule's health exactly)
}

// death is a unit that reached 0 HP this tick and the unit that did it.
type death struct{ id, by UnitID }
