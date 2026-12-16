package rules

import (
	"errors"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// Info is 社畜亂打 for the lobby. Version "1" is the first finished game
// (it was "0.N" while being built); it changes whenever Picture, Input or
// Event change, so different builds never join one match (realtime.Wire).
//
// Bots is true for the practice mode: the lobby's 電腦補位 fills seats with
// computer players, which package bot plays (the screen wraps these rules
// with bot.Wrap; the rules themselves still refuse a Bot seat). The seat
// counts include computer seats, so a lone host can start: the room fills
// up to MinPlayers with the computer on its own.
var Info = game.Info{ID: "shechu", Name: "社畜亂打", Version: "1", MinPlayers: 2, MaxPlayers: 6,
	PlayerStep: 2, Bots: true, Mode: game.Realtime, Options: options()} // 分隊, 選角時間, 節奏, 電腦強度

// ErrUneven refuses an odd number of players, so the rules never depend on
// the lobby having checked PlayerStep.
var ErrUneven = errors.New("shechu: 2, 4 or 6 players")

// config is what New's options set.
type config struct {
	startAt time.Duration // the fight clock at its start
	picks   []kit.CharID  // each seat's 社畜, skipping the Pick phase
}

// Game is the rules for shell.Realtime.
type Game struct{ cfg config }

// Option changes how matches start; only tests and devplay use them.
type Option func(*config)

// New is the rules with opts applied.
func New(opts ...Option) Game {
	var g Game
	for _, o := range opts {
		o(&g.cfg)
	}
	return g
}

// StartAt starts the fight clock at d instead of 0:00 (tests and devplay
// only), so 15:00 and 20:00 can be reached quickly.
func StartAt(d time.Duration) Option { return func(c *config) { c.startAt = d } }

// Picks gives seat i the 社畜 chars[i] and skips the Pick phase (tests
// and devplay only). NewMatch refuses a list that does not have one 社畜
// per seat, all different.
func Picks(chars ...kit.CharID) Option {
	return func(c *config) { c.picks = append([]kit.CharID(nil), chars...) }
}

// TPS is sim.TPS.
func (Game) TPS() int { return sim.TPS }

// NewMatch starts a match. Odd counts are refused with ErrUneven.
func (g Game) NewMatch(setup game.MatchSetup) (game.RealtimeMatch[Picture, Input, Event], error) {
	if n := len(setup.Seats); n < Info.MinPlayers || n > Info.MaxPlayers || n%2 != 0 {
		return nil, ErrUneven
	}
	m, err := newMatch(g.cfg, setup)
	if err != nil {
		return nil, err
	}
	return m, nil
}
