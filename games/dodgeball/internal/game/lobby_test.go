package game

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/settings"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestLobbyConfig(t *testing.T) {
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg := lobbyConfig(chars)
	if cfg.Boss == "" || len(cfg.Chars) != len(chars)-1 {
		t.Fatalf("cfg = boss %q, %d chars of %d", cfg.Boss, len(cfg.Chars), len(chars))
	}
	for _, id := range cfg.Chars {
		if id == cfg.Boss {
			t.Errorf("boss %q listed among the selectable characters", id)
		}
	}
}

func TestMatchCharsFollowsLobbyOrder(t *testing.T) {
	all := []roster.Character{{Character: characters.Character{ID: "boss"}, Boss: true}, {Character: characters.Character{ID: "a"}}, {Character: characters.Character{ID: "b"}}, {Character: characters.Character{ID: "c"}}}
	got, err := matchChars(all, []string{"boss", "c", "a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ID != "boss" || got[1].ID != "c" || got[2].ID != "a" {
		t.Errorf("got %+v", got)
	}
	if _, err := matchChars(all, []string{"boss", "zzz"}); err == nil {
		t.Error("an unknown id must be an error")
	}
}

func TestNewMatchUsesHostSeat(t *testing.T) {
	all := []roster.Character{{Character: characters.Character{ID: "boss"}, Boss: true}, {Character: characters.Character{ID: "a"}}, {Character: characters.Character{ID: "b"}}, {Character: characters.Character{ID: "c"}}}
	lm := lobby.Match{
		Chars:   []string{"boss", "c", "a", "b"},
		Players: []lobby.PlayerNo{0, 0, lobby.Host, 0},
		Rules:   sim.Rules{BallSpeed: 7, BallSlowdown: 0.5},
	}
	m, err := newMatch(all, 5, lm)
	if err != nil {
		t.Fatal(err)
	}
	if m.state.P1 != 2 {
		t.Errorf("P1 = %d, want actor 2 (character a)", m.state.P1)
	}
	if m.state.Rules != lm.Rules {
		t.Errorf("rules = %+v, want %+v", m.state.Rules, lm.Rules)
	}
	if len(m.ctrls) != 4 {
		t.Errorf("%d controllers, want 4", len(m.ctrls))
	}
}

func TestLobbyPrefs(t *testing.T) {
	st := lobby.State{
		Slots: []lobby.Slot{{Player: 0, Char: "x"}, {Player: lobby.Host, Char: "amy"}, {Player: 0, Char: "y"}},
		Rules: sim.Rules{BallSpeed: 7.5, BallSlowdown: 0.25},
	}
	got := lobbyPrefs(settings.Default(), st)
	if got.Char != "amy" || got.HeadCount != 3 || got.BallSpeed != 7.5 || got.BallSlowdown != 0.25 {
		t.Errorf("prefs = %+v", got)
	}
	if got.Music != settings.DefaultMusic {
		t.Error("volumes must be kept")
	}
}
