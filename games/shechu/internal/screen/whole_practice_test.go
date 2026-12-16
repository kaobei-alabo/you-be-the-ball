package screen

import (
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/party"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// solidChecked are the rules with the hard rule checked on the host state
// after every Step (sim's CheckSolid), below bot.Wrap, so the computer
// players' moves are checked with the people's. The first violation is
// kept for checkSolids.
type solidChecked struct{ rules.Game }

var (
	solidMu    sync.Mutex
	solidFirst error
	solidSteps int
)

func (g solidChecked) NewMatch(s game.MatchSetup) (game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], error) {
	m, err := g.Game.NewMatch(s)
	if err != nil {
		return nil, err
	}
	return &solidMatch{m}, nil
}

type solidMatch struct {
	game.RealtimeMatch[rules.Picture, rules.Input, rules.Event]
}

func (m *solidMatch) Step(in map[game.SeatID]rules.Input) (rules.Picture, []rules.Event) {
	p, evs := m.RealtimeMatch.Step(in)
	solidMu.Lock()
	defer solidMu.Unlock()
	solidSteps++
	if s := rules.StateOf(m.RealtimeMatch); s != nil && solidFirst == nil {
		solidFirst = s.CheckSolid()
	}
	return p, evs
}

// checkSolids fails t if the host state ever had a body inside a solid, or
// a screen pictured or drew a point inside one.
func checkSolids(t *testing.T) {
	t.Helper()
	solidMu.Lock()
	err, steps := solidFirst, solidSteps
	solidMu.Unlock()
	if err != nil {
		t.Errorf("the host state after %d steps: %v", steps, err)
	}
	if steps == 0 {
		t.Error("the host-state check never ran")
	}
	if _, bad := view.GuardCount(); bad > 0 || view.DrawnCount() > 0 {
		t.Errorf("%d pictured and %d drawn points inside a solid", bad, view.DrawnCount())
	}
}

// TestPracticeInTheApp: the practice mode through the real lobby. A lone
// host opens a room, chooses 社畜亂打, sets 電腦補位 to 5 with →, starts,
// picks 客服 on the pick screen; the five computer seats pick after, each
// a different 社畜, and play: some seconds of the fight in which they walk
// out of the base, with the hard rule checked on the host state and on
// every picture and draw. The screens name them 「電腦 1」 to 「電腦 5」.
func TestPracticeInTheApp(t *testing.T) {
	if os.Getenv("SHECHU_APP") != "1" || os.Getenv("CI") != "" {
		t.Skip("SHECHU_APP=1 runs the real app (mDNS, minutes on software OpenGL); never on CI")
	}
	appMu.Lock()
	appViews = nil
	appMu.Unlock()
	cast, err := characters.Load()
	if err != nil {
		t.Fatal(err)
	}
	host := newPartyApp(t, &appBoard{}, cast)
	apps := []*party.App{host}
	press(t, host, ui.Input{Chars: []rune("阿明")})
	press(t, host, ui.Press(ui.Confirm)) // the name, then home
	press(t, host, ui.Press(ui.Confirm)) // 建立房間
	if host.Room() == nil {
		t.Fatal("建立房間 opened no room")
	}
	chooseShechu(t, host, apps)
	startMatch(t, host, apps, 5, 6)
	want := []string{"阿明", "電腦 1", "電腦 2", "電腦 3", "電腦 4", "電腦 5"}
	if got := seatNames(appView(0).m); !slices.Equal(got, want) {
		t.Errorf("the screen names the seats %q, want %q", got, want)
	}
	practiceFight(t, apps)
	pauseAndResume(t, host)
	checkSolids(t)
	host.Room().Do(session.Command{Op: session.OpEnd})
	until(t, 10*time.Second, "back in the lobby", nil, func() bool { return host.Room().State().Match == nil }, apps...)
	settle(t, apps)
}

// practiceFight picks 客服 with the arrows and Space, then plays until the
// fight has run 6 s, and checks the computer seats picked and walked.
func practiceFight(t *testing.T, apps []*party.App) {
	t.Helper()
	dst := ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	until(t, 20*time.Second, "the picture says Pick", dst, func() bool { return phaseOf(0) == rules.PhasePick }, apps...)
	for range 2 { // 主管, then 客服
		press(t, apps[0], ui.Press(ui.Right))
	}
	press(t, apps[0], ui.Press(ui.Confirm))
	var fightAt uint32
	var first []rules.HeroPic
	until(t, 120*time.Second, "6 s of fight", dst, func() bool {
		p := appView(0).Picture()
		if p.Phase == rules.PhaseFight && fightAt == 0 {
			fightAt, first = p.Tick, slices.Clone(p.Heroes)
		}
		return fightAt > 0 && p.Tick >= fightAt+360
	}, apps...)
	p := appView(0).Picture()
	if len(p.Heroes) != 6 || p.Heroes[0].Char != int8(kit.CharService) {
		t.Fatalf("the picture has %d 社畜, seat 0 on %d (want 6, 客服)", len(p.Heroes), p.Heroes[0].Char)
	}
	seen, walked := map[int8]bool{}, 0
	for i, h := range p.Heroes {
		if h.Char < 0 || seen[h.Char] {
			t.Errorf("seat %d plays %d: no pick, or one already taken", i, h.Char)
		}
		seen[h.Char] = true
		if i > 0 && (h.X != first[i].X || h.Y != first[i].Y) {
			walked++
		}
	}
	if walked < 4 {
		t.Errorf("only %d of the five computer seats moved in 6 s of fight", walked)
	}
	if !appView(0).Ready() {
		t.Error("the view has not drawn the 3D world after the 3-2-1")
	}
	checkSolids(t)
}

// pauseAndResume: alone in the match, the Esc menu stops it (the computer
// seats too: nothing moves while the menu is open), and closing the menu
// counts down and plays on.
func pauseAndResume(t *testing.T, host *party.App) {
	t.Helper()
	apps := []*party.App{host}
	press(t, host, ui.Input{Esc: true})
	settle(t, apps)
	before := appView(0).Picture().Tick
	settle(t, apps) // 0.2 s more with the menu open
	if after := appView(0).Picture().Tick; after != before {
		t.Errorf("the match ran on from tick %d to %d with the menu open", before, after)
	}
	press(t, host, ui.Input{Esc: true})
	until(t, 10*time.Second, "the match plays on after the menu", nil, func() bool {
		return appView(0).Picture().Tick > before+30
	}, apps...)
}
