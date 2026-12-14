package sim

// EvKind is what an event says happened (architecture 5.3). package rules
// re-exports it and its constants, since events travel as they are.
type EvKind uint8

const (
	EvShot EvKind = iota
	EvHit
	EvHeal
	EvCast
	EvNoTarget
	EvChain
	EvRing
	EvDeath
	EvBldgDown
	EvUnlock
	EvLevel
	EvRespawn
	EvMeeting
	EvBack
	EvWave
	EvAlert
	EvCountdown
	EvGo
	EvPickMove
	EvPickLock
	EvEnd
)

// Event is one passing thing to show or play: one concrete struct, so it
// needs no gob.Register. A shot is shooter A, target B, kind T and flight
// ticks N.
type Event struct {
	K    EvKind
	A, B UnitID
	X, Y int16
	N    int16
	T    uint8
}
