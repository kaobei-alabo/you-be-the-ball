package kit

// The vocabulary of ability rows (architecture 4.7). Every constant carries
// its type's name, so none can collide.

// Aim is how an ability finds its target at the press.
type Aim uint8

const (
	AimSelf Aim = iota
	AimEnemy
	AimEnemyHero
	AimAllyHeal
	AimAllyBuff
	AimAllyCleanse
	AimFlagged
	AimFacing
)

// Miss is what an ability does with no valid target.
type Miss uint8

const (
	MissRefuse Miss = iota
	MissFacing
	MissSelf
)

// Class is what strip, cleanse and immunity see an effect as.
type Class uint8

const (
	ClassNone Class = iota
	ClassControl
	ClassSlow
	ClassDisplace
	ClassBuff
	ClassShield
	ClassDebuff
	ClassZone
)

// Who is which units in an Area an effect applies to.
type Who uint8

const (
	WhoTarget Who = iota
	WhoSelf
	WhoEnemies
	WhoEnemyHeroes
	WhoEnemyUnits
	WhoOthers
	WhoAllies
	WhoAllyHeroes
	WhoAllyMinions
	WhoAll
)

// Op is one operation of the interpreter; sim has a case for every one.
type Op uint8

const (
	OpDamage Op = iota
	OpDoT
	OpHeal
	OpHealFull
	OpShield
	OpSlow
	OpHaste
	OpAtkInterval
	OpReach
	OpDmgTaken
	OpDmgDealt
	OpStun
	OpRoot
	OpSilence
	OpTaunt
	OpAggro
	OpSeize
	OpStrip
	OpCleanse
	OpImmune
	OpKnockback
	OpPull
	OpSwap
	OpCDAdd
	OpCDCutPct
	OpCDSet
	OpCDOverride
	OpFreeCast
	OpFlag
	OpConsumeFlag
	OpBuildingDisable
	OpLifesteal
	OpReflect
	OpInstantAttack
	OpNextAttackPct
	OpExtraTarget
	OpRefund
	OpHalveCDIfNoHero
	OpMark // +Pct damage taken from every source, a debuff strip never removes (查帳)
	NOps   // the number of Ops
)

// Scale is how an effect's size grows with the situation.
type Scale uint8

const (
	ScaleNone        Scale = iota
	ScaleMissingHP         //
	ScaleDistance          // Base at 0 px up to Max at the row's Range (觸及率: 50→110 over 0..210)
	ScaleDealtToTeam       // 40% of 4 s, max 400
	ScaleCombo             // Pct per earlier hit in a row on the same target, up to Max (行銷's 按讚)
)

// MoveKind is how an ability moves its caster. Every one goes through
// phys: dashes, charges and run-throughs are swept and stop at the first
// solid; blinks and warps are placed on free ground. A swap is not a
// MoveKind: it is OpSwap on the target, which moves both units.
type MoveKind uint8

const (
	MoveDash       MoveKind = iota // to the target (stopping beside it), or Dist along the facing with no target
	MoveCharge                     // Dist toward the target at Speed, stopping at the first enemy touched
	MoveRunThrough                 // max(Dist, the target's distance + Past) through the target, collecting the path
	MoveAway                       // Dist away from the target (along the facing with none)
	MoveBlink                      // placed beside the target, on the caster's side
	MoveWarpPast                   // placed Past px beyond the target, on the side away from the caster
)

// DeliverKind is how an ability reaches its target.
type DeliverKind uint8

const (
	DeliverNow DeliverKind = iota
	DeliverMissile
	DeliverDelay
	DeliverGrow
)

// AreaKind is which units an ability touches.
type AreaKind uint8

const (
	AreaOne AreaKind = iota
	AreaFirstTouched
	AreaPath
	AreaCircleAtTarget
	AreaCircleAtSelf
	AreaLine
	AreaChain
	AreaAllAllies
)

// Ability is one ability row (architecture 4.7). Range is centre to
// centre at the press; Line asks for a clear straight line on the walk
// mask to the target (the four abilities that move their caster to it);
// Unique keeps one zone of the row per caster (a new one replaces it).
// Hits go to the units the Area returns that match each effect's Who;
// Self to the caster when the ability goes off; After to the caster once
// its Move has ended.
type Ability struct {
	Name              string
	CD                Sec
	Aim               Aim
	Range             float64
	Line              bool
	Miss              Miss
	WindUp            Sec
	Move              *Move
	Deliver           Deliver
	Area              Area
	Hits, Self, After []Effect
	Zone              *Zone
	Summon            *Summon
	Recast            *Recast
	Unique            bool
}

// Written is whether the row has been filled in beyond its name and
// cooldown. Since M4 all 42 are; the sim still refuses the keys of a row
// that is not, at no cost, so a row cut down to its name can never crash
// a match.
func (a *Ability) Written() bool {
	return a.Move != nil || len(a.Hits)+len(a.Self)+len(a.After) > 0 || a.Zone != nil || a.Summon != nil || a.Recast != nil
}

// Move is the caster's own movement in an ability: Dist and Past in px,
// Speed in px/s (0 for a placed move).
type Move struct {
	Kind              MoveKind
	Dist, Speed, Past float64
}

// Deliver is how the ability's hit travels.
type Deliver struct {
	Kind  DeliverKind
	Speed float64
	Delay Sec
	R0    float64
}

// Area is the shape the ability's hit covers.
type Area struct {
	Kind    AreaKind
	R, L, W float64
	Jumps   int
	Falloff float64
}

// Effect is one operation applied to the units Who names. Base and Lvl
// are its size at level 1 and what each level adds; Pct is a share (a
// slow's 0.4, a damage-taken modifier's −0.35) or, for OpAtkInterval, the
// factor on the attack interval (0.8 for "25% faster"); Dur is how long a
// status lasts; R a radius it looks in; Slot and Value an ability slot and
// a time in seconds for the cooldown ops; Max a cap on a scaled part (or
// for ScaleDistance the size at the row's full Range); Ramp the sizes of a
// zone's ticks in turn. Delay holds the effect back that long after it
// would land (通宵加班's 爆肝 comes when the 7 s buff ends); Once lets it
// land on one unit at most once in that long from the same row (改需求's
// +2.5 s at most once per 4 s on one target).
type Effect struct {
	Op             Op
	Class          Class
	Who            Who
	Base, Lvl, Pct float64
	Dur            Sec
	R              float64
	Slot           int8
	Value          Sec
	Scale          Scale
	Max            float64
	Ramp           []float64
	Delay, Once    Sec
	// Burnout marks a slow as 爆肝 (通宵加班's follow-up): the same slow for
	// every rule (class, cleanse, immunity, strip), but its own status
	// kind, so the picture says 爆肝 instead of the screen guessing.
	Burnout bool
}

// Zone is an area that stays (or follows its owner) and ticks: Tick runs
// on the units inside every Every seconds (0: every tick), End on those
// inside when it ends. A status a Tick puts on lasts until the zone's
// next tick (so it holds while the unit stays inside and ends as it
// leaves); Tick effects carry no Dur. KnockbackMul multiplies the knockbacks on enemies
// of its owner standing in it (小心地滑).
type Zone struct {
	R               float64
	Dur             Sec
	Follow          bool
	Every           Sec
	Ramp            []float64
	Tick, End       []Effect
	OwnerOn, NoCast bool
	KnockbackMul    float64
}

// Recast lets the same key be pressed again within Life (限時動態's return).
type Recast struct{ Life Sec }

// Summon places a unit (董事長立牌). Kind holds a world.BodyKind value as
// a plain number, because kit imports nothing of this module (so the kit
// can never depend on the map).
type Summon struct {
	Kind      uint8 // a world.BodyKind
	HP, HPLvl float64
	Life      Sec
	Dist      float64
}
