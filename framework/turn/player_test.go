package turn

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// flaky is a game.Sync whose first n Submits fail with ErrNoHost; it keeps
// receipts like the real ones, so a retry with the same ID gets the same step.
type flaky struct {
	mu       sync.Mutex
	failures int
	seqs     map[string]int
	ids      []string
	changes  chan struct{}
}

func (f *flaky) Submit(_ context.Context, id string, cmd []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ids = append(f.ids, id)
	if f.failures > 0 {
		f.failures--
		return 0, ErrNoHost
	}
	if string(cmd) == "bad" {
		return 0, errors.New("not your turn")
	}
	if seq, ok := f.seqs[id]; ok {
		return seq, nil
	}
	f.seqs[id] = len(f.seqs) + 2
	return f.seqs[id], nil
}
func (f *flaky) State() []byte            { return nil }
func (f *flaky) Changes() <-chan struct{} { return f.changes }

func results(t *testing.T, p *Player, n int) []PlayResult {
	t.Helper()
	var got []PlayResult
	end := time.Now().Add(3 * time.Second)
	for len(got) < n && time.Now().Before(end) {
		got = append(got, p.Results()...)
		time.Sleep(5 * time.Millisecond)
	}
	if len(got) < n {
		t.Fatalf("got %d results, want %d", len(got), n)
	}
	return got
}

func TestPlayDoesNotBlockAndRetriesWithTheSameID(t *testing.T) {
	f := &flaky{failures: 2, seqs: map[string]int{}}
	p := NewPlayer(f)
	defer p.Close()
	start := time.Now()
	id := p.Play([]byte("add"))
	if time.Since(start) > 10*time.Millisecond {
		t.Fatal("Play blocked")
	}
	r := results(t, p, 1)[0]
	if r.ID != id || r.Err != nil || r.Seq != 2 {
		t.Fatalf("result %+v", r)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.ids) != 3 || f.ids[0] != f.ids[1] || f.ids[1] != f.ids[2] {
		t.Fatal("retries used different IDs:", f.ids)
	}
}

func TestARefusedPlayReportsTheGamesError(t *testing.T) {
	p := NewPlayer(&flaky{seqs: map[string]int{}})
	defer p.Close()
	id := p.Play([]byte("bad"))
	r := results(t, p, 1)[0]
	if r.ID != id || r.Err == nil || r.Err.Error() != "not your turn" {
		t.Fatalf("result %+v", r)
	}
}

func TestPlaysAreSentInOrderWithDistinctIDs(t *testing.T) {
	f := &flaky{seqs: map[string]int{}}
	p := NewPlayer(f)
	defer p.Close()
	a, b := p.Play([]byte("add")), p.Play([]byte("add"))
	rs := results(t, p, 2)
	if rs[0].ID != a || rs[1].ID != b || rs[0].Seq != 2 || rs[1].Seq != 3 {
		t.Fatalf("results %+v", rs)
	}
	if f.ids[0] == f.ids[1] {
		t.Fatal("two plays shared an ID")
	}
}

func TestTwoPlayersNeverShareIDs(t *testing.T) {
	f := &flaky{seqs: map[string]int{}}
	p, q := NewPlayer(f), NewPlayer(f) // say, before and after a restart
	defer p.Close()
	defer q.Close()
	p.Play([]byte("add"))
	results(t, p, 1)
	q.Play([]byte("add"))
	if r := results(t, q, 1)[0]; r.Seq != 3 {
		t.Fatal("the second player's move was taken for the first one's:", r)
	}
}
