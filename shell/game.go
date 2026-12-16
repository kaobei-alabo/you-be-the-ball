// Package shell is where a game meets the app [spec P4, P6]: a game
// registers its rules and its screen here, and the app runs its matches. A
// match is shown by a Scene, which runs the rules (framework/realtime or
// framework/turn), feeds the game's screen and owns the match menu: ESC
// opens it in every game, with Continue, Leave and any items the game adds
// [spec Q14]. Quitting the app follows the system: ⌘Q on a Mac, Alt+F4 or
// closing the window on Windows.
//
// Games must not use ESC themselves.
package shell

import (
	"fmt"
	"sort"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/turn"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Match tells a game's screen which match it shows.
type Match struct {
	Setup game.MatchSetup
	Me    game.SeatID // this player's seat
	Host  bool        // this player runs the match
}

// RealtimeView is a real-time game's screen. Every player runs one.
type RealtimeView[S any, I comparable, E any] interface {
	// Input turns this frame's keys into this player's input (e.g. the
	// keys held). The framework reads the keyboard and hands in what the
	// game may see: not ESC, Tab or F11, and nothing the match menu used
	// until those keys are let go [spec Q19]. It is not called while the
	// menu is open. Once the match is over, its input no longer counts.
	Input(in ui.Input) I
	// Update takes the picture to show and every event since the last call:
	// play sounds, start effects. It runs every frame, menu open or not.
	Update(state S, events []E)
	// Draw draws the picture last given to Update.
	Draw(dst *ebiten.Image)
}

// TurnView is a turn-based game's screen. Every player runs one.
type TurnView interface {
	// Update takes this frame's keys (as RealtimeView.Input does) and plays
	// moves through the TurnPlay it was given. It is not called while the
	// match menu is open. It keeps being called while the end of the match
	// is shown, with no keys, to finish the last move.
	Update(in ui.Input) error
	Draw(dst *ebiten.Image)
}

// TurnPlay is how a turn-based screen plays: the game's state, and moves
// that never block the screen.
type TurnPlay interface {
	State() []byte
	Changes() <-chan struct{}
	// Play queues a move; its outcome comes later from Results.
	Play(cmd []byte) turn.PlayID
	Results() []turn.PlayResult
}

// MenuItem is an entry a game adds to the match menu.
type MenuItem struct {
	Label    string
	HostOnly bool   // shown to the player running the match only
	Do       func() // runs on the game loop when chosen; the menu then closes
}

// Menu is optional for a view: the items it adds to the match menu, such as
// 「暫停全場」. Asked each time the menu opens.
type Menu interface {
	MenuItems() []MenuItem
}

// Closer is optional for a view: Close is called once, when the match is
// over for this player (it ended, they left it, or the host was lost), to
// stop what the view started, such as its music.
type Closer interface {
	Close()
}

// ResultView is optional for a view: it draws the end of the match from the
// game's result. Without it the app shows its own.
type ResultView interface {
	DrawResult(dst *ebiten.Image, result []byte)
}

// Detailed is optional for a real-time view that draws more pixels than
// ui.ScreenW x ui.ScreenH, such as a 3D scene. Detail is how many times
// larger (1 or 2); it is asked every frame. While it is above 1 the app gives
// Draw and DrawResult a screen that many times as large and draws its own
// pictures (menu, pause, notices, Tab cards) at 1x, scaled up. A view takes
// its scale from dst.Bounds(), never from Detail: the screen can lag a
// frame behind, as the first frame of a match is drawn before the app has
// asked.
type Detailed interface{ Detail() int }

// Game is a registered game: what it is, and how to run its matches.
type Game struct {
	Info   game.Info
	run    runner
	adjust game.Adjuster // the rules, when they link options; else nil
}

// runner starts matches of one game; it hides the game's own types.
type runner interface {
	tps() int
	host(h hostConn, m Match) (matchRun, error)
	guest(g guestConn, m Match) (matchRun, error)
}

// Realtime makes a Game of a real-time game's rules and screen.
func Realtime[S any, I comparable, E any](info game.Info, rules game.RealtimeGame[S, I, E], screen func(Match) (RealtimeView[S, I, E], error)) Game {
	info.Mode = game.Realtime
	a, _ := rules.(game.Adjuster)
	return Game{Info: info, run: realtimeRunner[S, I, E]{info, rules, screen}, adjust: a}
}

// Turn makes a Game of a turn-based game's rules and screen.
func Turn(info game.Info, rules game.TurnGame, screen func(Match, TurnPlay) (TurnView, error)) Game {
	info.Mode = game.Turn
	a, _ := rules.(game.Adjuster)
	return Game{Info: info, run: turnRunner{info, rules, screen}, adjust: a}
}

// SetOption is o with option key moved to choice v and the others adjusted
// to it, as the game's rules say when they are a game.Adjuster [spec Q17].
func (g Game) SetOption(o game.Options, key string, v int) (game.Options, error) {
	return g.Info.Set(o, key, v, g.adjust)
}

// TPS is how many frames a second the app must run while showing a match of
// g (ebiten.SetTPS).
func (g Game) TPS() int { return g.run.tps() }

var (
	regMu    sync.Mutex
	registry = map[string]Game{}
)

// Register adds a game to the app. It panics on an invalid or repeated
// game, as a mistake in the program, not in what a player did.
func Register(g Game) {
	if err := g.Info.Validate(); err != nil {
		panic(fmt.Sprintf("shell: register %q: %v", g.Info.ID, err))
	}
	if g.run == nil {
		panic(fmt.Sprintf("shell: register %q: make the Game with Realtime or Turn", g.Info.ID))
	}
	regMu.Lock()
	defer regMu.Unlock()
	if _, dup := registry[g.Info.ID]; dup {
		panic(fmt.Sprintf("shell: game %q registered twice", g.Info.ID))
	}
	registry[g.Info.ID] = g
}

// Games lists the registered games by name.
func Games() []Game {
	regMu.Lock()
	defer regMu.Unlock()
	out := make([]Game, 0, len(registry))
	for _, g := range registry {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Info.Name < out[j].Info.Name })
	return out
}

// Lookup finds a registered game by ID.
func Lookup(id string) (Game, bool) {
	regMu.Lock()
	defer regMu.Unlock()
	g, ok := registry[id]
	return g, ok
}
