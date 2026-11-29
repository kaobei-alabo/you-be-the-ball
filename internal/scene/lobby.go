package scene

// Lobby focus positions [spec 18.4]: the local player's card, the setting
// rows, then the two buttons. Flow.Cursor holds one of these.
const (
	LobbyCard = iota
	LobbyHeadCount
	LobbyDifficulty
	LobbyBallSpeed
	LobbySlowdown
	LobbyStart
	LobbyBack
	LobbyItems
)

// A guest's lobby focus positions [spec 19.2]: the card, 準備／取消準備 and
// 離開房間. A guest only sees the settings; it cannot change them.
const (
	GuestCard = iota
	GuestReady
	GuestLeave
	GuestItems
)

// lobbyAdjustable reports whether ←→ change the value at focus i.
func lobbyAdjustable(i int) bool { return i >= LobbyCard && i <= LobbySlowdown }

// updateLobby moves the focus (↑↓), asks the owner to change values (←→)
// and handles the buttons. The scene knows nothing of seats or rules: the
// owner applies CmdLobbyAdjust to its lobby.State and picks the cue
// (CueMove, or CueBack when the value is already at its limit).
func (f Flow) updateLobby(k Keys) (Flow, Out) {
	if f.Role == RoleGuest {
		return f.updateGuestLobby(k)
	}
	switch {
	case k.Esc:
		return f.leaveLobby()
	case k.Down:
		f.Cursor = (f.Cursor + 1) % LobbyItems
		return f, Out{Cue: CueMove}
	case k.Up:
		f.Cursor = (f.Cursor + LobbyItems - 1) % LobbyItems
		return f, Out{Cue: CueMove}
	case k.Left && lobbyAdjustable(f.Cursor):
		return f, Out{Cmd: CmdLobbyAdjust, Dir: -1}
	case k.Right && lobbyAdjustable(f.Cursor):
		return f, Out{Cmd: CmdLobbyAdjust, Dir: 1}
	case k.Confirm:
		switch f.Cursor {
		case LobbyStart:
			return f, Out{Cmd: CmdLobbyStart}
		case LobbyBack:
			return f.leaveLobby()
		}
	}
	return f, Out{}
}

// leaveLobby is Esc / 返回: solo goes to the title, a host closes the room.
func (f Flow) leaveLobby() (Flow, Out) {
	if f.Role == RoleHost {
		return f.leaveRoom()
	}
	return f.goToAt(SceneTitle, itemTitleStart), Out{Cue: CueBack}
}

// updateGuestLobby: ←→ on the card cycle the guest's character, 準備
// toggles ready, 離開房間 or Esc leave the room.
func (f Flow) updateGuestLobby(k Keys) (Flow, Out) {
	switch {
	case k.Esc:
		return f.leaveRoom()
	case k.Down:
		f.Cursor = (f.Cursor + 1) % GuestItems
		return f, Out{Cue: CueMove}
	case k.Up:
		f.Cursor = (f.Cursor + GuestItems - 1) % GuestItems
		return f, Out{Cue: CueMove}
	case k.Left && f.Cursor == GuestCard:
		return f, Out{Cmd: CmdLobbyAdjust, Dir: -1}
	case k.Right && f.Cursor == GuestCard:
		return f, Out{Cmd: CmdLobbyAdjust, Dir: 1}
	case k.Confirm && f.Cursor == GuestReady:
		return f, Out{Cmd: CmdLobbyReady, Cue: CueOK}
	case k.Confirm && f.Cursor == GuestLeave:
		return f.leaveRoom()
	}
	return f, Out{}
}
