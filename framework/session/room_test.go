package session

import (
	"context"
	"errors"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
	"github.com/kaobei-alabo/you-be-the-ball/framework/turn"
)

const app = "test-1"

func openNode(t *testing.T) *node.Node {
	t.Helper()
	n, err := node.Open(t.TempDir(), "/ip4/127.0.0.1/tcp/0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { n.Close() })
	return n
}

func config(n *node.Node, name, char string) Config {
	return Config{Node: n, App: app, Cast: cast, Games: findGame, Name: name, Char: char, Hold: 3 * time.Second}
}

func create(t *testing.T, name, char string) *Room {
	t.Helper()
	r, err := Create(config(openNode(t), name, char))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func invite(t *testing.T, r *Room) node.Invite {
	t.Helper()
	inv, err := r.Invite()
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func enter(t *testing.T, n *node.Node, inv node.Invite, name, char string) (*Room, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r, err := Join(ctx, config(n, name, char), inv)
	if err == nil {
		t.Cleanup(func() { r.Close() })
	}
	return r, err
}

func mustEnter(t *testing.T, host *Room, name, char string) *Room {
	t.Helper()
	r, err := enter(t, openNode(t), invite(t, host), name, char)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// until waits for ok, failing after within.
func until(t *testing.T, within time.Duration, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(within); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("not within %v: %s", within, what)
		}
	}
}

func peers(s State) []string {
	var out []string
	for _, m := range s.Members {
		out = append(out, m.Peer)
	}
	return out
}

func TestFivePlayersJoiningAtOnceSeeTheSameOrder(t *testing.T) {
	host := create(t, "Host", "")
	inv := invite(t, host)
	nodes := make([]*node.Node, 3) // with the host, four: the cast's size
	for i := range nodes {
		nodes[i] = openNode(t)
	}
	rooms := make([]*Room, len(nodes))
	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			r, err := Join(ctx, config(nodes[i], "p", "champion"), inv)
			if err != nil {
				t.Error(err)
				return
			}
			rooms[i] = r
		}()
	}
	wg.Wait()
	for _, r := range rooms {
		if r != nil {
			t.Cleanup(func() { r.Close() })
		}
	}
	if t.Failed() {
		return
	}
	all := append([]*Room{host}, rooms...)
	until(t, 2*time.Second, "everyone sees four members", func() bool {
		for _, r := range all {
			if len(r.State().Members) != 4 {
				return false
			}
		}
		return true
	})
	want := peers(host.State())
	chars := map[string]bool{}
	for _, m := range host.State().Members {
		chars[m.Char] = true
	}
	if len(chars) != 4 {
		t.Errorf("characters %v: everyone has their own", chars)
	}
	for _, r := range all {
		if got := peers(r.State()); !slices.Equal(got, want) {
			t.Errorf("%v sees %v, the host %v", r.Me(), got, want)
		}
	}
}

func TestARoomTurnsAwayTheWrongVersionAFullRoomAndTheKicked(t *testing.T) {
	host := create(t, "Host", "")
	inv := invite(t, host)
	other := config(openNode(t), "Old", "")
	other.App = "test-0"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := Join(ctx, other, inv); !errors.Is(err, ErrVersion) {
		t.Errorf("another version: %v", err)
	}

	kicked := mustEnter(t, host, "Bea", "")
	host.Do(Command{Op: OpKick, Peer: kicked.Me()})
	until(t, 2*time.Second, "the kicked player learns it", func() bool { return errors.Is(kicked.Err(), turn.ErrKicked) })
	if _, err := enter(t, kicked.cfg.Node, inv, "Bea", ""); err == nil {
		t.Error("the kicked player came back")
	}

	for range 3 {
		mustEnter(t, host, "p", "")
	}
	if _, err := enter(t, openNode(t), inv, "late", ""); !errors.Is(err, ErrFull) {
		t.Errorf("a full room: %v", err)
	}
}

func TestATakenCharacterIsSwappedOnJoining(t *testing.T) {
	host := create(t, "Host", "ted")
	bea := mustEnter(t, host, "Bea", "ted")
	m, _ := bea.State().Member(bea.Me())
	if m.Char != "champion" || m.Want != "ted" {
		t.Errorf("Bea has %q having asked for %q", m.Char, m.Want)
	}
}

func TestWhenTheHostCrashesTheFirstToJoinHostsWithinThreeSeconds(t *testing.T) {
	hostNode := openNode(t)
	host, err := Create(Config{Node: hostNode, App: app, Cast: cast, Games: findGame, Name: "Host"})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	b := mustEnter(t, host, "Bea", "")
	c := mustEnter(t, host, "Cy", "")
	until(t, 2*time.Second, "everyone in", func() bool { return len(c.State().Members) == 3 })
	hostNode.Close()
	start := time.Now()
	until(t, 3*time.Second, "Bea hosts and Cy follows", func() bool { return b.Host() == b.Me() && c.Host() == b.Me() })
	t.Logf("new host after %v", time.Since(start))
	until(t, 3*time.Second, "the room says so, and the old host is away", func() bool {
		s := c.State()
		m, _ := s.Member(host.Me())
		return s.Host == b.Me() && m.Away
	})
	c.Do(Command{Op: OpName, Name: "Cy 2"})
	until(t, 2*time.Second, "the room goes on", func() bool { m, _ := b.State().Member(c.Me()); return m.Name == "Cy 2" })
}

func TestAPlayerAwayFiveSecondsKeepsTheirPlace(t *testing.T) {
	cfg := config(openNode(t), "Host", "")
	cfg.Hold = 0 // the real one [spec D14]
	host, err := Create(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	n := openNode(t)
	bea, err := enter(t, n, invite(t, host), "Bea", "mia")
	if err != nil {
		t.Fatal(err)
	}
	n.SetOffline(true)
	until(t, 3*time.Second, "the host marks Bea away", func() bool { m, _ := host.State().Member(bea.Me()); return m.Away })
	time.Sleep(5 * time.Second) // within the hold [spec P5]
	n.SetOffline(false)
	until(t, 5*time.Second, "Bea is back in the same place", func() bool {
		m, ok := host.State().Member(bea.Me())
		return ok && !m.Away && bea.Host() == host.Me()
	})
	if m, _ := host.State().Member(bea.Me()); m.Char != "mia" || peers(host.State())[1] != bea.Me() {
		t.Errorf("Bea came back as %+v", m)
	}
}

func TestAPlayerAwayTooLongLeavesTheRoom(t *testing.T) {
	host := create(t, "Host", "")
	n := openNode(t)
	bea, err := enter(t, n, invite(t, host), "Bea", "mia")
	if err != nil {
		t.Fatal(err)
	}
	n.Close()
	until(t, 8*time.Second, "Bea is released", func() bool { _, ok := host.State().Member(bea.Me()); return !ok })
}

func TestRoomsNearbyAreListed(t *testing.T) {
	if testing.Short() || os.Getenv("CI") != "" {
		t.Skip("mDNS needs a network interface that multicasts, which CI runners may not have")
	}
	host := create(t, "Host", "")
	host.Do(Command{Op: OpGame, Game: "ball"})
	finder := openNode(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	found := make(chan Listing, 8)
	go Browse(ctx, finder, func(l Listing) { found <- l })
	for {
		select {
		case l := <-found:
			if l.Invite.Room != host.ID() || l.Game != "ball" {
				continue // another room nearby, or before the game was chosen
			}
			if l.HostName != "Host" || l.Members != 1 || l.Cap != len(cast) || !l.Joinable(app) || l.Joinable("test-0") {
				t.Fatalf("listing %+v", l)
			}
			if _, err := enter(t, finder, l.Invite, "Finder", ""); err != nil {
				t.Fatal("joining from the listing:", err)
			}
			return
		case <-ctx.Done():
			t.Fatal("the room was not found")
		}
	}
}

func TestAHostLeavingHandsTheRoomToTheFirstToJoin(t *testing.T) {
	host := create(t, "Host", "")
	b := mustEnter(t, host, "Bea", "")
	c := mustEnter(t, host, "Cy", "")
	until(t, 2*time.Second, "everyone in", func() bool { return len(c.State().Members) == 3 })
	host.Close()
	until(t, time.Second, "Bea hosts", func() bool { return b.Host() == b.Me() && c.Host() == b.Me() })
	defer func() {
		if t.Failed() {
			for _, r := range []*Room{b, c} {
				s := r.State()
				t.Logf("%s: host %s, members %v", r.Me()[len(r.Me())-4:], s.Host[len(s.Host)-4:], peers(s))
			}
			t.Logf("old host %s", host.Me()[len(host.Me())-4:])
		}
	}()
	until(t, time.Second, "the host left the room", func() bool {
		s := c.State()
		_, there := s.Member(host.Me())
		return !there && s.Host == b.Me()
	})
}

func TestAPlayerReleasedWhileCutOffJoinsAgainOnceBack(t *testing.T) {
	host := create(t, "Host", "")
	n := openNode(t)
	bea, err := enter(t, n, invite(t, host), "Bea", "mia")
	if err != nil {
		t.Fatal(err)
	}
	n.SetOffline(true)
	until(t, 8*time.Second, "Bea is released", func() bool { _, ok := host.State().Member(bea.Me()); return !ok })
	host.Do(Command{Op: OpName, Name: "Host 2"}) // the room went on meanwhile
	n.SetOffline(false)
	until(t, 5*time.Second, "Bea is back in the room", func() bool {
		m, ok := host.State().Member(bea.Me())
		return ok && m.Char == "mia" && bea.Host() == host.Me()
	})
	if m, _ := bea.State().Member(host.Me()); m.Name != "Host 2" {
		t.Error("Bea does not have the room as it went on:", m.Name)
	}
}

func TestARealtimeMatchEndsWhenItsHostLeaves(t *testing.T) {
	hostNode := openNode(t)
	host, err := Create(Config{Node: hostNode, App: app, Cast: cast, Games: findGame, Name: "Host"})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	b := mustEnter(t, host, "Bea", "")
	until(t, 2*time.Second, "Bea in", func() bool { return len(host.State().Members) == 2 })
	host.Do(Command{Op: OpGame, Game: "ball"})
	host.Do(Command{Op: OpStart})
	until(t, 2*time.Second, "the match starts", func() bool { return b.State().Match != nil })
	hostNode.Close()
	until(t, 4*time.Second, "Bea hosts the room and the match is over", func() bool {
		s := b.State()
		return s.Host == b.Me() && s.Match == nil
	})
}

// A room where nothing happens keeps everyone: nobody is marked away and
// the host never changes. (The host used to send nothing while the room
// did not change, so its guests took it for gone every Timeout.)
func TestAQuietRoomStaysTogether(t *testing.T) {
	host := create(t, "Host", "")
	bea := mustEnter(t, host, "Bea", "")
	until(t, 2*time.Second, "Bea in", func() bool { return len(host.State().Members) == 2 })
	for end := time.Now().Add(3 * Timeout); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		m, _ := host.State().Member(bea.Me())
		if m.Away || bea.Host() != host.Me() || bea.m.Hosting() != nil {
			t.Fatalf("after a quiet %v: Bea away %v, Bea thinks %s hosts", time.Since(end.Add(-3*Timeout)), m.Away, bea.Host())
		}
	}
}

// As a player found it: the host's node was already findable (it had
// browsed, or hosted before) when the finder first saw it with no room;
// the room it opens then, and the next one, are still listed.
func TestARoomOpenedAfterTheFinderSawItsNodeIsListed(t *testing.T) {
	if testing.Short() || os.Getenv("CI") != "" {
		t.Skip("mDNS needs a network interface that multicasts, which CI runners may not have")
	}
	hostNode, finder := openNode(t), openNode(t)
	if err := hostNode.Announce(service); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var mu sync.Mutex
	listed := map[string]bool{}
	go Browse(ctx, finder, func(l Listing) { mu.Lock(); listed[l.Invite.Room] = true; mu.Unlock() })
	time.Sleep(2 * time.Second) // the finder has seen the host's node, hosting nothing
	shown := func(id string) func() bool {
		return func() bool { mu.Lock(); defer mu.Unlock(); return listed[id] }
	}
	first, err := Create(config(hostNode, "Host", ""))
	if err != nil {
		t.Fatal(err)
	}
	until(t, 6*time.Second, "the first room is listed", shown(first.ID()))
	first.Close()
	second, err := Create(config(hostNode, "Host", ""))
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	until(t, 6*time.Second, "the second room is listed", shown(second.ID()))
}

// A refusal comes back from the host as text; known makes each of the
// room's errors one again, the new ones included.
func TestARefusalIsKnownAgainAfterTheTrip(t *testing.T) {
	for _, want := range []error{ErrFull, ErrBanned, ErrNotHost, ErrNotMember, ErrInMatch, ErrNoGame, ErrPlayers, ErrPlayerStep, ErrHostPlays, ErrNoMatch} {
		if got := known(errors.New(want.Error())); !errors.Is(got, want) {
			t.Errorf("%q came back as %v", want, got)
		}
	}
	if other := errors.New("session: something else"); known(other) != other {
		t.Error("an unknown refusal is kept as it is")
	}
}
