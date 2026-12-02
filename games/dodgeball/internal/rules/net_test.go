package rules

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/realtime"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// TestAMatchOverTheNetwork plays a whole match between a host and a guest
// over TCP, the way the app runs it: both see the same end and result.
func TestAMatchOverTheNetwork(t *testing.T) {
	if testing.Short() {
		t.Skip("plays a whole match")
	}
	s := setup([]string{"mia", "ziv"}, 2)
	o := realtime.Options{Version: realtime.Wire(Info)}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h, err := realtime.NewHost(ln, game.RealtimeGame[View, Input, Event](newGame(t)), s, o)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	joined := make(chan error, 1)
	var g *realtime.Guest[View, Input, Event]
	go func() {
		var err error
		g, err = realtime.Join[View, Input, Event](ctx, c, s, s.Seats[1].Peer, o)
		joined <- err
	}()
	for waiting := true; waiting; { // the host welcomes the guest as it plays
		select {
		case err := <-joined:
			if err != nil {
				t.Fatal(err)
			}
			waiting = false
		default:
			h.Frame(Input{})
			time.Sleep(time.Millisecond)
		}
	}
	defer g.Close()

	var hostView, guestView View
	var hostResult, guestResult []byte
	var hostOver, guestOver bool
	launches := 0
	deadline := time.Now().Add(time.Minute)
	for !(hostOver && guestOver) {
		if time.Now().After(deadline) {
			t.Fatalf("no end within a minute: host over %v at tick %d, guest over %v at tick %d",
				hostOver, hostView.State.Tick, guestOver, guestView.State.Tick)
		}
		hostView, _, hostOver, hostResult = h.Frame(Input{})
		v, evs, _, over, res, err := g.Frame(Input{Left: true})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range evs {
			if _, ok := e.(sim.EvLaunch); ok {
				launches++
			}
		}
		guestView, guestOver, guestResult = v, over, res
		time.Sleep(100 * time.Microsecond)
	}
	if guestView.State.Tick != hostView.State.Tick || guestView.State.Result != hostView.State.Result {
		t.Errorf("guest ended at tick %d with %d, host at %d with %d",
			guestView.State.Tick, guestView.State.Result, hostView.State.Tick, hostView.State.Result)
	}
	if string(guestResult) != string(hostResult) || len(hostResult) == 0 {
		t.Errorf("results differ:\nhost  %s\nguest %s", hostResult, guestResult)
	}
	if launches == 0 {
		t.Error("the guest heard no throw all match")
	}
	if len(guestView.Chars) != 5 || guestView.Chars[1] != "ziv" {
		t.Errorf("guest sees cast %v", guestView.Chars)
	}
}
