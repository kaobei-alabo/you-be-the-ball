package render

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// resultsBackdrop is the opacity of the shade under the results.
const resultsBackdrop = 0.82

// Renderer paints a View onto the 768×432 logical screen.
type Renderer struct {
	Art   *art.Art
	Chars []roster.Character

	cine cineState
}

// Tag is a head label in a match with players: Label ("P1", "P2"…) above Actor.
type Tag struct {
	Actor sim.ActorID
	Label string
}

// View is everything one frame needs.
type View struct {
	State sim.State
	Fx    view.Fx
	// Results draws the results over the court; otherwise the match.
	Results bool

	// Me is the local player's actor: gold head label, highlighted in the
	// roster. It is only read when Tags is set; without Tags it is State.P1.
	Me sim.ActorID
	// Tags are the humans' head labels. Empty: "P1" on State.P1.
	Tags []Tag
	// ResultsHint is the line under the results: the framework decides
	// what comes after a match [spec Q14].
	ResultsHint string
}

// Draw paints one frame.
func (r *Renderer) Draw(dst *ebiten.Image, v View) {
	r.drawWorld(dst, v)
	if v.Results {
		overlay(dst, resultsBackdrop)
		r.drawResults(dst, v)
	}
}

// drawWorld paints the court, actors, HUD, roster and the phase overlays.
func (r *Renderer) drawWorld(dst *ebiten.Image, v View) {
	s := v.State
	dst.DrawImage(r.Art.Court, nil)
	skip := sim.ActorID(-1)
	if s.Phase == sim.PhaseCinematic {
		skip = s.LastHit.Victim
	}
	tags, me := v.headTags(), v.me()
	r.drawActors(dst, s, skip, tags, me)
	r.drawHUD(dst, s)
	r.drawRoster(dst, s, tags, me)
	switch s.Phase {
	case sim.PhaseCountdown:
		r.drawCountdown(dst, s)
	case sim.PhaseHitStop:
		r.drawImpact(dst, v)
	case sim.PhaseCinematic:
		r.drawCinematic(dst, v)
	case sim.PhasePlaying:
		r.drawGo(dst, v.Fx)
	}
}
