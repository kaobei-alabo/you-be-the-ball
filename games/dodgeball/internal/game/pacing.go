package game

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// The host sends one Update per tick (60 Hz), but Wi-Fi delivers them in
// bursts: nothing for 30 ms, then three at once. A guest therefore keeps
// the updates it has not shown yet in a queue, and every frame decides how
// many of them to consume [spec 19.1 L6].

// paceCount returns how many queued updates the guest should consume this
// frame. queued is the number waiting (oldest first). 0 means "keep showing
// the current picture"; queued means "jump to the newest".
//
// Trade-off: consuming everything at once gives the lowest delay but makes
// motion stutter after a burst; holding a small buffer (1-2 updates) is
// smooth but adds 16-33 ms of delay; when the queue grows long (the guest
// fell behind) it must catch up quickly or the delay keeps growing.
func paceCount(queued int) int {
	switch {
	case queued > paceCatchUp:
		return queued - paceBuffer // fell behind: jump to the newest, keep the buffer
	case queued > paceBuffer+1:
		// A little behind, e.g. after a burst: one extra per frame until the
		// buffer is back. Taking only one here would never drain the queue,
		// since one more arrives each frame [spec D16].
		return 2
	case queued > paceBuffer:
		return 1 // steady: advance in step with the host
	default:
		return 0 // buffer not filled yet: hold the current picture
	}
}

// Pacing knobs, to tune after playtests: keep paceBuffer updates in hand
// (each adds ~16 ms of delay) and catch up once more than paceCatchUp wait.
const (
	paceBuffer  = 1
	paceCatchUp = 4
)

// consume takes the first n updates off queue and returns the newest of
// them plus every event they carried, so no sound or effect is skipped.
// ok is false when n is 0 or the queue is empty.
func consume(queue []netplay.Update, n int) (shown netplay.Update, events []sim.Event, rest []netplay.Update, ok bool) {
	n = min(n, len(queue))
	if n <= 0 {
		return netplay.Update{}, nil, queue, false
	}
	for _, u := range queue[:n] {
		if u.Match != nil {
			events = append(events, u.Match.Events...)
		}
	}
	return queue[n-1], events, queue[n:], true
}
