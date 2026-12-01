package game

import (
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// TestLANMatchEndToEnd plays a short match over loopback: the host steps
// the sim and broadcasts every tick, the guest's view follows within a few
// ticks, and the guest's keys move its own employee.
func TestLANMatchEndToEnd(t *testing.T) {
	r := newLANRig(t, 4)
	g, err := r.dial(true)
	if err != nil {
		t.Fatal(err)
	}
	g.SendLobby(netplay.LobbyCmd{Op: netplay.OpSetReady, Ready: true})
	r.until(true, "ready", func() bool { return lobby.CanStart(r.lobby) })
	lm, err := lobby.Start(r.lobby, lobby.Host)
	if err != nil {
		t.Fatal(err)
	}
	if r.match, err = newMatch(r.chars, 11, lm); err != nil {
		t.Fatal(err)
	}
	mine, _ := lm.ActorOf(g.Player())
	start := r.match.state.Actors[mine].Pos

	var gv guestView
	for tick := 0; tick < 2*sim.TPS; tick++ { // the 3-2-1 countdown: inner may move
		g.SendInput(sim.Input{Right: true})
		r.lobby, r.match = r.host.pump(r.lobby, r.match, false)
		var evs []sim.Event
		r.match, evs = r.match.advance(false)
		r.host.broadcast(netplay.ScreenPlay, r.lobby, r.match, evs)
		time.Sleep(time.Second / sim.TPS / 4) // 4x real time
		gv, _ = gv.tick(g.Updates())
	}
	time.Sleep(50 * time.Millisecond)
	gv, _ = gv.tick(g.Updates())

	if gv.screen != netplay.ScreenPlay {
		t.Fatalf("guest screen %v, want play", gv.screen)
	}
	if lag := r.match.state.Tick - gv.state.Tick; lag < 0 || lag > paceCatchUp {
		t.Fatalf("guest shows tick %d, host is at %d", gv.state.Tick, r.match.state.Tick)
	}
	if a, ok := gv.me(g.Player()); !ok || a != mine {
		t.Fatalf("guest thinks it plays %d (%v), want %d", a, ok, mine)
	}
	host, seen := r.match.state.Actors[mine].Pos, gv.state.Actors[mine].Pos
	if host.X <= start.X {
		t.Fatalf("holding → did not move the guest's actor: %v → %v", start, host)
	}
	if seen.X <= start.X {
		t.Fatalf("the guest does not see its own move: %v → %v", start, seen)
	}
}
