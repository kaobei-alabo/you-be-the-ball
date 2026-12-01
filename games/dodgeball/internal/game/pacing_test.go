package game

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestPaceCount(t *testing.T) {
	cases := []struct {
		queued, want int
	}{
		{0, 0},   // nothing to show
		{1, 0},   // only the buffer: hold
		{2, 1},   // steady state: one in, one out
		{3, 2},   // a small burst: one extra per frame until the buffer is back
		{4, 2},   // the same, from further behind
		{5, 4},   // fell behind: jump, keep one
		{60, 59}, // a one-second stall
	}
	for _, c := range cases {
		if got := paceCount(c.queued); got != c.want {
			t.Errorf("paceCount(%d) = %d, want %d", c.queued, got, c.want)
		}
	}
}

// TestPaceSteadyDelay: with one update arriving per frame the guest shows
// every update exactly once and stays paceBuffer behind.
func TestPaceSteadyDelay(t *testing.T) {
	var queue []netplay.Update
	shown := 0
	for seq := uint64(1); seq <= 100; seq++ {
		queue = append(queue, netplay.Update{Seq: seq})
		u, _, rest, ok := consume(queue, paceCount(len(queue)))
		queue = rest
		if !ok {
			continue
		}
		shown++
		if lag := seq - u.Seq; lag != paceBuffer {
			t.Fatalf("frame %d shows seq %d, lag %d, want %d", seq, u.Seq, lag, paceBuffer)
		}
	}
	if shown != 100-paceBuffer {
		t.Fatalf("shown %d updates, want %d", shown, 100-paceBuffer)
	}
}

func TestConsumeKeepsEveryEvent(t *testing.T) {
	ev := func(n int) []sim.Event { return []sim.Event{sim.EvCountdown{N: n}} }
	queue := []netplay.Update{
		{Seq: 1, Match: &netplay.MatchView{Events: ev(3)}},
		{Seq: 2}, // a lobby update carries no match
		{Seq: 3, Match: &netplay.MatchView{Events: ev(2)}},
		{Seq: 4, Match: &netplay.MatchView{Events: ev(1)}},
	}
	u, evs, rest, ok := consume(queue, 3)
	if !ok || u.Seq != 3 || len(rest) != 1 || rest[0].Seq != 4 {
		t.Fatalf("consume = seq %d, rest %v, ok %v", u.Seq, rest, ok)
	}
	if len(evs) != 2 || evs[0] != (sim.EvCountdown{N: 3}) || evs[1] != (sim.EvCountdown{N: 2}) {
		t.Fatalf("events = %v, want countdown 3 then 2", evs)
	}
	if _, _, rest, ok := consume(queue, 0); ok || len(rest) != len(queue) {
		t.Fatal("consume(0) must hold the queue")
	}
	if u, _, rest, ok := consume(queue, 99); !ok || u.Seq != 4 || len(rest) != 0 {
		t.Fatal("consume(n > len) must take everything")
	}
}

// TestPacingDrainsBackAfterABurst: after a Wi-Fi burst leaves updates queued,
// a guest that then receives one update per frame must get back to holding
// only paceBuffer within half a second; each extra update held is a frame of
// delay the guest would otherwise keep for good [spec D16].
func TestPacingDrainsBackAfterABurst(t *testing.T) {
	for burst := paceBuffer + 1; burst <= paceCatchUp; burst++ {
		queued := burst
		for range sim.TPS / 2 {
			queued++ // this frame's update
			queued -= paceCount(queued)
		}
		if queued > paceBuffer {
			t.Errorf("after a burst of %d, %d updates are still held half a second later; want %d", burst, queued, paceBuffer)
		}
	}
}
