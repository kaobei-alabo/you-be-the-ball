// Package sim is the host's match of 社畜亂打: phases, picks, walking,
// casts, statuses, damage, minions, camps, buildings, experience and the end
// rules (architecture section 4).
//
// It is pure and deterministic: fixed-point positions through package phys
// (sim cannot write a position itself), float64 health summed in a fixed
// order, one seeded generator, seats read 0..5 and no map ever ranged over.
// So the same seed and keys give the same match, and the two halves of the
// map stay exact mirrors.
//
// sim must not import framework/game: the framework glue is package rules,
// so sim can be stepped, cloned and hashed in plain tests.
package sim
