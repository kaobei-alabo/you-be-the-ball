package netplay

import (
	"context"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	p2phost "github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func newPeer(t *testing.T, listen string) p2phost.Host {
	t.Helper()
	h, err := libp2p.New(libp2p.ListenAddrStrings(listen), libp2p.DisableRelay())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// TestRoomOverLibp2p plays the same protocol as over TCP, on a libp2p stream
// over each transport: join, welcome, keys up, updates down, room closed.
func TestRoomOverLibp2p(t *testing.T) {
	for name, listen := range map[string]string{
		"tcp":  "/ip4/127.0.0.1/tcp/0",
		"quic": "/ip4/127.0.0.1/udp/0/quic-v1",
	} {
		t.Run(name, func(t *testing.T) {
			hostPeer, guestPeer := newPeer(t, listen), newPeer(t, listen)
			h, err := Listen(HostConfig{Listener: ListenP2P(hostPeer), Broadcast: "-"})
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close()

			ch := make(chan dialResult, 1)
			go func() {
				ctx := context.Background()
				c, err := DialP2P(ctx, guestPeer, peer.AddrInfo{ID: hostPeer.ID(), Addrs: hostPeer.Addrs()})
				if err != nil {
					ch <- dialResult{err: err}
					return
				}
				g, err := Join(ctx, c)
				ch <- dialResult{g, err}
			}()
			m, _ := pollUntil(t, h, MsgJoin)
			h.Welcome(m.Guest, 2)
			r := <-ch
			if r.err != nil {
				t.Fatal("join over libp2p:", r.err)
			}
			g := r.g
			if g.Player() != 2 {
				t.Fatal("welcomed as", g.Player())
			}

			g.SendInput(sim.Input{Left: true})
			if in, _ := pollUntil(t, h, MsgInput); !in.Input.Left {
				t.Fatal("keys did not arrive:", in.Input)
			}

			st := newState(t, 3)
			h.Broadcast(Update{Screen: ScreenPlay, Match: &MatchView{State: st, Events: []sim.Event{sim.EvGo{}}}})
			var got []Update
			waitFor(t, "an update", 2*time.Second, func() bool { got = append(got, g.Updates()...); return len(got) > 0 })
			if got[0].Match == nil || len(got[0].Match.State.Actors) != len(st.Actors) || len(got[0].Match.Events) != 1 {
				t.Fatalf("update arrived as %+v", got[0])
			}

			returnsWithin(t, "close", 2*time.Second, func() { _ = h.Close() })
			waitFor(t, "the guest to see the room close", 2*time.Second, func() bool { return g.Err() != nil })
			if reasonOf(g.Err()) != ReasonHostClosed {
				t.Fatal("guest saw", g.Err(), "not the room closing")
			}
		})
	}
}
