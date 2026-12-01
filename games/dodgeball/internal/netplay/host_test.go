package netplay

import (
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestHandshakeAndWelcome(t *testing.T) {
	h := listenLocal(t)
	g, _ := join(t, h, 2)
	if g.Player() != 2 {
		t.Fatalf("Player = %d, want 2", g.Player())
	}
	h.Broadcast(Update{Screen: ScreenLobby})
	var got []Update
	waitFor(t, "first update", time.Second, func() bool {
		got = append(got, g.Updates()...)
		return len(got) > 0
	})
	if got[0].Screen != ScreenLobby || g.Err() != nil {
		t.Fatalf("update %+v err %v", got[0], g.Err())
	}
}

func TestRejectFullSurfacesFromDial(t *testing.T) {
	h := listenLocal(t)
	ch := dialAsync(h.Addr().String())
	m, _ := pollUntil(t, h, MsgJoin)
	h.Reject(m.Guest, ReasonFull)
	r := <-ch
	if reasonOf(r.err) != ReasonFull {
		t.Fatalf("Dial err = %v, want ReasonFull", r.err)
	}
	time.Sleep(50 * time.Millisecond)
	if msgs := h.Poll(); len(msgs) != 0 {
		t.Fatalf("rejected guest reported: %+v", msgs)
	}
}

func TestSlowGuestGetsNewestStateAndEveryEvent(t *testing.T) {
	h := listenLocal(t)
	g, _ := join(t, h, 2)
	const n = 1000
	for i := 1; i <= n; i++ {
		h.Broadcast(playUpdate(0, i, ev(i)))
	}
	var evs []sim.Event
	var last Update
	waitFor(t, "last update", 3*time.Second, func() bool {
		for _, u := range g.Updates() {
			evs = append(evs, u.Match.Events...)
			last = u
		}
		return last.Match != nil && last.Match.State.Tick == n
	})
	if last.Seq != n {
		t.Fatalf("last Seq = %d, want %d", last.Seq, n)
	}
	if len(evs) != n {
		t.Fatalf("got %d events, want %d", len(evs), n)
	}
	for i, e := range evs {
		if e != ev(i+1) {
			t.Fatalf("event %d = %v, want %v", i, e, ev(i+1))
		}
	}
}

func TestGuestCloseReportsLeave(t *testing.T) {
	h := listenLocal(t)
	g, id := join(t, h, 2)
	returnsWithin(t, "Guest.Close", time.Second, func() { _ = g.Close() })
	m, _ := pollUntil(t, h, MsgLeave)
	if m.Guest != id {
		t.Fatalf("leave for %d, want %d", m.Guest, id)
	}
}

func TestKickReportsNoLeave(t *testing.T) {
	h := listenLocal(t)
	g, id := join(t, h, 2)
	h.Kick(id)
	waitFor(t, "guest sees the drop", 2*time.Second, func() bool { return g.Err() != nil })
	time.Sleep(50 * time.Millisecond)
	for _, m := range h.Poll() {
		if m.Kind == MsgLeave {
			t.Fatalf("kicked guest reported MsgLeave")
		}
	}
}

func TestHostCloseTellsGuests(t *testing.T) {
	h, err := Listen(HostConfig{Addr: "127.0.0.1:0", Broadcast: "-"})
	if err != nil {
		t.Fatal(err)
	}
	g, _ := join(t, h, 2)
	g2, _ := join(t, h, 3)
	returnsWithin(t, "Host.Close", 2*time.Second, func() { _ = h.Close() })
	for _, gg := range []*Guest{g, g2} {
		waitFor(t, "closed reason", time.Second, func() bool { return gg.Err() != nil })
		if reasonOf(gg.Err()) != ReasonHostClosed {
			t.Fatalf("Err = %v, want ReasonHostClosed", gg.Err())
		}
	}
	if _, err := net.Dial("tcp", h.Addr().String()); err == nil {
		t.Fatal("port still accepting after Close")
	}
}

func TestHostCloseWithHandshakingConn(t *testing.T) {
	h, err := Listen(HostConfig{Addr: "127.0.0.1:0", Broadcast: "-"})
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("tcp", h.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	time.Sleep(20 * time.Millisecond)
	returnsWithin(t, "Host.Close", time.Second, func() { _ = h.Close() })
}

func TestListenBadAddr(t *testing.T) {
	if _, err := Listen(HostConfig{Addr: "nope:-1"}); err == nil {
		t.Fatal("Listen accepted a bad address")
	}
}

func TestLobbyCommandsReachPollInOrder(t *testing.T) {
	h := listenLocal(t)
	g, id := join(t, h, 2)
	g.SendLobby(LobbyCmd{Op: OpCycle, Dir: 1})
	g.SendInput(sim.Input{Up: true})           // keys are not messages: see Inputs
	g.SendLobby(LobbyCmd{Op: OpCycle, Dir: 5}) // invalid: dropped by the host
	g.SendLobby(LobbyCmd{Op: OpSetReady, Ready: true})
	want := []GuestMsg{
		{Guest: id, Kind: MsgLobby, Lobby: LobbyCmd{Op: OpCycle, Dir: 1}},
		{Guest: id, Kind: MsgLobby, Lobby: LobbyCmd{Op: OpSetReady, Ready: true}},
	}
	var got []GuestMsg
	waitFor(t, "two commands", 2*time.Second, func() bool {
		got = append(got, h.Poll()...)
		return len(got) >= len(want)
	})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

// TestKeysArriveOnePerTickInOrder: a press and its release that reach the
// host between two ticks are both seen, one per tick [spec D15].
func TestKeysArriveOnePerTickInOrder(t *testing.T) {
	h := listenLocal(t)
	g, id := join(t, h, 2)
	fire := sim.Input{Fire: true}
	g.SendInput(fire)
	g.SendInput(sim.Input{})
	time.Sleep(100 * time.Millisecond) // both arrive before the next tick
	if got := h.Inputs()[id]; got != fire {
		t.Fatalf("first tick got %+v, want the press", got)
	}
	if got := h.Inputs()[id]; got != (sim.Input{}) {
		t.Fatalf("second tick got %+v, want the release", got)
	}
}
