package game

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/settings"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// TestLobbyToMatch drives the real roster through the lobby wiring: open
// with saved prefs, press ←→ on every row, start, and play a few seconds.
func TestLobbyToMatch(t *testing.T) {
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	prefs := settings.Default()
	prefs.Char, prefs.HeadCount = "ted", 19 // more than the 13 seatable characters
	st, err := newLobby(chars, prefs, 7)
	if err != nil {
		t.Fatal(err)
	}
	if st.HeadCount() != len(chars)-1 || hostChar(st) != "ted" {
		t.Fatalf("opened with %d seats, host %q; want %d and ted", st.HeadCount(), hostChar(st), len(chars)-1)
	}
	for _, focus := range []int{scene.LobbyCard, scene.LobbyHeadCount, scene.LobbyDifficulty, scene.LobbyBallSpeed, scene.LobbySlowdown} {
		for _, dir := range []int{-1, -1, 1} {
			st, _ = adjustLobby(st, focus, dir)
		}
	}
	lm, err := lobby.Start(st, lobby.Host)
	if err != nil {
		t.Fatal(err)
	}
	m, err := newMatch(chars, 7, lm)
	if err != nil {
		t.Fatal(err)
	}
	p1, _ := lm.ActorOf(lobby.Host)
	if m.state.P1 != p1 || lm.Chars[p1] != hostChar(st) || m.state.Rules != st.Rules {
		t.Fatalf("match P1 %d rules %+v; lobby P1 %d char %s rules %+v", m.state.P1, m.state.Rules, p1, hostChar(st), st.Rules)
	}
	if len(m.state.Actors) != st.HeadCount()+1 {
		t.Fatalf("%d actors for %d seats + boss", len(m.state.Actors), st.HeadCount())
	}
	for i := 0; i < 5*sim.TPS; i++ {
		m, _ = m.advance(false)
	}
}

func hostChar(st lobby.State) string {
	for _, s := range st.Slots {
		if s.Player == lobby.Host {
			return s.Char
		}
	}
	return ""
}
