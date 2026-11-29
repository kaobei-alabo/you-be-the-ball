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
		{"down wraps", SceneTitle, 1, Keys{Down: true}, 0, CueMove},
		{"up wraps", SceneTitle, 0, Keys{Up: true}, 1, CueMove},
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
		{"title quit", Flow{SceneTitle, 1}, Keys{Confirm: true}, SceneTitle, CmdQuit, CueOK},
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
			if f.Scene != tt.from.Scene && f.Cursor != 0 {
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
