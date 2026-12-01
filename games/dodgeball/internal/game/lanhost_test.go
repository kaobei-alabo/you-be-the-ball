package game

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// lanRig is a host on loopback plus a lobby of n seats.
type lanRig struct {
	t     *testing.T
	host  *lanHost
	lobby lobby.State
	match match
	chars []roster.Character
}

func newLANRig(t *testing.T, seats int) *lanRig {
	t.Helper()
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	h, err := openLANHost(netplay.HostConfig{Addr: "127.0.0.1:0", Broadcast: "-"}, func() uint64 { return 9 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.close)
	lb, err := lobby.New(lobbyConfig(chars), seats, 3)
	if err != nil {
		t.Fatal(err)
	}
	return &lanRig{t: t, host: h, lobby: lb, chars: chars}
}

// dial joins in the background while the rig keeps pumping, as the game
// loop would.
func (r *lanRig) dial(inLobby bool) (*netplay.Guest, error) {
	r.t.Helper()
	type res struct {
		g   *netplay.Guest
		err error
	}
	done := make(chan res, 1)
	go func() {
		g, err := netplay.Dial(context.Background(), r.host.net.Addr().String())
		done <- res{g, err}
	}()
	for {
		select {
		case x := <-done:
			if x.g != nil {
				r.t.Cleanup(func() { _ = x.g.Close() })
			}
			return x.g, x.err
		case <-time.After(5 * time.Millisecond):
			r.lobby, r.match = r.host.pump(r.lobby, r.match, inLobby)
		}
	}
}

// until pumps until cond holds or a second passes.
func (r *lanRig) until(inLobby bool, what string, cond func() bool) {
	r.t.Helper()
	deadline := time.Now().Add(time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			r.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
		r.lobby, r.match = r.host.pump(r.lobby, r.match, inLobby)
	}
}

func humans(lb lobby.State) int {
	n := 0
	for _, s := range lb.Slots {
		if s.Human() {
			n++
		}
	}
	return n
}

func TestLANHostSeatsAndFreesGuests(t *testing.T) {
	r := newLANRig(t, 3)
	g, err := r.dial(true)
	if err != nil {
		t.Fatal(err)
	}
	if g.Player() != lobby.Host+1 || humans(r.lobby) != 2 {
		t.Fatalf("player %d, humans %d", g.Player(), humans(r.lobby))
	}
	before := r.lobby.Slots[1].Char
	g.SendLobby(netplay.LobbyCmd{Op: netplay.OpCycle, Dir: 1})
	r.until(true, "cycle", func() bool { return r.lobby.Slots[1].Char != before })
	g.SendLobby(netplay.LobbyCmd{Op: netplay.OpSetReady, Ready: true})
	r.until(true, "ready", func() bool { return r.lobby.Slots[1].Ready })

	_ = g.Close()
	r.until(true, "leave", func() bool { return humans(r.lobby) == 1 })
}

func TestLANHostRejects(t *testing.T) {
	cases := []struct {
		name    string
		seats   int
		inLobby bool
		want    netplay.Reason
	}{
		{"in match", 3, false, netplay.ReasonInMatch},
		{"full", 2, true, netplay.ReasonFull}, // the second guest finds no NPC seat
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newLANRig(t, c.seats)
			if c.want == netplay.ReasonFull {
				if _, err := r.dial(true); err != nil {
					t.Fatal(err)
				}
			}
			_, err := r.dial(c.inLobby)
			var rej netplay.RejectError
			if !errors.As(err, &rej) || rej.Reason != c.want {
				t.Fatalf("err = %v, want reason %v", err, c.want)
			}
		})
	}
}

// TestLANHostRoutesInputAndHandsOverToAI: mid-match the guest's keys reach
// its actor; once it leaves an AI plays that actor.
func TestLANHostRoutesInputAndHandsOverToAI(t *testing.T) {
	r := newLANRig(t, 3)
	g, err := r.dial(true)
	if err != nil {
		t.Fatal(err)
	}
	g.SendLobby(netplay.LobbyCmd{Op: netplay.OpSetReady, Ready: true})
	r.until(true, "ready", func() bool { return lobby.CanStart(r.lobby) })
	lm, err := lobby.Start(r.lobby, lobby.Host)
	if err != nil {
		t.Fatal(err)
	}
	if r.match, err = newMatch(r.chars, 5, lm); err != nil {
		t.Fatal(err)
	}
	a, _ := lm.ActorOf(g.Player())
	rc, ok := r.match.ctrls[a].(*remote)
	if !ok {
		t.Fatalf("guest actor controller is %T, want *remote", r.match.ctrls[a])
	}
	g.SendInput(sim.Input{Left: true})
	r.until(false, "input", func() bool { return rc.in.Left })

	_ = g.Close()
	r.until(false, "AI takeover", func() bool { _, isRemote := r.match.ctrls[a].(*remote); return !isRemote })
	if _, still := r.match.cast.ActorOf(g.Player()); still {
		t.Fatal("the left guest still has an actor")
	}
}

func TestAnnounceOf(t *testing.T) {
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	lb, err := lobby.New(lobbyConfig(chars), 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if a := announceOf(lb, true); !a.Joinable || a.Humans != 1 || a.Seats != 2 || a.HostChar != lb.Slots[0].Char {
		t.Fatalf("open lobby: %+v", a)
	}
	if a := announceOf(lb, false); a.Joinable {
		t.Fatal("joinable outside the lobby")
	}
	full, _, _ := lobby.Join(lb)
	if a := announceOf(full, true); a.Joinable {
		t.Fatal("joinable when full")
	}
}
