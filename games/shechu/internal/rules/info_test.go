package rules

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

func TestInfo(t *testing.T) {
	if err := Info.Validate(); err != nil {
		t.Fatal(err)
	}
	if Info.PlayerStep != 2 || Info.Bots || New().TPS() != 60 {
		t.Errorf("Info %+v, TPS %d: want PlayerStep 2, no bots, 60 TPS", Info, New().TPS())
	}
}

func TestOddCountsAreRefused(t *testing.T) {
	for _, n := range []int{1, 3, 5, 7} {
		players := make([]string, n)
		for i := range players {
			players[i] = string(rune('a' + i))
		}
		if _, err := New().NewMatch(gametest.Setup(Info.ID, players, 0)); !errors.Is(err, ErrUneven) {
			t.Errorf("%d players: err %v, want ErrUneven", n, err)
		}
	}
}

// TestPickLabelsAreThePickTimes: each 選角時間 label the lobby shows is the
// time the match then gives (one table, so the two cannot drift).
func TestPickLabelsAreThePickTimes(t *testing.T) {
	var opt *game.Option
	for i := range Info.Options {
		if Info.Options[i].Key == OptPick {
			opt = &Info.Options[i]
		}
	}
	if opt == nil {
		t.Fatal("no 選角時間 option")
	}
	want := []string{"20 秒", "30 秒", "45 秒"}
	if !slices.Equal(opt.Choices, want) {
		t.Errorf("labels %q, want %q", opt.Choices, want)
	}
	for i, label := range opt.Choices {
		var sec int
		if _, err := fmt.Sscanf(label, "%d 秒", &sec); err != nil {
			t.Fatalf("label %q: %v", label, err)
		}
		setup := gametest.Setup(Info.ID, []string{"a", "b"}, 0)
		setup.Options = game.Options{OptPick: i}
		m, err := newMatch(config{}, setup)
		if err != nil {
			t.Fatal(err)
		}
		if got := m.s.Cfg.PickTicks; got != sim.Ticks(kit.Sec(sec)) {
			t.Errorf("choice %d (%s): the match gives %d ticks, want %d", i, label, got, sim.Ticks(kit.Sec(sec)))
		}
	}
}
