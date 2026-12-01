package scene

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/settings"
)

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
		{"down wraps", SceneTitle, 3, Keys{Down: true}, 0, CueMove},
		{"up wraps", SceneTitle, 0, Keys{Up: true}, 3, CueMove},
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
		{"title start", Flow{Scene: SceneTitle, Cursor: 0}, Keys{Confirm: true}, SceneLobby, CmdOpenLobby, CueOK},
		{"title lan opens", Flow{Scene: SceneTitle, Cursor: 1}, Keys{Confirm: true}, SceneLAN, CmdLANOpen, CueOK},
		{"title settings", Flow{Scene: SceneTitle, Cursor: 2}, Keys{Confirm: true}, SceneSettings, CmdNone, CueOK},
		{"title quit", Flow{Scene: SceneTitle, Cursor: 3}, Keys{Confirm: true}, SceneTitle, CmdQuit, CueOK},
		{"settings back item", Flow{Scene: SceneSettings, Cursor: ItemSettingsBack}, Keys{Confirm: true}, SceneTitle, CmdSaveSettings, CueBack},
		{"settings back esc", Flow{Scene: SceneSettings, Cursor: 2}, Keys{Esc: true}, SceneTitle, CmdSaveSettings, CueBack},
		{"settings rules", Flow{Scene: SceneSettings, Cursor: ItemRules}, Keys{Confirm: true}, SceneRules, CmdNone, CueOK},
		{"settings confirm on bar", Flow{Scene: SceneSettings, Cursor: ItemMusic}, Keys{Confirm: true}, SceneSettings, CmdNone, CueNone},
		{"rules back space", Flow{Scene: SceneRules, Cursor: 1}, Keys{Confirm: true}, SceneSettings, CmdNone, CueBack},
		{"rules back esc", Flow{Scene: SceneRules, Cursor: 0}, Keys{Esc: true}, SceneSettings, CmdNone, CueBack},
		{"title esc ignored", Flow{Scene: SceneTitle, Cursor: 0}, Keys{Esc: true}, SceneTitle, CmdNone, CueNone},
		{"play esc pauses", Flow{Scene: ScenePlay, Cursor: 0}, Keys{Esc: true}, ScenePause, CmdNone, CuePause},
		{"play confirm ignored", Flow{Scene: ScenePlay, Cursor: 0}, Keys{Confirm: true}, ScenePlay, CmdNone, CueNone},
		{"pause resume", Flow{Scene: ScenePause, Cursor: 0}, Keys{Confirm: true}, ScenePlay, CmdNone, CueOK},
		{"pause esc resumes", Flow{Scene: ScenePause, Cursor: 1}, Keys{Esc: true}, ScenePlay, CmdNone, CuePause},
		{"pause to title", Flow{Scene: ScenePause, Cursor: 1}, Keys{Confirm: true}, SceneTitle, CmdNone, CueBack},
		{"results again", Flow{Scene: SceneResults, Cursor: 0}, Keys{Confirm: true}, SceneLobby, CmdNone, CueOK},
		{"results to title", Flow{Scene: SceneResults, Cursor: 1}, Keys{Confirm: true}, SceneTitle, CmdNone, CueBack},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := tt.from.Update(tt.keys)
			if f.Scene != tt.wantScene || out.Cmd != tt.wantCmd || out.Cue != tt.wantCue {
				t.Errorf("scene=%v cmd=%v cue=%v; want %v %v %v", f.Scene, out.Cmd, out.Cue, tt.wantScene, tt.wantCmd, tt.wantCue)
			}
			if f.Scene != tt.from.Scene && f.Scene != SceneTitle && f.Scene != SceneSettings && f.Cursor != 0 {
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
	if MenuLen(SceneTitle) != 4 {
		t.Errorf("title menu has %d items, want 4 (start/lan/settings/quit)", MenuLen(SceneTitle))
	}
	if MenuLen(SceneSettings) != 4 {
		t.Errorf("settings menu has %d items, want 4", MenuLen(SceneSettings))
	}
}

func TestReturnFromSettingsSelectsSettings(t *testing.T) {
	f, _ := Flow{Scene: SceneSettings, Cursor: 1}.Update(Keys{Esc: true})
	if f.Scene != SceneTitle || f.Cursor != itemTitleSettings {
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
			f, out := Flow{Scene: SceneRules, Cursor: tt.start}.Update(tt.keys)
			if f.Scene != SceneRules || f.Cursor != tt.want || out.Cue != tt.wantCue {
				t.Errorf("got %+v cue=%v; want page %d cue=%v", f, out.Cue, tt.want, tt.wantCue)
			}
		})
	}
	if SettingsPageCount() < 2 {
		t.Error("settings should span several pages")
	}
}

func TestSettingsMenuNavigation(t *testing.T) {
	tests := []struct {
		name  string
		start int
		keys  Keys
		want  int
	}{
		{"down", ItemMusic, Keys{Down: true}, ItemSFX},
		{"down wraps", ItemSettingsBack, Keys{Down: true}, ItemMusic},
		{"up wraps", ItemMusic, Keys{Up: true}, ItemSettingsBack},
		{"up", ItemRules, Keys{Up: true}, ItemSFX},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := Flow{Scene: SceneSettings, Cursor: tt.start}.Update(tt.keys)
			if f.Cursor != tt.want || out.Cue != CueMove {
				t.Errorf("cursor=%d cue=%v, want %d CueMove", f.Cursor, out.Cue, tt.want)
			}
		})
	}
}

func TestSettingsVolumeAdjust(t *testing.T) {
	tests := []struct {
		name    string
		cursor  int
		vol     settings.Settings
		keys    Keys
		want    settings.Settings
		wantCue Cue
	}{
		{"music up", ItemMusic, settings.Settings{Music: 7, SFX: 8}, Keys{Right: true}, settings.Settings{Music: 8, SFX: 8}, CueVolume},
		{"music down", ItemMusic, settings.Settings{Music: 7, SFX: 8}, Keys{Left: true}, settings.Settings{Music: 6, SFX: 8}, CueVolume},
		{"sfx up", ItemSFX, settings.Settings{Music: 7, SFX: 8}, Keys{Right: true}, settings.Settings{Music: 7, SFX: 9}, CueVolume},
		{"music clamps at max", ItemMusic, settings.Settings{Music: 10, SFX: 8}, Keys{Right: true}, settings.Settings{Music: 10, SFX: 8}, CueNone},
		{"sfx clamps at zero", ItemSFX, settings.Settings{Music: 7, SFX: 0}, Keys{Left: true}, settings.Settings{Music: 7, SFX: 0}, CueNone},
		{"rules row ignores arrows", ItemRules, settings.Settings{Music: 7, SFX: 8}, Keys{Right: true}, settings.Settings{Music: 7, SFX: 8}, CueNone},
		{"back row ignores arrows", ItemSettingsBack, settings.Settings{Music: 7, SFX: 8}, Keys{Left: true}, settings.Settings{Music: 7, SFX: 8}, CueNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out := Flow{Scene: SceneSettings, Cursor: tt.cursor, Vol: tt.vol}.Update(tt.keys)
			if f.Vol != tt.want || out.Cue != tt.wantCue || f.Scene != SceneSettings {
				t.Errorf("vol=%+v cue=%v scene=%v, want %+v %v", f.Vol, out.Cue, f.Scene, tt.want, tt.wantCue)
			}
		})
	}
}

func TestVolumeSurvivesSceneChanges(t *testing.T) {
	vol := settings.Settings{Music: 3, SFX: 4}
	f := NewWith(vol)
	f.Cursor = itemTitleSettings
	f, _ = f.Update(Keys{Confirm: true}) // settings
	f.Cursor = ItemRules
	f, _ = f.Update(Keys{Confirm: true}) // rules
	f, _ = f.Update(Keys{Esc: true})     // settings
	f, _ = f.Update(Keys{Esc: true})     // title
	f.Cursor = itemTitleStart
	f, _ = f.Update(Keys{Confirm: true}) // lobby
	f = f.StartMatch().MatchOver()
	if f.Vol != vol {
		t.Errorf("volume lost: %+v, want %+v", f.Vol, vol)
	}
}

func TestNewWithClamps(t *testing.T) {
	if got := NewWith(settings.Settings{Music: 99, SFX: -2}).Vol; got != (settings.Settings{Music: 10, SFX: 0}) {
		t.Errorf("got %+v", got)
	}
}
