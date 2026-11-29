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

// lobbyAdjustable reports whether ←→ change the value at focus i.
func lobbyAdjustable(i int) bool { return i >= LobbyCard && i <= LobbySlowdown }

// updateLobby moves the focus (↑↓), asks the owner to change values (←→)
// and handles the buttons. The scene knows nothing of seats or rules: the
// owner applies CmdLobbyAdjust to its lobby.State and picks the cue
// (CueMove, or CueBack when the value is already at its limit).
func (f Flow) updateLobby(k Keys) (Flow, Out) {
	switch {
	case k.Esc:
		return f.goToAt(SceneTitle, itemTitleStart), Out{Cue: CueBack}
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
			return f.goToAt(SceneTitle, itemTitleStart), Out{Cue: CueBack}
		}
	}
	return f, Out{}
}
