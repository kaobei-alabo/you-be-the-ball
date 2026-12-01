package render

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

func TestHeadTagsFallBackToP1(t *testing.T) {
	v := View{State: sim.State{P1: 3}, Me: 5} // Me is ignored without Tags
	tags := v.headTags()
	if len(tags) != 1 || tags[0] != (Tag{Actor: 3, Label: ui.LabelP1}) || v.me() != 3 {
		t.Errorf("solo tags %+v me %d", tags, v.me())
	}
	v.Tags = []Tag{{Actor: 3, Label: "P1"}, {Actor: 5, Label: "P2"}}
	if got := v.headTags(); len(got) != 2 || v.me() != 5 {
		t.Errorf("lan tags %+v me %d", got, v.me())
	}
}

func TestRosterTag(t *testing.T) {
	s := sim.State{P1: 0}
	tags := []Tag{{Actor: 0, Label: "P1"}, {Actor: 2, Label: "P3"}}
	tests := []struct {
		id   sim.ActorID
		tags []Tag
		want string
	}{
		{0, nil, ui.TagP1},
		{2, nil, ui.TagNPC},
		{2, tags, "P3"},
		{1, tags, ui.TagNPC},
	}
	for _, tt := range tests {
		if got := rosterTag(s, tt.tags, tt.id); got != tt.want {
			t.Errorf("rosterTag(%d) = %q, want %q", tt.id, got, tt.want)
		}
	}
}

func TestMyPlayerAndReadyLabel(t *testing.T) {
	if (View{}).myPlayer() != lobby.Host {
		t.Error("MyPlayer 0 means the host")
	}
	st := lobby.State{Slots: []lobby.Slot{{Player: lobby.Host}, {Player: 2, Ready: true}, {Player: 3}}}
	if readyLabel(st, 2) != ui.LobbyUnready || readyLabel(st, 3) != ui.LobbyReady {
		t.Error("ready button should read 取消準備 once ready")
	}
}

func TestLANLines(t *testing.T) {
	if got := lanLines(0); len(got) != 4 || got[1].item != -1 || got[2].item != scene.LANItemIP(0) {
		t.Errorf("empty list rows %+v", got)
	}
	got := lanLines(2)
	if len(got) != 5 || got[2].room != 1 || got[4].item != scene.LANItemBack(2) {
		t.Errorf("two-room rows %+v", got)
	}
}
