package game

import (
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// TestQuickTapBetweenTicksReachesTheSim: a guest's press and release that
// both reach the host between two ticks must both reach its actor, one tick
// each [spec D15]. Taking only the newest keys would lose the press, and the
// sim launches on the press.
func TestQuickTapBetweenTicksReachesTheSim(t *testing.T) {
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

	g.SendInput(sim.Input{Fire: true})
	g.SendInput(sim.Input{})
	time.Sleep(100 * time.Millisecond) // both reach the host before its next tick

	fired := false
	for range 3 {
		r.lobby, r.match = r.host.pump(r.lobby, r.match, false)
		if r.match.ctrls[mine].Next(r.match.state).Fire {
			fired = true
		}
	}
	if !fired {
		t.Fatal("the press never reached the guest's actor")
	}
}
