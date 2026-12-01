// Package scene is the pure scene state machine and menu logic of the game
// [spec 3, 8.3]. It knows nothing about drawing or the simulation.
package scene

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/settings"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

// Scene is which screen is active.
type Scene int

const (
	SceneTitle Scene = iota
	ScenePlay
	ScenePause
	SceneResults
	SceneSettings // volume and rules menu [spec 15.4]; Cursor is the item
	SceneRules    // rules and controls pages; Cursor is the page index
	SceneLobby    // character-select room [spec 18]; Cursor is a Lobby* (or Guest*) focus
	// LAN play [spec 19].
	SceneLAN        // room list; Cursor 0 = host, 1..Rooms = rooms, then IP entry, back
	SceneIPEntry    // typing a host address into Flow.Text
	SceneConnecting // waiting for the host's answer; no input
	SceneNotice     // Flow.Notice (e.g. a reject reason); any key returns to SceneLAN
	SceneGuestMenu  // a guest's Esc overlay during play: 繼續 / 離開房間
)

// Role is who this machine is in a LAN game.
type Role int

const (
	RoleSolo  Role = iota // offline, or not in a room
	RoleHost              // runs the sim and the room
	RoleGuest             // only sends input and draws what the host sends
)

// Keys are the just-pressed keys the flow reacts to.
type Keys struct {
	Up, Down, Left, Right, Confirm, Esc bool
	// Text is the characters typed this frame; only SceneIPEntry reads it.
	Text      []rune
	Backspace bool
}

// Cue is a UI sound request produced by a transition.
type Cue int

const (
	CueNone Cue = iota
	CueMove
	CueOK
	CueBack
	CuePause
	CueVolume // a volume level changed; play an effect at the new level
)

// Cmd is a side effect the owner must perform.
type Cmd int

const (
	CmdNone         Cmd = iota
	CmdQuit             // close the program
	CmdSaveSettings     // persist Flow.Vol
	CmdOpenLobby        // the lobby was opened from the title: rebuild it from the saved choices
	CmdLobbyAdjust      // change the value under the lobby focus by Out.Dir (-1 / +1)
	CmdLobbyStart       // the host pressed 開始遊戲; the owner calls Flow.StartMatch on success
	CmdLANOpen          // the LAN list opened: start browsing for rooms
	CmdLANExit          // the LAN list closed: stop browsing
	CmdLANHost          // 建立房間: listen, then call Flow.HostLobby
	CmdLANJoin          // join room Out.Index (0-based row), then Connecting / GuestLobby
	CmdLANJoinIP        // join the host at Out.Text, then Connecting / GuestLobby
	CmdLANLeave         // close the room (host) or leave it (guest)
	CmdLobbyReady       // a guest pressed 準備／取消準備; the owner toggles it
)

// Out is what one Update asks the owner to do.
type Out struct {
	Cmd   Cmd
	Cue   Cue
	Dir   int    // CmdLobbyAdjust: -1 or +1
	Index int    // CmdLANJoin: the 0-based room row
	Text  string // CmdLANJoinIP: the typed address
}

// Menu cursor positions per scene.
const (
	itemTitleStart    = 0
	itemTitleLAN      = 1 // 區域連線: greyed out, cannot be confirmed
	itemTitleSettings = 2
	itemTitleQuit     = 3
	itemPauseResume   = 0
	itemPauseTitle    = 1
	itemResultAgain   = 0
	itemResultTitle   = 1

	ItemMusic        = 0
	ItemSFX          = 1
	ItemRules        = 2
	ItemSettingsBack = 3
	settingsItems    = 4
)

// Flow is the current scene plus the menu cursor. It is a value type;
// Update returns a new Flow.
type Flow struct {
	Scene  Scene
	Cursor int
	Vol    settings.Settings // volume levels, edited on the settings menu
	Role   Role              // solo, LAN host or LAN guest
	Rooms  int               // rows of the LAN list, set every frame by WithRooms
	Text   string            // the address typed on SceneIPEntry
	Notice string            // the message shown on SceneNotice
}

// New starts at the title screen with the default volumes.
func New() Flow { return NewWith(settings.Default()) }

// NewWith starts at the title screen with the given (clamped) volumes.
func NewWith(s settings.Settings) Flow { return Flow{Scene: SceneTitle, Vol: s.Clamped()} }

// MenuLen is the number of items of the scene's menu (0 when it has none).
func MenuLen(s Scene) int {
	switch s {
	case SceneTitle:
		return 4
	case SceneSettings:
		return settingsItems
	case ScenePause, SceneResults, SceneGuestMenu:
		return 2
	default:
		return 0
	}
}

// SettingsPageCount is the number of pages of the settings screen.
func SettingsPageCount() int { return len(ui.SettingsPages) }

// Running reports whether the simulation should be stepped. A guest never
// steps it: the host sends every state.
func (f Flow) Running() bool { return f.Scene == ScenePlay && f.Role != RoleGuest }

// MatchOver moves Play to Results; other scenes are unchanged.
func (f Flow) MatchOver() Flow {
	if f.Scene != ScenePlay {
		return f
	}
	return f.goTo(SceneResults)
}

// StartMatch moves the lobby to Play once the owner has built the match.
func (f Flow) StartMatch() Flow {
	if f.Scene != SceneLobby {
		return f
	}
	return f.goTo(ScenePlay)
}

func (f Flow) goTo(s Scene) Flow { return f.goToAt(s, 0) }

// goToAt changes scene keeping the role, the room count and the volumes;
// the cursor is set and Text / Notice are cleared.
func (f Flow) goToAt(s Scene, cursor int) Flow {
	return Flow{Scene: s, Cursor: cursor, Vol: f.Vol, Role: f.Role, Rooms: f.Rooms}
}

// leaveTo changes scene as goToAt and drops the LAN role.
func (f Flow) leaveTo(s Scene, cursor int) Flow {
	g := f.goToAt(s, cursor)
	g.Role = RoleSolo
	return g
}

// Update applies one frame of just-pressed keys.
func (f Flow) Update(k Keys) (Flow, Out) {
	if f.Scene == ScenePlay {
		switch {
		case k.Esc && f.Role == RoleGuest:
			return f.goTo(SceneGuestMenu), Out{Cue: CuePause}
		case k.Esc:
			return f.goTo(ScenePause), Out{Cue: CuePause}
		}
		return f, Out{}
	}
	if (f.Scene == ScenePause || f.Scene == SceneGuestMenu) && k.Esc {
		return f.goTo(ScenePlay), Out{Cue: CuePause}
	}
	if next, out, ok := f.updateLAN(k); ok {
		return next, out
	}
	if f.Scene == SceneResults && f.Role == RoleGuest {
		return f.updateGuestResults(k)
	}
	switch f.Scene {
	case SceneSettings:
		return f.updateSettings(k)
	case SceneRules:
		return f.updateRules(k)
	case SceneLobby:
		return f.updateLobby(k)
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

// updateSettings drives the settings menu: Up/Down move, Left/Right change
// a volume, Space confirms, Esc leaves (saving).
func (f Flow) updateSettings(k Keys) (Flow, Out) {
	n := settingsItems
	switch {
	case k.Esc:
		return f.leaveSettings()
	case k.Down:
		f.Cursor = (f.Cursor + 1) % n
		return f, Out{Cue: CueMove}
	case k.Up:
		f.Cursor = (f.Cursor + n - 1) % n
		return f, Out{Cue: CueMove}
	case k.Left:
		return f.adjust(-1)
	case k.Right:
		return f.adjust(1)
	case k.Confirm:
		switch f.Cursor {
		case ItemRules:
			return f.goToAt(SceneRules, 0), Out{Cue: CueOK}
		case ItemSettingsBack:
			return f.leaveSettings()
		}
	}
	return f, Out{}
}

// adjust changes the volume under the cursor by delta, clamped to the bar.
func (f Flow) adjust(delta int) (Flow, Out) {
	var cur *int
	switch f.Cursor {
	case ItemMusic:
		cur = &f.Vol.Music
	case ItemSFX:
		cur = &f.Vol.SFX
	default:
		return f, Out{}
	}
	next := settings.ClampLevel(*cur + delta)
	if next == *cur {
		return f, Out{}
	}
	*cur = next // f is this call's own copy
	return f, Out{Cue: CueVolume}
}

func (f Flow) leaveSettings() (Flow, Out) {
	return f.goToAt(SceneTitle, itemTitleSettings), Out{Cmd: CmdSaveSettings, Cue: CueBack}
}

// updateRules pages with Up/Down; Space or Esc returns to the settings menu.
func (f Flow) updateRules(k Keys) (Flow, Out) {
	switch {
	case k.Confirm || k.Esc:
		return f.goToAt(SceneSettings, ItemRules), Out{Cue: CueBack}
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
		case itemTitleLAN:
			return f.leaveTo(SceneLAN, 0), Out{Cmd: CmdLANOpen, Cue: CueOK}
		case itemTitleSettings:
			return f.goToAt(SceneSettings, ItemMusic), Out{Cue: CueOK}
		}
		return f.goTo(SceneLobby), Out{Cmd: CmdOpenLobby, Cue: CueOK}
	case ScenePause:
		if f.Cursor == itemPauseTitle {
			return f.toTitle()
		}
		return f.goTo(ScenePlay), Out{Cue: CueOK}
	case SceneGuestMenu:
		return f.confirmGuestMenu()
	case SceneResults:
		if f.Cursor == itemResultTitle {
			return f.toTitle()
		}
		return f.goTo(SceneLobby), Out{Cue: CueOK} // seats and rules are kept [spec 18.1]
	}
	return f, Out{}
}

// toTitle is 回標題 from pause or results. A host closes the room and lands
// on 區域連線.
func (f Flow) toTitle() (Flow, Out) {
	if f.Role == RoleHost {
		return f.leaveTo(SceneTitle, itemTitleLAN), Out{Cmd: CmdLANLeave, Cue: CueBack}
	}
	return f.goTo(SceneTitle), Out{Cue: CueBack}
}
