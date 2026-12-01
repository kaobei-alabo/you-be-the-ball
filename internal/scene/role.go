package scene

// Guest menu items (SceneGuestMenu) [spec 19.1 L4].
const (
	itemGuestResume = 0
	itemGuestLeave  = 1
)

// Connecting shows 「連線中…」 while a join is pending.
func (f Flow) Connecting() Flow { return f.goTo(SceneConnecting) }

// HostLobby opens the lobby as the room's host.
func (f Flow) HostLobby() Flow {
	g := f.goToAt(SceneLobby, LobbyCard)
	g.Role = RoleHost
	return g
}

// GuestLobby opens the host's lobby as a guest, focused on the card.
func (f Flow) GuestLobby() Flow {
	g := f.goToAt(SceneLobby, GuestCard)
	g.Role = RoleGuest
	return g
}

// ShowNotice shows msg (e.g. a reject reason) and leaves any room.
func (f Flow) ShowNotice(msg string) Flow {
	g := f.leaveTo(SceneNotice, 0)
	g.Notice = msg
	return g
}

// Follow moves a guest to the host's scene s (lobby, play or results). It
// is a no-op for other roles and scenes, when the flow is already there,
// and for play while the guest menu is open.
func (f Flow) Follow(s Scene) Flow {
	if f.Role != RoleGuest || f.Scene == s {
		return f
	}
	switch s {
	case SceneLobby, SceneResults:
		return f.goTo(s)
	case ScenePlay:
		if f.Scene == SceneGuestMenu {
			return f
		}
		return f.goTo(s)
	}
	return f
}

// ResultItems is the number of buttons on the results screen: a guest
// only has 離開房間.
func (f Flow) ResultItems() int {
	if f.Role == RoleGuest {
		return 1
	}
	return MenuLen(SceneResults)
}

// leaveRoom drops the LAN role and returns to the LAN list.
func (f Flow) leaveRoom() (Flow, Out) {
	return f.leaveTo(SceneLAN, 0), Out{Cmd: CmdLANLeave, Cue: CueBack}
}

func (f Flow) confirmGuestMenu() (Flow, Out) {
	if f.Cursor == itemGuestLeave {
		return f.leaveRoom()
	}
	return f.goToAt(ScenePlay, itemGuestResume), Out{Cue: CueOK}
}

// updateGuestResults: the single 離開房間 button; otherwise the guest waits
// for the host.
func (f Flow) updateGuestResults(k Keys) (Flow, Out) {
	if k.Confirm {
		return f.leaveRoom()
	}
	return f, Out{}
}
