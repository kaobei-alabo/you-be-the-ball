package turn

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
)

const memberProto = "/test/turn/1"

// fast notices a lost host within a fraction of a second, so the tests
// are quick; the app's default is play.DefaultTimeout.
var fast = Options{Timeout: 500 * time.Millisecond, Heartbeat: 100 * time.Millisecond}

// party opens one node per player and starts a game hosted by the first,
// with the others in it.
func party(t *testing.T, players int) ([]*node.Node, []*Member) {
	t.Helper()
	ns := make([]*node.Node, players)
	for i := range ns {
		n, err := node.Open(t.TempDir(), "/ip4/127.0.0.1/tcp/0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { n.Close() })
		ns[i] = n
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
	s := room.Setup{ID: room.Token(), Players: players, Created: time.Now(), Expires: time.Now().Add(time.Hour)}
	for _, n := range ns {
		s.Roster = append(s.Roster, room.Member{Peer: n.ID()})
	}
	ms := make([]*Member, players)
	var err error
	if ms[0], err = Create(ns[0].Protocol(memberProto), s, tally{}, fast); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < players; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		ms[i], err = Enter(ctx, ns[i].Protocol(memberProto), ns[0].ID(), tally{}, ns[i].ID(), fast)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, m := range ms {
		t.Cleanup(func() { _ = m.Close() })
	}
	return ns, ms
}

// playMove makes a move with a fresh ID, retrying while the host changes, as a
// turn.Player does.
func playMove(t *testing.T, m *Member, id string) int {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		seq, err := m.Submit(ctx, id, []byte("add"))
		cancel()
		if err == nil {
			return seq
		}
		if !errors.Is(err, ErrNoHost) {
			t.Fatal(err)
		}
	}
	t.Fatal("no host took the move")
	return 0
}

// waitHost waits until every member in ms says host hosts.
func waitHost(t *testing.T, ms []*Member, host string, within time.Duration) {
	t.Helper()
	end := time.Now().Add(within)
	for {
		agreed := true
		for _, m := range ms {
			agreed = agreed && m.Host() == host
		}
		if agreed {
			return
		}
		if time.Now().After(end) {
			for _, m := range ms {
				t.Logf("%s thinks %s hosts", m.Me()[len(m.Me())-6:], m.Host())
			}
			t.Fatalf("nobody agreed %s hosts within %v", host, within)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestWhenTheHostCrashesTheNextMemberHostsAndTheGameGoesOn(t *testing.T) {
	ns, ms := party(t, 3)
	for i := range 3 {
		playMove(t, ms[1], "before-"+strconv.Itoa(i))
	}
	last := playMove(t, ms[2], "before-last")
	ns[0].Close() // the host's program is gone, without a word
	start := time.Now()
	waitHost(t, ms[1:], ns[1].ID(), 3*time.Second)
	t.Logf("new host after %v", time.Since(start))
	if ms[1].Hosting() == nil {
		t.Fatal("the next member does not host")
	}
	if seq := playMove(t, ms[2], "after"); seq != last+1 {
		t.Errorf("the next step is %d, want %d: steps go on from the same version", seq, last+1)
	}
	if string(ms[1].State()) != "5" || string(ms[2].State()) != "5" {
		t.Errorf("states %s and %s, want 5", ms[1].State(), ms[2].State())
	}
}

func TestAHostLeavingHandsTheGameOver(t *testing.T) {
	ns, ms := party(t, 3)
	playMove(t, ms[2], "one")
	start := time.Now()
	_ = ms[0].Close()
	// Usually well under 100ms; the bound is the design's, not the usual:
	// a member may wait grace for the one ahead of it to notice.
	waitHost(t, ms[1:], ns[1].ID(), 2*grace)
	t.Logf("new host after %v", time.Since(start))
	if seq := playMove(t, ms[2], "two"); seq != 3 {
		t.Errorf("step %d, want 3", seq)
	}
}

func TestTheHostAfterAGoneHostIsSkipped(t *testing.T) {
	ns, ms := party(t, 4)
	playMove(t, ms[3], "one")
	ns[1].Close() // the one who would host next is already gone
	ns[0].Close()
	waitHost(t, ms[2:], ns[2].ID(), 4*time.Second)
	if seq := playMove(t, ms[3], "two"); seq != 3 {
		t.Errorf("step %d, want 3", seq)
	}
}

func TestAKickedMemberStaysOut(t *testing.T) {
	ns, ms := party(t, 3)
	ms[0].Hosting().Kick(ns[2].ID())
	for end := time.Now().Add(2 * time.Second); ms[2].Err() == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the kicked member did not learn it")
		}
	}
	if !errors.Is(ms[2].Err(), ErrKicked) {
		t.Fatalf("err %v, want ErrKicked", ms[2].Err())
	}
	time.Sleep(3 * fast.Timeout)
	if ms[2].Hosting() != nil || ms[0].Hosting() == nil {
		t.Fatal("being kicked started a hand-over")
	}
	// The other guest stays (it may be reconnecting on a loaded machine).
	for end := time.Now().Add(3 * time.Second); len(ms[0].Hosting().Online()) != 2; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("online %v, want the host and one guest", ms[0].Hosting().Online())
		}
	}
}

func TestAMemberBackOnANewLinkKeepsItsSeat(t *testing.T) {
	ns, ms := party(t, 2)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// The guest's program restarted before the host noticed the old link drop.
	again, err := Enter(ctx, ns[1].Protocol(memberProto), ns[0].ID(), tally{}, ns[1].ID(), fast)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if seq := playMove(t, again, "back"); seq != 2 {
		t.Errorf("step %d, want 2", seq)
	}
	if !errors.Is(ms[1].Err(), ErrClosed) && ms[1].Err() != nil {
		t.Errorf("the old link: %v", ms[1].Err())
	}
}

func TestNobodyTakesAnothersSeatOverLibp2p(t *testing.T) {
	ns, _ := party(t, 3)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// node 2 claims node 1's seat
	if m, err := Enter(ctx, ns[2].Protocol(memberProto), ns[0].ID(), tally{}, ns[1].ID(), fast); err == nil {
		m.Close()
		t.Fatal("a member took another's seat")
	}
}

func TestAMemberCutOffRejoinsTheHostOnceBack(t *testing.T) {
	ns, ms := party(t, 2)
	playMove(t, ms[1], "one")
	ns[1].SetOffline(true) // the guest cannot tell this from the host being gone
	for end := time.Now().Add(3 * time.Second); ms[1].Hosting() == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the cut-off member never took over")
		}
	}
	playMove(t, ms[0], "while-apart") // the real host goes on
	ns[1].SetOffline(false)
	waitHost(t, ms, ns[0].ID(), 5*time.Second)
	if ms[1].Hosting() != nil {
		t.Fatal("still hosting")
	}
	if seq := playMove(t, ms[1], "after"); seq != 4 {
		t.Errorf("step %d, want 4: the host's game goes on", seq)
	}
}
