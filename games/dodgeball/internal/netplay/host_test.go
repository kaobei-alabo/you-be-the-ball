package netplay

import (
	"encoding/gob"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

type rawPeer struct {
	conn net.Conn
	enc  *gob.Encoder
	dec  *gob.Decoder
}

// rawGuest dials h by hand and exchanges hello with the given version.
func rawGuest(t *testing.T, h *Host, version string) rawPeer {
	t.Helper()
	c, err := net.Dial("tcp", h.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	p := rawPeer{c, gob.NewEncoder(c), gob.NewDecoder(c)}
	if err := p.enc.Encode(hello{Version: version}); err != nil {
		t.Fatal(err)
	}
	var hi hello
	if err := p.dec.Decode(&hi); err != nil || hi.Version != Version {
		t.Fatalf("host hello = %+v, %v", hi, err)
	}
	return p
}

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

func TestVersionReject(t *testing.T) {
	h := listenLocal(t)
	p := rawGuest(t, h, "ybtb-lan-0")
	var m toGuest
	if err := p.dec.Decode(&m); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.Kind != gReject || m.Reason != ReasonVersion {
		t.Fatalf("got %+v, want version reject", m)
	}
	time.Sleep(50 * time.Millisecond)
	if msgs := h.Poll(); len(msgs) != 0 {
		t.Fatalf("version mismatch was reported: %+v", msgs)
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

func TestCommandsReachPollInOrder(t *testing.T) {
	h := listenLocal(t)
	g, id := join(t, h, 2)
	up, fire := sim.Input{Up: true}, sim.Input{Fire: true}
	g.SendLobby(LobbyCmd{Op: OpCycle, Dir: 1})
	g.SendInput(up)
	g.SendLobby(LobbyCmd{Op: OpCycle, Dir: 5}) // invalid: dropped by the host
	g.SendLobby(LobbyCmd{Op: OpSetReady, Ready: true})
	g.SendInput(up)
	g.SendInput(fire)
	want := []GuestMsg{
		{Guest: id, Kind: MsgLobby, Lobby: LobbyCmd{Op: OpCycle, Dir: 1}},
		{Guest: id, Kind: MsgInput, Input: up},
		{Guest: id, Kind: MsgLobby, Lobby: LobbyCmd{Op: OpSetReady, Ready: true}},
		{Guest: id, Kind: MsgInput, Input: fire},
	}
	var got []GuestMsg
	last := sim.Input{}
	waitFor(t, "four commands", 2*time.Second, func() bool {
		for _, m := range h.Poll() {
			if m.Kind == MsgInput && m.Input == last {
				continue // heartbeat repeat
			}
			if m.Kind == MsgInput {
				last = m.Input
			}
			got = append(got, m)
		}
		return len(got) >= len(want)
	})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestMessagesBeforeWelcomeDropped(t *testing.T) {
	h := listenLocal(t)
	p := rawGuest(t, h, Version)
	m, _ := pollUntil(t, h, MsgJoin)
	early := sim.Input{Left: true}
	if err := p.enc.Encode(toHost{Kind: hInput, Input: early}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	h.Welcome(m.Guest, 2)
	var w toGuest
	if err := p.dec.Decode(&w); err != nil || w.Kind != gWelcome || w.Player != 2 {
		t.Fatalf("welcome = %+v, %v", w, err)
	}
	late := sim.Input{Right: true}
	if err := p.enc.Encode(toHost{Kind: hInput, Input: late}); err != nil {
		t.Fatal(err)
	}
	got, all := pollUntil(t, h, MsgInput)
	if got.Input != late || len(all) != 1 {
		t.Fatalf("got %+v (all %+v), want only the late input", got, all)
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

func TestSilentGuestTimesOut(t *testing.T) {
	h := listenLocal(t)
	p := rawGuest(t, h, Version)
	m, _ := pollUntil(t, h, MsgJoin)
	h.Welcome(m.Guest, 2)
	start := time.Now()
	l, _ := pollUntil(t, h, MsgLeave)
	if l.Guest != m.Guest {
		t.Fatalf("leave for %d, want %d", l.Guest, m.Guest)
	}
	if el := time.Since(start); el < tune.timeout/2 {
		t.Fatalf("timed out after %v, before the timeout %v", el, tune.timeout)
	}
	_ = p.conn.SetReadDeadline(time.Now().Add(time.Second))
	for {
		var x toGuest
		if err := p.dec.Decode(&x); err != nil {
			return // the host closed the connection
		}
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
