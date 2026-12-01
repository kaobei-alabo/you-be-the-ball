package netplay

import (
	"bytes"
	"encoding/gob"
	"reflect"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func allEvents() []sim.Event {
	hit := sim.HitInfo{Victim: 2, By: 0, Day: 3, Dog: 1}
	return []sim.Event{
		sim.EvCountdown{N: 3}, sim.EvGo{}, sim.EvWindUp{Actor: 1, Dir: sim.Vec{X: 1}},
		sim.EvLaunch{Actor: 1, Dir: sim.Vec{Y: -1}}, sim.EvLand{Actor: 1, Side: 1},
		sim.EvOutOfBounds{Actor: 4, Respawn: 0}, sim.EvHit{Hit: hit},
		sim.EvCinematic{Hit: hit, Skippable: true}, sim.EvReassign{},
		sim.EvGameOver{Result: sim.ResultOuterWin},
	}
}

func matchUpdate(t *testing.T, n int, evs []sim.Event) Update {
	chars := make([]string, n)
	for i := range chars {
		chars[i] = "char" + string(rune('a'+i))
	}
	return Update{Seq: 9, Screen: ScreenPlay, Match: &MatchView{
		State: newState(t, n), Events: evs, Chars: chars,
		Seats: []Seat{{Actor: 1, Player: 1}, {Actor: 2, Player: 2}},
	}}
}

func TestUpdateGobRoundTrip(t *testing.T) {
	u := matchUpdate(t, 14, allEvents())
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(toGuest{Kind: gUpdate, Update: &u}); err != nil {
		t.Fatalf("encode: %v", err)
	}
	var got toGuest
	if err := gob.NewDecoder(&buf).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !reflect.DeepEqual(u.Match, got.Update.Match) {
		t.Fatalf("match differs:\n%+v\n%+v", u.Match, got.Update.Match)
	}
}

// TestUpdateWireSize logs the steady-state size of one Update (after the
// gob type descriptors went out with the first message).
func TestUpdateWireSize(t *testing.T) {
	u := matchUpdate(t, 14, allEvents()[:4])
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(toGuest{Kind: gUpdate, Update: &u}); err != nil {
		t.Fatal(err)
	}
	first := buf.Len()
	buf.Reset()
	if err := enc.Encode(toGuest{Kind: gUpdate, Update: &u}); err != nil {
		t.Fatal(err)
	}
	t.Logf("Update with 14 actors and 4 events: first %d bytes, then %d bytes", first, buf.Len())
	if buf.Len() > 4096 {
		t.Fatalf("steady-state update is %d bytes; want <= 4096", buf.Len())
	}
}

func TestValidLobbyCmd(t *testing.T) {
	tests := []struct {
		c    LobbyCmd
		want bool
	}{
		{LobbyCmd{Op: OpCycle, Dir: 1}, true},
		{LobbyCmd{Op: OpCycle, Dir: -1}, true},
		{LobbyCmd{Op: OpCycle, Dir: 0}, false},
		{LobbyCmd{Op: OpCycle, Dir: 2}, false},
		{LobbyCmd{Op: OpSetReady, Ready: true}, true},
		{LobbyCmd{Op: OpSetReady}, true},
		{LobbyCmd{Op: 7}, false},
		{LobbyCmd{Op: -1}, false},
	}
	for _, tt := range tests {
		if got := validLobbyCmd(tt.c); got != tt.want {
			t.Errorf("validLobbyCmd(%+v) = %v, want %v", tt.c, got, tt.want)
		}
	}
}

func TestValidUpdate(t *testing.T) {
	m := &MatchView{}
	tests := []struct {
		name string
		u    *Update
		want bool
	}{
		{"nil", nil, false},
		{"lobby", &Update{Screen: ScreenLobby}, true},
		{"lobby with match", &Update{Screen: ScreenLobby, Match: m}, false},
		{"play", &Update{Screen: ScreenPlay, Match: m}, true},
		{"play without match", &Update{Screen: ScreenPlay}, false},
		{"results", &Update{Screen: ScreenResults, Match: m}, true},
		{"bad screen", &Update{Screen: 9, Match: m}, false},
		{"nil event", &Update{Screen: ScreenPlay, Match: &MatchView{Events: []sim.Event{nil}}}, false},
	}
	for _, tt := range tests {
		if got := validUpdate(tt.u); got != tt.want {
			t.Errorf("%s: validUpdate = %v, want %v", tt.name, got, tt.want)
		}
	}
}
