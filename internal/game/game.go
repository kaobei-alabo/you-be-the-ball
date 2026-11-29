// Package game wires everything into an ebiten.Game: scene flow, the sim
// loop, controllers, rendering and audio [spec 3, 8].
package game

import (
	"fmt"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/kaobei-alabo/you-be-the-ball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/internal/audio"
	"github.com/kaobei-alabo/you-be-the-ball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/internal/render"
	"github.com/kaobei-alabo/you-be-the-ball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/internal/settings"
	"github.com/kaobei-alabo/you-be-the-ball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/internal/view"
)

// Game implements ebiten.Game.
type Game struct {
	chars []roster.Character
	sound *audio.Player
	// rnd paints matches (indexed by ActorID); lobbyRnd paints everything
	// else and indexes art by roster position.
	rnd      *render.Renderer
	lobbyRnd *render.Renderer
	lobby    lobby.State
	flow     scene.Flow
	match    match
	seedFn   func() uint64
	// settingsPath is where the volumes are saved; empty disables saving.
	settingsPath string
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
	path, err := settings.DefaultPath()
	if err != nil {
		log.Printf("game: settings will not be saved: %v", err)
	}
	vol := settings.Default()
	if path != "" {
		vol = settings.Load(path)
	}
	base := &render.Renderer{Art: a, Chars: chars}
	g := &Game{
		chars:        chars,
		sound:        snd,
		rnd:          base,
		lobbyRnd:     &render.Renderer{Art: a, Chars: chars},
		flow:         scene.NewWith(vol),
		seedFn:       func() uint64 { return uint64(time.Now().UnixNano()) },
		settingsPath: path,
	}
	g.applyVolumes()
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
	g.applyVolumes() // before the cue, so a changed effect level is heard at once
	g.playCue(out.Cue)
	g.sound.PlayMusic(view.ThemeFor(g.flow.Scene)) // no-op while the theme is unchanged
	switch out.Cmd {
	case scene.CmdSaveSettings:
		g.saveSettings()
	case scene.CmdQuit:
		return ebiten.Termination
	case scene.CmdOpenLobby:
		if err := g.openLobby(); err != nil {
			return fmt.Errorf("game: %w", err)
		}
	case scene.CmdLobbyAdjust:
		g.adjustLobbyCmd(out.Dir)
	case scene.CmdLobbyStart:
		if err := g.startFromLobby(); err != nil {
			return err
		}
	}
	if g.flow.Scene == scene.SceneLobby && len(g.lobby.Slots) == 0 {
		// e.g. 再玩一次 from a debug results scene: no room exists yet
		if err := g.openLobby(); err != nil {
			return fmt.Errorf("game: %w", err)
		}
	}
	if g.flow.Running() {
		// Space confirms menu items too; only a press made while already
		// playing may skip the cinematic.
		g.advance(wasPlaying && inpututil.IsKeyJustPressed(ebiten.KeySpace))
	}
	return nil
}

// applyVolumes pushes the flow's volume levels to the audio player.
func (g *Game) applyVolumes() {
	g.sound.SetMusicVolume(settings.Gain(g.flow.Vol.Music))
	g.sound.SetSFXVolume(settings.Gain(g.flow.Vol.SFX))
}

// saveSettings persists the volumes; a failure is logged, never fatal.
func (g *Game) saveSettings() {
	if g.settingsPath == "" {
		return
	}
	if err := settings.Save(g.settingsPath, g.flow.Vol); err != nil {
		log.Printf("game: %v", err)
	}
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
	r := g.rnd
	if g.flow.Scene == scene.SceneLobby {
		r = g.lobbyRnd
	}
	r.Draw(screen, render.View{Flow: g.flow, State: g.match.state, Fx: g.match.fx, Lobby: g.lobby})
}

// Layout fixes the logical resolution; ebiten scales it to the window.
func (g *Game) Layout(int, int) (int, int) { return sim.ScreenW, sim.ScreenH }

// readKeys samples the just-pressed menu keys [spec 5.4, 8.3].
func readKeys() scene.Keys {
	return scene.Keys{
		Up:      inpututil.IsKeyJustPressed(ebiten.KeyArrowUp),
		Down:    inpututil.IsKeyJustPressed(ebiten.KeyArrowDown),
		Left:    inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft),
		Right:   inpututil.IsKeyJustPressed(ebiten.KeyArrowRight),
		Confirm: inpututil.IsKeyJustPressed(ebiten.KeySpace),
		Esc:     inpututil.IsKeyJustPressed(ebiten.KeyEscape),
	}
}
