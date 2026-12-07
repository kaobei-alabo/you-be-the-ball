package party

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/games/counter"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/music"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// pair is a game for two at most, so the host has to pick who plays.
var pairInfo = game.Info{ID: "pair", Name: "兩人遊戲", Version: "1", MinPlayers: 2, MaxPlayers: 2, Mode: game.Turn}

type blankView struct{}

func (blankView) Update(ui.Input) error  { return nil }
func (blankView) Draw(dst *ebiten.Image) {}

// still is a real-time game where nothing happens and that never ends.
var stillInfo = game.Info{ID: "still", Name: "即時遊戲", Version: "1", MinPlayers: 2, MaxPlayers: 4, Mode: game.Realtime}

type (
	still      struct{}
	stillMatch struct{}
	stillView  struct{}
	noInput    struct{}
)

func (still) TPS() int { return 60 }
func (still) NewMatch(game.MatchSetup) (game.RealtimeMatch[int, noInput, int], error) {
	return stillMatch{}, nil
}
func (stillMatch) Step(map[game.SeatID]noInput) (int, []int) { return 0, nil }
func (stillMatch) Away(game.SeatID)                          {}
func (stillMatch) Back(game.SeatID)                          {}
func (stillMatch) Over() (bool, []byte)                      { return false, nil }
func (stillView) Input(ui.Input) noInput                     { return noInput{} }
func (stillView) Update(int, []int)                          {}
func (stillView) Draw(*ebiten.Image)                         {}

// linked is a game with a difficulty that sets its speed, as dodgeball's
// does: the app must adjust the speed when the host picks a difficulty.
var linkedInfo = game.Info{ID: "linked", Name: "連動遊戲", Version: "1", MinPlayers: 1, MaxPlayers: 4, Mode: game.Turn,
	Options: []game.Option{
		{Key: "level", Label: "難度", Choices: []string{"簡單", "困難"}},
		{Key: "speed", Label: "速度", Choices: []string{"慢", "中", "快"}},
	}}

type linked struct{ counter.Game }

func (linked) Adjust(o game.Options, changed string) game.Options {
	if changed == "level" {
		o["speed"] = 2 * o["level"]
	}
	return o
}

func init() {
	ball, err := dodgeball.Game()
	if err != nil {
		panic(err)
	}
	shell.Register(ball)
	shell.Register(shell.Turn(linkedInfo, linked{}, func(shell.Match, shell.TurnPlay) (shell.TurnView, error) {
		return blankView{}, nil
	}))
	shell.Register(shell.Realtime[int, noInput, int](stillInfo, still{}, func(shell.Match) (shell.RealtimeView[int, noInput, int], error) {
		return stillView{}, nil
	}))
	shell.Register(shell.Turn(pairInfo, counter.Game{}, func(shell.Match, shell.TurnPlay) (shell.TurnView, error) {
		return blankView{}, nil
	}))
	shell.Register(shell.Turn(counter.Info, counter.Game{}, func(shell.Match, shell.TurnPlay) (shell.TurnView, error) {
		return blankView{}, nil
	}))
}

// board is a shared clipboard, as two players passing an invite around.
type board struct{ text string }

func (b *board) Copy(s string) error    { b.text = s; return nil }
func (b *board) Paste() (string, error) { return b.text, nil }

func cast(t *testing.T) []characters.Character {
	t.Helper()
	c, err := characters.Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newApp(t *testing.T, clip Clipboard) *App {
	t.Helper()
	a, err := New(Config{Dir: t.TempDir(), App: "test", Listen: "/ip4/127.0.0.1/tcp/0", Cast: cast(t), Clipboard: clip, Hold: 3 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	a.setFullscrn = func() {}
	t.Cleanup(func() { a.Close() })
	return a
}

// typeName gets a new app past its first screen.
func typeName(t *testing.T, a *App, name string) {
	t.Helper()
	if _, ok := a.screen.(*nameScreen); !ok {
		t.Fatalf("first screen %T, want the nickname", a.screen)
	}
	step(t, a, ui.Input{Chars: []rune(name)})
	step(t, a, ui.Press(ui.Confirm))
	if _, ok := a.screen.(*homeScreen); !ok {
		t.Fatalf("after the name: %T", a.screen)
	}
}

func step(t *testing.T, a *App, in ui.Input) {
	t.Helper()
	if err := a.Step(in); err != nil {
		t.Fatal(err)
	}
}

// list is the list the current screen shows.
func list(t *testing.T, a *App) *ui.List {
	t.Helper()
	switch s := a.screen.(type) {
	case *homeScreen:
		return &s.list
	case *nearbyScreen:
		return &s.list
	case *settingsScreen:
		return &s.list
	case *lobbyScreen:
		if s.mode == modeRows {
			s.build(a, a.room.State())
			return &s.list
		}
	}
	t.Fatalf("%T has no list", a.screen)
	return nil
}

// choose moves to the item labelled label and confirms it.
func choose(t *testing.T, a *App, label string) {
	t.Helper()
	if _, ok := a.screen.(*lobbyScreen); ok {
		moveTo(t, a, label)
		step(t, a, ui.Press(ui.Confirm))
		return
	}
	l := list(t, a)
	i := slices.IndexFunc(l.Items, func(it ui.Item) bool { return it.Label == label })
	if i < 0 {
		var have []string
		for _, it := range l.Items {
			have = append(have, it.Label)
		}
		t.Fatalf("no %q in %v", label, have)
	}
	l.Cursor = i
	step(t, a, ui.Press(ui.Confirm))
}

// lobby is a's lobby with its rows as the room now is.
func lobby(t *testing.T, a *App) *lobbyScreen {
	t.Helper()
	l, ok := a.screen.(*lobbyScreen)
	if !ok {
		t.Fatalf("%s is on %T, not the lobby", a.settings.Name, a.screen)
	}
	l.build(a, a.room.State())
	return l
}

// moveTo presses ↓ until the lobby's cursor is on the row labelled label,
// as a player would.
func moveTo(t *testing.T, a *App, label string) {
	t.Helper()
	l := lobby(t, a)
	for range 2*len(l.rows) + 2 {
		if l.list.Cursor < len(l.rows) && l.rows[l.list.Cursor].item.Label == label {
			return
		}
		step(t, a, ui.Press(ui.Down))
		l = lobby(t, a)
	}
	var have []string
	for _, r := range l.rows {
		if !r.item.Disabled {
			have = append(have, r.item.Label)
		}
	}
	t.Fatalf("%s cannot reach %q in %v", a.settings.Name, label, have)
}

// value is what the lobby's row labelled label shows.
func value(t *testing.T, a *App, label string) string {
	t.Helper()
	v, ok := shows(t, a, label)
	if !ok {
		t.Fatalf("no row %q", label)
	}
	return v
}

// shows is what the row labelled label shows, if the lobby has that row
// yet: for waiting on a room that is still catching up.
func shows(t *testing.T, a *App, label string) (string, bool) {
	t.Helper()
	for _, r := range lobby(t, a).rows {
		if r.item.Label == label {
			return r.item.Value, true
		}
	}
	return "", false
}

// chooseGame steps the 遊戲 row with → until the room has info's game.
func chooseGame(t *testing.T, a *App, info game.Info) {
	t.Helper()
	moveTo(t, a, LobbyGame)
	for range len(shell.Games()) + 1 {
		before := a.room.State().Game
		if before == info.ID {
			return
		}
		step(t, a, ui.Press(ui.Right))
		run(t, 2*time.Second, "the next game", func() bool { return a.room.State().Game != before }, a)
	}
	t.Fatalf("%s never came round", info.Name)
}

// setOption steps the option row labelled label with → until it shows
// choice; the room has it a moment later.
func setOption(t *testing.T, a *App, label, choice string) {
	t.Helper()
	moveTo(t, a, label)
	for range 64 {
		if strings.Contains(value(t, a, label), " "+choice+" ") {
			return
		}
		step(t, a, ui.Press(ui.Right))
	}
	t.Fatalf("%s never showed %s", label, choice)
}

// onStage moves the stage's cursor with → to the member called name and
// presses Confirm.
func onStage(t *testing.T, a *App, name string) {
	t.Helper()
	l := lobby(t, a)
	members := a.room.State().Members
	for range len(members) + 1 {
		if l.stage < len(members) && members[l.stage].Name == name {
			step(t, a, ui.Press(ui.Confirm))
			return
		}
		step(t, a, ui.Press(ui.Right))
	}
	t.Fatalf("%s is not on the stage", name)
}

// run steps every app until ok, failing after within.
func run(t *testing.T, within time.Duration, what string, ok func() bool, apps ...*App) {
	t.Helper()
	for end := time.Now().Add(within); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("not within %v: %s", within, what)
		}
		for _, a := range apps {
			step(t, a, ui.Input{})
		}
	}
}

// host opens a room; guests join it with its invite.
func party(t *testing.T, names ...string) []*App {
	t.Helper()
	clip := &board{}
	apps := make([]*App, len(names))
	for i, n := range names {
		apps[i] = newApp(t, clip)
		typeName(t, apps[i], n)
	}
	choose(t, apps[0], HomeCreate)
	if apps[0].room == nil {
		t.Fatal("no room")
	}
	choose(t, apps[0], LobbyInvite)
	for _, g := range apps[1:] {
		choose(t, g, HomeInvite)
		step(t, g, ui.Input{Paste: true})
		step(t, g, ui.Press(ui.Confirm))
		run(t, 5*time.Second, g.settings.Name+" joins", func() bool { return g.room != nil }, apps...)
	}
	run(t, 3*time.Second, "everyone sees everyone", func() bool {
		for _, a := range apps {
			if len(a.room.State().Members) != len(apps) {
				return false
			}
		}
		return true
	}, apps...)
	return apps
}

func TestTheFirstRunAsksANameAndKeepsIt(t *testing.T) {
	dir := t.TempDir()
	a, err := New(Config{Dir: dir, App: "test", Listen: "/ip4/127.0.0.1/tcp/0", Cast: cast(t), Clipboard: &board{}})
	if err != nil {
		t.Fatal(err)
	}
	typeName(t, a, "小明")
	a.Close()
	b, err := New(Config{Dir: dir, App: "test", Listen: "/ip4/127.0.0.1/tcp/0", Cast: cast(t), Clipboard: &board{}})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, ok := b.screen.(*homeScreen); !ok || b.settings.Name != "小明" {
		t.Fatalf("second run: %T, name %q", b.screen, b.settings.Name)
	}
	if a.Me() != b.Me() {
		t.Error("the profile's identity changed")
	}
}

func TestPlayersMeetInARoomByInvite(t *testing.T) {
	apps := party(t, "Host", "Bea")
	s := apps[1].room.State()
	if s.Host != apps[0].Me() {
		t.Error("the creator hosts")
	}
	chars := map[string]bool{}
	for _, m := range s.Members {
		chars[m.Char] = true
	}
	if len(chars) != 2 {
		t.Errorf("characters %v: one each", chars)
	}
}

func TestAMatchStartsForThePlayersAndEndsBackInTheLobby(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host := apps[0]
	chooseGame(t, host, counter.Info)
	run(t, 2*time.Second, "the game is chosen", func() bool { return apps[1].room.State().Game == counter.Info.ID }, apps...)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "both play", func() bool {
		return host.match != nil && host.match.scene != nil && apps[1].match != nil && apps[1].match.scene != nil
	}, apps...)
	// The match is over when it says so; the counter never does, so the
	// host ends it from the lobby's menu… which the match covers. End it
	// as the room would.
	host.room.Do(session.Command{Op: session.OpEnd})
	run(t, 3*time.Second, "both are back in the lobby", func() bool {
		return host.match == nil && apps[1].match == nil
	}, apps...)
	if _, ok := apps[1].screen.(*lobbyScreen); !ok {
		t.Errorf("Bea is on %T", apps[1].screen)
	}
}

func TestOnlyThePickedPlayTheGameOfTwo(t *testing.T) {
	apps := party(t, "Host", "Bea", "Cy", "Dee")
	host := apps[0]
	chooseGame(t, host, pairInfo)
	run(t, 2*time.Second, "the game is chosen", func() bool { return host.room.State().Game == pairInfo.ID }, apps...)
	choose(t, host, LobbyPick)
	// The first two are ticked; untick Bea and tick Dee, on the stage.
	onStage(t, host, "Bea")
	onStage(t, host, "Dee")
	step(t, host, ui.Input{Esc: true})
	run(t, 2*time.Second, "the pick is in", func() bool { return len(host.room.State().Picked) == 2 }, apps...)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "Host and Dee play", func() bool {
		return host.match != nil && host.match.scene != nil && apps[3].match != nil && apps[3].match.scene != nil
	}, apps...)
	for _, i := range []int{1, 2} {
		if apps[i].match != nil {
			t.Errorf("%s plays", apps[i].settings.Name)
		}
	}
	if seats := host.room.State().Match.Setup.Seats; len(seats) != 2 || seats[1].Peer != apps[3].Me() {
		t.Errorf("seats %+v", seats)
	}
}

func TestAKickedPlayerIsSentHome(t *testing.T) {
	apps := party(t, "Host", "Bea")
	choose(t, apps[0], LobbyKick)
	onStage(t, apps[0], "Bea")
	run(t, 3*time.Second, "Bea is home", func() bool {
		_, home := apps[1].screen.(*homeScreen)
		return home && apps[1].room == nil
	}, apps...)
	if apps[1].notice != KickedNotice {
		t.Errorf("Bea is told %q", apps[1].notice)
	}
}

func TestATakenCharacterCannotBePicked(t *testing.T) {
	apps := party(t, "Host", "Bea")
	bea := apps[1]
	hostChar := mine(apps[0].room.State(), apps[0]).Char
	beaChar := mine(bea.room.State(), bea).Char
	choose(t, bea, LobbyChar)
	// The picker is a grid; → walks it.
	pick := func(id string) {
		t.Helper()
		l := bea.screen.(*lobbyScreen)
		for range len(bea.cfg.Cast) + 1 {
			if bea.cfg.Cast[l.char].ID == id {
				step(t, bea, ui.Press(ui.Confirm))
				return
			}
			step(t, bea, ui.Press(ui.Right))
		}
		t.Fatalf("no %s in the picker", id)
	}
	pick(hostChar)
	if l := bea.screen.(*lobbyScreen); l.mode != modeChar {
		t.Fatal("the host's character was taken")
	}
	steady(t, 300*time.Millisecond, apps...)
	if got := mine(apps[0].room.State(), bea).Char; got != beaChar {
		t.Fatalf("Bea has %s, the host's being %s", got, hostChar)
	}
	want := bea.cfg.Cast[len(bea.cfg.Cast)-1]
	pick(want.ID)
	run(t, 2*time.Second, "Bea has "+want.NameZH, func() bool {
		return mine(apps[0].room.State(), bea).Char == want.ID
	}, apps...)
	if bea.settings.Char != want.ID {
		t.Error("the choice is kept for the next room")
	}
}

func TestLeavingTakesTwoPressesOfEsc(t *testing.T) {
	apps := party(t, "Host", "Bea")
	step(t, apps[1], ui.Input{Esc: true})
	if apps[1].room == nil {
		t.Fatal("left on the first ESC")
	}
	step(t, apps[1], ui.Input{Esc: true})
	if apps[1].room != nil {
		t.Fatal("still in the room")
	}
	run(t, 3*time.Second, "the host sees Bea go", func() bool { return len(apps[0].room.State().Members) == 1 }, apps[0])
}

func TestStartingWithTooFewSaysWhy(t *testing.T) {
	apps := party(t, "Host")
	chooseGame(t, apps[0], counter.Info)
	run(t, 2*time.Second, "chosen", func() bool { return apps[0].room.State().Game != "" }, apps...)
	choose(t, apps[0], LobbyStart)
	want := fmt.Sprintf(ErrStartFmt, "人數不符合這款遊戲")
	run(t, 2*time.Second, "the refusal shows", func() bool { return apps[0].notice == want }, apps...)
	if apps[0].room.State().Match != nil {
		t.Error("started anyway")
	}
}

// leaveMatch has a leaves its match from the match menu, confirming if asked.
func leaveMatch(t *testing.T, a *App) {
	t.Helper()
	step(t, a, ui.Input{Esc: true})
	step(t, a, ui.Press(ui.Up)) // wraps to 離開對局
	step(t, a, ui.Press(ui.Confirm))
	if a.match != nil && a.match.scene != nil {
		step(t, a, ui.Press(ui.Confirm)) // the host is asked to confirm
	}
	if a.match != nil && a.match.scene != nil {
		t.Fatalf("%s is still in the match", a.settings.Name)
	}
}

func TestTheLastPlayerToLeaveAMatchEndsIt(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host, bea := apps[0], apps[1]
	chooseGame(t, host, counter.Info)
	run(t, 2*time.Second, "chosen", func() bool { return bea.room.State().Game == counter.Info.ID }, apps...)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "both play", func() bool {
		return host.match != nil && host.match.scene != nil && bea.match != nil && bea.match.scene != nil
	}, apps...)

	leaveMatch(t, host)
	run(t, 3*time.Second, "the host is out of the match, which goes on", func() bool {
		m := bea.room.State().Match
		return m != nil && !m.Plays(host.Me()) && m.Plays(bea.Me())
	}, apps...)
	if bea.match == nil || bea.match.scene == nil {
		t.Fatal("Bea's match ended with the host leaving it")
	}
	if _, ok := host.screen.(*lobbyScreen); !ok {
		t.Fatalf("the host is on %T", host.screen)
	}

	leaveMatch(t, bea)
	run(t, 3*time.Second, "the match is over", func() bool {
		return host.room.State().Match == nil && bea.room.State().Match == nil
	}, apps...)
	for _, a := range apps {
		if plays(a.room.State(), host.Me()) || plays(a.room.State(), bea.Me()) {
			t.Errorf("%s still shows someone playing", a.settings.Name)
		}
	}
}

func TestARealtimeHostLeavingEndsTheMatchForEveryone(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host, bea := apps[0], apps[1]
	chooseGame(t, host, stillInfo)
	run(t, 2*time.Second, "chosen", func() bool { return bea.room.State().Game == stillInfo.ID }, apps...)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "both play", func() bool {
		return host.match != nil && host.match.scene != nil && bea.match != nil && bea.match.scene != nil
	}, apps...)
	leaveMatch(t, host)
	run(t, 3*time.Second, "Bea is back in the lobby too", func() bool {
		return bea.room.State().Match == nil && bea.match == nil
	}, apps...)
}

// steady fails if, for d, any app sees the room change hands or anyone in
// it away: nothing should break while nobody comes or goes.
func steady(t *testing.T, d time.Duration, apps ...*App) {
	t.Helper()
	host := apps[0].room.Host()
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		for _, a := range apps {
			step(t, a, ui.Input{})
			s := a.room.State()
			if a.room.Host() != host || s.Host != host {
				t.Fatalf("%s sees the room change hands", a.settings.Name)
			}
			for _, m := range s.Members {
				if m.Away {
					t.Fatalf("%s sees %s away", a.settings.Name, m.Name)
				}
			}
		}
	}
}

// The host leaving a turn-based match hands it to Bea, who keeps checking
// whether the host runs it again; that check must not cut the room's link,
// which shares the connection.
func TestAHostOutOfATurnMatchKeepsTheRoomSteady(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host, bea := apps[0], apps[1]
	chooseGame(t, host, counter.Info)
	run(t, 2*time.Second, "chosen", func() bool { return bea.room.State().Game == counter.Info.ID }, apps...)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "both play", func() bool {
		return host.match != nil && host.match.scene != nil && bea.match != nil && bea.match.scene != nil
	}, apps...)
	leaveMatch(t, host)
	steady(t, 4*time.Second, apps...)
	leaveMatch(t, bea)
	run(t, 3*time.Second, "the match is over for both", func() bool {
		return host.room.State().Match == nil && bea.room.State().Match == nil
	}, apps...)
	steady(t, 2*time.Second, apps...)
}

// A player who leaves a match while cut off from the room's host (their
// leaving reaches only their own copy of the room) is still shown playing
// once back, so the app tells the room again until it shows them gone.
func TestLeavingAMatchWhileCutOffReachesTheRoomOnceBack(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host, bea := apps[0], apps[1]
	chooseGame(t, host, counter.Info)
	run(t, 2*time.Second, "chosen", func() bool { return bea.room.State().Game == counter.Info.ID }, apps...)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "both play", func() bool {
		return host.match != nil && host.match.scene != nil && bea.match != nil && bea.match.scene != nil
	}, apps...)
	leaveMatch(t, host)
	run(t, 3*time.Second, "the host is out", func() bool { return !host.room.State().Match.Plays(host.Me()) }, apps...)

	bea.node.SetOffline(true)
	leaveMatch(t, bea)
	run(t, 4*time.Second, "Bea's leaving is only on her side", func() bool { return bea.room.Host() == bea.Me() }, apps...)
	bea.node.SetOffline(false)
	run(t, 10*time.Second, "the host's room has the match over", func() bool {
		return host.room.State().Match == nil && bea.room.Host() == host.Me() && bea.room.State().Match == nil
	}, apps...)
}

// TestTheHostSetsTheOptionsAndEveryoneSeesThem: options are the host's to
// change, from the lobby; everyone sees them, the host's app keeps them for
// next time, and the match is started with them [spec Q17].
func TestTheHostSetsTheOptionsAndEveryoneSeesThem(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host, bea := apps[0], apps[1]
	chooseGame(t, host, counter.Info)
	setOption(t, host, "目標", "20")
	run(t, 2*time.Second, "Bea sees a target of 20", func() bool {
		return bea.room.State().Options[counter.OptTarget] == 2
	}, apps...)
	if got := value(t, bea, "目標"); got != "20" {
		t.Errorf("Bea's lobby shows %q, want 20 (no arrows: not hers to change)", got)
	}
	for _, r := range lobby(t, bea).rows {
		if !r.right && !r.item.Disabled {
			t.Errorf("Bea can change %s", r.item.Label)
		}
	}
	if host.settings.Options[counter.Info.ID][counter.OptTarget] != 2 {
		t.Error("the host's app does not keep the target")
	}

	// Away to another game and back: the counter comes back as it was.
	chooseGame(t, host, pairInfo)
	chooseGame(t, host, counter.Info)
	run(t, 2*time.Second, "the target is back", func() bool { return bea.room.State().Options[counter.OptTarget] == 2 }, apps...)

	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "both play", func() bool {
		return host.match != nil && host.match.scene != nil && bea.match != nil && bea.match.scene != nil
	}, apps...)
	if got := host.room.State().Match.Setup.Options[counter.OptTarget]; got != 2 {
		t.Errorf("the match's target is choice %d, want 2", got)
	}
}

// TestQuickPressesAddUp: → pressed three times before the room answers
// moves three steps, not one.
func TestQuickPressesAddUp(t *testing.T) {
	apps := party(t, "Host")
	host := apps[0]
	// No game yet, so the computer seats can be asked for.
	moveTo(t, host, LobbyBots)
	step(t, host, ui.Press(ui.Right))
	step(t, host, ui.Press(ui.Right))
	run(t, 2*time.Second, "two computer seats", func() bool { return host.room.State().Bots == 2 }, host)
	steady(t, 200*time.Millisecond, host)
	if got := host.room.State().Bots; got != 2 {
		t.Errorf("%d computer seats after it settled, want 2", got)
	}

	chooseGame(t, host, counter.Info)
	moveTo(t, host, "目標")
	for range 3 {
		step(t, host, ui.Press(ui.Right))
	}
	run(t, 2*time.Second, "the target is 50", func() bool { return host.room.State().Options[counter.OptTarget] == 3 }, host)
	steady(t, 200*time.Millisecond, host)
	if got := host.room.State().Options[counter.OptTarget]; got != 3 {
		t.Errorf("target choice %d after it settled, want 3", got)
	}

	// The same for the game.
	games := shell.Games()
	i := slices.IndexFunc(games, func(g shell.Game) bool { return g.Info.ID == counter.Info.ID })
	want := games[(i+2)%len(games)].Info
	moveTo(t, host, LobbyGame)
	step(t, host, ui.Press(ui.Right))
	step(t, host, ui.Press(ui.Right))
	run(t, 2*time.Second, "two games on: "+want.Name, func() bool { return host.room.State().Game == want.ID }, host)
}

// TestAnOptionSetsTheOnesItStandsFor: the game's Adjust runs in the host's
// lobby, and everyone gets the result.
func TestAnOptionSetsTheOnesItStandsFor(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host, bea := apps[0], apps[1]
	chooseGame(t, host, linkedInfo)
	setOption(t, host, "難度", "困難")
	run(t, 2*time.Second, "Bea sees 困難 and its speed", func() bool {
		o := bea.room.State().Options
		return o["level"] == 1 && o["speed"] == 2
	}, apps...)
	if got := value(t, host, "速度"); got != "◀ 快 ▶" {
		t.Errorf("the host's lobby shows the speed as %q", got)
	}
}

// TestEveryLobbyViewDraws draws the lobby as the host and a guest, in each
// of its modes, and the members overlay, with a pick and a computer seat
// on the stage.
func TestEveryLobbyViewDraws(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host, bea := apps[0], apps[1]
	dst := ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	draw := func(a *App) {
		t.Helper()
		a.Draw(dst)
		a.tab = true
		a.Draw(dst)
		a.tab = false
	}
	// No game yet: the computer seats asked for stand as shadows.
	moveTo(t, host, LobbyBots)
	step(t, host, ui.Press(ui.Right))
	step(t, host, ui.Press(ui.Right))
	run(t, 2*time.Second, "two computer seats", func() bool { return bea.room.State().Bots == 2 }, apps...)
	draw(host)
	draw(bea)
	chooseGame(t, host, counter.Info)
	draw(host)
	draw(bea)
	for _, label := range []string{LobbyPick, LobbyKick, LobbyChar} {
		choose(t, host, label)
		draw(host)
		step(t, host, ui.Input{Esc: true})
	}
}

// TestTabShowsTheRoomOnlyInAMatch: the lobby's stage already shows
// everyone; in a match, whose screen is the game's, holding Tab does
// [spec Q19].
func TestTabShowsTheRoomOnlyInAMatch(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host := apps[0]
	step(t, host, ui.Input{Tab: true})
	if host.membersShown() {
		t.Error("Tab shows the members in the lobby")
	}
	chooseGame(t, host, counter.Info)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "both play", func() bool {
		return host.match != nil && host.match.scene != nil && apps[1].match != nil && apps[1].match.scene != nil
	}, apps...)
	step(t, host, ui.Input{Tab: true})
	if !host.membersShown() {
		t.Error("holding Tab in a match does not show the members")
	}
	step(t, host, ui.Input{})
	if host.membersShown() {
		t.Error("the members stay after Tab is let go")
	}
}

// TestDodgeballInTheApp plays dodgeball from the room as people would: the
// host picks it and 困難 (its speeds follow), two of the four play with
// one computer seat, each in the character they have in the room, and
// when both have left the match everyone is back in the lobby [spec P6].
func TestDodgeballInTheApp(t *testing.T) {
	apps := party(t, "Host", "Bea", "Cy", "Dee")
	host, bea := apps[0], apps[1]
	ball, ok := shell.Lookup("dodgeball")
	if !ok {
		t.Fatal("dodgeball is not registered")
	}
	chooseGame(t, host, ball.Info)
	setOption(t, host, "難度", "困難")
	run(t, 2*time.Second, "Bea sees 困難 and its speeds", func() bool {
		level, _ := shows(t, bea, "難度")
		speed, _ := shows(t, bea, "球速")
		slow, _ := shows(t, bea, "減速")
		return level == "困難" && speed == "8.0" && slow == "1.0"
	}, apps...)

	choose(t, host, LobbyPick)
	onStage(t, host, "Cy")
	onStage(t, host, "Dee")
	step(t, host, ui.Input{Esc: true})
	moveTo(t, host, LobbyBots)
	step(t, host, ui.Press(ui.Right))
	run(t, 2*time.Second, "two picked and a computer seat", func() bool {
		s := bea.room.State()
		return len(s.Picked) == 2 && s.Bots == 1
	}, apps...)
	if got := value(t, host, LobbyStart); got != fmt.Sprintf(LobbyStartBots, 2, 1) {
		t.Errorf("開始 says %q", got)
	}

	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "Host and Bea play", func() bool {
		return host.match != nil && host.match.scene != nil && bea.match != nil && bea.match.scene != nil
	}, apps...)
	for _, a := range apps[2:] {
		if a.match != nil {
			t.Errorf("%s plays", a.settings.Name)
		}
	}
	s := host.room.State()
	seats := s.Match.Setup.Seats
	if len(seats) != 3 || !seats[2].Bot {
		t.Fatalf("seats %+v: two players and a computer", seats)
	}
	for _, seat := range seats[:2] {
		m, _ := s.Member(seat.Peer)
		if characters.Of(seat) != m.Char {
			t.Errorf("%s plays %s, has %s in the room", m.Name, characters.Of(seat), m.Char)
		}
	}
	if got := s.Match.Setup.Options; got["difficulty"] != 2 {
		t.Errorf("the match's options %v, want 困難", got)
	}
	steady(t, 500*time.Millisecond, apps...) // frames of play, nobody dropping out
	dst := ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	host.Draw(dst)
	bea.Draw(dst)

	leaveMatch(t, bea)
	leaveMatch(t, host)
	run(t, 3*time.Second, "everyone is back in the lobby", func() bool {
		for _, a := range apps {
			if a.match != nil || a.room.State().Match != nil {
				return false
			}
		}
		return true
	}, apps...)
	for _, a := range apps {
		if _, ok := a.screen.(*lobbyScreen); !ok {
			t.Errorf("%s is on %T", a.settings.Name, a.screen)
		}
		for _, m := range a.room.State().Members {
			if plays(a.room.State(), m.Peer) {
				t.Errorf("%s shows %s playing", a.settings.Name, m.Name)
			}
		}
	}
}

// The app plays music.Village on every screen but a match's; in a match
// the game's own plays [spec Q18]. The music is one for the program, so
// these tests run one app, or apps that are all in the same place.
func TestTheRoomHasMusicAndTheMatchItsOwn(t *testing.T) {
	a := newApp(t, nil)
	typeName(t, a, "Solo")
	step(t, a, ui.Input{})
	if got := sound.Song(); got != music.Village {
		t.Errorf("home plays %q, want %q", got, music.Village)
	}
	choose(t, a, HomeCreate)
	step(t, a, ui.Input{})
	if got := sound.Song(); got != music.Village {
		t.Errorf("the room plays %q, want %q", got, music.Village)
	}

	ball, _ := shell.Lookup("dodgeball")
	chooseGame(t, a, ball.Info)
	moveTo(t, a, LobbyBots)
	step(t, a, ui.Press(ui.Right))
	run(t, 2*time.Second, "a computer seat", func() bool { return a.room.State().Bots == 1 }, a)
	choose(t, a, LobbyStart)
	run(t, 5*time.Second, "dodgeball's music in its match", func() bool {
		return a.match != nil && a.match.scene != nil && sound.Song() == music.Forest
	}, a)

	leaveMatch(t, a)
	run(t, 3*time.Second, "the room's music back in the room", func() bool {
		_, inLobby := a.screen.(*lobbyScreen)
		return inLobby && a.match == nil && sound.Song() == music.Village
	}, a)
}

func TestAGameWithoutMusicPlaysInQuiet(t *testing.T) {
	apps := party(t, "Host", "Bea")
	host := apps[0]
	chooseGame(t, host, stillInfo)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, "both play", func() bool {
		for _, a := range apps {
			if a.match == nil || a.match.scene == nil {
				return false
			}
		}
		return true
	}, apps...)
	steady(t, 200*time.Millisecond, apps...)
	if got := sound.Song(); got != "" {
		t.Errorf("a match of a game with no music plays %q", got)
	}
}
