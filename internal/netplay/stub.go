package netplay

// Contract stubs: replace this file with the real implementation.

import (
	"context"
	"net"

	"github.com/kaobei-alabo/you-be-the-ball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/internal/sim"
)

type host struct{}

func listen(HostConfig) (*Host, error)        { return nil, ErrNotImplemented }
func (*host) addr() net.Addr                  { return nil }
func (*host) poll() []GuestMsg                { return nil }
func (*host) welcome(GuestID, lobby.PlayerNo) {}
func (*host) reject(GuestID, Reason)          {}
func (*host) kick(GuestID)                    {}
func (*host) broadcast(Update)                {}
func (*host) setAnnounce(Announce)            {}
func (*host) close() error                    { return ErrNotImplemented }

type guest struct{}

func dial(context.Context, string) (*Guest, error) { return nil, ErrNotImplemented }
func (*guest) player() lobby.PlayerNo              { return 0 }
func (*guest) updates() []Update                   { return nil }
func (*guest) sendInput(sim.Input)                 {}
func (*guest) sendLobby(LobbyCmd)                  {}
func (*guest) err() error                          { return ErrNotImplemented }
func (*guest) close() error                        { return ErrNotImplemented }

type browser struct{}

func browse(context.Context, string) (*Browser, error) { return nil, ErrNotImplemented }
func (*browser) rooms() []Room                         { return nil }

func localIPv4() (string, error) { return "", ErrNotImplemented }
