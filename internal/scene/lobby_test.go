package scene

import "testing"

func lobbyFlow(cursor int) Flow { return Flow{Scene: SceneLobby, Cursor: cursor} }

func TestLobbyFocusMoves(t *testing.T) {
	tests := []struct {
		name  string
		start int
		keys  Keys
		want  int
	}{
		{"down from card", LobbyCard, Keys{Down: true}, LobbyHeadCount},
		{"down through rows", LobbyHeadCount, Keys{Down: true}, LobbyDifficulty},
		{"down to buttons", LobbySlowdown, Keys{Down: true}, LobbyStart},
		{"down wraps", LobbyBack, Keys{Down: true}, LobbyCard},
		{"up wraps", LobbyCard, Keys{Up: true}, LobbyBack},
		{"up", LobbyStart, Keys{Up: true}, LobbySlowdown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := lobbyFlow(tt.start).Update(tt.keys)
			if f.Scene != SceneLobby || f.Cursor != tt.want || out.Cue != CueMove || out.Cmd != CmdNone {
				t.Errorf("got %+v %+v, want cursor %d with CueMove", f, out, tt.want)
			}
		})
	}
}

func TestLobbyAdjust(t *testing.T) {
	for _, row := range []int{LobbyCard, LobbyHeadCount, LobbyDifficulty, LobbyBallSpeed, LobbySlowdown} {
		for _, dir := range []int{-1, 1} {
			k := Keys{Left: dir < 0, Right: dir > 0}
			f, out := lobbyFlow(row).Update(k)
			if out.Cmd != CmdLobbyAdjust || out.Dir != dir || f.Cursor != row || out.Cue != CueNone {
				t.Errorf("row %d dir %d: %+v %+v", row, dir, f, out)
			}
		}
	}
	for _, row := range []int{LobbyStart, LobbyBack} {
		if _, out := lobbyFlow(row).Update(Keys{Left: true}); out.Cmd != CmdNone {
			t.Errorf("buttons ignore arrows, row %d gave %+v", row, out)
		}
	}
}

func TestLobbyConfirmAndBack(t *testing.T) {
	tests := []struct {
		name      string
		start     int
		keys      Keys
		wantScene Scene
		wantCmd   Cmd
		wantCue   Cue
	}{
		{"start button", LobbyStart, Keys{Confirm: true}, SceneLobby, CmdLobbyStart, CueNone},
		{"back button", LobbyBack, Keys{Confirm: true}, SceneTitle, CmdNone, CueBack},
		{"esc anywhere", LobbyHeadCount, Keys{Esc: true}, SceneTitle, CmdNone, CueBack},
		{"confirm on row does nothing", LobbyBallSpeed, Keys{Confirm: true}, SceneLobby, CmdNone, CueNone},
		{"confirm on card does nothing", LobbyCard, Keys{Confirm: true}, SceneLobby, CmdNone, CueNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := lobbyFlow(tt.start).Update(tt.keys)
			if f.Scene != tt.wantScene || out.Cmd != tt.wantCmd || out.Cue != tt.wantCue {
				t.Errorf("got %v %+v, want %v %v %v", f.Scene, out, tt.wantScene, tt.wantCmd, tt.wantCue)
			}
		})
	}
}

func TestStartMatchOnlyFromLobby(t *testing.T) {
	if got := lobbyFlow(LobbyStart).StartMatch(); got.Scene != ScenePlay || got.Cursor != 0 {
		t.Errorf("lobby -> %+v", got)
	}
	if got := (Flow{Scene: SceneTitle}).StartMatch(); got.Scene != SceneTitle {
		t.Errorf("title must not start: %+v", got)
	}
}

func TestLobbyIsNotRunning(t *testing.T) {
	if lobbyFlow(0).Running() {
		t.Error("the lobby must not step the sim")
	}
}
