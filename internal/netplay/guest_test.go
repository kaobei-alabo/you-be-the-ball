package netplay

import (
	"context"
	"encoding/gob"
	"net"
	"strconv"
	"testing"
	"time"
)

// fakeHost accepts one guest, exchanges hello and welcomes it, then hands
// the connection to the test.
func fakeHost(t *testing.T) (string, <-chan rawPeer) {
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
		if p.dec.Decode(&hi) != nil || p.enc.Encode(hello{Version: Version}) != nil {
			return
		}
		if p.enc.Encode(toGuest{Kind: gWelcome, Player: 4}) != nil {
			return
		}
		ch <- p
	}()
	return ln.Addr().String(), ch
}

func TestHostSilentIsHostLost(t *testing.T) {
	addr, ch := fakeHost(t)
	g, err := Dial(context.Background(), addr)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	p := <-ch
	defer p.conn.Close()
	if g.Player() != 4 {
		t.Fatalf("Player = %d", g.Player())
	}
	waitFor(t, "host lost", 3*tune.timeout, func() bool { return g.Err() != nil })
	if reasonOf(g.Err()) != ReasonHostLost {
		t.Fatalf("Err = %v, want ReasonHostLost", g.Err())
	}
}

func TestHostVanishIsHostLost(t *testing.T) {
	addr, ch := fakeHost(t)
	g, err := Dial(context.Background(), addr)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	p := <-ch
	_ = p.conn.Close()
	waitFor(t, "host lost", time.Second, func() bool { return g.Err() != nil })
	if reasonOf(g.Err()) != ReasonHostLost {
		t.Fatalf("Err = %v, want ReasonHostLost", g.Err())
	}
	returnsWithin(t, "Guest.Close", time.Second, func() { _ = g.Close() })
}

func TestGuestDropsInvalidUpdate(t *testing.T) {
	addr, ch := fakeHost(t)
	g, err := Dial(context.Background(), addr)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	p := <-ch
	defer p.conn.Close()
	bad := Update{Seq: 1, Screen: ScreenPlay} // no Match
	good := Update{Seq: 2, Screen: ScreenLobby}
	for _, u := range []Update{bad, good} {
		if err := p.enc.Encode(toGuest{Kind: gUpdate, Update: &u}); err != nil {
			t.Fatal(err)
		}
	}
	var got []Update
	waitFor(t, "good update", time.Second, func() bool {
		got = append(got, g.Updates()...)
		return len(got) > 0
	})
	if len(got) != 1 || got[0].Seq != 2 {
		t.Fatalf("got %+v, want only Seq 2", got)
	}
}

func TestDialWaitsBoundedByTimeout(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() { // accept but never answer
		c, err := ln.Accept()
		if err == nil {
			defer c.Close()
			time.Sleep(3 * tune.timeout)
		}
	}()
	start := time.Now()
	if _, err := Dial(context.Background(), ln.Addr().String()); err == nil {
		t.Fatal("Dial succeeded against a mute host")
	}
	if el := time.Since(start); el > 2*tune.timeout {
		t.Fatalf("Dial took %v, want about %v", el, tune.timeout)
	}
}

func TestDialHonoursContext(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := Dial(ctx, ln.Addr().String()); err == nil {
		t.Fatal("Dial succeeded")
	}
	if el := time.Since(start); el > tune.timeout/2 {
		t.Fatalf("Dial ignored ctx: took %v", el)
	}
}

func TestDialRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	if _, err := Dial(context.Background(), addr); err == nil {
		t.Fatal("Dial to a closed port succeeded")
	}
}

func TestDialAddr(t *testing.T) {
	def := ":" + strconv.Itoa(Port)
	tests := []struct{ in, want string }{
		{"192.168.1.5", "192.168.1.5" + def},
		{"192.168.1.5:9000", "192.168.1.5:9000"},
		{" 10.0.0.2 ", "10.0.0.2" + def},
		{"::1", "[::1]" + def},
		{"[::1]:7", "[::1]:7"},
	}
	for _, tt := range tests {
		if got := dialAddr(tt.in); got != tt.want {
			t.Errorf("dialAddr(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
