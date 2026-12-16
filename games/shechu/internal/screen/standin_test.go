package screen

import (
	"fmt"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// TestStandInNoticesAndMarks: through the wrapper the screens are given,
// a person who drops in the Pick gets a stand-in: every screen says
// 「ziv 斷線，電腦代打」 and marks the seat 「（代打）ziv」 on the pick
// screen; when ziv is back it says 「ziv 回來了」 and the mark goes.
func TestStandInNoticesAndMarks(t *testing.T) {
	v, _ := New(twoSeats(), NewResources())
	defer v.Close()
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, bot.Wrap(rules.New()), twoSeats().Setup)
	step := func(n int) {
		for range n {
			r.Step(map[game.SeatID]rules.Input{0: {}})
			v.Update(r.State, nil)
		}
	}
	step(1)
	if r.State.Phase != rules.PhasePick {
		t.Fatalf("phase %d, want the Pick", r.State.Phase)
	}
	r.Match.Away(1)
	step(3 * rules.New().TPS())
	if want := fmt.Sprintf(hud.StrStandInFmt, "ziv"); v.stand.note != want {
		t.Errorf("notice %q, want %q", v.stand.note, want)
	}
	f := v.frame(v.now())
	if f.Pick == nil || f.Pick.Seats[1].Name != hud.StrStandInMark+"ziv" || f.Pick.Seats[0].Name != "mia" {
		t.Errorf("the pick screen names the seats %+v", f.Pick)
	}
	r.Match.Back(1)
	step(1)
	if want := fmt.Sprintf(hud.StrStandInBackFmt, "ziv"); v.stand.note != want {
		t.Errorf("notice %q, want %q", v.stand.note, want)
	}
	if f := v.frame(v.now()); f.Pick.Seats[1].Name != "ziv" {
		t.Errorf("after Back seat 1 is named %q", f.Pick.Seats[1].Name)
	}
}

// TestTheMarkIsTheWrappersAlone: the stand-in bit is none of the rules'
// own hero flags, so no screen reads it as anything else.
func TestTheMarkIsTheWrappersAlone(t *testing.T) {
	for _, f := range []uint8{rules.HeroAway, rules.HeroDead, rules.HeroFreeCast, rules.HeroRecast, rules.HeroCasting, rules.HeroForced} {
		if f&bot.FlagStandIn != 0 {
			t.Errorf("bot.FlagStandIn %08b is the rules' flag %08b", bot.FlagStandIn, f)
		}
	}
}
