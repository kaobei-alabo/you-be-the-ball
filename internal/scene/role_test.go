package scene

import "testing"

func host(s Scene, cursor int) Flow { return Flow{Scene: s, Cursor: cursor, Role: RoleHost} }

// TestRoleTransitions covers the host's and guest's lobby, pause, play,
// results and guest-menu keys [contract B].
func TestRoleTransitions(t *testing.T) {
	tests := []struct {
		name       string
		from       Flow
		keys       Keys
		wantScene  Scene
		wantCursor int
		wantRole   Role
		want       Out
	}{
		// host lobby: like solo, but leaving closes the room
		{"host lobby start", host(SceneLobby, LobbyStart), Keys{Confirm: true}, SceneLobby, LobbyStart, RoleHost, Out{Cmd: CmdLobbyStart}},
		{"host lobby adjust", host(SceneLobby, LobbyHeadCount), Keys{Right: true}, SceneLobby, LobbyHeadCount, RoleHost, Out{Cmd: CmdLobbyAdjust, Dir: 1}},
		{"host lobby back", host(SceneLobby, LobbyBack), Keys{Confirm: true}, SceneLAN, 0, RoleSolo, Out{Cmd: CmdLANLeave, Cue: CueBack}},
		{"host lobby esc", host(SceneLobby, LobbyCard), Keys{Esc: true}, SceneLAN, 0, RoleSolo, Out{Cmd: CmdLANLeave, Cue: CueBack}},
		// guest lobby: card, ready, leave
		{"guest card down", guest(SceneLobby, GuestCard), Keys{Down: true}, SceneLobby, GuestReady, RoleGuest, Out{Cue: CueMove}},
		{"guest down wraps", guest(SceneLobby, GuestLeave), Keys{Down: true}, SceneLobby, GuestCard, RoleGuest, Out{Cue: CueMove}},
		{"guest up wraps", guest(SceneLobby, GuestCard), Keys{Up: true}, SceneLobby, GuestLeave, RoleGuest, Out{Cue: CueMove}},
		{"guest card left", guest(SceneLobby, GuestCard), Keys{Left: true}, SceneLobby, GuestCard, RoleGuest, Out{Cmd: CmdLobbyAdjust, Dir: -1}},
		{"guest card right", guest(SceneLobby, GuestCard), Keys{Right: true}, SceneLobby, GuestCard, RoleGuest, Out{Cmd: CmdLobbyAdjust, Dir: 1}},
		{"guest ready ignores arrows", guest(SceneLobby, GuestReady), Keys{Right: true}, SceneLobby, GuestReady, RoleGuest, Out{}},
		{"guest ready", guest(SceneLobby, GuestReady), Keys{Confirm: true}, SceneLobby, GuestReady, RoleGuest, Out{Cmd: CmdLobbyReady, Cue: CueOK}},
		{"guest card confirm", guest(SceneLobby, GuestCard), Keys{Confirm: true}, SceneLobby, GuestCard, RoleGuest, Out{}},
		{"guest leave", guest(SceneLobby, GuestLeave), Keys{Confirm: true}, SceneLAN, 0, RoleSolo, Out{Cmd: CmdLANLeave, Cue: CueBack}},
		{"guest lobby esc", guest(SceneLobby, GuestReady), Keys{Esc: true}, SceneLAN, 0, RoleSolo, Out{Cmd: CmdLANLeave, Cue: CueBack}},
		// play
		{"host esc pauses", host(ScenePlay, 0), Keys{Esc: true}, ScenePause, 0, RoleHost, Out{Cue: CuePause}},
		{"guest esc opens menu", guest(ScenePlay, 0), Keys{Esc: true}, SceneGuestMenu, 0, RoleGuest, Out{Cue: CuePause}},
		// pause (host only)
		{"host pause resume", host(ScenePause, itemPauseResume), Keys{Confirm: true}, ScenePlay, 0, RoleHost, Out{Cue: CueOK}},
		{"host pause title", host(ScenePause, itemPauseTitle), Keys{Confirm: true}, SceneTitle, itemTitleLAN, RoleSolo, Out{Cmd: CmdLANLeave, Cue: CueBack}},
		// guest menu
		{"guest menu down", guest(SceneGuestMenu, 0), Keys{Down: true}, SceneGuestMenu, 1, RoleGuest, Out{Cue: CueMove}},
		{"guest menu wraps", guest(SceneGuestMenu, 1), Keys{Down: true}, SceneGuestMenu, 0, RoleGuest, Out{Cue: CueMove}},
		{"guest menu resume", guest(SceneGuestMenu, 0), Keys{Confirm: true}, ScenePlay, 0, RoleGuest, Out{Cue: CueOK}},
		{"guest menu esc", guest(SceneGuestMenu, 1), Keys{Esc: true}, ScenePlay, 0, RoleGuest, Out{Cue: CuePause}},
		{"guest menu leave", guest(SceneGuestMenu, 1), Keys{Confirm: true}, SceneLAN, 0, RoleSolo, Out{Cmd: CmdLANLeave, Cue: CueBack}},
		// results
		{"host again", host(SceneResults, itemResultAgain), Keys{Confirm: true}, SceneLobby, 0, RoleHost, Out{Cue: CueOK}},
		{"host results title", host(SceneResults, itemResultTitle), Keys{Confirm: true}, SceneTitle, itemTitleLAN, RoleSolo, Out{Cmd: CmdLANLeave, Cue: CueBack}},
		{"guest results leave", guest(SceneResults, 0), Keys{Confirm: true}, SceneLAN, 0, RoleSolo, Out{Cmd: CmdLANLeave, Cue: CueBack}},
		{"guest results one item", guest(SceneResults, 0), Keys{Down: true}, SceneResults, 0, RoleGuest, Out{}},
		{"guest results esc ignored", guest(SceneResults, 0), Keys{Esc: true}, SceneResults, 0, RoleGuest, Out{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := tt.from.Update(tt.keys)
			if f.Scene != tt.wantScene || f.Cursor != tt.wantCursor || f.Role != tt.wantRole || out != tt.want {
				t.Errorf("got %v cursor %d role %v %+v; want %v cursor %d role %v %+v",
					f.Scene, f.Cursor, f.Role, out, tt.wantScene, tt.wantCursor, tt.wantRole, tt.want)
			}
		})
	}
}

func TestMenuLenNewScenes(t *testing.T) {
	if MenuLen(SceneGuestMenu) != 2 {
		t.Errorf("guest menu has %d items, want 2", MenuLen(SceneGuestMenu))
	}
	if n := (Flow{Scene: SceneResults, Role: RoleGuest}).ResultItems(); n != 1 {
		t.Errorf("guest results have %d items, want 1", n)
	}
	if n := (Flow{Scene: SceneResults, Role: RoleHost}).ResultItems(); n != 2 {
		t.Errorf("host results have %d items, want 2", n)
	}
}
