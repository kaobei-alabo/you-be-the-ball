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
	NOps // the number of Ops
)

// Scale is how an effect's size grows with the situation.
type Scale uint8

const (
	ScaleNone        Scale = iota
	ScaleMissingHP         //
	ScaleDistance          // 50→110 over 0..210
	ScaleDealtToTeam       // 40% of 4 s, max 400
	ScaleCombo             // Pct per earlier hit in a row on the same target, up to Max (行銷's 按讚)
)

// MoveKind is how an ability moves its caster.
type MoveKind uint8

const (
	MoveDash MoveKind = iota
	MoveCharge
	MoveRunThrough
	MoveAway
	MoveBlink
	MoveWarpPast
	MoveSwap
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

// Ability is one ability row.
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

// Move is the caster's own movement in an ability.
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

// Effect is one operation applied to the units Who names.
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
}

// Zone is an area that stays and ticks.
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
