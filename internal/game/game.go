// Package game wires everything into an ebiten.Game: scene flow, the sim
// loop, controllers, rendering and audio [spec 3, 8].
package game

import (
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"you-be-the-ball-cpn/internal/art"
	"you-be-the-ball-cpn/internal/audio"
	"you-be-the-ball-cpn/internal/render"
	"you-be-the-ball-cpn/internal/roster"
	"you-be-the-ball-cpn/internal/scene"
	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/view"
)

// Game implements ebiten.Game.
type Game struct {
	chars  []roster.Character
	sound  *audio.Player
	rnd    *render.Renderer
	flow   scene.Flow
	match  match
	seedFn func() uint64
}

// New loads assets and opens the title screen. debug, when not empty, skips
// the title and shows a hand-built scene (see DebugScenes).
func New(debug string) (*Game, error) {
	chars, err := roster.Load()
	if err != nil {
		return nil, fmt.Errorf("game: %w", err)
	}
	chars = debugChars(debug, chars)
	a, err := art.Load(chars)
	if err != nil {
		return nil, fmt.Errorf("game: load art: %w", err)
	}
	snd, err := audio.New()
	if err != nil {
		return nil, fmt.Errorf("game: init audio: %w", err)
	}
	g := &Game{
		chars:  chars,
		sound:  snd,
		rnd:    &render.Renderer{Art: a, Chars: chars},
		flow:   scene.New(),
		seedFn: func() uint64 { return uint64(time.Now().UnixNano()) },
	}
	if debug != "" {
		if err := g.enterDebug(debug); err != nil {
			return nil, err
		}
	}
	return g, nil
}

// Update runs one 60 Hz tick: menus first, then the sim when playing.
func (g *Game) Update() error {
	wasPlaying := g.flow.Running()
	flow, out := g.flow.Update(readKeys())
	g.flow = flow
	g.playCue(out.Cue)
	g.sound.PlayMusic(view.ThemeFor(g.flow.Scene)) // no-op while the theme is unchanged
	switch out.Cmd {
	case scene.CmdQuit:
		return ebiten.Termination
	case scene.CmdNewMatch:
		m, err := newMatch(g.chars, g.seedFn())
		if err != nil {
			return fmt.Errorf("game: %w", err)
		}
		g.match = m
	}
	if g.flow.Running() {
		// Space confirms menu items too; only a press made while already
		// playing may skip the cinematic.
		g.advance(wasPlaying && inpututil.IsKeyJustPressed(ebiten.KeySpace))
	}
	return nil
}

// advance steps the match once, plays its sounds and ends the game when
// the sim says so.
func (g *Game) advance(skip bool) {
	next, evs := g.match.advance(skip)
	g.match = next
	for _, ev := range evs {
		if snd, ok := view.SoundFor(ev); ok {
			g.sound.Play(snd)
		}
	}
	if g.match.over() {
		g.flow = g.flow.MatchOver()
	}
}

func (g *Game) playCue(c scene.Cue) {
	if snd, ok := view.CueSound(c); ok {
		g.sound.Play(snd)
	}
}

// Draw renders the current scene.
func (g *Game) Draw(screen *ebiten.Image) {
	g.rnd.Draw(screen, render.View{Flow: g.flow, State: g.match.state, Fx: g.match.fx})
}

// Layout fixes the logical resolution; ebiten scales it to the window.
func (g *Game) Layout(int, int) (int, int) { return sim.ScreenW, sim.ScreenH }

// readKeys samples the just-pressed menu keys [spec 5.4, 8.3].
func readKeys() scene.Keys {
	return scene.Keys{
		Up:      inpututil.IsKeyJustPressed(ebiten.KeyArrowUp),
		Down:    inpututil.IsKeyJustPressed(ebiten.KeyArrowDown),
		Confirm: inpututil.IsKeyJustPressed(ebiten.KeySpace),
		Esc:     inpututil.IsKeyJustPressed(ebiten.KeyEscape),
	}
}
