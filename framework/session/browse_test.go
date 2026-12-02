package session

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
)

// lan is a pretend LAN for browse: the nodes mDNS reports, and what each
// one says when asked.
type lan struct {
	mu      sync.Mutex
	rooms   map[string]string // node → its room's ID; "" hosts none
	away    map[string]bool   // unreachable
	asks    map[string]int
	reports chan string
}

func newLAN() *lan {
	return &lan{rooms: map[string]string{}, away: map[string]bool{}, asks: map[string]int{}, reports: make(chan string, 8)}
}

func (l *lan) set(p, room string) { l.mu.Lock(); l.rooms[p] = room; l.mu.Unlock() }

func (l *lan) discover(ctx context.Context, f func(string)) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case p := <-l.reports:
			f(p)
		}
	}
}

func (l *lan) ask(_ context.Context, p string) (Listing, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.asks[p]++
	switch {
	case l.away[p]:
		return Listing{}, errors.New("unreachable")
	case l.rooms[p] == "":
		return Listing{}, node.ErrNotServed
	}
	return Listing{Invite: node.Invite{Room: l.rooms[p]}, HostName: p}, nil
}

// browseFor runs browse over l and reports the rooms found, by ID.
func browseFor(t *testing.T, l *lan, forget time.Duration) (rooms func() map[string]bool) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var mu sync.Mutex
	got := map[string]bool{}
	go browse(ctx, 20*time.Millisecond, forget, l.discover, l.ask, func(li Listing) {
		mu.Lock()
		got[li.Invite.Room] = true
		mu.Unlock()
	})
	return func() map[string]bool {
		mu.Lock()
		defer mu.Unlock()
		out := map[string]bool{}
		for k, v := range got {
			out[k] = v
		}
		return out
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(2 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("never: " + what)
		}
	}
}

// mDNS reports a node once. A room it opens afterwards must still be found.
func TestARoomOpenedAfterItsNodeWasSeenIsFound(t *testing.T) {
	l := newLAN()
	rooms := browseFor(t, l, forgetFor)
	l.reports <- "host" // seen while it hosts nothing
	eventually(t, "asked once", func() bool { l.mu.Lock(); defer l.mu.Unlock(); return l.asks["host"] > 0 })
	l.set("host", "r1")
	eventually(t, "r1 listed", func() bool { return rooms()["r1"] })
	l.set("host", "")   // left it…
	l.set("host", "r2") // …and opened another
	eventually(t, "r2 listed", func() bool { return rooms()["r2"] })
}

func TestANodeUnreachableTooLongIsNoLongerAsked(t *testing.T) {
	l := newLAN()
	l.away["gone"] = true
	browseFor(t, l, 100*time.Millisecond)
	l.reports <- "gone"
	time.Sleep(300 * time.Millisecond)
	l.mu.Lock()
	before := l.asks["gone"]
	l.mu.Unlock()
	time.Sleep(200 * time.Millisecond)
	l.mu.Lock()
	after := l.asks["gone"]
	l.mu.Unlock()
	if after != before {
		t.Errorf("still asked after being dropped: %d then %d", before, after)
	}
}
