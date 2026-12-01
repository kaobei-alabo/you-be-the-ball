package netplay

import (
	"reflect"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func ev(n int) sim.Event { return sim.EvCountdown{N: n} }

func playUpdate(seq uint64, tick int, evs ...sim.Event) Update {
	return Update{Seq: seq, Screen: ScreenPlay, Match: &MatchView{
		State: sim.State{Tick: tick}, Events: evs, Chars: []string{"x"},
	}}
}

func TestMergeUpdate(t *testing.T) {
	tests := []struct {
		name    string
		pending *Update
		next    Update
		want    Update
	}{
		{"no pending", nil, playUpdate(1, 1, ev(1)), playUpdate(1, 1, ev(1))},
		{
			"appends events, keeps newest state",
			ptr(playUpdate(1, 1, ev(1), ev(2))), playUpdate(2, 2, ev(3)),
			playUpdate(2, 2, ev(1), ev(2), ev(3)),
		},
		{
			"pending lobby then match",
			&Update{Seq: 1, Screen: ScreenLobby}, playUpdate(2, 5, ev(4)),
			playUpdate(2, 5, ev(4)),
		},
		{
			"match then lobby drops match",
			ptr(playUpdate(1, 1, ev(1))), Update{Seq: 2, Screen: ScreenLobby},
			Update{Seq: 2, Screen: ScreenLobby},
		},
	}
	for _, tt := range tests {
		got := mergeUpdate(tt.pending, tt.next)
		if !reflect.DeepEqual(*got, tt.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tt.name, got, tt.want)
		}
	}
}

func TestMergeUpdateDoesNotAlias(t *testing.T) {
	caller := []sim.Event{ev(1)}
	u := playUpdate(1, 1)
	u.Match.Events = caller
	got := mergeUpdate(nil, u)
	got = mergeUpdate(got, playUpdate(2, 2, ev(2)))
	if len(caller) != 1 || caller[0] != ev(1) {
		t.Fatalf("caller slice changed: %v", caller)
	}
	if u.Match.State.Tick != 1 || len(got.Match.Events) != 2 {
		t.Fatalf("bad merge: %+v", got.Match)
	}
}

func ptr(u Update) *Update { return &u }
