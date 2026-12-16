package screen

import (
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
)

// Resources are what every 社畜亂打 screen of the app run shares, made
// lazily by the first match: the background generation (and, from M7, the
// audio player).
type Resources struct {
	once    sync.Once
	pending *scene3d.Pending
	// quality decides the automatic fall to the smaller picture, once
	// per app run (architecture 6.2), so it is kept across matches.
	quality view.Quality
}

// NewResources allocates the struct only: no generation, no goroutine.
func NewResources() *Resources { return &Resources{} }

// Start starts the background generation the first time it is called and
// returns it; it never blocks.
func (r *Resources) Start() *scene3d.Pending {
	r.once.Do(func() { r.pending = scene3d.Prepare() })
	return r.pending
}

// Game is 社畜亂打 for shell.Register.
func Game(r *Resources) shell.Game { return newGame(r, rules.New(), nil) }

// newGame is Game over the rules inner, with made called on every screen
// it makes (the app test checks the host state behind inner and keeps the
// screens). inner is wrapped with bot.Wrap, so the seats the lobby's
// 電腦補位 adds are played by computer players on the host; a room without
// them gets inner's own match, unchanged.
func newGame(r *Resources, inner bot.Rules, made func(*View)) shell.Game {
	return shell.Realtime[rules.Picture, rules.Input, rules.Event](rules.Info, bot.Wrap(inner),
		func(m shell.Match) (shell.RealtimeView[rules.Picture, rules.Input, rules.Event], error) {
			v, err := New(m, r)
			if err != nil {
				return nil, err
			}
			if made != nil {
				made(v)
			}
			return v, nil
		})
}
