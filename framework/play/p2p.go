package play

import (
	"context"
	"fmt"
	"net"
	"sync"

	p2phost "github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
)

// ListenP2P serves a room on h: each incoming stream of protocol proto is
// one guest connection. Pass it to Listen. A game names its protocol with
// its version, so a guest of another build is not even connected.
func ListenP2P(h p2phost.Host, proto protocol.ID) net.Listener {
	l := &p2pListener{h: h, proto: proto, conns: make(chan net.Conn), done: make(chan struct{})}
	h.SetStreamHandler(proto, func(s network.Stream) {
		select {
		case l.conns <- streamConn{s}:
		case <-l.done:
			_ = s.Reset()
		}
	})
	return l
}

// DialP2P opens a guest connection to the room peer to serves on proto;
// pass it to Join.
func DialP2P(ctx context.Context, h p2phost.Host, to peer.AddrInfo, proto protocol.ID) (net.Conn, error) {
	if err := h.Connect(ctx, to); err != nil {
		return nil, fmt.Errorf("play: connect %s: %w", to.ID, err)
	}
	s, err := h.NewStream(ctx, to.ID, proto)
	if err != nil {
		return nil, fmt.Errorf("play: open stream to %s: %w", to.ID, err)
	}
	return streamConn{s}, nil
}

type p2pListener struct {
	h     p2phost.Host
	proto protocol.ID
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func (l *p2pListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

// Close stops accepting; the libp2p host itself stays open (its owner closes it).
func (l *p2pListener) Close() error {
	l.once.Do(func() {
		l.h.RemoveStreamHandler(l.proto)
		close(l.done)
	})
	return nil
}

func (l *p2pListener) Addr() net.Addr { return p2pAddr(l.h.ID().String()) }

type p2pAddr string

func (a p2pAddr) Network() string { return "libp2p" }
func (a p2pAddr) String() string  { return string(a) }

// streamConn is a libp2p stream as a net.Conn; streams already have
// Read, Write and deadlines.
type streamConn struct{ network.Stream }

func (c streamConn) LocalAddr() net.Addr  { return p2pAddr(c.Conn().LocalPeer().String()) }
func (c streamConn) RemoteAddr() net.Addr { return p2pAddr(c.Conn().RemotePeer().String()) }

// RemotePeer is the other end's identity, authenticated by libp2p.
func (c streamConn) RemotePeer() peer.ID { return c.Conn().RemotePeer() }

// PeerOf is the authenticated identity at the other end of a libp2p link
// (ListenP2P, DialP2P), or "" for any other connection, such as plain TCP,
// whose other end is whoever it says it is.
func PeerOf(c net.Conn) string {
	if a, ok := c.(interface{ RemotePeer() peer.ID }); ok {
		return a.RemotePeer().String()
	}
	return ""
}

// Close ends the stream, resetting it if a clean close fails so the other
// side is not left waiting.
func (c streamConn) Close() error {
	if err := c.Stream.Close(); err != nil {
		_ = c.Stream.Reset()
		return err
	}
	return nil
}
