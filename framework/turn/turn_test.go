package turn

import (
	"context"
	"errors"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

// tally is a tiny turn-based game: "add" adds one, anything else is refused.
type tally struct{}

func (tally) Initial() []byte { return []byte("0") }

func (tally) Decide(state []byte, actor string, cmd []byte) ([]byte, error) {
	if string(cmd) != "add" {
		return nil, errors.New("tally: unknown move")
	}
	return cmd, nil
}

func (tally) Apply(state, event []byte) ([]byte, error) {
	n, err := strconv.Atoi(string(state))
	if err != nil {
		return nil, err
	}
	return []byte(strconv.Itoa(n + 1)), nil
}

func setup(players int) room.Setup {
	s := room.Setup{ID: room.Token(), Players: players, Created: time.Now(), Expires: time.Now().Add(time.Hour)}
	for i := range players {
		s.Roster = append(s.Roster, room.Member{Peer: "p" + strconv.Itoa(i+1)})
	}
	return s
}

var quick = Options{Timeout: 400 * time.Millisecond, Heartbeat: 50 * time.Millisecond}

// table starts a host and joins guests to it over loopback.
func table(t *testing.T, guests int) (*Host, []*Guest) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h, err := NewHost(ln, setup(guests+1), tally{}, quick)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	gs := make([]*Guest, guests)
	for i := range gs {
		c, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		if gs[i], err = JoinGuest(context.Background(), c, tally{}, "p"+strconv.Itoa(i+2), quick); err != nil {
			t.Fatal("join:", err)
		}
		t.Cleanup(func() { _ = gs[i].Close() })
	}
	return h, gs
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	end := time.Now().Add(2 * time.Second)
	for time.Now().Before(end) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)
	return c
}

// Both ends are what a match screen plays through.
var (
	_ game.Sync = (*Host)(nil)
	_ game.Sync = (*Guest)(nil)
)

func TestEveryoneSeesEveryStep(t *testing.T) {
	h, gs := table(t, 2)
	if gs[0].Me() != "p2" || gs[1].Me() != "p3" {
		t.Fatalf("seated as %q and %q", gs[0].Me(), gs[1].Me())
	}
	if seq, err := h.Submit(ctx(t), "h-1", []byte("add")); err != nil || seq != 2 {
		t.Fatalf("host move: seq %d, %v", seq, err)
	}
	if seq, err := gs[0].Submit(ctx(t), "g-1", []byte("add")); err != nil || seq != 3 {
		t.Fatalf("guest move: seq %d, %v", seq, err)
	}
	for i, g := range gs {
		waitFor(t, "guest "+strconv.Itoa(i)+" to catch up", func() bool { return string(g.State()) == "2" })
	}
	if string(h.State()) != "2" {
		t.Fatal("host state", string(h.State()))
	}
}

func TestChangesIsSignalled(t *testing.T) {
	h, gs := table(t, 1)
	if _, err := h.Submit(ctx(t), "h-1", []byte("add")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-gs[0].Changes():
	case <-time.After(2 * time.Second):
		t.Fatal("no change signalled to the guest")
	}
}

// TestRetryGetsTheOriginalReceipt: a guest that retries a move (say, after
// its first Submit timed out) gets the step it was played at, and it is
// played once [spec D13].
func TestRetryGetsTheOriginalReceipt(t *testing.T) {
	h, gs := table(t, 1)
	first, err := gs[0].Submit(ctx(t), "g-1", []byte("add"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Submit(ctx(t), "h-1", []byte("add")); err != nil {
		t.Fatal(err)
	}
	again, err := gs[0].Submit(ctx(t), "g-1", []byte("add"))
	if err != nil || again != first {
		t.Fatalf("retry got seq %d, %v; want %d", again, err, first)
	}
	if string(h.State()) != "2" {
		t.Fatal("played twice: state", string(h.State()))
	}
}

func TestARefusedMoveReturnsTheGamesError(t *testing.T) {
	h, gs := table(t, 1)
	_, err := gs[0].Submit(ctx(t), "g-1", []byte("jump"))
	if err == nil || err.Error() != "tally: unknown move" {
		t.Fatalf("got %v, want the game's error", err)
	}
	if string(h.State()) != "0" {
		t.Fatal("a refused move changed the state:", string(h.State()))
	}
}

func TestSubmitWithoutAHostGivesUp(t *testing.T) {
	h, gs := table(t, 1)
	_ = h.Close()
	waitFor(t, "the guest to see the room close", func() bool { return gs[0].Err() != nil })
	if _, err := gs[0].Submit(ctx(t), "g-1", []byte("add")); err == nil {
		t.Fatal("a move was accepted with no host")
	}
}

func TestOnlyARosterPeerWithAFreeSeatIsSeated(t *testing.T) {
	h, _ := table(t, 1) // p2 is seated; the roster is p1 (the host) and p2
	for _, peer := range []string{"p1", "p2", "nobody"} {
		c, err := net.Dial("tcp", h.p.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		cctx, cancel := context.WithTimeout(context.Background(), time.Second)
		if _, err := JoinGuest(cctx, c, tally{}, peer, quick); err == nil {
			t.Errorf("%s was seated", peer)
		}
		cancel()
	}
}

func TestOverAndTheResult(t *testing.T) {
	h, gs := table(t, 1)
	if done, _ := h.Over(); done {
		t.Fatal("over at the start")
	}
	if done, _ := gs[0].Over(); done {
		t.Fatal("over at the start")
	}
}

// finite is tally that ends at 2.
type finite struct{ tally }

func (finite) Finished(state []byte) bool { return string(state) == "2" }

// TestTheMoveThatEndsTheGameIsConfirmed: a game's receipts go when it ends,
// so the guest whose move ended it must still learn it was played.
func TestTheMoveThatEndsTheGameIsConfirmed(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h, err := NewHost(ln, setup(2), finite{}, quick)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	g, err := JoinGuest(ctx(t), c, finite{}, "p2", quick)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	if _, err := h.Submit(ctx(t), "h-1", []byte("add")); err != nil {
		t.Fatal(err)
	}
	if seq, err := g.Submit(ctx(t), "g-1", []byte("add")); err != nil || seq != 3 {
		t.Fatalf("the last move: seq %d, %v", seq, err)
	}
	if done, result := g.Over(); !done || string(result) != "2" {
		t.Fatalf("over %v, result %q", done, result)
	}
}
