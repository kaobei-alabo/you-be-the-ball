package shell

import (
	"context"
	"errors"
	"net"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

func TestMain(m *testing.M) {
	Link.Timeout, Link.Heartbeat = 400*time.Millisecond, 50*time.Millisecond
	m.Run()
}

// ---- the menu ----------------------------------------------------------

type pauser struct{ paused bool }

func (p *pauser) MenuItems() []MenuItem {
	return []MenuItem{{Label: "暫停全場", HostOnly: true, Do: func() { p.paused = true }}}
}

func labels(m *menu) []string { return m.state("").Items }

func TestEscOpensTheMenuWithTheGamesItems(t *testing.T) {
	var m menu
	v := &pauser{}
	m.update(Keys{Esc: true}, true, v, "")
	if !m.open || !slices.Equal(labels(&m), []string{LabelContinue, "暫停全場", LabelLeave}) {
		t.Fatalf("host menu %v", labels(&m))
	}
	m.update(Keys{Esc: true}, true, v, "")
	if m.open {
		t.Fatal("ESC did not close the menu")
	}
	m.update(Keys{Esc: true}, false, v, "")
	if !slices.Equal(labels(&m), []string{LabelContinue, LabelLeave}) {
		t.Fatalf("a guest sees a host-only item: %v", labels(&m))
	}
}

func TestChoosingAGameItemRunsIt(t *testing.T) {
	var m menu
	v := &pauser{}
	m.update(Keys{Esc: true}, true, v, "")
	m.update(Keys{Down: true}, true, v, "")
	m.update(Keys{Confirm: true}, true, v, "")
	if !v.paused || m.open {
		t.Fatalf("paused %v, open %v", v.paused, m.open)
	}
}

func TestLeavingAsksTheHostFirst(t *testing.T) {
	var m menu
	m.update(Keys{Esc: true}, true, nil, WarnHostEndsMatch)
	m.update(Keys{Up: true}, true, nil, WarnHostEndsMatch) // wraps to 離開對局
	if m.update(Keys{Confirm: true}, true, nil, WarnHostEndsMatch) {
		t.Fatal("left without asking")
	}
	if m.state(WarnHostEndsMatch).Confirm != WarnHostEndsMatch {
		t.Fatal("no warning shown")
	}
	m.update(Keys{Esc: true}, true, nil, WarnHostEndsMatch)
	if !m.open || m.confirming {
		t.Fatal("ESC should cancel the question, not the menu")
	}
	m.update(Keys{Confirm: true}, true, nil, WarnHostEndsMatch)
	if !m.update(Keys{Confirm: true}, true, nil, WarnHostEndsMatch) {
		t.Fatal("confirming did not leave")
	}
}

func TestAGuestLeavesAtOnce(t *testing.T) {
	var m menu
	m.update(Keys{Esc: true}, false, nil, "")
	m.update(Keys{Up: true}, false, nil, "")
	if !m.update(Keys{Confirm: true}, false, nil, "") {
		t.Fatal("a guest was asked to confirm")
	}
}

// ---- registering -------------------------------------------------------

func TestRegisterRefusesMistakes(t *testing.T) {
	for name, g := range map[string]Game{
		"invalid info": Turn(game.Info{ID: "x"}, tally{}, nil),
		"not made":     {Info: game.Info{ID: "y", Name: "Y", Version: "1", MinPlayers: 1, MaxPlayers: 2, Mode: game.Turn}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: registered", name)
				}
			}()
			Register(g)
		}()
	}
	regMu.Lock()
	delete(registry, "tally-reg") // from an earlier run with -count
	regMu.Unlock()
	g := Turn(game.Info{ID: "tally-reg", Name: "Tally", Version: "1", MinPlayers: 2, MaxPlayers: 4}, tally{}, nil)
	Register(g)
	if got, ok := Lookup("tally-reg"); !ok || got.Info.Mode != game.Turn {
		t.Fatal("lookup:", got.Info, ok)
	}
	defer func() {
		if recover() == nil {
			t.Error("registered twice")
		}
	}()
	Register(g)
}

// ---- a real-time match, end to end ----------------------------------------

// dash: press Go to move one step; reach 5 to win; the computer never moves.
type dashKeys struct{ Go bool }

type dash struct{}

func (dash) TPS() int { return 60 }
func (dash) NewMatch(s game.MatchSetup) (game.RealtimeMatch[[]int, dashKeys, string], error) {
	return &dashMatch{pos: make([]int, len(s.Seats)), held: map[game.SeatID]bool{}}, nil
}

type dashMatch struct {
	pos  []int
	held map[game.SeatID]bool
	won  int
}

func (m *dashMatch) Step(in map[game.SeatID]dashKeys) ([]int, []string) {
	var evs []string
	for seat, k := range in {
		if k.Go && !m.held[seat] {
			m.pos[seat]++
			evs = append(evs, "step")
			if m.pos[seat] >= 5 && m.won == 0 {
				m.won = int(seat) + 1
			}
		}
		m.held[seat] = k.Go
	}
	return slices.Clone(m.pos), evs
}
func (m *dashMatch) Away(game.SeatID)     {}
func (m *dashMatch) Back(game.SeatID)     {}
func (m *dashMatch) Over() (bool, []byte) { return m.won != 0, []byte(strconv.Itoa(m.won)) }

// dashView presses Go on every other frame while `press` is set.
type dashView struct {
	press  bool
	frame  int
	shown  []int
	events int
}

func (v *dashView) Input() dashKeys {
	v.frame++
	return dashKeys{Go: v.press && v.frame%2 == 0}
}
func (v *dashView) Update(s []int, evs []string) { v.shown, v.events = s, v.events+len(evs) }
func (v *dashView) Draw(*ebiten.Image)           {}

var dashInfo = game.Info{ID: "dash", Name: "Dash", Version: "1", MinPlayers: 2, MaxPlayers: 4}

var twoPlayers = game.MatchSetup{Game: "dash", Seats: []game.Seat{
	{ID: 0, Peer: "mia", Name: "Mia"}, {ID: 1, Peer: "ziv", Name: "Ziv"}, {ID: 2, Bot: true}}}

func pair(t *testing.T, g Game, setup game.MatchSetup) (host, guest *Scene) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host, err = HostMatch(g, ln, setup)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = host.Close() })
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	ch := make(chan error, 1)
	go func() {
		var err error
		guest, err = JoinMatch(context.Background(), g, c, setup, "ziv")
		ch <- err
	}()
	for end := time.Now().Add(2 * time.Second); ; {
		_ = host.Update(Keys{}) // the host takes joins in its frames
		select {
		case err := <-ch:
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = guest.Close() })
			return host, guest
		case <-time.After(5 * time.Millisecond):
		}
		if time.Now().After(end) {
			t.Fatal("join timed out")
		}
	}
}

// run plays frames on both until cond or two seconds pass.
func run(host, guest *Scene, hk, gk func() Keys, cond func() bool) bool {
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		_ = host.Update(hk())
		_ = guest.Update(gk())
		if cond() {
			return true
		}
	}
	return false
}

func none() Keys { return Keys{} }

func TestARealtimeMatchToTheEnd(t *testing.T) {
	var hv, gv *dashView
	g := Realtime(dashInfo, game.RealtimeGame[[]int, dashKeys, string](dash{}), func(m Match) (RealtimeView[[]int, dashKeys, string], error) {
		v := &dashView{press: !m.Host} // only the guest runs
		if m.Host {
			hv = v
		} else {
			gv = v
		}
		return v, nil
	})
	host, guest := pair(t, g, twoPlayers)
	if !run(host, guest, none, none, func() bool { return host.over && guest.over }) {
		t.Fatalf("no end: host %v guest %v, guest sees %v", host.over, guest.over, gv.shown)
	}
	if string(host.result) != "2" || string(guest.result) != "2" {
		t.Fatalf("results %q %q; want seat 1 (the guest) to win", host.result, guest.result)
	}
	if gv.events == 0 || hv.events == 0 {
		t.Fatal("events did not reach the screens")
	}
	_ = guest.Update(Keys{Confirm: true})
	if out, done := guest.Done(); !done || !out.Over || string(out.Result) != "2" {
		t.Fatalf("guest outcome %+v, %v", out, done)
	}
}

func TestInputPausesWhileTheMenuIsOpen(t *testing.T) {
	var gv *dashView
	g := Realtime(dashInfo, game.RealtimeGame[[]int, dashKeys, string](dash{}), func(m Match) (RealtimeView[[]int, dashKeys, string], error) {
		v := &dashView{press: !m.Host}
		if !m.Host {
			gv = v
		}
		return v, nil
	})
	host, guest := pair(t, g, twoPlayers)
	_ = guest.Update(Keys{Esc: true})
	before := gv.frame
	run(host, guest, none, none, func() bool { return false })
	if gv.frame != before {
		t.Fatal("the guest's input was read with the menu open")
	}
	if !guest.MenuOpen() || host.over {
		t.Fatal("the match should go on with the menu open")
	}
}

func TestAGuestSeesTheHostLeave(t *testing.T) {
	g := Realtime(dashInfo, game.RealtimeGame[[]int, dashKeys, string](dash{}), func(Match) (RealtimeView[[]int, dashKeys, string], error) {
		return &dashView{}, nil
	})
	host, guest := pair(t, g, twoPlayers)
	// the host leaves through the menu: ESC, up to 離開對局, confirm twice
	for _, k := range []Keys{{Esc: true}, {Up: true}, {Confirm: true}, {Confirm: true}} {
		_ = host.Update(k)
	}
	if out, done := host.Done(); !done || !out.Left {
		t.Fatalf("host outcome %+v, %v", out, done)
	}
	var out Outcome
	run(host, guest, none, none, func() bool { var done bool; out, done = guest.Done(); return done })
	if !errors.Is(out.Err, ErrHostLeft) {
		t.Fatalf("guest outcome %+v", out)
	}
}

// ---- a turn-based match ----------------------------------------------------

// tally: "add" adds one; it finishes at 3.
type tally struct{}

func (tally) Initial() []byte { return []byte("0") }
func (tally) Decide(_ []byte, _ string, cmd []byte) ([]byte, error) {
	if string(cmd) != "add" {
		return nil, errors.New("tally: unknown move")
	}
	return cmd, nil
}
func (tally) Apply(state, _ []byte) ([]byte, error) {
	n, _ := strconv.Atoi(string(state))
	return []byte(strconv.Itoa(n + 1)), nil
}
func (tally) Finished(state []byte) bool { return string(state) == "3" }

type tallyView struct {
	play    TurnPlay
	toPlay  int
	results []string
}

func (v *tallyView) Update() error {
	if v.toPlay > 0 {
		v.toPlay--
		v.play.Play([]byte("add"))
	}
	for _, r := range v.play.Results() {
		if r.Err != nil {
			v.results = append(v.results, r.Err.Error())
		} else {
			v.results = append(v.results, strconv.Itoa(r.Seq))
		}
	}
	return nil
}
func (v *tallyView) Draw(*ebiten.Image) {}

func TestATurnMatchToTheEnd(t *testing.T) {
	var gv *tallyView
	g := Turn(game.Info{ID: "tally", Name: "Tally", Version: "1", MinPlayers: 2, MaxPlayers: 2}, tally{}, func(m Match, p TurnPlay) (TurnView, error) {
		v := &tallyView{play: p}
		if !m.Host {
			v.toPlay, gv = 3, v
		}
		return v, nil
	})
	setup := game.MatchSetup{Game: "tally", Seats: []game.Seat{{ID: 0, Peer: "mia"}, {ID: 1, Peer: "ziv"}}}
	host, guest := pair(t, g, setup)
	// The last move's result may come a frame after the end: the screen
	// keeps running while the end shows.
	if !run(host, guest, none, none, func() bool { return host.over && guest.over && len(gv.results) == 3 }) {
		t.Fatalf("no end; guest results %v", gv.results)
	}
	if string(guest.result) != "3" || !slices.Equal(gv.results, []string{"2", "3", "4"}) {
		t.Fatalf("result %q, guest's moves %v", guest.result, gv.results)
	}
}
