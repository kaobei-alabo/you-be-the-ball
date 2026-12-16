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

// Forced is a move the unit does not walk: its own dash, charge,
// run-through or warp from an ability (Slot ≥ 0: the ability's hits come
// when it ends), or a knockback, pull or swap put on it (Slot −1). A swept
// one goes Move in all, spread over N ticks so that every tick's part is
// one phys Sweep (it ends early at the first solid); a placed one (warp,
// blink, swap) is one phys Place at Dest, searched from the free point
// Via, on the tick after it is set (architecture 4.4). Hit is what a
// run-through or charge has touched so far (each enemy once), HitHero
// whether a 社畜 was among them; Target is the unit an own move goes for
// and From the unit that forced a displacement.
type Forced struct {
	Move      world.Pt // the whole swept move, 1/16 px
	N, Left   int32    // ticks in all, ticks still to go (0: none)
	Kind      uint8    // forcedDash …
	Slot      int8     // the ability of an own move, or −1 for a displacement
	HitHero   bool
	NHit      uint8
	Hit       [8]UnitID
	Target    UnitID
	From      UnitID
	Dest, Via world.Pt // a placed move: where to, and the free point to search from
}

// Hero is a 社畜 in play.
type Hero struct {
	Core
	Seat  int8
	Char  kit.CharID
	Level int32
	XP    float64 // shares keep their fractions (architecture 4.11)
	CD    [3]int32
	// Walked is the way the 社畜 last walked or dashed (8-way). A move
	// with no target goes this way (map.md 12.21, 12.22), not the way it
	// last swung, which Facing also follows.
	Walked uint8
	AtkT   int32 // ticks until the next attack may start
	AtkN   int32 // attacks made, for the every-Nth riders
	Combo  struct {
		Target UnitID // the target of the attacks in a row
		N      int32  // how many in a row, this one included
	}
	Cast   CastJob // the ability locked at its press, while it winds up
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
	AwayFor int32    // ticks away (fight, countdown, ending), for the forfeit and the short-handed bonus
	Short   int8     // teammates counted missing (ShortAfter): the bonus now in MaxHP and in every hit it deals
	Touched [6]int32 // by seat: the clock until which that seat's damage makes an assist on this 社畜
	Helped  [6]int32 // by seat: the clock until which that seat's healing of this 社畜 makes an assist
	Hurt    int32    // the clock until which 趕打卡 is off (it was hurt)
	Stats   Stats
	Keys    Keys
	Prev    Keys
	PrevOK  bool
}

// SK is a kind of status (architecture 4.6). Every kind is one bit of
// HeroPic.Status (bit k for kind k), so there are at most 31.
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
	SKRefund // 轉正機會: the caster gets Mag of the cooldown of slot Abil back if this unit dies first
	SKAggro  // a minion or creature goes for Src (很高興為您服務); not control
	SKOnce   // hidden: an effect with kit.Effect.Once landed from Src's ability Abil (Aux: its op) and may not again yet
)

// Status is one status on a unit: its kind and class, the unit it came
// from and the ability slot (Abil, so strip can tell abilities 1 and 2
// from 3), ticks left, its size (a slow's share, a shield's HP left, a
// damage modifier's share, an attack-interval factor) and a second number
// (Aux: a DoT's ticks to its next blow, 甩鍋's radius, a cd override's
// slot).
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
// nothing, and the record the chain limit reads (design.md "Control
// rules"): ccEnd is the clock when its last control ended, ccLog the
// spans of control within the last 6 s (start, end; end −1 while it
// lasts), ccAt the next slot of that ring.
type Statuses struct {
	N     uint8
	A     [16]Status
	ccEnd int32
	ccLog [8][2]int32
	ccAt  uint8
}

// Minion is a 派遣人員 or 工讀生: a lane unit on the MinionLane layer.
// Grow is its HP and damage factor, fixed when it spawned; AtkT the ticks
// until its next attack may start; Off how far right of its travel it
// walks beside the lane line (its wave slot's offset, px), so a wave keeps
// its formation and walks back into it after a fight. Out is a minion of
// a wave still on its way out of its 總公司 (map.md section 5): until it
// has walked to its clear line nothing may aim at it, hit, heal, control
// or move it, it does not attack, other minions do not push it, and it
// does not count against a building's protection. Minions added by tests
// and scripted scenes start ordinary.
type Minion struct {
	Core
	Lane int8
	Grow float64
	AtkT int32
	Off  float64
	Out  bool
}

// Creature is one creature of a neutral camp (map.md section 6): its camp
// and its member slot in it (world.Camp.Members, Spots); Grow, its HP and
// damage factor fixed when the camp appeared; AtkT the ticks until its
// next attack may start (a stunned one's does not run: a stunned copier
// does not shoot); Fade the ticks left of a reset's fade, while it is not
// in play; Shots the copier's shots since its last jam and Jam the ticks
// left of 卡紙; Ring the clock's ticks to its next ring (0 while asleep).
type Creature struct {
	Core
	Camp   int8
	Member int8
	Grow   float64
	AtkT   int32
	Fade   int32
	Shots  int32
	Jam    int32
	Ring   int32
}

// Camp is one neutral camp's state (the creatures are in State.Creatures).
// Up: its creatures are on the map; else Next is the clock from which it
// may appear (1:00 for the first time, then its respawn after the last
// creature died), waiting while a 社畜 stands in its area or any foot is
// on a member's spot. Awake: a 社畜 has damaged it since it appeared or
// reset; WakeAt is when, LastHurt the clock of the latest 社畜 damage and
// LastDealt of the latest damage one of its creatures dealt. Target is the
// 社畜 it fights; Hitters by seat the clock of that seat's latest damage
// to it (the aggro switch takes the nearest that hit it in the last 4 s).
// RootAt is when the whiteboard's next slam may root (會議延長).
type Camp struct {
	Up        bool
	Awake     bool
	Next      int32
	WakeAt    int32
	LastHurt  int32
	LastDealt int32
	RootAt    int32
	Target    UnitID
	Hitters   [6]int32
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

// Decoy is a 董事長立牌: a fixed, non-blocking body on free ground that
// the enemy aims at as if it were a 社畜 and that takes damage only
// (design.md "Control rules"); Owner is the 秘書 who set it, Left the
// ticks it has left.
type Decoy struct {
	Core
	Owner UnitID
	Left  int32
}

// Drop is an ability's area that lands later where it was cast (法院傳票's
// summons 0.8 s on, Logo 再大一點's logo growing for 1 s): whose and which
// row, the point and the target locked at the press, the ticks left and
// in all (a growing area's radius is worked out from them).
type Drop struct {
	Owner  UnitID
	Seat   int8
	Char   kit.CharID
	Slot   int8
	At     world.Pt
	Target UnitID
	Left   int32
	N      int32
}

// Later is an effect held back by its kit.Effect.Delay (通宵加班's 爆肝):
// the unit it lands on, the caster, the slot and level it was cast at, the
// ticks left and the effect itself.
type Later struct {
	To   UnitID
	Src  UnitID
	Slot int8
	Lvl  int8 // the caster's level when it was cast
	Left int32
	E    kit.Effect // the row's effect (kit data, never changed), its Delay done
}

// CastJob is an ability locked at its press (design.md "Aim rules": the
// target is locked and the cooldown spent then) waiting for its wind-up
// to run out: the slot, the ticks left, the target (0 for none), the
// locked point (the target's point, or the facing point with none) and
// where the caster stood. On is false when nothing is winding up.
type CastJob struct {
	On     bool
	Slot   int8
	Left   int32
	Target UnitID
	At     world.Pt
	From   world.Pt
}

// Zone is a lasting area of an ability (小心地滑's puddle, the recorded
// call): whose it is (Owner, Seat, Team), which row (Char, Slot), where
// (At; a Follow zone moves with its owner), how long it has left and the
// ticks to its next tick.
type Zone struct {
	Owner UnitID
	Seat  int8
	Team  world.Team
	Char  kit.CharID
	Slot  int8
	At    world.Pt
	Left  int32
	Next  int32
	N     int32 // ticks of effects it has run (a Ramp's step)
}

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
	ActWindUp // (map.md section 11's record keeps a value for it; unused)
	ActJam    // the copier's 卡紙: jammed, it cannot shoot
	ActRing   // the clock's 0.6 s telegraph before it rings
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
	Camps     [8]Camp  // world.Camps order
	Decoy     [2]Decoy // by team (DecoyID)
	Minions   []Minion
	Missiles  []Missile
	Zones     []Zone
	Hits      []Hit
	Drops     []Drop
	Later     []Later
	Pick      [6]PickSlot
	Kills     [2]int // enemy 社畜 deaths credited to each team's 社畜 (the sum of its seats' kills)
	End       EndInfo
	pans      []Hit             // 甩鍋's frying pans thrown this tick: next tick's hits (architecture 4.8)
	ev        []Event           // events of the tick so far, and of Away and Back since the last Step
	over      bool              // the Ending has run out: Over reports true
	pairs     uint32            // minion id pairs handed out (ids 64+2k, 65+2k)
	dead      []death           // units brought to 0 this tick, in the order the hits did it
	press     [MaxSeats]Keys    // the keys each seat pressed this tick (step 0)
	snap      []world.Pt        // scratch: the minions' points at the start of step 8 …
	walks     []world.Pt        // … and their steps, worked out before any moves
	area      []UnitID          // scratch: the units of the area being delivered
	disp      []dispReq         // scratch: displacements asked for since the last settle (displace.go)
	held      []heldFx          // scratch: strips and cleanses of this tick's releases (takeOffHeld)
	holdOff   bool              // the releases of step 4 are running: strips and cleanses wait
	steal     [MaxSeats]float64 // scratch: lifesteal healed at the end of step 10 (stealBack)
	noWaves   bool              // tests only: no wave leaves (scripted scenes place their own minions)
	noCamps   bool              // tests only: no camp appears (scripted scenes far from them, whose numbers a creature would change)
	noRegen   bool              // tests only: no 社畜 regenerates (scenes that count one rule's health exactly)
	noShort   bool              // tests only (the balance bench): no short-handed bonus, to compare with it
}

// death is a unit that reached 0 HP this tick and the unit that did it.
type death struct{ id, by UnitID }
