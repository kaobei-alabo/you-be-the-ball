package scene

import "testing"

func TestMenuMoveWraps(t *testing.T) {
	tests := []struct {
		name   string
		scene  Scene
		start  int
		keys   Keys
		want   int
		wantCu Cue
	}{
		{"down", SceneTitle, 0, Keys{Down: true}, 1, CueMove},
		{"down wraps", SceneTitle, 2, Keys{Down: true}, 0, CueMove},
		{"up wraps", SceneTitle, 0, Keys{Up: true}, 2, CueMove},
		{"up", SceneResults, 1, Keys{Up: true}, 0, CueMove},
		{"no key", SceneTitle, 1, Keys{}, 1, CueNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := Flow{Scene: tt.scene, Cursor: tt.start}.Update(tt.keys)
			if f.Cursor != tt.want || out.Cue != tt.wantCu || out.Cmd != CmdNone {
				t.Errorf("cursor=%d cue=%v cmd=%v; want cursor=%d cue=%v", f.Cursor, out.Cue, out.Cmd, tt.want, tt.wantCu)
			}
		})
	}
}

func TestTransitions(t *testing.T) {
	tests := []struct {
		name      string
		from      Flow
		keys      Keys
		wantScene Scene
		wantCmd   Cmd
		wantCue   Cue
	}{
		{"title start", Flow{SceneTitle, 0}, Keys{Confirm: true}, ScenePlay, CmdNewMatch, CueOK},
		{"title settings", Flow{SceneTitle, 1}, Keys{Confirm: true}, SceneSettings, CmdNone, CueOK},
		{"title quit", Flow{SceneTitle, 2}, Keys{Confirm: true}, SceneTitle, CmdQuit, CueOK},
		{"settings back space", Flow{SceneSettings, 0}, Keys{Confirm: true}, SceneTitle, CmdNone, CueBack},
		{"settings back esc", Flow{SceneSettings, 2}, Keys{Esc: true}, SceneTitle, CmdNone, CueBack},
		{"title esc ignored", Flow{SceneTitle, 0}, Keys{Esc: true}, SceneTitle, CmdNone, CueNone},
		{"play esc pauses", Flow{ScenePlay, 0}, Keys{Esc: true}, ScenePause, CmdNone, CuePause},
		{"play confirm ignored", Flow{ScenePlay, 0}, Keys{Confirm: true}, ScenePlay, CmdNone, CueNone},
		{"pause resume", Flow{ScenePause, 0}, Keys{Confirm: true}, ScenePlay, CmdNone, CueOK},
		{"pause esc resumes", Flow{ScenePause, 1}, Keys{Esc: true}, ScenePlay, CmdNone, CuePause},
		{"pause to title", Flow{ScenePause, 1}, Keys{Confirm: true}, SceneTitle, CmdNone, CueBack},
		{"results again", Flow{SceneResults, 0}, Keys{Confirm: true}, ScenePlay, CmdNewMatch, CueOK},
		{"results to title", Flow{SceneResults, 1}, Keys{Confirm: true}, SceneTitle, CmdNone, CueBack},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := tt.from.Update(tt.keys)
			if f.Scene != tt.wantScene || out.Cmd != tt.wantCmd || out.Cue != tt.wantCue {
				t.Errorf("scene=%v cmd=%v cue=%v; want %v %v %v", f.Scene, out.Cmd, out.Cue, tt.wantScene, tt.wantCmd, tt.wantCue)
			}
			if f.Scene != tt.from.Scene && f.Scene != SceneTitle && f.Cursor != 0 {
				t.Errorf("cursor not reset on scene change: %d", f.Cursor)
			}
		})
	}
}

func TestMatchOver(t *testing.T) {
	if got := (Flow{Scene: ScenePlay}).MatchOver(); got.Scene != SceneResults || got.Cursor != 0 {
		t.Errorf("play -> %+v", got)
	}
	if got := (Flow{Scene: ScenePause, Cursor: 1}).MatchOver(); got.Scene != ScenePause {
		t.Errorf("pause must not end: %+v", got)
	}
}

func TestOnlyPlayRunsSim(t *testing.T) {
	if !(Flow{Scene: ScenePlay}).Running() || (Flow{Scene: ScenePause}).Running() {
		t.Error("only ScenePlay steps the sim")
	}
}

func TestMenuItems(t *testing.T) {
	if MenuLen(SceneTitle) != 3 {
		t.Errorf("title menu has %d items, want 3 (start/settings/quit)", MenuLen(SceneTitle))
	}
	if MenuLen(SceneSettings) != 0 {
		t.Error("settings is a page, not a menu")
	}
}

func TestReturnFromSettingsSelectsSettings(t *testing.T) {
	f, _ := Flow{SceneSettings, 1}.Update(Keys{Esc: true})
	if f.Scene != SceneTitle || f.Cursor != 1 {
		t.Errorf("got %+v, want title with cursor on settings", f)
	}
}

func TestSettingsPaging(t *testing.T) {
	last := SettingsPageCount() - 1
	tests := []struct {
		name    string
		start   int
		keys    Keys
		want    int
		wantCue Cue
	}{
		{"down", 0, Keys{Down: true}, 1, CueMove},
		{"up", 2, Keys{Up: true}, 1, CueMove},
		{"up at first stays", 0, Keys{Up: true}, 0, CueNone},
		{"down at last stays", last, Keys{Down: true}, last, CueNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := Flow{SceneSettings, tt.start}.Update(tt.keys)
			if f.Scene != SceneSettings || f.Cursor != tt.want || out.Cue != tt.wantCue {
				t.Errorf("got %+v cue=%v; want page %d cue=%v", f, out.Cue, tt.want, tt.wantCue)
			}
		})
	}
	if SettingsPageCount() < 2 {
		t.Error("settings should span several pages")
	}
}
