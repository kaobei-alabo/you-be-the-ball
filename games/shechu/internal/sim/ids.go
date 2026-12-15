package sim

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// UnitID names a unit for its whole life, in pictures and events. Ranges:
// 1..6 heroes (seat+1), 16..29 buildings, 32..47 creatures, 48 and 49
// the decoys (48 + team: one per team, and a 秘書 is picked once a match,
// so in play there is at most one; mirror tests field twins), 64+ minions (blue even, red odd, allocated in mirror pairs), so twins
// have ids that differ only in the team bit.
type UnitID uint16

// The first id of each range.
const (
	IDHero     UnitID = 1
	IDBuilding UnitID = 16
	IDCreature UnitID = 32
	IDDecoy    UnitID = 48
	IDMinion   UnitID = 64
)

// DecoyID is the id of team t's 董事長立牌.
func DecoyID(t world.Team) UnitID { return IDDecoy + UnitID(t) }

// HeroID is the id of the 社畜 in seat.
func HeroID(seat int) UnitID { return IDHero + UnitID(seat) }

// UnitKind is what a unit is to the rules (not Hero…: those are the struct
// types).
type UnitKind uint8

const (
	UnitHero UnitKind = iota
	UnitMinion
	UnitCreature
	UnitBuilding
	UnitDecoy
)
