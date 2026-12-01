package netplay

import (
	"slices"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// cloneMatch deep-copies m so the copy shares no slice with the caller.
func cloneMatch(m *MatchView, events []sim.Event) *MatchView {
	return &MatchView{
		State:  m.State.Clone(),
		Events: events,
		Chars:  slices.Clone(m.Chars),
		Seats:  slices.Clone(m.Seats),
	}
}

// mergeUpdate folds u into a still-pending update: u's Screen, Lobby and
// match state win, and u's Events go after the pending ones. A nil pending
// just copies u. Neither argument is modified.
func mergeUpdate(pending *Update, u Update) *Update {
	out := u
	if u.Match == nil {
		return &out
	}
	var prev []sim.Event
	if pending != nil && pending.Match != nil {
		prev = pending.Match.Events
	}
	out.Match = cloneMatch(u.Match, slices.Concat(prev, u.Match.Events))
	return &out
}
