package render

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/internal/view"
)

// Backdrop opacity under menus and the results panel.
const (
	menuBackdrop     = 0.6
	resultsBackdrop  = 0.82
	settingsBackdrop = 0.86
)

// Renderer paints a View onto the 768×432 logical screen.
type Renderer struct {
	Art   *art.Art
	Chars []roster.Character

	cine cineState
}

// View is everything one frame needs. State is meaningless on the title
// screen.
type View struct {
	Flow  scene.Flow
	State sim.State
	Fx    view.Fx
	// Lobby is the room shown on the lobby scene.
	Lobby lobby.State
	// Paused hides the cinematic's text so the pause panel never overlaps it.
	Paused bool
}

// Draw paints one frame.
func (r *Renderer) Draw(dst *ebiten.Image, v View) {
	switch v.Flow.Scene {
	case scene.SceneTitle:
		dst.DrawImage(r.Art.Court, nil)
		overlay(dst, menuBackdrop)
		r.drawTitle(dst, v.Flow)
	case scene.SceneSettings:
		dst.DrawImage(r.Art.Court, nil)
		overlay(dst, settingsBackdrop)
		r.drawSettingsMenu(dst, v.Flow)
	case scene.SceneRules:
		dst.DrawImage(r.Art.Court, nil)
		overlay(dst, settingsBackdrop)
		r.drawRules(dst, v.Flow)
	case scene.SceneLobby:
		r.drawLobby(dst, v)
	case scene.ScenePlay:
		r.drawWorld(dst, v)
	case scene.ScenePause:
		v.Paused = true
		r.drawWorld(dst, v)
		overlay(dst, menuBackdrop)
		r.drawPause(dst, v.Flow)
	case scene.SceneResults:
		r.drawWorld(dst, v)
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
	r.drawActors(dst, s, skip)
	r.drawHUD(dst, s)
	r.drawRoster(dst, s)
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
