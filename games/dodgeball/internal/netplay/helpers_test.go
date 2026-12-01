package netplay

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// TestMain shortens every network timer so the package runs in seconds.
// It is set once before any goroutine starts, so it is race-free.
func TestMain(m *testing.M) {
	tune = tuning{
		timeout:   400 * time.Millisecond,
		heartbeat: 50 * time.Millisecond,
		announce:  50 * time.Millisecond,
	}
	os.Exit(m.Run())
}

// waitFor polls cond until it holds or the deadline passes.
func waitFor(t *testing.T, what string, d time.Duration, cond func() bool) {
	t.Helper()
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// returnsWithin fails if f does not return within d.
func returnsWithin(t *testing.T, what string, d time.Duration, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not return within %v", what, d)
	}
}

func listenLocal(t *testing.T) *Host {
	t.Helper()
	h, err := Listen(HostConfig{Addr: "127.0.0.1:0", Broadcast: "-"})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// pollUntil collects host messages until one of kind k arrives.
func pollUntil(t *testing.T, h *Host, k MsgKind) (GuestMsg, []GuestMsg) {
	t.Helper()
	var all []GuestMsg
	end := time.Now().Add(2 * time.Second)
	for time.Now().Before(end) {
		for _, m := range h.Poll() {
			all = append(all, m)
			if m.Kind == k {
				return m, all
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no message of kind %d; got %+v", k, all)
	return GuestMsg{}, nil
}

type dialResult struct {
	g   *Guest
	err error
}

func dialAsync(addr string) <-chan dialResult {
	ch := make(chan dialResult, 1)
	go func() {
		g, err := Dial(context.Background(), addr)
		ch <- dialResult{g, err}
	}()
	return ch
}

// join dials h and welcomes the guest as player p.
func join(t *testing.T, h *Host, p lobby.PlayerNo) (*Guest, GuestID) {
	t.Helper()
	ch := dialAsync(h.Addr().String())
	m, _ := pollUntil(t, h, MsgJoin)
	h.Welcome(m.Guest, p)
	r := <-ch
	if r.err != nil {
		t.Fatalf("Dial: %v", r.err)
	}
	t.Cleanup(func() { _ = r.g.Close() })
	return r.g, m.Guest
}

func reasonOf(err error) Reason {
	var re RejectError
	if errors.As(err, &re) {
		return re.Reason
	}
	return ReasonNone
}

func newState(t *testing.T, n int) sim.State {
	t.Helper()
	roles := []sim.Role{sim.RoleBoss}
	for i := 1; i < n; i++ {
		roles = append(roles, sim.RoleEmployee)
	}
	s, err := sim.New(sim.Setup{Seed: 3, Roles: roles, P1: 1})
	if err != nil {
		t.Fatal(err)
	}
	return s
}
