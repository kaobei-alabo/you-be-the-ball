package bot

// The rules' own numbers the computer players need, spelled here so the
// package reads nothing of the host's simulation (it imports rules, world
// and kit only, like a guest's screen); TestTheRulesNumbersAgree checks
// each against the rules.
const (
	tps      = 60 // steps a second (rules.Game.TPS)
	maxSeats = 6  // seats in a match at most
	pickCols = 7  // columns of the pick grid: card i is at column i mod 7
	heroID0  = 1  // the unit id of seat 0's 社畜 (a 列管 flag's ZonePic.HP is the flagged unit's id)
)

// OptStrength is the room option 「電腦強度」 the wrapper reads from
// MatchSetup.Options: StrengthEasy (簡單, the default) or StrengthNormal
// (普通). The rules declare it in Info.Options under this key (the bot
// package cannot be imported by rules, so the key is spelled here and the
// rules' option must use the same string; TestTheOptionKeyAgrees checks).
const OptStrength = "strength"

// StrengthLabel and StrengthChoices are the option as the lobby shows it,
// for the rules' Info.Options (game.Option{Key: OptStrength, Label:
// StrengthLabel, Choices: StrengthChoices}).
const StrengthLabel = "電腦強度"

// StrengthChoices are the option's choices in order: index 0 is
// StrengthEasy.
var StrengthChoices = []string{"簡單", "普通"}

// The strengths, as OptStrength's choice indexes.
const (
	StrengthEasy   = 0 // 簡單: slower to react, uses abilities less, retreats late
	StrengthNormal = 1 // 普通
)

// Strength is one strength's numbers: how a computer player reacts, how
// much it uses its abilities and how careful it is. Easy is meant to be
// beaten by a new player; Normal has to be played against.
type Strength struct {
	// React is the ticks between two looks at the abilities (a person's
	// reaction time); Jitter adds 0..Jitter more, seeded, so two computer
	// seats never press on the same beat.
	React, Jitter int
	// Think is the ticks between two decisions of where to walk on a lane
	// street: between them it keeps holding the arrows it chose. Off the
	// street (round its base) every strength decides every tick.
	Think int
	// UseChance is the chance that a look which finds a good ability
	// actually presses it.
	UseChance float64
	// Farm: the area and damage abilities are also used on a crowd of
	// minions, not only on 社畜.
	Farm bool
	// Siege: with its minions taking an enemy building's shots, the seat
	// walks up to the building's wall, where the game's aim (the nearest
	// enemy) is the building, rather than staying behind its wave.
	Siege bool
	// RetreatAt is the share of health below which the seat backs off
	// from a fight it is losing; HomeAt the share below which it walks
	// home to heal, HealedAt the share at which it comes back.
	RetreatAt, HomeAt, HealedAt float64
	// HealAt is the share of an ally's health below which a heal is used;
	// HealMiss the share of what a heal gives an ally must be missing for
	// it to be used anyway (more than 1 waits for a deeper wound).
	HealAt, HealMiss float64
	// Engage is how far beyond its reach it steps out at an enemy 社畜;
	// Leash how far from its place by the wave it may follow one.
	Engage, Leash float64
	// TowerPad is the margin it keeps round an enemy building's range.
	TowerPad float64
	// Mates is the preset (OptStrength index) a computer seat plays at on
	// the people's side, when only one side has people: the room's
	// strength is how hard the other side is, while a beginner's own
	// computer teammates still heal, cover and push like teammates.
	Mates int
}

// strengths are the two presets, by OptStrength index.
var strengths = [2]Strength{
	StrengthEasy: {React: 40, Jitter: 30, Think: 15, UseChance: 0.3, Farm: false, Siege: false,
		RetreatAt: 0.15, HomeAt: 0.15, HealedAt: 0.8, HealAt: 0.35, HealMiss: 1.0,
		Engage: 40, Leash: 140, TowerPad: 0, Mates: StrengthNormal},
	StrengthNormal: {React: 8, Jitter: 10, Think: 1, UseChance: 0.9, Farm: true, Siege: true,
		RetreatAt: 0.25, HomeAt: 0.2, HealedAt: 0.95, HealAt: 0.55, HealMiss: 0.6,
		Engage: 160, Leash: 260, TowerPad: 24, Mates: StrengthNormal},
}

// StrengthOf is the preset of choice i (out of range: Easy).
func StrengthOf(i int) Strength {
	if i < 0 || i >= len(strengths) {
		return strengths[StrengthEasy]
	}
	return strengths[i]
}

// Pick numbers, in ticks.
const (
	// pickAfterMin..pickAfterMax: a computer seat locks this long after the
	// people of its team have locked (or after the phase starts, on a team
	// with no people), seeded.
	pickAfterMin = tps * 1
	pickAfterMax = tps * 5 / 2
	// pickLate: with this little of the timer left it locks whatever the
	// people are doing, so it never leaves its pick to the timer.
	pickLate = tps * 4
)

// Lane numbers, in px.
const (
	gateProg   = 380.0    // where a lane is joined from the base, measured from the own end
	slotProg   = 128.0    // where a wave appears (world's slots: its 總公司 doors since 2026-12-16), from the own end
	laneBand   = 110.0    // a unit this far off a lane line is not on that lane
	laneAhead  = 56.0     // steer to the lane point this far along from the projection
	laneNear   = 14.0     // close enough to a point to stand
	rangedBack = 70.0     // a ranged 社畜 keeps this far behind its wave's front
	meleeBack  = 8.0      // a melee one this far
	waitBack   = 50.0     // with no wave it waits this far behind its outermost building
	minionPace = 60.0     // px/s a wave walks (design.md), for meeting the next one
	defendR    = 320.0    // an enemy this near an own building that was hit is attacking it
	homeHealR  = 76.0     // this near its 總公司's box a seat heals (the rules' 90 px, less a margin)
	sightR     = 340.0    // enemies this near count for a fight
	dangerMul  = 1.25     // a fight is lost when the enemies' strength passes the allies' by this
	homeHurt   = 0.25     // a seat this far above HomeAt goes home too when it is losing a fight
	towerHold  = 300.0    // enemy minions this near its outermost building: it holds there
	coverMin   = 1        // own minions in an enemy building's range before a seat goes in
	siegeCover = 2        // own minions in an enemy building's range before a seat walks up to its wall …
	siegeHP    = 0.5      // … with at least this share of its health
	siegeGap   = 6.0      // px between its foot and the wall
	limboHP    = 0.5      // a seat under this share of its health …
	limboTicks = 15 * tps // … this long with no foe near goes home to heal
)

// The fight (fight.go), px and shares.
const (
	lvlWeight   = 0.12  // a 社畜's strength in a fight is its health share times 1 + this a level
	lowR        = 220.0 // allies this near are looked at for a heal or a shield …
	heldR       = 200.0 // … and this near for a cleanse
	losingPad   = 0.25  // losing a fight, a seat backs off this far above RetreatAt already
	chasePad    = 0.1   // it goes after a foe only this far above RetreatAt (unless it is winning)
	finishShare = 0.3   // a foe under this share of its health is followed …
	finishLeash = 2.0   // … this many times as far from its place by the wave
	coverPad    = 0.1   // this far above HomeAt it may stand in a building's range behind its minions
	outPad      = 20.0  // out of a building's range it stops this far before the stretch …
	outStep     = 40.0  // … and at least this far back from where it stands
	anchorMin   = 150.0 // never nearer its own end than this (its base's door)
	defendAhead = 60.0  // defending an own building, it stands this far in front of it
	meleeIn     = 6.0   // a melee seat closes to this far inside its reach …
	rangedIn    = 12.0  // … a ranged one this far inside …
	kiteShare   = 0.5   // … and steps back from a foe nearer than this share of its reach
	backOff     = 200.0 // losing a fight, it walks this far back along its lane
)

// Steering and unsticking.
const (
	probePx   = 10.0 // a step is tried this far ahead on the walk mask
	gateSlack = 60.0 // walking home, it keeps to its lane until this near the gate
	// streetEdge: a seat this far inside a lane street's edge is on it (and
	// steers along it); seenSlack: a person this far behind its lane's
	// gate is on that lane already, for the lane plan.
	streetEdge = 10.0
	seenSlack  = 60.0
	offStep    = 18.0 // teammates on one lane stand this far apart across it …
	offShare   = 0.7  // … within this share of how far off the line a 社畜 may steer
	// stuckTicks: wanting to walk this long outside a fight without getting
	// stuckSpan px from where it stood (a 社畜 walks 2 px a step, so 180 px
	// in that time; slowed, 90) …
	stuckTicks = 90
	stuckSpan  = 40.0
	nudgeTicks = 28 // … gives a sideways step this long
	// flowNear: within this of its respawn point, off the street, a seat
	// follows the flow field to its lane's gate; flowLeave: it keeps to the
	// field until this near the lane line, well inside the street's
	// LaneHalfW, so the field and the lane steering never take turns.
	flowNear  = 900.0
	flowLeave = 40.0
	laneEvery = tps     // the lane plan is looked at again once a second
	humanSeen = 3       // seconds a person must be on a lane before it counts as theirs
	stallSecs = 150     // a lane whose enemy buildings have held this long is left for a free one …
	stallFrom = 4 * 600 // … counted from 4:00 (Picture.Clock), once the waves have had time to push
	// switchNear, switchUntil: a seat changes lane only this near its
	// respawn point (px), while dead, or before this Picture.Clock (the
	// first minute, when everyone is still near the base).
	switchNear  = 500.0
	switchUntil = 600
)

// A call for help (help.go), from helpFrom on: a person under helpAt of its health with an
// enemy 社畜 in sight, or just fallen, on a lane brings one computer
// teammate there for helpSecs, standing helpBack px behind the person; no
// new call for helpRest seconds after one ends.
const (
	helpAt   = 0.5
	helpFrom = 2 * 60 * 10 // Picture.Clock: the first two minutes are the lanes' own
	helpSecs = 120
	helpRest = 45
	helpBack = 40.0
)

// When abilities are used (cast.go), px and shares.
const (
	rangeSlack  = 6.0   // a foe this far inside an aimed ability's range, so it is still in range when it goes off
	crowdSlack  = 10.0  // minions this far inside it, for a crowd
	areaShare   = 0.75  // a foe within this share of an area's radius round the caster …
	windShare   = 0.6   // … or this share for one with a wind-up, which a foe may walk out of
	crowdShare  = 0.8   // a crowd of minions within this share of an area's radius
	zoneSlack   = 30.0  // a lasting zone round the caster goes with a foe this far outside it (it walks in) …
	zoneChase   = 60.0  // … or, chasing as a melee seat with the foe in reach, this far
	areaHurt    = 0.5   // a heal round the caster goes when allies in it miss this share of what it gives …
	areaHurtN   = 2     // … this many of them
	fightHealAt = 0.8   // in a fight a heal goes on an ally under this share of its health
	shieldBelow = 0.9   // a shield goes on an ally under this share of its health, in a fight
	cleanseLow  = 0.5   // a cleanse (with its immunity) goes on an ally this low in a fight, held or not
	escapeR     = 260.0 // an escape goes with a foe this near; a team or ally ability with one this near in a fight
	buffSlack   = 40.0  // a self buff goes with a foe this far beyond its reach …
	buffR       = 200.0 // … or this near while it fights or chases one
	moveShare   = 0.35  // an ability that carries the seat to a foe goes only above this share of its health …
	landR       = 250.0 // … and not where it would land among landFoes or more enemy 社畜 within this, more than its allies
	landFoes    = 2
)

// Late game: from 15:00 (the rules' 末班捷運) every 總公司 can be hurt.
const lateClock = 15 * 60 * 10 // Picture.Clock, 0.1 s

// Caps of what a tick reads from the picture, so the work per step is
// bounded whatever is on the map.
const (
	maxMinions = 128 // 9 alive per lane per team is the rules' safety limit (54)
)

// Stand-ins (away.go). A person who drops after the Gather has their seat
// stood in for once they have been away dropGrace: a link that blinks and
// comes straight back does not hand the 社畜 back and forth. Until then
// the 社畜 stands still. A person who has not arrived by the end of the
// Gather (the rules wait at most 10 s for everyone, sim.GatherMax) is
// stood in for from the Pick's first step: that wait is the grace for
// someone still connecting, and the stand-in only chooses a 社畜 when the
// Pick's timer is nearly out, so a late arrival still picks.
const dropGrace = 2 * tps
