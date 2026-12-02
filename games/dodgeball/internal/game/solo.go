package game

import (
	"fmt"
	"log"
	"net"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	shui "github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// soloPeer is the player's identity when playing alone; the room layer
// gives every player a lasting one [spec P5].
const soloPeer = "local"

// soloSetup is the match the lobby decided on, for the framework: the host
// in seat 0 with their character, then a computer seat for every other
// employee, keeping the characters the lobby showed. The boss is the
// game's own.
func soloSetup(chars []roster.Character, lm lobby.Match, seed uint64) (game.MatchSetup, error) {
	me, ok := lm.ActorOf(lobby.Host)
	if !ok {
		return game.MatchSetup{}, fmt.Errorf("solo: the host has no seat")
	}
	boss, _ := roster.Boss(chars)
	s := game.MatchSetup{
		Game:    rules.Info.ID,
		Seed:    seed,
		Options: rules.Options{Rules: lm.Rules}.Encode(),
		Seats:   []game.Seat{{ID: 0, Peer: soloPeer, Name: "P1", Look: characters.SeatLook(lm.Chars[me])}},
	}
	for i, id := range lm.Chars {
		if i == int(me) || id == boss.ID {
			continue
		}
		s.Seats = append(s.Seats, game.Seat{ID: game.SeatID(len(s.Seats)), Bot: true, Look: characters.SeatLook(id)})
	}
	return s, s.Validate()
}

// startSolo hosts the lobby's match through the framework, on a port only
// this machine can reach.
func (g *Game) startSolo(lm lobby.Match) error {
	setup, err := soloSetup(g.chars, lm, g.seedFn())
	if err != nil {
		return fmt.Errorf("game: %w", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("game: %w", err)
	}
	sc, err := shell.HostMatch(g.dodge, shell.Loopback(ln), setup)
	if err != nil {
		return fmt.Errorf("game: %w", err)
	}
	g.solo = sc
	g.flow.Vol = lobbyPrefs(g.flow.Vol, g.lobby)
	g.saveSettings()
	g.playCue(scene.CueOK)
	return nil
}

// updateSolo runs the match; when the player moves on, they are back in
// the lobby with its seats and rules kept [spec 18.1].
func (g *Game) updateSolo() {
	_ = g.solo.Update(shui.Read())
	out, done := g.solo.Done()
	if !done {
		return
	}
	g.solo = nil
	if out.Err != nil {
		log.Printf("game: the match ended: %v", out.Err)
	}
	g.sound.PlayMusic(view.ThemeFor(g.flow.Scene))
}
