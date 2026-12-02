package game

import (
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/settings"
)

// TestASoloMatchIsWhatTheLobbyShowed: the framework's match has the
// player's character, the lobby's computer players in the lobby's
// characters, and the lobby's rules.
func TestASoloMatchIsWhatTheLobbyShowed(t *testing.T) {
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	prefs := settings.Default()
	prefs.HeadCount, prefs.Char = 4, "mia"
	st, err := newLobby(chars, prefs, 3)
	if err != nil {
		t.Fatal(err)
	}
	lm, err := lobby.Start(st, lobby.Host)
	if err != nil {
		t.Fatal(err)
	}
	s, err := soloSetup(chars, lm, 9)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Humans()) != 1 || len(s.Seats) != 4 {
		t.Fatalf("seats %+v; want the player and 3 computer seats", s.Seats)
	}
	r := gametest.NewRealtime[rules.View, rules.Input, rules.Event](t, rules.NewWith(chars), s)
	r.Step(nil)
	var want []string
	me, _ := lm.ActorOf(lobby.Host)
	want = append(want, lm.Chars[me])
	for i, id := range lm.Chars {
		if i != int(me) && id != lobbyConfig(chars).Boss {
			want = append(want, id)
		}
	}
	if got := r.State.Chars[:4]; !slices.Equal(got, want) || got[0] != "mia" {
		t.Errorf("match cast %v, lobby showed %v", got, want)
	}
	if r.State.State.Rules != lm.Rules {
		t.Errorf("rules %+v, lobby chose %+v", r.State.State.Rules, lm.Rules)
	}
}
