package play

import (
	"context"
	"encoding/gob"
	"errors"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"
)

// A tiny game: commands are strings, an input is the keys held, an update
// is a counter plus the events since the last update a guest saw.
type keys struct{ Left, Fire bool }

type view struct {
	N      int
	Events []int
}

func testConfig() Config[view] {
	return Config[view]{
		Version:   "test-1",
		Timeout:   400 * time.Millisecond,
		Heartbeat: 50 * time.Millisecond,
		Merge: func(older, newer view) view {
			newer.Events = slices.Concat(older.Events, newer.Events)
			return newer
		},
		Valid: func(v view) bool { return v.N >= 0 },
	}
}

type host = Host[string, keys, view]
type guest = Guest[string, keys, view]

func listen(t *testing.T) *host {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h := Listen[string, keys, view](ln, testConfig())
	t.Cleanup(func() { _ = h.Close() })
	return h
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

// pollUntil collects host messages until one of kind k arrives.
func pollUntil(t *testing.T, h *host, k MsgKind) (Msg[string], []Msg[string]) {
	t.Helper()
	var all []Msg[string]
	var got Msg[string]
	waitFor(t, "a message", func() bool {
		for _, m := range h.Poll() {
			all = append(all, m)
			if m.Kind == k {
				got = m
				return true
			}
		}
		return false
	})
	return got, all
}

// join connects a guest to h and welcomes it as player p.
func join(t *testing.T, h *host, p int) (*guest, GuestID) {
	t.Helper()
	type res struct {
		g   *guest
		err error
	}
	ch := make(chan res, 1)
	go func() {
		c, err := net.Dial("tcp", h.Addr().String())
		if err != nil {
			ch <- res{err: err}
			return
		}
		g, err := Join[string, keys, view](context.Background(), c, testConfig())
		ch <- res{g, err}
	}()
	m, _ := pollUntil(t, h, MsgJoin)
	h.Welcome(m.Guest, p)
	r := <-ch
	if r.err != nil {
		t.Fatal("join:", r.err)
	}
	t.Cleanup(func() { _ = r.g.Close() })
	return r.g, m.Guest
}

func TestCommandsInputsAndUpdatesFlow(t *testing.T) {
	h := listen(t)
	g, id := join(t, h, 2)
	if g.Player() != 2 {
		t.Fatal("welcomed as", g.Player())
	}
	g.Send("ready")
	if m, _ := pollUntil(t, h, MsgCmd); m.Cmd != "ready" || m.Guest != id {
		t.Fatalf("command arrived as %+v", m)
	}
	g.Input(keys{Left: true})
	waitFor(t, "the keys", func() bool { return h.Inputs()[id].Left })

	h.Broadcast(view{N: 7, Events: []int{1}})
	var fs []Frame[view]
	waitFor(t, "an update", func() bool { fs = append(fs, g.Updates()...); return len(fs) > 0 })
	if fs[0].Update.N != 7 || fs[0].Seq != 1 || fs[0].Acked != g.LastInput() {
		t.Fatalf("frame %+v; want N 7, Seq 1, Acked %d", fs[0], g.LastInput())
	}
}

// TestEveryInputReachesTheGameInOrder: inputs that arrive between two frames
// are handed out one per frame, so a tap is never lost [spec D15].
func TestEveryInputReachesTheGameInOrder(t *testing.T) {
	h := listen(t)
	g, id := join(t, h, 2)
	press, release := keys{Fire: true}, keys{}
	g.Input(press)
	g.Input(release)
	g.Input(press)
	time.Sleep(100 * time.Millisecond)
	for i, want := range []keys{press, release, press, press} {
		if got := h.Inputs()[id]; got != want {
			t.Fatalf("frame %d: %+v, want %+v (the last is held)", i, got, want)
		}
	}
}

func TestInputQueue(t *testing.T) {
	a, b := keys{Left: true}, keys{Fire: true}
	t.Run("holds the last input when none is waiting", func(t *testing.T) {
		q := inputQueue[keys]{max: 8, target: 2}
		q.push(1, a)
		if in, seq := q.next(); in != a || seq != 1 {
			t.Fatal(in, seq)
		}
		if in, seq := q.next(); in != a || seq != 0 {
			t.Fatal(in, seq)
		}
	})
	t.Run("ignores repeats and stale inputs", func(t *testing.T) {
		q := inputQueue[keys]{max: 8, target: 2}
		q.push(2, a)
		q.push(2, b) // a heartbeat repeats the last seq
		q.push(1, b)
		if len(q.q) != 1 {
			t.Fatal(q.q)
		}
	})
	t.Run("a long queue collapses equal runs but keeps every change", func(t *testing.T) {
		q := inputQueue[keys]{max: 8, target: 2}
		for i, in := range []keys{a, a, a, b, b, a, a} {
			q.push(uint64(i+1), in)
		}
		var got []keys
		var seqs []uint64
		for range 3 {
			in, seq := q.next()
			got, seqs = append(got, in), append(seqs, seq)
		}
		if !slices.Equal(got, []keys{a, b, a}) || !slices.Equal(seqs, []uint64{3, 5, 7}) {
			t.Fatalf("got %v %v; want a b a, acked 3 5 7", got, seqs)
		}
	})
	t.Run("past max the oldest go", func(t *testing.T) {
		q := inputQueue[keys]{max: 3, target: 2}
		for i := range 6 {
			q.push(uint64(i+1), keys{Left: i%2 == 0, Fire: i%3 == 0}) // all different from their neighbours
		}
		if len(q.q) != 3 || q.q[0].seq != 4 {
			t.Fatalf("kept %v; want the newest 3", q.q)
		}
	})
}

func TestSlowGuestGetsNewestUpdateWithEveryEvent(t *testing.T) {
	m := newMailbox(testConfig().merge)
	m.putUpdate(1, view{N: 1, Events: []int{1}})
	m.putUpdate(2, view{N: 2, Events: []int{2}})
	msgs, _ := m.take(5)
	if len(msgs) != 1 || msgs[0].Update.N != 2 || !slices.Equal(msgs[0].Update.Events, []int{1, 2}) || msgs[0].Seq != 2 || msgs[0].Acked != 5 {
		t.Fatalf("took %+v", msgs)
	}
}

func TestGuestKeepsAtMostMaxFramesAndEveryEvent(t *testing.T) {
	g := &guest{cfg: testConfig()}
	var q []Frame[view]
	for i := range maxFrames + 2 {
		q = g.pushFrame(q, Frame[view]{Seq: uint64(i + 1), Update: view{N: i, Events: []int{i}}})
	}
	if len(q) != maxFrames || q[0].Seq != 3 || !slices.Equal(q[0].Update.Events, []int{0, 1, 2}) {
		t.Fatalf("first kept %+v of %d", q[0], len(q))
	}
}

// ---- the raw wire ------------------------------------------------------

type rawPeer struct {
	conn net.Conn
	enc  *gob.Encoder
	dec  *gob.Decoder
}

func rawGuest(t *testing.T, h *host, version string) rawPeer {
	t.Helper()
	c, err := net.Dial("tcp", h.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	p := rawPeer{c, gob.NewEncoder(c), gob.NewDecoder(c)}
	var hi hello
	if p.enc.Encode(hello{Version: version}) != nil || p.dec.Decode(&hi) != nil {
		t.Fatal("hello failed")
	}
	return p
}

func TestVersionMismatchIsRefusedAndNotReported(t *testing.T) {
	h := listen(t)
	p := rawGuest(t, h, "test-0")
	var m toGuest[view]
	if err := p.dec.Decode(&m); err != nil || m.Kind != gReject || m.Reason != ReasonVersion {
		t.Fatalf("got %+v, %v; want a version reject", m, err)
	}
	time.Sleep(50 * time.Millisecond)
	if msgs := h.Poll(); len(msgs) != 0 {
		t.Fatalf("reported %+v", msgs)
	}
}

func TestMessagesBeforeWelcomeAreDropped(t *testing.T) {
	h := listen(t)
	p := rawGuest(t, h, testConfig().Version)
	m, _ := pollUntil(t, h, MsgJoin)
	if err := p.enc.Encode(toHost[string, keys]{Kind: hCmd, Cmd: "early"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	h.Welcome(m.Guest, 2)
	var w toGuest[view]
	if err := p.dec.Decode(&w); err != nil || w.Kind != gWelcome || w.Player != 2 {
		t.Fatalf("welcome %+v, %v", w, err)
	}
	if err := p.enc.Encode(toHost[string, keys]{Kind: hCmd, Cmd: "late"}); err != nil {
		t.Fatal(err)
	}
	got, all := pollUntil(t, h, MsgCmd)
	if got.Cmd != "late" || len(all) != 1 {
		t.Fatalf("got %+v (all %+v), want only the late command", got, all)
	}
}

func TestSilentGuestTimesOut(t *testing.T) {
	h := listen(t)
	p := rawGuest(t, h, testConfig().Version)
	m, _ := pollUntil(t, h, MsgJoin)
	h.Welcome(m.Guest, 2)
	start := time.Now()
	if l, _ := pollUntil(t, h, MsgLeave); l.Guest != m.Guest {
		t.Fatalf("leave for %d, want %d", l.Guest, m.Guest)
	}
	if el := time.Since(start); el < testConfig().Timeout/2 {
		t.Fatalf("left after %v, before the timeout", el)
	}
	_ = p.conn.Close()
}

// fakeHost welcomes one guest by hand and hands the connection to the test.
func fakeHost(t *testing.T) (*guest, rawPeer) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	ch := make(chan rawPeer, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		p := rawPeer{c, gob.NewEncoder(c), gob.NewDecoder(c)}
		var hi hello
		if p.dec.Decode(&hi) == nil && p.enc.Encode(hello{Version: hi.Version}) == nil &&
			p.enc.Encode(toGuest[view]{Kind: gWelcome, Player: 4}) == nil {
			ch <- p
		}
	}()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	g, err := Join[string, keys, view](context.Background(), c, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = g.Close() })
	return g, <-ch
}

func reasonOf(err error) Reason {
	var re RejectError
	if errors.As(err, &re) {
		return re.Reason
	}
	return ReasonNone
}

func TestSilentHostIsHostLost(t *testing.T) {
	g, p := fakeHost(t)
	defer p.conn.Close()
	waitFor(t, "the guest to give up", func() bool { return g.Err() != nil })
	if reasonOf(g.Err()) != ReasonHostLost {
		t.Fatal(g.Err())
	}
}

func TestVanishedHostIsHostLost(t *testing.T) {
	g, p := fakeHost(t)
	_ = p.conn.Close()
	waitFor(t, "the guest to notice", func() bool { return g.Err() != nil })
	if reasonOf(g.Err()) != ReasonHostLost {
		t.Fatal(g.Err())
	}
}

func TestGuestDropsInvalidUpdates(t *testing.T) {
	g, p := fakeHost(t)
	defer p.conn.Close()
	for _, n := range []int{-1, 3} {
		v := view{N: n}
		if err := p.enc.Encode(toGuest[view]{Kind: gUpdate, Seq: 1, Update: &v}); err != nil {
			t.Fatal(err)
		}
	}
	var fs []Frame[view]
	waitFor(t, "the valid update", func() bool { fs = append(fs, g.Updates()...); return len(fs) > 0 })
	if len(fs) != 1 || fs[0].Update.N != 3 {
		t.Fatalf("got %+v", fs)
	}
}

func TestHostCloseTellsGuests(t *testing.T) {
	h := listen(t)
	g, _ := join(t, h, 2)
	_ = h.Close()
	waitFor(t, "the guest to hear", func() bool { return g.Err() != nil })
	if reasonOf(g.Err()) != ReasonHostClosed {
		t.Fatal(g.Err())
	}
}

func TestRoomOverLibp2p(t *testing.T) {
	const proto = "/play-test/1"
	for name, addr := range map[string]string{"tcp": "/ip4/127.0.0.1/tcp/0", "quic": "/ip4/127.0.0.1/udp/0/quic-v1"} {
		t.Run(name, func(t *testing.T) {
			a, err := libp2p.New(libp2p.ListenAddrStrings(addr), libp2p.DisableRelay())
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			b, err := libp2p.New(libp2p.ListenAddrStrings(addr), libp2p.DisableRelay())
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			h := Listen[string, keys, view](ListenP2P(a, proto), testConfig())
			defer h.Close()
			go func() { // welcome the first guest; t must not be used off the test goroutine
				for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
					for _, m := range h.Poll() {
						if m.Kind == MsgJoin {
							h.Welcome(m.Guest, 3)
							return
						}
					}
				}
			}()
			c, err := DialP2P(context.Background(), b, peer.AddrInfo{ID: a.ID(), Addrs: a.Addrs()}, proto)
			if err != nil {
				t.Fatal(err)
			}
			g, err := Join[string, keys, view](context.Background(), c, testConfig())
			if err != nil {
				t.Fatal(err)
			}
			defer g.Close()
			h.Broadcast(view{N: 9})
			var fs []Frame[view]
			waitFor(t, "an update", func() bool { fs = append(fs, g.Updates()...); return len(fs) > 0 })
			if g.Player() != 3 || fs[0].Update.N != 9 {
				t.Fatalf("player %d, frame %+v", g.Player(), fs[0])
			}
		})
	}
}

// TestDroppedInputsDoNotPlayOut: inputs dropped while the game does not run
// leave the newest in use, so a held key stays held and a tap is gone.
func TestDroppedInputsDoNotPlayOut(t *testing.T) {
	q := inputQueue[int]{max: 16, target: inputTarget}
	q.push(1, 1)
	q.push(2, 0)
	q.push(3, 5)
	q.drop()
	if in, _ := q.next(); in != 5 {
		t.Errorf("after drop the input in use is %d, want the newest 5", in)
	}
	if in, seq := q.next(); in != 5 || seq != 0 {
		t.Errorf("then %d (seq %d), want 5 held and nothing new", in, seq)
	}
}

func TestADismissedGuestIsToldWhy(t *testing.T) {
	h := listen(t)
	g, id := join(t, h, 1)
	h.Dismiss(id, ReasonKicked)
	waitFor(t, "the guest to be told", func() bool { return g.Err() != nil })
	var re RejectError
	if !errors.As(g.Err(), &re) || re.Reason != ReasonKicked {
		t.Fatalf("err %v, want ReasonKicked", g.Err())
	}
}

func TestGuestsGetTheLastUpdateBeforeTheHostCloses(t *testing.T) {
	h := listen(t)
	g, _ := join(t, h, 1)
	h.Broadcast(view{N: 7})
	_ = h.Close()
	waitFor(t, "the end", func() bool { return g.Err() != nil })
	fs := g.Updates()
	if len(fs) == 0 || fs[len(fs)-1].Update.N != 7 {
		t.Fatalf("updates %+v: the last one was lost", fs)
	}
}

// A host with nothing new to send still keeps its guests: a turn-based
// game or a room's lobby may not change for minutes.
func TestAQuietHostKeepsItsGuests(t *testing.T) {
	h := listen(t)
	g, _ := join(t, h, 1)
	time.Sleep(3 * testConfig().Timeout)
	if err := g.Err(); err != nil {
		t.Fatalf("the guest gave up on a quiet host: %v", err)
	}
}
