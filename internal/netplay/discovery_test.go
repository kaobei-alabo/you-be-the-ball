package netplay

import (
	"context"
	"encoding/json"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestBrowserSeesThenForgetsRoom(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b, err := Browse(ctx, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h, err := Listen(HostConfig{Addr: "127.0.0.1:0", Broadcast: b.impl.addr().String()})
	if err != nil {
		t.Fatal(err)
	}
	a := Announce{HostChar: "cpn", Humans: 1, Seats: 4, Joinable: true}
	h.SetAnnounce(a)
	var rooms []Room
	waitFor(t, "room listed", time.Second, func() bool {
		rooms = b.Rooms()
		return len(rooms) == 1 && rooms[0].Announce == a
	})
	port := h.Addr().(*net.TCPAddr).Port
	if want := "127.0.0.1:" + strconv.Itoa(port); rooms[0].Addr != want {
		t.Fatalf("Addr = %q, want %q", rooms[0].Addr, want)
	}
	_ = h.Close()
	waitFor(t, "room forgotten", 3*tune.timeout, func() bool { return len(b.Rooms()) == 0 })
	cancel()
	select {
	case <-b.impl.done:
	case <-time.After(time.Second):
		t.Fatal("browser goroutine did not exit after ctx cancel")
	}
}

func TestBrowseBadAddr(t *testing.T) {
	if _, err := Browse(context.Background(), "nope:-1"); err == nil {
		t.Fatal("Browse accepted a bad address")
	}
}

func TestDecodeBeacon(t *testing.T) {
	good := beacon{Magic: magic, Version: Version, TCPPort: 42043,
		Announce: Announce{HostChar: "cpn", Humans: 2, Seats: 5, Joinable: true}}
	mut := func(f func(*beacon)) []byte {
		b := good
		f(&b)
		out, _ := json.Marshal(b)
		return out
	}
	tests := []struct {
		name string
		in   []byte
		ok   bool
	}{
		{"good", mut(func(*beacon) {}), true},
		{"magic", mut(func(b *beacon) { b.Magic = "nope" }), false},
		{"version", mut(func(b *beacon) { b.Version = "ybtb-lan-0" }), false},
		{"port 0", mut(func(b *beacon) { b.TCPPort = 0 }), false},
		{"port big", mut(func(b *beacon) { b.TCPPort = 70000 }), false},
		{"humans > seats", mut(func(b *beacon) { b.Humans = 9 }), false},
		{"negative", mut(func(b *beacon) { b.Humans = -1 }), false},
		{"long name", mut(func(b *beacon) { b.HostChar = strings.Repeat("x", 100) }), false},
		{"garbage", []byte("{"), false},
		{"oversize", append(mut(func(*beacon) {}), make([]byte, maxDatagram)...), false},
	}
	for _, tt := range tests {
		got, ok := decodeBeacon(tt.in)
		if ok != tt.ok {
			t.Errorf("%s: ok = %v, want %v", tt.name, ok, tt.ok)
		}
		if ok && got != good {
			t.Errorf("%s: got %+v", tt.name, got)
		}
	}
}

func TestBeaconRoundTrip(t *testing.T) {
	a := Announce{HostChar: "王", Humans: 1, Seats: 2}
	b, err := encodeBeacon(a, 1234)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := decodeBeacon(b)
	if !ok || got.Announce != a || got.TCPPort != 1234 {
		t.Fatalf("got %+v ok=%v", got, ok)
	}
}
