package netplay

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

// P2PProtocol is the libp2p protocol a room is served on. It carries the
// same gob stream as the TCP transport, so only how a connection is opened
// differs [spec P1: libp2p at 60 fps].
const P2PProtocol = protocol.ID("/you-be-the-ball/netplay/" + Version)

// ListenP2P serves rooms on h: each incoming P2PProtocol stream is one
// guest connection. Pass it as HostConfig.Listener.
func ListenP2P(h p2phost.Host) net.Listener {
	l := &p2pListener{h: h, conns: make(chan net.Conn), done: make(chan struct{})}
	h.SetStreamHandler(P2PProtocol, func(s network.Stream) {
		select {
		case l.conns <- streamConn{s}:
		case <-l.done:
			_ = s.Reset()
		}
	})
	return l
}

// DialP2P opens a guest connection to the room served by peer to; pass it
// to Join.
func DialP2P(ctx context.Context, h p2phost.Host, to peer.AddrInfo) (net.Conn, error) {
	if err := h.Connect(ctx, to); err != nil {
		return nil, fmt.Errorf("netplay: connect %s: %w", to.ID, err)
	}
	s, err := h.NewStream(ctx, to.ID, P2PProtocol)
	if err != nil {
		return nil, fmt.Errorf("netplay: open stream to %s: %w", to.ID, err)
	}
	return streamConn{s}, nil
}

type p2pListener struct {
	h     p2phost.Host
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
		l.h.RemoveStreamHandler(P2PProtocol)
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

// Close ends the stream, resetting it if a clean close fails so the other
// side is not left waiting.
func (c streamConn) Close() error {
	if err := c.Stream.Close(); err != nil {
		_ = c.Stream.Reset()
		return err
	}
	return nil
}
