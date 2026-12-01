package game

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func playUpdate(seq uint64, tick int, evs ...sim.Event) netplay.Update {
	return netplay.Update{Seq: seq, Screen: netplay.ScreenPlay, Match: &netplay.MatchView{
		State:  sim.State{Tick: tick},
		Events: evs,
		Seats:  []netplay.Seat{{Actor: 1, Player: lobby.Host}, {Actor: 4, Player: 2}},
	}}
}

func TestGuestViewShowsFirstUpdateAtOnce(t *testing.T) {
	v, _ := guestView{}.tick([]netplay.Update{{Seq: 1, Screen: netplay.ScreenLobby}})
	if !v.seen || v.screen != netplay.ScreenLobby || len(v.queue) != 0 {
		t.Fatalf("first update not shown: %+v", v)
	}
}

func TestGuestViewPacesAndKeepsEvents(t *testing.T) {
	v, _ := guestView{}.tick([]netplay.Update{playUpdate(1, 1)})
	// a burst of three: one is shown, two stay queued, no event is lost
	v, evs := v.tick([]netplay.Update{
		playUpdate(2, 2, sim.EvCountdown{N: 3}),
		playUpdate(3, 3, sim.EvCountdown{N: 2}),
		playUpdate(4, 4),
	})
	if v.state.Tick != 2 || len(v.queue) != 2 || len(evs) != 1 {
		t.Fatalf("after burst: tick %d, queued %d, events %v", v.state.Tick, len(v.queue), evs)
	}
	v, evs = v.tick(nil)
	if v.state.Tick != 3 || len(evs) != 1 || evs[0] != (sim.EvCountdown{N: 2}) {
		t.Fatalf("next frame: tick %d, events %v", v.state.Tick, evs)
	}
	v, _ = v.tick(nil) // only the buffer left: hold
	if v.state.Tick != 3 {
		t.Fatalf("held frame moved to tick %d", v.state.Tick)
	}
	if a, ok := v.me(2); !ok || a != 4 {
		t.Fatalf("me(2) = %d, %v", a, ok)
	}
	if _, ok := v.me(3); ok {
		t.Fatal("me(3) should have no actor")
	}
}

func TestGuestViewDoesNotAliasQueue(t *testing.T) {
	v, _ := guestView{}.tick([]netplay.Update{playUpdate(1, 1)})
	v, _ = v.tick([]netplay.Update{playUpdate(2, 2), playUpdate(3, 3)})
	old := v
	_, _ = v.tick([]netplay.Update{playUpdate(4, 4)})
	if len(old.queue) != 1 || old.queue[0].Seq != 3 {
		t.Fatalf("tick modified an older view's queue: %+v", old.queue)
	}
}
