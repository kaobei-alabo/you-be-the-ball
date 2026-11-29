// Package game wires everything into an ebiten.Game: scenes, the sim loop,
// controllers, rendering and audio.
//
// TODO(agent-ui): this is a minimal skeleton that runs one match and draws
// placeholders. Replace with the scenes of spec §3 and §8 (title, play,
// pause, cinematic, results) and the HUD/roster of §8.
package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"you-be-the-ball-cpn/internal/ai"
	"you-be-the-ball-cpn/internal/art"
	"you-be-the-ball-cpn/internal/audio"
	"you-be-the-ball-cpn/internal/control"
	"you-be-the-ball-cpn/internal/roster"
	"you-be-the-ball-cpn/internal/sim"
)

// Game implements ebiten.Game.
type Game struct {
	chars       []roster.Character
	art         *art.Art
	sound       *audio.Player
	state       sim.State
	controllers []control.Controller
}

// New loads assets and starts a match with the given seed.
func New(seed uint64) (*Game, error) {
	chars, err := roster.Load()
	if err != nil {
		return nil, fmt.Errorf("game: %w", err)
	}
	a, err := art.Load(chars)
	if err != nil {
		return nil, fmt.Errorf("game: load art: %w", err)
	}
	snd, err := audio.New()
	if err != nil {
		return nil, fmt.Errorf("game: init audio: %w", err)
	}
	st, err := sim.New(roster.SetupFor(chars, seed))
	if err != nil {
		return nil, fmt.Errorf("game: new match: %w", err)
	}
	ctrls := make([]control.Controller, len(chars))
	for i := range ctrls {
		if sim.ActorID(i) == st.P1 {
			ctrls[i] = control.Keyboard{}
		} else {
			ctrls[i] = ai.New(sim.ActorID(i), seed+uint64(i)+1)
		}
	}
	return &Game{chars: chars, art: a, sound: snd, state: st, controllers: ctrls}, nil
}

// Update advances the simulation one tick.
func (g *Game) Update() error {
	skip := inpututil.IsKeyJustPressed(ebiten.KeySpace)
	next, _ := sim.Step(g.state, control.Frame(g.state, g.controllers, skip))
	g.state = next
	return nil
}

// Draw renders the court, actors and HUD.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.DrawImage(g.art.Court, nil)
	for i, a := range g.state.Actors {
		img := g.art.Characters[i].Idle[art.FaceDown]
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(a.Pos.X-art.CharW/2, a.Pos.Y-art.CharH+sim.BodyRadius)
		screen.DrawImage(img, op)
		if sim.ActorID(i) == g.state.P1 {
			drawText(screen, g.art.Font, "P1", a.Pos.X-5, a.Pos.Y-art.CharH-4)
		}
	}
	drawText(screen, g.art.Font, fmt.Sprintf("%d 天", g.state.DaysLeft()), sim.ScreenW/2-12, 4)
}

// Layout fixes the logical resolution; ebiten scales it to the window.
func (g *Game) Layout(int, int) (int, int) { return sim.ScreenW, sim.ScreenH }

func drawText(dst *ebiten.Image, face text.Face, s string, x, y float64) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(color.White)
	text.Draw(dst, s, face, op)
}
