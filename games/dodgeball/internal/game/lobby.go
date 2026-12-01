package game

import (
	"fmt"
	"log"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/render"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/settings"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// lobbyConfig lists the boss and every other character in roster order.
func lobbyConfig(chars []roster.Character) lobby.Config {
	var cfg lobby.Config
	for _, c := range chars {
		if c.Boss {
			cfg.Boss = c.ID
		} else {
			cfg.Chars = append(cfg.Chars, c.ID)
		}
	}
	return cfg
}

// newLobby opens a room from the saved choices [spec 18.4]: head count and
// rules when valid, the saved character when it exists.
func newLobby(chars []roster.Character, prefs settings.Settings, seed uint64) (lobby.State, error) {
	cfg := lobbyConfig(chars)
	n := max(lobby.MinPlayers, min(prefs.HeadCount, len(cfg.Chars)))
	st, err := lobby.New(cfg, n, seed)
	if err != nil {
		return lobby.State{}, fmt.Errorf("open lobby: %w", err)
	}
	if next, err := lobby.SetRules(st, lobby.Host, prefs.Rules()); err == nil {
		st = next
	}
	if prefs.Char != "" {
		if next, err := lobby.Pick(st, lobby.Host, prefs.Char); err == nil {
			st = next
		}
	}
	return st, nil
}

// adjustLobby applies ←→ at focus to the room. changed is false when the
// value is at its limit or the lobby refused the change.
func adjustLobby(st lobby.State, focus, dir int) (next lobby.State, changed bool) {
	var err error
	switch focus {
	case scene.LobbyCard:
		next, err = lobby.Cycle(st, lobby.Host, dir)
	case scene.LobbyHeadCount:
		next, err = lobby.SetHeadCount(st, lobby.Host, st.HeadCount()+dir)
	case scene.LobbyDifficulty, scene.LobbyBallSpeed, scene.LobbySlowdown:
		return adjustRules(st, focus, dir)
	default:
		return st, false
	}
	if err != nil {
		return st, false
	}
	return next, true
}

func adjustRules(st lobby.State, focus, dir int) (lobby.State, bool) {
	r, ok := st.Rules, true
	switch focus {
	case scene.LobbyDifficulty:
		var d lobby.Difficulty
		if d, ok = view.NextPreset(lobby.DifficultyOf(r), dir); ok {
			r = lobby.Preset(d)
		}
	case scene.LobbyBallSpeed:
		r, ok = view.StepBallSpeed(r, dir)
	case scene.LobbySlowdown:
		r, ok = view.StepSlowdown(r, dir)
	}
	if !ok {
		return st, false
	}
	next, err := lobby.SetRules(st, lobby.Host, r)
	if err != nil {
		return st, false
	}
	return next, true
}

// lobbyPrefs copies the room's choices into the settings to save.
func lobbyPrefs(prefs settings.Settings, st lobby.State) settings.Settings {
	for _, s := range st.Slots {
		if s.Player == lobby.Host {
			prefs.Char = s.Char
		}
	}
	prefs.HeadCount = st.HeadCount()
	prefs.BallSpeed, prefs.BallSlowdown = st.Rules.BallSpeed, st.Rules.BallSlowdown
	return prefs
}

// matchRenderer returns a renderer whose art and names are indexed by the
// match's ActorIDs (the order of ids), not by roster position.
func matchRenderer(base *render.Renderer, all []roster.Character, ids []string) (*render.Renderer, error) {
	idx := make(map[string]int, len(all))
	for i, c := range all {
		idx[c.ID] = i
	}
	a := *base.Art
	a.Characters = make([]art.Character, len(ids))
	chars := make([]roster.Character, len(ids))
	for i, id := range ids {
		j, ok := idx[id]
		if !ok {
			return nil, fmt.Errorf("match renderer: unknown character %q", id)
		}
		a.Characters[i], chars[i] = base.Art.Characters[j], all[j]
	}
	return &render.Renderer{Art: &a, Chars: chars}, nil
}

// openLobby (re)builds the room from the saved choices.
func (g *Game) openLobby() error {
	st, err := newLobby(g.chars, g.flow.Vol, g.seedFn())
	if err != nil {
		return err
	}
	g.lobby = st
	return nil
}

// adjustLobbyCmd handles CmdLobbyAdjust and plays the move or denied cue.
func (g *Game) adjustLobbyCmd(dir int) {
	if g.net.guest != nil {
		// a guest only cycles its own character; the host decides [spec 18.5]
		g.net.guest.SendLobby(netplay.LobbyCmd{Op: netplay.OpCycle, Dir: dir})
		g.playCue(scene.CueMove)
		return
	}
	next, changed := adjustLobby(g.lobby, g.flow.Cursor, dir)
	if !changed {
		g.playCue(scene.CueBack)
		return
	}
	g.lobby = next
	g.playCue(scene.CueMove)
}

// startFromLobby handles CmdLobbyStart: build the match from the room,
// remember the choices and switch to play.
func (g *Game) startFromLobby() error {
	lm, err := lobby.Start(g.lobby, lobby.Host)
	if err != nil {
		g.playCue(scene.CueBack)
		log.Printf("game: cannot start: %v", err)
		return nil
	}
	m, err := newMatch(g.chars, g.seedFn(), lm)
	if err != nil {
		return fmt.Errorf("game: %w", err)
	}
	rnd, err := matchRenderer(g.lobbyRnd, g.chars, lm.Chars)
	if err != nil {
		return fmt.Errorf("game: %w", err)
	}
	g.match, g.rnd = m, rnd
	g.flow.Vol = lobbyPrefs(g.flow.Vol, g.lobby)
	g.saveSettings()
	g.flow = g.flow.StartMatch()
	g.playCue(scene.CueOK)
	return nil
}
