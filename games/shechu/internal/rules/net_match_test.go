package rules_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/realtime"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
)

// The phases before the fight with the 社畜 given (line-up and 3-2-1),
// and the Ending, in frames, with room for joining.
const (
	preFight  = 6*60 + 120
	endFrames = 10*60 + 120
)

// fightSecs is the length of the fight the whole-match tests play: the
// match starts that long before 20:00 大樓熄燈 (or a 總公司 falls first).
func fightSecs() int {
	if testing.Short() {
		return 10
	}
	return 60
}

// framesFor is the frame budget of a match with secs of fight.
func framesFor(secs int) int { return preFight + secs*60 + endFrames + 600 }

// TestWholeMatchesOverTheNetwork: matches of 2, 4 and 6 players through
// framework/realtime, from the line-up to the result, every guest drawing
// through a view.Model: every picture a guest shows is the host's of the
// same tick; every guest ends on the host's final picture and result,
// having been given every event from its first frame on, in order; the
// result reads back; the host's sim keeps the hard rule every frame and no
// guest draws a point inside a solid.
func TestWholeMatchesOverTheNetwork(t *testing.T) {
	for _, n := range []int{2, 4, 6} {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			secs := fightSecs()
			d0 := view.DrawnCount()
			_, bad0 := view.GuardCount()
			run := playNet(t, netPlan{seats: n, startAt: 20*time.Minute - time.Duration(secs)*time.Second,
				maxFrames: framesFor(secs), views: true})
			checkEnd(t, run)
			for seat := 1; seat < n; seat++ {
				checkEvents(t, run, seat, run.current(seat), true)
			}
			if d := view.DrawnCount() - d0; d != 0 {
				t.Errorf("guests drew %d points inside a solid", d)
			}
			if _, bad := view.GuardCount(); bad != bad0 {
				t.Errorf("guests were sent %d points inside a solid", bad-bad0)
			}
			if n == 6 {
				logSizes(t, run)
			}
		})
	}
}

// TestAWholeMatchMeasured plays a whole 6-player match from 0:00 to its end
// over the network and logs the picture size and events per frame, typical
// and worst. It takes minutes, so it runs only with SHECHU_WHOLE=1.
func TestAWholeMatchMeasured(t *testing.T) {
	if os.Getenv("SHECHU_WHOLE") != "1" {
		t.Skip("set SHECHU_WHOLE=1 to play a whole 20-minute match")
	}
	run := playNet(t, netPlan{seats: 6, maxFrames: framesFor(20 * 60)})
	checkEnd(t, run)
	logSizes(t, run)
}

// TestGuestsComeAndGo: a 3v3 in which one guest joins after the fight has
// begun, one drops for a few seconds and comes back, and one leaves for
// good. A seat with no player is 去開會 (HeroAway) until it joins, within
// 3.5 s of a drop and until it is back; a returning player gets a new link
// that is shown the host's pictures from then on; nobody draws a 社畜 at a
// meeting once its fade is over; the match still ends for everyone left
// on the host's final picture and result.
func TestGuestsComeAndGo(t *testing.T) {
	secs := 20
	plan := netPlan{seats: 6, startAt: 20*time.Minute - time.Duration(secs)*time.Second,
		joinAt: map[int]int{1: 5 * 60}, dropAt: map[int]int{2: 3 * 60, 3: 4 * 60}, backAt: map[int]int{2: 7 * 60},
		maxFrames: framesFor(secs), views: true}
	run := playNet(t, plan)
	checkEnd(t, run)
	fightTick := uint32(0)
	if run.fightAt >= 0 {
		fightTick = firstFightTick(run)
	}
	at := func(rel int) uint32 { return fightTick + uint32(rel) }
	// The late one: away from the start until it joined, then back.
	checkAway(t, run, 1, at(0), at(5*60), true)
	checkAway(t, run, 1, at(5*60+120), at(secs*60), false)
	// The one that came back: away within 3.5 s of the drop, back 2 s after.
	checkAway(t, run, 2, at(3*60+210), at(7*60), true)
	checkAway(t, run, 2, at(7*60+120), at(secs*60), false)
	// The one that left: away from 3.5 s after the drop to the end.
	checkAway(t, run, 3, at(4*60+210), at(secs*60), true)
	if n := len(run.links[2]); n != 2 {
		t.Fatalf("seat 2 had %d links, want 2", n)
	}
	checkEvents(t, run, 2, run.links[2][1], true)
	checkEvents(t, run, 2, run.links[2][0], false)
	if run.drawnAway > 0 {
		t.Errorf("guests drew a 社畜 at its meeting in %d frames", run.drawnAway)
	}
}

// TestA1v1GuestLeavingForfeits: in a 1v1 the guest leaves for good; 15 s
// later its team forfeits, and the host's result, sent to nobody, says so.
func TestA1v1GuestLeavingForfeits(t *testing.T) {
	secs := 40
	run := playNet(t, netPlan{seats: 2, startAt: 20*time.Minute - time.Duration(secs)*time.Second,
		dropAt: map[int]int{1: 60}, maxFrames: framesFor(secs)})
	if !run.over {
		t.Fatal("the match never ended")
	}
	r, err := rules.DecodeResult(run.result)
	if err != nil {
		t.Fatal(err)
	}
	if r.Reason != "forfeit" || r.Winner != "blue" {
		t.Errorf("ended %q, won by %q; want a forfeit won by blue (seat 0)", r.Reason, r.Winner)
	}
	// Away from the drop (1 s into the fight, seen within 3.5 s) for 15 s.
	if away := run.endAt - run.fightAt - 60; away < 15*60-2 || away > 15*60+210 { // a frame either way: when the leave is read
		t.Errorf("forfeited %.1f s after the guest left, want 15 s (+ up to 3.5 s to notice)", float64(away)/60)
	}
}

// TestTheHostLeaving: when the host leaves in the middle of the fight, the
// match is over for every guest without a result, as the framework says
// (realtime.ErrHostLeft; there is no host handover).
func TestTheHostLeaving(t *testing.T) {
	secs := 30
	run := playNet(t, netPlan{seats: 4, startAt: 20*time.Minute - time.Duration(secs)*time.Second,
		hostLeave: 2 * 60, maxFrames: preFight + 2*60 + 6*60})
	for seat := 1; seat < 4; seat++ {
		l := run.current(seat)
		if !errors.Is(l.err, realtime.ErrHostLeft) {
			t.Errorf("seat %d: Frame ended with %v, want ErrHostLeft", seat, l.err)
		}
		if l.over || l.result != nil {
			t.Errorf("seat %d: over %v with result %q, want neither", seat, l.over, l.result)
		}
		if l.frames == 0 {
			t.Errorf("seat %d never saw a picture", seat)
		}
	}
}

// firstFightTick is the tick of the host's first fight picture.
func firstFightTick(run *netRun) uint32 {
	ticks := make([]uint32, 0, len(run.hostPics))
	for tk := range run.hostPics {
		ticks = append(ticks, tk)
	}
	slices.Sort(ticks)
	// The fight began fightAt frames in; a tick a frame from the first.
	return ticks[0] + uint32(run.fightAt)
}

// checkAway holds that seat's 社畜 is (or is not) away in every host
// picture of ticks [from, to).
func checkAway(t *testing.T, run *netRun, seat int, from, to uint32, want bool) {
	t.Helper()
	away := map[uint32]bool{}
	for _, tk := range run.awayTicks[seat] {
		away[tk] = true
	}
	wrong := 0
	for tk := from; tk < to; tk++ {
		if _, pictured := run.hostPics[tk]; pictured && away[tk] != want {
			wrong++
		}
	}
	if wrong > 0 {
		t.Errorf("seat %d: %d pictures of ticks %d..%d not away=%v", seat, wrong, from, to, want)
	}
}

// checkEnd holds that the match ended and every guest still there ended on
// the host's final picture and result, and that the result reads back to
// the same JSON.
func checkEnd(t *testing.T, run *netRun) {
	t.Helper()
	if run.solidErr != nil || run.mismatch > 0 {
		t.Errorf("hard rule %v; %d guest pictures differ from the host's", run.solidErr, run.mismatch)
	}
	if !run.over || len(run.result) == 0 {
		t.Fatalf("the match did not end in %d frames (phase %d, tick %d)", run.frames, run.final.Phase, run.final.Tick)
	}
	final := picHash(t, &run.final)
	for seat := 1; seat < run.plan.seats; seat++ {
		l := run.current(seat)
		if l == nil || l.err != nil {
			continue // gone for good
		}
		if !l.over || string(l.result) != string(run.result) {
			t.Errorf("seat %d: over %v, result %s; host %s", seat, l.over, l.result, run.result)
		}
		if picHash(t, &l.last) != final {
			t.Errorf("seat %d ended on tick %d, the host on %d: not the same picture", seat, l.last.Tick, run.final.Tick)
		}
	}
	r, err := rules.DecodeResult(run.result)
	if err != nil {
		t.Fatal(err)
	}
	again, err := json.Marshal(r)
	if err != nil || string(again) != string(run.result) {
		t.Errorf("the result does not round-trip:\n%s\n%s", run.result, again)
	}
	if len(r.Seats) != run.plan.seats || len(r.Teams) != run.plan.seats || r.MVP < -1 || r.MVP >= run.plan.seats { // -1: nobody scored (本月從缺)
		t.Errorf("result %+v for %d seats", r, run.plan.seats)
	}
}

// checkEvents holds that a link was given the host's events, in order and
// none twice or lost, from its first frame: a run of the host's that ends
// at the host's last if the link saw the end.
func checkEvents(t *testing.T, run *netRun, seat int, l *link, toEnd bool) {
	t.Helper()
	got, all := l.evs, run.hostEvs
	if len(got) == 0 {
		if len(all) > 0 && toEnd {
			t.Errorf("seat %d was given no event", seat)
		}
		return
	}
	if toEnd {
		if len(got) > len(all) || !slices.Equal(got, all[len(all)-len(got):]) {
			t.Errorf("seat %d: its %d events are not the host's last %d", seat, len(got), len(got))
		}
		return
	}
	for k := 0; k+len(got) <= len(all); k++ {
		if all[k] == got[0] && slices.Equal(got, all[k:k+len(got)]) {
			return
		}
	}
	t.Errorf("seat %d: its %d events are not a run of the host's", seat, len(got))
}

// logSizes logs what the host sent each frame of the fight: the gob size
// of its picture and events through one encoder, the events, and the bytes
// a guest read off its link (framing and heartbeats included).
func logSizes(t *testing.T, run *netRun) {
	t.Helper()
	b, e := stats(run.picBytes), stats(run.evCounts)
	guests := 0
	for seat := 1; seat < run.plan.seats; seat++ {
		guests += len(run.links[seat])
	}
	wire := float64(run.bytes.Load()) / float64(max(guests, 1)) / float64(max(run.frames, 1))
	t.Logf("%d fight frames: frame bytes mean %d, median %d, p99 %d, worst %d; events a frame mean %.1f, median %d, p99 %d, worst %d; a guest read %.0f B a frame",
		len(run.picBytes), b.mean, b.p50, b.p99, b.max, e.meanF, e.p50, e.p99, e.max, wire)
	if b.max > 1700 {
		t.Errorf("the largest frame was %d B, budget 1.7 KB (architecture 5.5)", b.max)
	}
}

// stat is a summary of a list of numbers.
type stat struct {
	mean, p50, p99, max int
	meanF               float64
}

func stats(xs []int) stat {
	if len(xs) == 0 {
		return stat{}
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	sum := 0
	for _, x := range s {
		sum += x
	}
	return stat{mean: sum / len(s), meanF: float64(sum) / float64(len(s)), p50: s[len(s)/2], p99: s[len(s)*99/100], max: s[len(s)-1]}
}
