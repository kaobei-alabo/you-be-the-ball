package realtime

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
)

const proto = "/test/realtime/1"

// p2pMatch serves a race on node host for the players on nodes ps.
func p2pMatch(t *testing.T, host *node.Node, ps ...*node.Node) (*Host[[]int, keys, string], *raceMatch, game.MatchSetup) {
	t.Helper()
	s := game.MatchSetup{Game: "race", Seats: []game.Seat{{ID: 0, Peer: host.ID(), Name: "host"}}}
	for i, p := range ps {
		s.Seats = append(s.Seats, game.Seat{ID: game.SeatID(i + 1), Peer: p.ID(), Name: "guest"})
	}
	var m *raceMatch
	g := gameFunc(func(s game.MatchSetup) (game.RealtimeMatch[[]int, keys, string], error) {
		mm, err := race{goal: 1000}.NewMatch(s)
		m = mm.(*raceMatch)
		return mm, err
	})
	h, err := NewHost(host.Listen(proto), game.RealtimeGame[[]int, keys, string](g), s, quick)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h, m, s
}

func openNodes(t *testing.T, n int) []*node.Node {
	t.Helper()
	ns := make([]*node.Node, n)
	for i := range ns {
		nd, err := node.Open(t.TempDir(), "/ip4/127.0.0.1/tcp/0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { nd.Close() })
		ns[i] = nd
	}
	for _, a := range ns {
		info, err := a.AddrInfo()
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range ns {
			b.Learn(info)
		}
	}
	return ns
}

// joinAs has node from claim peer's seat, running the host meanwhile.
func joinAs(t *testing.T, h *Host[[]int, keys, string], s game.MatchSetup, from, host *node.Node, peer string) *Guest[[]int, keys, string] {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := from.Dial(ctx, host.ID(), proto)
	if err != nil {
		t.Fatal(err)
	}
	type joined struct {
		g   *Guest[[]int, keys, string]
		err error
	}
	ch := make(chan joined, 1)
	go func() {
		g, err := Join[[]int, keys, string](ctx, c, s, peer, quick)
		ch <- joined{g, err}
	}()
	for {
		h.Frame(keys{})
		select {
		case j := <-ch:
			if j.err != nil {
				t.Fatal(j.err)
			}
			t.Cleanup(func() { _ = j.g.Close() })
			return j.g
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// runUntil runs the host and guests until ok or two seconds pass.
func runUntil(h *Host[[]int, keys, string], gs []*Guest[[]int, keys, string], ok func() bool) bool {
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		h.Frame(keys{})
		for _, g := range gs {
			g.Frame(keys{})
		}
		if ok() {
			return true
		}
	}
	return false
}

func TestNobodyTakesAnotherPlayersSeatOverLibp2p(t *testing.T) {
	ns := openNodes(t, 3)
	host, ziv, stranger := ns[0], ns[1], ns[2]
	h, m, s := p2pMatch(t, host, ziv)
	g := joinAs(t, h, s, stranger, host, ziv.ID()) // claims Ziv's seat
	if !runUntil(h, []*Guest[[]int, keys, string]{g}, func() bool { _, _, _, _, _, err := g.Frame(keys{}); return err != nil }) {
		t.Fatal("a stranger kept Ziv's seat")
	}
	if len(m.backs) != 0 {
		t.Fatal("the seat was taken:", m.backs)
	}
	mine := joinAs(t, h, s, ziv, host, ziv.ID())
	if !runUntil(h, []*Guest[[]int, keys, string]{mine}, func() bool { return slices.Equal(m.backs, []game.SeatID{1}) }) {
		t.Fatal("Ziv did not get the seat that is theirs:", m.backs)
	}
}

func TestAPlayerBackOnANewLinkTakesTheirSeatAtOnce(t *testing.T) {
	ns := openNodes(t, 2)
	host, ziv := ns[0], ns[1]
	h, m, s := p2pMatch(t, host, ziv)
	old := joinAs(t, h, s, ziv, host, ziv.ID())
	if !runUntil(h, []*Guest[[]int, keys, string]{old}, func() bool { return len(m.backs) == 1 }) {
		t.Fatal("not seated")
	}
	// The player's program restarted: a new link, before the old one timed out.
	again := joinAs(t, h, s, ziv, host, ziv.ID())
	gs := []*Guest[[]int, keys, string]{old, again}
	if !runUntil(h, gs, func() bool { _, _, _, _, _, err := old.Frame(keys{}); return err != nil }) {
		t.Fatal("the old link was not dropped")
	}
	again.Frame(keys{Go: true})
	again.Frame(keys{})
	if !runUntil(h, gs[1:], func() bool { return slices.Contains(m.presses, 1) }) {
		t.Fatal("the new link does not play the seat")
	}
	if len(m.aways) != 1 || len(m.backs) != 1 {
		t.Errorf("aways %v, backs %v: taking the seat over is neither", m.aways, m.backs)
	}
}
