package realtime

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

// race is a tiny real-time game: each seat has a position; a press of Go
// moves it one step; the computer moves its seats (and away players') every
// frame; the match ends when someone reaches the goal.
type keys struct{ Go bool }

type race struct{ goal int }

func (race) TPS() int { return 60 }

func (r race) NewMatch(s game.MatchSetup) (game.RealtimeMatch[[]int, keys, string], error) {
	m := &raceMatch{goal: r.goal, pos: make([]int, len(s.Seats)), prev: map[game.SeatID]bool{}, cpu: map[game.SeatID]bool{}}
	for _, seat := range s.Seats {
		m.cpu[seat.ID] = seat.Bot
	}
	return m, nil
}

type raceMatch struct {
	goal    int
	pos     []int
	prev    map[game.SeatID]bool // Go held last frame, for the press edge
	cpu     map[game.SeatID]bool
	aways   []game.SeatID
	backs   []game.SeatID
	presses []game.SeatID
	winner  int
}

func (m *raceMatch) Step(in map[game.SeatID]keys) ([]int, []string) {
	var evs []string
	for i := range m.pos {
		seat := game.SeatID(i)
		k := in[seat]
		if m.cpu[seat] {
			m.pos[i]++
			continue
		}
		if k.Go && !m.prev[seat] {
			m.pos[i]++
			m.presses = append(m.presses, seat)
			evs = append(evs, "step")
		}
		m.prev[seat] = k.Go
	}
	for i, p := range m.pos {
		if p >= m.goal && m.winner == 0 {
			m.winner = i + 1
		}
	}
	return slices.Clone(m.pos), evs
}

func (m *raceMatch) Away(s game.SeatID) { m.aways = append(m.aways, s); m.cpu[s] = true }
func (m *raceMatch) Back(s game.SeatID) { m.backs = append(m.backs, s); m.cpu[s] = false }
func (m *raceMatch) Over() (bool, []byte) {
	return m.winner != 0, []byte{byte(m.winner)}
}

var setup = game.MatchSetup{Game: "race", Seats: []game.Seat{
	{ID: 0, Peer: "mia", Name: "Mia"},
	{ID: 1, Peer: "ziv", Name: "Ziv"},
	{ID: 2, Bot: true},
}}

var quick = Options{Version: "race/1", Timeout: 400 * time.Millisecond, Heartbeat: 50 * time.Millisecond}

func startHost(t *testing.T, goal int) (*Host[[]int, keys, string], *raceMatch) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var m *raceMatch
	g := gameFunc(func(s game.MatchSetup) (game.RealtimeMatch[[]int, keys, string], error) {
		mm, err := race{goal: goal}.NewMatch(s)
		m = mm.(*raceMatch)
		return mm, err
	})
	h, err := NewHost(ln, game.RealtimeGame[[]int, keys, string](g), setup, quick)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h, m
}

type gameFunc func(game.MatchSetup) (game.RealtimeMatch[[]int, keys, string], error)

func (gameFunc) TPS() int { return 60 }
func (f gameFunc) NewMatch(s game.MatchSetup) (game.RealtimeMatch[[]int, keys, string], error) {
	return f(s)
}

func join(t *testing.T, h *Host[[]int, keys, string], peer string) (*Guest[[]int, keys, string], error) {
	t.Helper()
	c, err := net.Dial("tcp", h.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	ch := make(chan error, 1)
	var g *Guest[[]int, keys, string]
	go func() {
		var err error
		g, err = Join[[]int, keys, string](context.Background(), c, setup, peer, quick)
		ch <- err
	}()
	// the host takes joins in Frame, as its game loop would
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); {
		h.Frame(keys{})
		select {
		case err := <-ch:
			if err == nil {
				t.Cleanup(func() { _ = g.Close() })
			}
			return g, err
		default:
			time.Sleep(5 * time.Millisecond)
		}
	}
	t.Fatal("join timed out")
	return nil, nil
}

// frames runs the host and the guest together for n frames.
func frames(h *Host[[]int, keys, string], g *Guest[[]int, keys, string], n int) (shown []int) {
	for range n {
		h.Frame(keys{})
		if s, _, ok, _, _, _ := g.Frame(keys{}); ok {
			shown = s
		}
		time.Sleep(2 * time.Millisecond)
	}
	return shown
}

func TestPlayersWhoHaveNotJoinedAreAwayUntilTheyDo(t *testing.T) {
	h, m := startHost(t, 1000)
	if !slices.Equal(m.aways, []game.SeatID{1}) {
		t.Fatal("away at the start:", m.aways)
	}
	if _, err := join(t, h, "ziv"); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(2 * time.Second); len(m.backs) == 0 && time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		h.Frame(keys{})
	}
	if !slices.Equal(m.backs, []game.SeatID{1}) {
		t.Fatal("back after joining:", m.backs)
	}
}

func TestAGuestsTapBetweenTwoFramesReachesTheGame(t *testing.T) {
	h, m := startHost(t, 1000)
	g, err := join(t, h, "ziv")
	if err != nil {
		t.Fatal(err)
	}
	frames(h, g, 10)
	g.Frame(keys{Go: true}) // pressed and released before the host's next frame
	g.Frame(keys{})
	time.Sleep(100 * time.Millisecond)
	frames(h, g, 5)
	if !slices.Contains(m.presses, 1) {
		t.Fatal("the guest's tap was lost; presses:", m.presses)
	}
}

func TestTheGuestSeesThePictureAndEveryEvent(t *testing.T) {
	h, _ := startHost(t, 1000)
	g, err := join(t, h, "ziv")
	if err != nil {
		t.Fatal(err)
	}
	frames(h, g, 5)
	h.Frame(keys{Go: true}) // the host's own seat steps once
	var evs []string
	var shown []int
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end) && len(evs) == 0; time.Sleep(5 * time.Millisecond) {
		h.Frame(keys{})
		s, e, ok, _, _, _ := g.Frame(keys{})
		if ok {
			shown, evs = s, append(evs, e...)
		}
	}
	if !slices.Equal(evs, []string{"step"}) || shown[0] != 1 {
		t.Fatalf("events %v, picture %v", evs, shown)
	}
}

func TestALeavingGuestIsAwayAndCanComeBack(t *testing.T) {
	h, m := startHost(t, 1000)
	g, err := join(t, h, "ziv")
	if err != nil {
		t.Fatal(err)
	}
	frames(h, g, 5)
	_ = g.Close()
	for end := time.Now().Add(2 * time.Second); len(m.aways) < 2 && time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		h.Frame(keys{})
	}
	if !slices.Equal(m.aways, []game.SeatID{1, 1}) {
		t.Fatal("aways:", m.aways)
	}
	if _, err := join(t, h, "ziv"); err != nil {
		t.Fatal("rejoin:", err)
	}
	for end := time.Now().Add(2 * time.Second); len(m.backs) < 2 && time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		h.Frame(keys{})
	}
	if len(m.backs) != 2 {
		t.Fatal("backs:", m.backs)
	}
}

func TestOnlySeatedPlayersMayJoin(t *testing.T) {
	h, _ := startHost(t, 1000)
	c, err := net.Dial("tcp", h.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Join[[]int, keys, string](context.Background(), c, setup, "ban", quick); err == nil {
		t.Fatal("a peer without a seat joined")
	}
}

func TestEveryoneSeesTheEndAndTheResult(t *testing.T) {
	h, _ := startHost(t, 30) // the computer's seat gets there first
	g, err := join(t, h, "ziv")
	if err != nil {
		t.Fatal(err)
	}
	var over bool
	var result []byte
	for end := time.Now().Add(2 * time.Second); !over && time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		h.Frame(keys{})
		_, _, _, over, result, _ = g.Frame(keys{})
	}
	if !over || !slices.Equal(result, []byte{3}) {
		t.Fatalf("over %v, result %v; want seat 2 (the computer) to win", over, result)
	}
	if _, _, hostOver, res := h.Frame(keys{}); !hostOver || !slices.Equal(res, []byte{3}) {
		t.Fatal("the host lost the result after the end")
	}
}

func TestAGuestLearnsTheHostLeft(t *testing.T) {
	h, _ := startHost(t, 1000)
	g, err := join(t, h, "ziv")
	if err != nil {
		t.Fatal(err)
	}
	frames(h, g, 5)
	_ = h.Close()
	var gerr error
	for end := time.Now().Add(2 * time.Second); gerr == nil && time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		_, _, _, _, _, gerr = g.Frame(keys{})
	}
	if !errors.Is(gerr, ErrHostLeft) {
		t.Fatal("guest saw", gerr)
	}
}

func TestPace(t *testing.T) {
	for _, c := range []struct{ queued, want int }{{0, 0}, {1, 0}, {2, 1}, {3, 2}, {4, 2}, {5, 4}, {60, 59}} {
		if got := pace(c.queued); got != c.want {
			t.Errorf("pace(%d) = %d, want %d", c.queued, got, c.want)
		}
	}
	for burst := paceBuffer + 1; burst <= paceCatchUp; burst++ {
		q := burst
		for range 30 {
			q++
			q -= pace(q)
		}
		if q > paceBuffer {
			t.Errorf("after a burst of %d, %d still held half a second later", burst, q)
		}
	}
}

// TestTheHostHoldsTheMatchForEveryone: paused, the match stands still and
// every guest is told; resumed, everyone counts down together before play
// goes on.
func TestTheHostHoldsTheMatchForEveryone(t *testing.T) {
	h, m := startHost(t, 1_000_000)
	g, err := join(t, h, "ziv")
	if err != nil {
		t.Fatal(err)
	}
	frames(h, g, 5)
	h.Pause()
	before := slices.Clone(m.pos)
	shown := frames(h, g, 20)
	if !slices.Equal(m.pos, before) {
		t.Fatalf("paused match moved: %v → %v", before, m.pos)
	}
	if !slices.Equal(shown, before) || !g.Hold().Paused || !h.Hold().Paused {
		t.Fatalf("guest shows %v (hold %+v), want %v paused", shown, g.Hold(), before)
	}
	h.Resume()
	if c := h.Hold().Countdown; h.Hold().Paused || c != ResumeSeconds*60 {
		t.Fatalf("resumed: hold %+v, want a %d-frame countdown", h.Hold(), ResumeSeconds*60)
	}
	frames(h, g, ResumeSeconds*60-1)
	if !slices.Equal(m.pos, before) {
		t.Fatal("the match moved during the countdown")
	}
	if g.Hold().Countdown == 0 && g.Hold().Paused {
		t.Fatalf("guest hold %+v during the countdown", g.Hold())
	}
	frames(h, g, 10)
	if slices.Equal(m.pos, before) || h.Hold().Held() {
		t.Fatalf("after the countdown: %v, hold %+v; want play again", m.pos, h.Hold())
	}
	if frames(h, g, 30); g.Hold().Held() {
		t.Fatalf("guest still held: %+v", g.Hold())
	}
}

// TestKeysPressedWhileHeldAreDropped: a guest's presses during a pause do
// not pile up and play out after it.
func TestKeysPressedWhileHeldAreDropped(t *testing.T) {
	h, m := startHost(t, 1_000_000)
	g, err := join(t, h, "ziv")
	if err != nil {
		t.Fatal(err)
	}
	h.Pause()
	for i := range 40 {
		g.Frame(keys{Go: i%2 == 0})
		time.Sleep(time.Millisecond)
		h.Frame(keys{})
	}
	time.Sleep(50 * time.Millisecond)
	h.Frame(keys{}) // drain what is still in flight
	h.Resume()
	presses := len(m.presses)
	for range ResumeSeconds*60 + 20 {
		h.Frame(keys{})
	}
	if got := len(m.presses) - presses; got > 0 {
		t.Errorf("%d presses made during the pause played out after it", got)
	}
}
