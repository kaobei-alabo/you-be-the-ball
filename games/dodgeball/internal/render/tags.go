package render

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// headTags are the head labels to draw: View.Tags, or "P1" on State.P1 in
// a solo match.
func (v View) headTags() []Tag {
	if len(v.Tags) > 0 {
		return v.Tags
	}
	return []Tag{{Actor: v.State.P1, Label: ui.LabelP1}}
}

// me is the local player's actor: View.Me with Tags, else State.P1.
func (v View) me() sim.ActorID {
	if len(v.Tags) > 0 {
		return v.Me
	}
	return v.State.P1
}

// myPlayer is the local player's lobby seat number.
func (v View) myPlayer() lobby.PlayerNo {
	if v.MyPlayer == 0 {
		return lobby.Host
	}
	return v.MyPlayer
}

// tagFor finds id's head label.
func tagFor(tags []Tag, id sim.ActorID) (string, bool) {
	for _, t := range tags {
		if t.Actor == id {
			return t.Label, true
		}
	}
	return "", false
}

// rosterTag is the tag under a roster portrait: the human's label, else
// NPC. A solo match keeps view.RosterTag.
func rosterTag(s sim.State, tags []Tag, id sim.ActorID) string {
	if l, ok := tagFor(tags, id); ok {
		return l
	}
	return view.RosterTag(s, id)
}
