package models

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Needed is every model a match with these 社畜 draws: each 社畜 in both
// team colours, the minions and the decoy in both, and the creatures once
// (they belong to no team). Duplicate and unknown 社畜 are dropped; the
// order is fixed (heroes by CharID, then the rest), so two machines build
// the same list.
func Needed(chars []kit.CharID) []Spec {
	var seen [kit.NChars]bool
	for _, c := range chars {
		if c < kit.NChars {
			seen[c] = true
		}
	}
	teams := []world.Team{world.TeamBlue, world.TeamRed}
	var out []Spec
	for c := range kit.CharID(kit.NChars) {
		if !seen[c] {
			continue
		}
		for _, t := range teams {
			out = append(out, Spec{Kind: world.KindHero, Char: c, Team: t})
		}
	}
	for _, k := range []world.BodyKind{world.KindDispatch, world.KindTemp, world.KindDecoy} {
		for _, t := range teams {
			out = append(out, Spec{Kind: k, Team: t})
		}
	}
	for _, k := range []world.BodyKind{world.KindCopier, world.KindMug, world.KindBoard, world.KindNote, world.KindClock} {
		out = append(out, Spec{Kind: k, Team: world.TeamNeutral})
	}
	return out
}
