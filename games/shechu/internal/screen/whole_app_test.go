package screen

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/party"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The real app with 社畜亂打 in it (architecture M7: "the full game, start to
// result, in the real app"), as far as it can go without a person: two
// party.App in one process on 127.0.0.1, driven only by key presses
// through App.Step, open a room, choose 社畜亂打, start with both players
// and play the match's first seconds through the real lobby code,
// shell.Scene and this package's View. The only shortcut is the invite:
// the host's room hands its invite to the shared clipboard, as the
// 複製邀請碼 row does, because which row a blind ↓ lands on depends on the
// lobby's layout. The room announces itself over mDNS as every party test
// does (party.Config has no switch for it), and two whole apps drawing on
// a software OpenGL take minutes, so the test runs only when asked:
// SHECHU_APP=1, and never on CI.

// appBoard is the clipboard both players share.
type appBoard struct{ text string }

func (b *appBoard) Copy(s string) error    { b.text = s; return nil }
func (b *appBoard) Paste() (string, error) { return b.text, nil }

// appViews are the 社畜亂打 screens the app made, host's and guest's (a
// guest's is made on JoinMatch's goroutine, hence the lock).
var (
	appMu    sync.Mutex
	appViews []*View
)

// appView is the i-th screen the app made, or nil.
func appView(i int) *View {
	appMu.Lock()
	defer appMu.Unlock()
	if i >= len(appViews) {
		return nil
	}
	return appViews[i]
}

func init() {
	res := NewResources()
	shell.Register(shell.Realtime[rules.Picture, rules.Input, rules.Event](rules.Info, rules.New(),
		func(m shell.Match) (shell.RealtimeView[rules.Picture, rules.Input, rules.Event], error) {
			v, err := New(m, res)
			if err == nil {
				appMu.Lock()
				appViews = append(appViews, v)
				appMu.Unlock()
			}
			return v, err
		}))
}

func newPartyApp(t *testing.T, clip party.Clipboard, cast []characters.Character) *party.App {
	t.Helper()
	a, err := party.New(party.Config{Dir: t.TempDir(), App: "test", Listen: "/ip4/127.0.0.1/tcp/0", Cast: cast,
		Clipboard: clip, Hold: 3 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Close() })
	return a
}

// press steps a with one key press, then a frame with nothing held.
func press(t *testing.T, a *party.App, in ui.Input) {
	t.Helper()
	for _, i := range []ui.Input{in, {}} {
		if err := a.Step(i); err != nil {
			t.Fatal(err)
		}
	}
}

// until steps every app (and draws each into dst when it is not nil)
// until ok, failing after within.
func until(t *testing.T, within time.Duration, what string, dst *ebiten.Image, ok func() bool, apps ...*party.App) {
	t.Helper()
	for n, end := 0, time.Now().Add(within); !ok(); n++ {
		if time.Now().After(end) {
			t.Fatalf("not within %v: %s", within, what)
		}
		for _, a := range apps {
			if err := a.Step(ui.Input{}); err != nil {
				t.Fatal(err)
			}
			if dst != nil && n%appDrawEvery == 0 {
				a.Draw(dst)
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// appDrawEvery: until draws one step in this many, enough to load and
// check the 3D world without a Draw per 2 ms loop.
const appDrawEvery = 4

// settle steps every app for a moment, so the room has heard a press.
func settle(t *testing.T, apps []*party.App) {
	t.Helper()
	for range 20 {
		for _, a := range apps {
			if err := a.Step(ui.Input{}); err != nil {
				t.Fatal(err)
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestShechuInTheApp: a room of two opens 社畜亂打 from the lobby, both
// players get its screen, pick with the arrows and Space, and the match
// runs through Pick into the fight on both, with the pictures agreeing and
// nothing pictured or drawn inside a solid.
func TestShechuInTheApp(t *testing.T) {
	if os.Getenv("SHECHU_APP") != "1" || os.Getenv("CI") != "" {
		t.Skip("SHECHU_APP=1 runs the two real apps (mDNS, minutes on software OpenGL); never on CI")
	}
	appMu.Lock()
	appViews = nil
	appMu.Unlock()
	cast, err := characters.Load()
	if err != nil {
		t.Fatal(err)
	}
	clip := &appBoard{}
	host, guest := newPartyApp(t, clip, cast), newPartyApp(t, clip, cast)
	apps := []*party.App{host, guest}
	for i, a := range apps {
		press(t, a, ui.Input{Chars: []rune([]string{"阿明", "小美"}[i])})
		press(t, a, ui.Press(ui.Confirm)) // the name, then home
	}
	press(t, host, ui.Press(ui.Confirm)) // 建立房間, the first item
	if host.Room() == nil {
		t.Fatal("建立房間 opened no room")
	}
	inv, err := host.Room().Invite()
	if err != nil {
		t.Fatal(err)
	}
	if clip.text, err = inv.Encode(); err != nil {
		t.Fatal(err)
	}
	press(t, guest, ui.Press(ui.Down))
	press(t, guest, ui.Press(ui.Down)) // 貼上邀請碼, the third item
	press(t, guest, ui.Press(ui.Confirm))
	press(t, guest, ui.Input{Paste: true})
	press(t, guest, ui.Press(ui.Confirm))
	until(t, 10*time.Second, "both are in the room", nil, func() bool {
		return guest.Room() != nil && len(host.Room().State().Members) == 2 && len(guest.Room().State().Members) == 2
	}, apps...)

	chooseShechu(t, host, apps)
	startMatch(t, host, apps)
	playIntoTheFight(t, apps)
	// End it as the room's 結束對局 does, so both screens are closed (an
	// open view left behind blanks the 2D draws of later tests).
	host.Room().Do(session.Command{Op: session.OpEnd})
	until(t, 10*time.Second, "both are back in the lobby", nil, func() bool {
		return host.Room().State().Match == nil && guest.Room().State().Match == nil
	}, apps...)
	settle(t, apps)
}

// chooseShechu moves the host's lobby cursor up to the 遊戲 row (from 開始,
// past the disabled rows) and steps it to 社畜亂打.
func chooseShechu(t *testing.T, host *party.App, apps []*party.App) {
	t.Helper()
	for range 8 {
		if host.Room().State().Game == rules.Info.ID {
			return
		}
		bots := host.Room().State().Bots
		press(t, host, ui.Press(ui.Right))
		settle(t, apps)
		s := host.Room().State()
		if s.Game == rules.Info.ID {
			break
		}
		if s.Bots != bots {
			press(t, host, ui.Press(ui.Left)) // that was 電腦補位: put it back
		}
		press(t, host, ui.Press(ui.Up))
	}
	until(t, 3*time.Second, "both see 社畜亂打 chosen", nil, func() bool {
		return host.Room().State().Game == rules.Info.ID && apps[1].Room().State().Game == rules.Info.ID
	}, apps...)
}

// startMatch moves down from 遊戲 past its options, 參加者 and (with no
// computer seats for this game) the disabled 電腦補位, to 開始, and presses it.
func startMatch(t *testing.T, host *party.App, apps []*party.App) {
	t.Helper()
	for range len(rules.Info.Options) + 2 {
		press(t, host, ui.Press(ui.Down))
	}
	press(t, host, ui.Press(ui.Confirm))
	until(t, 10*time.Second, "both get the 社畜亂打 screen", nil, func() bool {
		return host.Room().State().Match != nil && appView(1) != nil
	}, apps...)
	if seats := host.Room().State().Match.Setup.Seats; len(seats) != 2 {
		t.Fatalf("the match has %d seats, want 2", len(seats))
	}
}

// playIntoTheFight presses a 社畜 on each screen, then plays until the
// fight has run 3 s on both views, drawing one step in appDrawEvery.
func playIntoTheFight(t *testing.T, apps []*party.App) {
	t.Helper()
	dst := ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	until(t, 20*time.Second, "both pictures say Pick", dst, func() bool {
		return phaseOf(0) == rules.PhasePick && phaseOf(1) == rules.PhasePick
	}, apps...)
	for i, a := range apps {
		for range 2 + i { // the first → lands on 主管, then 客服 and 業務: neither needs a teammate
			press(t, a, ui.Press(ui.Right))
		}
		press(t, a, ui.Press(ui.Confirm))
	}
	var fightAt uint32
	until(t, 90*time.Second, "3 s of fight on both", dst, func() bool {
		p := appView(0).Picture()
		if p.Phase == rules.PhaseFight && fightAt == 0 {
			fightAt = p.Tick
		}
		return fightAt > 0 && p.Tick >= fightAt+180 && phaseOf(1) == rules.PhaseFight
	}, apps...)
	for i := range 2 {
		v := appView(i)
		p := v.Picture()
		if len(p.Heroes) != 2 {
			t.Fatalf("view %d pictures %d 社畜, want 2", i, len(p.Heroes))
		}
		got := [2]int8{p.Heroes[0].Char, p.Heroes[1].Char}
		if got != [2]int8{int8(kit.CharService), int8(kit.CharSales)} && got != [2]int8{int8(kit.CharSales), int8(kit.CharService)} {
			t.Errorf("view %d: the seats play %v, not the 客服 and 業務 picked with the arrows", i, got)
		}
		if !v.Ready() {
			t.Errorf("view %d has not drawn the 3D world after the 3-2-1", i)
		}
	}
	if _, bad := view.GuardCount(); bad > 0 || view.DrawnCount() > 0 {
		t.Errorf("%d pictured and %d drawn points inside a solid", bad, view.DrawnCount())
	}
}

// phaseOf is the phase of the i-th app view's newest picture.
func phaseOf(i int) rules.Phase {
	v := appView(i)
	if v == nil {
		return rules.PhaseGather
	}
	return v.Picture().Phase
}
