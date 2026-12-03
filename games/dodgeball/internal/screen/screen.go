// Package screen is dodgeball's screen in the framework [spec P4b]: it
// shows what the host sends, plays its sounds and reads the player's keys.
// The match menu, its end and leaving it are the framework's (package
// shell), and so is pausing; this screen draws the results.
package screen

import (
	"fmt"
	"log"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/render"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	shui "github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Resources are what every dodgeball screen shares: they are loaded once,
// and there is one audio player per app.
type Resources struct {
	Chars []roster.Character
	Art   *art.Art
	Sound *audio.Player // nil plays nothing
}

// Load reads the roster, the art and the sounds. Without a working audio
// device the game still loads, and plays in silence.
func Load() (*Resources, error) {
	chars, err := roster.Load()
	if err != nil {
		return nil, fmt.Errorf("dodgeball: %w", err)
	}
	a, err := art.Load(chars)
	if err != nil {
		return nil, fmt.Errorf("dodgeball: load art: %w", err)
	}
	snd, err := audio.New()
	if err != nil {
		log.Printf("dodgeball: no sound: %v", err)
		snd = nil
	}
	return &Resources{Chars: chars, Art: a, Sound: snd}, nil
}

// Game is dodgeball for shell.Register.
func Game(res *Resources) shell.Game {
	rs := rules.NewWith(res.Chars)
	return shell.Realtime[rules.View, rules.Input, rules.Event](rules.Info, rs,
		func(m shell.Match) (shell.RealtimeView[rules.View, rules.Input, rules.Event], error) {
			return New(m, res), nil
		})
}

// View is one player's screen of a match.
type View struct {
	m     shell.Match
	res   *Resources
	base  *render.Renderer // indexed by roster position
	rnd   *render.Renderer // indexed by the match's actors; nil until the first picture
	cast  []string
	shown rules.View
	fx    view.Fx
}

// New is the screen of match m.
func New(m shell.Match, res *Resources) *View {
	return &View{m: m, res: res, base: &render.Renderer{Art: res.Art, Chars: res.Chars}}
}

// Input implements shell.RealtimeView: the keys held, the shared ones
// [spec Q19]: arrows or WASD move, Space or Enter throws.
func (v *View) Input(in shui.Input) rules.Input {
	return rules.Input{Up: in.Holds(shui.Up), Down: in.Holds(shui.Down), Left: in.Holds(shui.Left), Right: in.Holds(shui.Right), Fire: in.Holds(shui.Confirm)}
}

// Update implements shell.RealtimeView.
func (v *View) Update(s rules.View, evs []rules.Event) {
	if v.rnd == nil || !slices.Equal(s.Chars, v.cast) {
		rnd, err := render.ForMatch(v.base, s.Chars)
		if err != nil {
			log.Printf("dodgeball: %v", err) // a newer host's character: keep the last picture
			return
		}
		v.rnd, v.cast = rnd, slices.Clone(s.Chars)
	}
	v.fx = v.fx.Observe(v.shown.State, evs).Tick()
	v.shown = s
	for _, ev := range evs {
		if snd, ok := view.SoundFor(ev); ok {
			v.res.Sound.Play(snd)
		}
	}
	theme := view.ThemeFor(scene.ScenePlay)
	if s.State.Phase == sim.PhaseOver {
		theme = view.ThemeFor(scene.SceneResults)
	}
	v.res.Sound.PlayMusic(theme)
}

// Close implements shell.Closer: the match is over for this player, so its
// music stops.
func (v *View) Close() { v.res.Sound.PlayMusic(audio.ThemeNone) }

// Draw implements shell.RealtimeView.
func (v *View) Draw(dst *ebiten.Image) {
	if v.rnd == nil {
		dst.DrawImage(v.res.Art.Court, nil) // until the host's first picture
		return
	}
	v.rnd.Draw(dst, v.frame(scene.ScenePlay))
}

// DrawResult implements shell.ResultView: the results over the last picture.
func (v *View) DrawResult(dst *ebiten.Image, _ []byte) {
	if v.rnd == nil {
		return
	}
	f := v.frame(scene.SceneResults)
	f.ResultsHint = ui.ResultsLeave
	v.rnd.Draw(dst, f)
}

func (v *View) frame(sc scene.Scene) render.View {
	return render.View{
		Flow:  scene.Flow{Scene: sc},
		State: v.shown.State,
		Fx:    v.fx,
		Me:    sim.ActorID(v.m.Me),
		Tags:  v.tags(),
	}
}

// tags label the players' actors P1, P2… by seat; the computer's have none.
func (v *View) tags() []render.Tag {
	var out []render.Tag
	for actor, seat := range v.shown.Seats {
		if seat == rules.NoSeat || int(seat) >= len(v.m.Setup.Seats) || v.m.Setup.Seats[seat].Bot {
			continue
		}
		out = append(out, render.Tag{Actor: sim.ActorID(actor), Label: fmt.Sprintf("P%d", seat+1)})
	}
	return out
}

var (
	_ shell.RealtimeView[rules.View, rules.Input, rules.Event] = (*View)(nil)
	_ shell.ResultView                                         = (*View)(nil)
)
