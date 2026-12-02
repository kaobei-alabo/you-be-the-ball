package render

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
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

// Tag is a head label in a LAN match: Label ("P1", "P2"…) above Actor.
type Tag struct {
	Actor sim.ActorID
	Label string
}

// RoomRow is one found room on the LAN list.
type RoomRow struct {
	Title    string // 〈房主角色〉的房間
	Count    string // 3/8 人
	Joinable bool   // false: in a match or full, drawn grey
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

	// Me is the local player's actor: gold head label, highlighted in the
	// roster. It is only read when Tags is set; without Tags it is State.P1.
	Me sim.ActorID
	// Tags are the humans' head labels. Empty: "P1" on State.P1.
	Tags []Tag
	// Rooms are the SceneLAN rows (Flow.Rooms of them).
	Rooms []RoomRow
	// HostIP, when set, is shown on the lobby: 「房間 IP：…」.
	HostIP string
	// HostPaused draws 「房主暫停中」 over a guest's match.
	HostPaused bool
	// ResultsHint, when set, replaces the results buttons: the framework
	// decides what comes after a match [spec Q14].
	ResultsHint string
	// MyPlayer is the local player's seat number in the lobby; 0 = lobby.Host.
	MyPlayer lobby.PlayerNo
}

// Draw paints one frame.
func (r *Renderer) Draw(dst *ebiten.Image, v View) {
	if r.drawLANScene(dst, v) {
		return
	}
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
		v.Paused = v.Paused || v.HostPaused
		r.drawWorld(dst, v)
		r.drawHostPaused(dst, v)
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
