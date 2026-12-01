package scene

import "testing"

func lanFlow(rooms, cursor int) Flow { return Flow{Scene: SceneLAN, Rooms: rooms, Cursor: cursor} }

func TestTitleOpensLAN(t *testing.T) {
	f, out := Flow{Scene: SceneTitle, Cursor: itemTitleLAN}.Update(Keys{Confirm: true})
	if f.Scene != SceneLAN || out.Cmd != CmdLANOpen || out.Cue != CueOK || f.Cursor != 0 {
		t.Errorf("got %+v %+v, want SceneLAN with CmdLANOpen", f, out)
	}
}

func TestLANMenuMoves(t *testing.T) {
	tests := []struct {
		name          string
		rooms, cursor int
		keys          Keys
		want          int
	}{
		{"down from host", 2, 0, Keys{Down: true}, 1},
		{"down to ip", 2, 2, Keys{Down: true}, 3},
		{"down wraps from back", 2, 4, Keys{Down: true}, 0},
		{"up wraps from host", 2, 0, Keys{Up: true}, 4},
		{"no rooms down", 0, 0, Keys{Down: true}, 1},
		{"no rooms wrap", 0, 2, Keys{Down: true}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := lanFlow(tt.rooms, tt.cursor).Update(tt.keys)
			if f.Scene != SceneLAN || f.Cursor != tt.want || out.Cue != CueMove || out.Cmd != CmdNone {
				t.Errorf("got %+v %+v, want cursor %d", f, out, tt.want)
			}
		})
	}
}

func TestLANMenuConfirm(t *testing.T) {
	tests := []struct {
		name          string
		rooms, cursor int
		keys          Keys
		wantScene     Scene
		wantCursor    int
		want          Out
	}{
		{"host", 2, 0, Keys{Confirm: true}, SceneLAN, 0, Out{Cmd: CmdLANHost, Cue: CueOK}},
		{"first room", 2, 1, Keys{Confirm: true}, SceneLAN, 1, Out{Cmd: CmdLANJoin, Cue: CueOK, Index: 0}},
		{"second room", 2, 2, Keys{Confirm: true}, SceneLAN, 2, Out{Cmd: CmdLANJoin, Cue: CueOK, Index: 1}},
		{"ip entry", 2, 3, Keys{Confirm: true}, SceneIPEntry, 0, Out{Cue: CueOK}},
		{"ip entry no rooms", 0, 1, Keys{Confirm: true}, SceneIPEntry, 0, Out{Cue: CueOK}},
		{"back", 2, 4, Keys{Confirm: true}, SceneTitle, itemTitleLAN, Out{Cmd: CmdLANExit, Cue: CueBack}},
		{"esc", 2, 1, Keys{Esc: true}, SceneTitle, itemTitleLAN, Out{Cmd: CmdLANExit, Cue: CueBack}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := lanFlow(tt.rooms, tt.cursor).Update(tt.keys)
			if f.Scene != tt.wantScene || f.Cursor != tt.wantCursor || out != tt.want {
				t.Errorf("got %v cursor %d %+v, want %v cursor %d %+v", f.Scene, f.Cursor, out, tt.wantScene, tt.wantCursor, tt.want)
			}
		})
	}
}

func TestWithRooms(t *testing.T) {
	tests := []struct {
		name          string
		from          Flow
		n             int
		wantRooms     int
		wantCursorPos int
	}{
		{"grow keeps host", lanFlow(1, 0), 3, 3, 0},
		{"grow keeps room row", lanFlow(1, 1), 3, 3, 1},
		{"grow keeps ip entry", lanFlow(1, 2), 3, 3, 4},
		{"grow keeps back", lanFlow(1, 3), 3, 3, 5},
		{"shrink keeps ip entry", lanFlow(3, 4), 1, 1, 2},
		{"shrink keeps back", lanFlow(3, 5), 0, 0, 2},
		{"shrink clamps room row", lanFlow(3, 3), 1, 1, 1},
		{"vanish clamps room row to host", lanFlow(2, 2), 0, 0, 0},
		{"negative is zero", lanFlow(2, 0), -4, 0, 0},
		{"other scene keeps cursor", Flow{Scene: SceneTitle, Cursor: 3, Rooms: 5}, 0, 0, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.from.WithRooms(tt.n)
			if got.Rooms != tt.wantRooms || got.Cursor != tt.wantCursorPos || got.Scene != tt.from.Scene {
				t.Errorf("got %+v, want rooms %d cursor %d", got, tt.wantRooms, tt.wantCursorPos)
			}
		})
	}
}

func TestIPEntryTyping(t *testing.T) {
	long := "1234567890123456789012345"
	tests := []struct {
		name string
		text string
		keys Keys
		want string
	}{
		{"digits and dots", "", Keys{Text: []rune("192.168.0.1")}, "192.168.0.1"},
		{"port colon", "10.0.0.2", Keys{Text: []rune(":42043")}, "10.0.0.2:42043"},
		{"filters letters and space", "", Keys{Text: []rune("a1 b2-3/")}, "123"},
		{"max 21", "", Keys{Text: []rune(long)}, long[:21]},
		{"full ignores more", long[:21], Keys{Text: []rune("9")}, long[:21]},
		{"backspace", "10.0", Keys{Backspace: true}, "10."},
		{"backspace empty", "", Keys{Backspace: true}, ""},
		{"backspace then type", "10.1", Keys{Backspace: true, Text: []rune("2")}, "10.2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := Flow{Scene: SceneIPEntry, Text: tt.text}.Update(tt.keys)
			if f.Scene != SceneIPEntry || f.Text != tt.want || out.Cmd != CmdNone {
				t.Errorf("got %q %+v, want %q", f.Text, out, tt.want)
			}
		})
	}
}

func TestIPEntryConfirmAndBack(t *testing.T) {
	tests := []struct {
		name      string
		from      Flow
		keys      Keys
		wantScene Scene
		wantText  string
		want      Out
	}{
		{"confirm joins", Flow{Scene: SceneIPEntry, Text: "10.0.0.2"}, Keys{Confirm: true}, SceneIPEntry, "10.0.0.2", Out{Cmd: CmdLANJoinIP, Cue: CueOK, Text: "10.0.0.2"}},
		{"confirm empty refuses", Flow{Scene: SceneIPEntry}, Keys{Confirm: true}, SceneIPEntry, "", Out{Cue: CueBack}},
		{"esc back to list", Flow{Scene: SceneIPEntry, Text: "10", Rooms: 2}, Keys{Esc: true}, SceneLAN, "", Out{Cue: CueBack}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := tt.from.Update(tt.keys)
			if f.Scene != tt.wantScene || f.Text != tt.wantText || out != tt.want {
				t.Errorf("got %v %q %+v, want %v %q %+v", f.Scene, f.Text, out, tt.wantScene, tt.wantText, tt.want)
			}
		})
	}
	f, _ := Flow{Scene: SceneIPEntry, Rooms: 2}.Update(Keys{Esc: true})
	if f.Cursor != 3 {
		t.Errorf("esc should land on 輸入 IP (cursor 3), got %d", f.Cursor)
	}
}

func TestConnectingIgnoresInput(t *testing.T) {
	from := Flow{Scene: SceneConnecting}
	for _, k := range []Keys{{Esc: true}, {Confirm: true}, {Down: true}, {Text: []rune("1")}} {
		if f, out := from.Update(k); f.Scene != SceneConnecting || out != (Out{}) {
			t.Errorf("keys %+v gave %+v %+v", k, f, out)
		}
	}
}

func TestNoticeReturnsToLAN(t *testing.T) {
	from := Flow{Scene: SceneNotice, Notice: "房間已滿"}
	for _, k := range []Keys{{Esc: true}, {Confirm: true}} {
		f, out := from.Update(k)
		if f.Scene != SceneLAN || f.Notice != "" || out.Cue != CueBack {
			t.Errorf("keys %+v gave %+v %+v", k, f, out)
		}
	}
	if f, _ := from.Update(Keys{Down: true}); f.Scene != SceneNotice || f.Notice != "房間已滿" {
		t.Errorf("arrows must not dismiss the notice: %+v", f)
	}
}

func TestOwnerTransitions(t *testing.T) {
	base := Flow{Scene: SceneLAN, Cursor: 2, Rooms: 1, Text: "1.2", Notice: "x"}
	tests := []struct {
		name      string
		got       Flow
		wantScene Scene
		wantRole  Role
		wantNote  string
	}{
		{"connecting", base.Connecting(), SceneConnecting, RoleSolo, ""},
		{"host lobby", base.HostLobby(), SceneLobby, RoleHost, ""},
		{"guest lobby", base.GuestLobby(), SceneLobby, RoleGuest, ""},
		{"notice", Flow{Scene: SceneConnecting, Role: RoleGuest}.ShowNotice("房主已離開"), SceneNotice, RoleSolo, "房主已離開"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := tt.got
			if g.Scene != tt.wantScene || g.Role != tt.wantRole || g.Notice != tt.wantNote || g.Text != "" || g.Cursor != 0 {
				t.Errorf("got %+v", g)
			}
		})
	}
	if g := base.GuestLobby(); g.Cursor != GuestCard {
		t.Errorf("guest lobby focus = %d, want the card", g.Cursor)
	}
}

func guest(s Scene, cursor int) Flow { return Flow{Scene: s, Cursor: cursor, Role: RoleGuest} }

func TestFollow(t *testing.T) {
	tests := []struct {
		name       string
		from       Flow
		to         Scene
		wantScene  Scene
		wantCursor int
	}{
		{"lobby to play", guest(SceneLobby, GuestReady), ScenePlay, ScenePlay, 0},
		{"play to results", guest(ScenePlay, 0), SceneResults, SceneResults, 0},
		{"results to lobby", guest(SceneResults, 0), SceneLobby, SceneLobby, GuestCard},
		{"same scene is a no-op", guest(SceneLobby, GuestLeave), SceneLobby, SceneLobby, GuestLeave},
		{"guest menu kept on play", guest(SceneGuestMenu, 1), ScenePlay, SceneGuestMenu, 1},
		{"guest menu left on results", guest(SceneGuestMenu, 1), SceneResults, SceneResults, 0},
		{"other scenes ignored", guest(ScenePlay, 0), SceneTitle, ScenePlay, 0},
		{"pause is not followed", guest(ScenePlay, 0), ScenePause, ScenePlay, 0},
		{"host ignores follow", Flow{Scene: SceneLobby, Role: RoleHost, Cursor: 2}, ScenePlay, SceneLobby, 2},
		{"solo ignores follow", Flow{Scene: SceneLobby}, ScenePlay, SceneLobby, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.from.Follow(tt.to)
			if got.Scene != tt.wantScene || got.Cursor != tt.wantCursor || got.Role != tt.from.Role {
				t.Errorf("got %+v, want %v cursor %d", got, tt.wantScene, tt.wantCursor)
			}
		})
	}
}

func TestRunningRule(t *testing.T) {
	tests := []struct {
		f    Flow
		want bool
	}{
		{Flow{Scene: ScenePlay}, true},
		{Flow{Scene: ScenePlay, Role: RoleHost}, true},
		{Flow{Scene: ScenePlay, Role: RoleGuest}, false},
		{Flow{Scene: SceneGuestMenu, Role: RoleGuest}, false},
		{Flow{Scene: ScenePause, Role: RoleHost}, false},
	}
	for _, tt := range tests {
		if got := tt.f.Running(); got != tt.want {
			t.Errorf("%+v Running = %v, want %v", tt.f, got, tt.want)
		}
	}
}

func TestGoToKeepsRoleAndRooms(t *testing.T) {
	f := Flow{Scene: ScenePlay, Role: RoleHost, Rooms: 3}.MatchOver()
	if f.Role != RoleHost || f.Rooms != 3 {
		t.Errorf("role or rooms lost: %+v", f)
	}
}
