package counter_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/turn"
	"github.com/kaobei-alabo/you-be-the-ball/games/counter"
)

// TestCounterOverTurn plays the counter with the host deciding and sending
// everyone the game [spec P3]: a retried move gets its original receipt.
func TestCounterOverTurn(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := room.Setup{ID: room.Token(), Players: 2, Created: time.Now(), Expires: time.Now().Add(time.Hour),
		Roster: []room.Member{{Peer: "alice"}, {Peer: "bob"}}}
	h, err := turn.NewHost(ln, s, counter.Game{}, turn.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	bob, err := turn.JoinGuest(ctx, c, counter.Game{}, "bob", turn.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer bob.Close()

	first, err := bob.Submit(ctx, "bob-1", []byte("inc"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Submit(ctx, "alice-1", []byte("inc")); err != nil {
		t.Fatal(err)
	}
	if again, err := bob.Submit(ctx, "bob-1", []byte("inc")); err != nil || again != first {
		t.Fatalf("retry: seq %d, %v; want the original %d", again, err, first)
	}
	if string(h.State()) != "2" {
		t.Fatalf("counter = %s, want 2", h.State())
	}
}

// TestATargetEndsTheCount: with a target the match ends when the count
// reaches it [spec Q17]; without one the state is the plain count, as
// before options.
func TestATargetEndsTheCount(t *testing.T) {
	g := counter.Game{}
	none, err := g.Start(game.MatchSetup{})
	if err != nil || string(none) != "0" {
		t.Fatalf("no options start at %q %v, want 0", none, err)
	}
	st, err := g.Start(game.MatchSetup{Options: game.Options{counter.OptTarget: 1}})
	if err != nil || string(st) != "0/10" {
		t.Fatalf("a target of 10 starts at %q %v", st, err)
	}
	for i := 0; i < 10; i++ {
		if g.Finished(st) {
			t.Fatalf("finished at %s", st)
		}
		ev, err := g.Decide(st, "alice", []byte("inc"))
		if err != nil {
			t.Fatal(err)
		}
		if st, err = g.Apply(st, ev); err != nil {
			t.Fatal(err)
		}
	}
	if string(st) != "10/10" || !g.Finished(st) {
		t.Errorf("after ten: %s, finished %v", st, g.Finished(st))
	}
	if _, err := g.Decide(st, "alice", []byte("inc")); err == nil {
		t.Error("counted past the target")
	}
}
