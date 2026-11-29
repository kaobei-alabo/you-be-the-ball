// Package scene is the pure scene state machine and menu logic of the game
// [spec 3, 8.3]. It knows nothing about drawing or the simulation.
package scene

import "you-be-the-ball-cpn/internal/ui"

// Scene is which screen is active.
type Scene int

const (
	SceneTitle Scene = iota
	ScenePlay
	ScenePause
	SceneResults
	SceneSettings // rules and controls [spec 15.4]; Cursor is the page index
)

// Keys are the just-pressed keys the flow reacts to.
type Keys struct {
	Up, Down, Confirm, Esc bool
}

// Cue is a UI sound request produced by a transition.
type Cue int

const (
	CueNone Cue = iota
	CueMove
	CueOK
	CueBack
	CuePause
)

// Cmd is a side effect the owner must perform.
type Cmd int

const (
	CmdNone     Cmd = iota
	CmdNewMatch     // build a fresh match with a new seed
	CmdQuit         // close the program
)

// Out is what one Update asks the owner to do.
type Out struct {
	Cmd Cmd
	Cue Cue
}

// Menu cursor positions per scene.
const (
	itemTitleStart    = 0
	itemTitleSettings = 1
	itemTitleQuit     = 2
	itemPauseResume   = 0
	itemPauseTitle    = 1
	itemResultAgain   = 0
	itemResultTitle   = 1
)

// Flow is the current scene plus the menu cursor. It is a value type;
// Update returns a new Flow.
type Flow struct {
	Scene  Scene
	Cursor int
}

// New starts at the title screen.
func New() Flow { return Flow{Scene: SceneTitle} }

// MenuLen is the number of items of the scene's menu (0 when it has none).
func MenuLen(s Scene) int {
	switch s {
	case SceneTitle:
		return 3
	case ScenePause, SceneResults:
		return 2
	default:
		return 0
	}
}

// SettingsPageCount is the number of pages of the settings screen.
func SettingsPageCount() int { return len(ui.SettingsPages) }

// Running reports whether the simulation should be stepped.
func (f Flow) Running() bool { return f.Scene == ScenePlay }

// MatchOver moves Play to Results; other scenes are unchanged.
func (f Flow) MatchOver() Flow {
	if f.Scene != ScenePlay {
		return f
	}
	return Flow{Scene: SceneResults}
}

func (f Flow) goTo(s Scene) Flow { return Flow{Scene: s} }

// Update applies one frame of just-pressed keys.
func (f Flow) Update(k Keys) (Flow, Out) {
	if f.Scene == ScenePlay {
		if k.Esc {
			return f.goTo(ScenePause), Out{Cue: CuePause}
		}
		return f, Out{}
	}
	if f.Scene == ScenePause && k.Esc {
		return f.goTo(ScenePlay), Out{Cue: CuePause}
	}
	if f.Scene == SceneSettings {
		return f.updateSettings(k)
	}
	if n := MenuLen(f.Scene); n > 0 {
		switch {
		case k.Down:
			f.Cursor = (f.Cursor + 1) % n
			return f, Out{Cue: CueMove}
		case k.Up:
			f.Cursor = (f.Cursor + n - 1) % n
			return f, Out{Cue: CueMove}
		}
	}
	if k.Confirm {
		return f.confirm()
	}
	return f, Out{}
}

// updateSettings pages with Up/Down; Space or Esc returns to the title.
func (f Flow) updateSettings(k Keys) (Flow, Out) {
	switch {
	case k.Confirm || k.Esc:
		return Flow{Scene: SceneTitle, Cursor: itemTitleSettings}, Out{Cue: CueBack}
	case k.Down && f.Cursor < SettingsPageCount()-1:
		f.Cursor++
		return f, Out{Cue: CueMove}
	case k.Up && f.Cursor > 0:
		f.Cursor--
		return f, Out{Cue: CueMove}
	}
	return f, Out{}
}

func (f Flow) confirm() (Flow, Out) {
	switch f.Scene {
	case SceneTitle:
		switch f.Cursor {
		case itemTitleQuit:
			return f, Out{Cmd: CmdQuit, Cue: CueOK}
		case itemTitleSettings:
			return f.goTo(SceneSettings), Out{Cue: CueOK}
		}
		return f.goTo(ScenePlay), Out{Cmd: CmdNewMatch, Cue: CueOK}
	case ScenePause:
		if f.Cursor == itemPauseTitle {
			return f.goTo(SceneTitle), Out{Cue: CueBack}
		}
		return f.goTo(ScenePlay), Out{Cue: CueOK}
	case SceneResults:
		if f.Cursor == itemResultTitle {
			return f.goTo(SceneTitle), Out{Cue: CueBack}
		}
		return f.goTo(ScenePlay), Out{Cmd: CmdNewMatch, Cue: CueOK}
	}
	return f, Out{}
}
