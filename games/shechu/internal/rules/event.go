package rules

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"

// Event is sim's event, sent as it is: one concrete struct, no
// gob.Register (architecture 5.3).
type Event = sim.Event

// EvKind is what an event says happened.
type EvKind = sim.EvKind

// The event kinds.
const (
	EvShot      = sim.EvShot
	EvHit       = sim.EvHit
	EvHeal      = sim.EvHeal
	EvCast      = sim.EvCast
	EvNoTarget  = sim.EvNoTarget
	EvChain     = sim.EvChain
	EvRing      = sim.EvRing
	EvDeath     = sim.EvDeath
	EvBldgDown  = sim.EvBldgDown
	EvUnlock    = sim.EvUnlock
	EvLevel     = sim.EvLevel
	EvRespawn   = sim.EvRespawn
	EvMeeting   = sim.EvMeeting
	EvBack      = sim.EvBack
	EvWave      = sim.EvWave
	EvAlert     = sim.EvAlert
	EvCountdown = sim.EvCountdown
	EvGo        = sim.EvGo
	EvPickMove  = sim.EvPickMove
	EvPickLock  = sim.EvPickLock
	EvEnd       = sim.EvEnd
	EvCancel    = sim.EvCancel
	EvRecast    = sim.EvRecast
	EvLand      = sim.EvLand
	EvCamp      = sim.EvCamp
)
