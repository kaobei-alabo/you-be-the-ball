package view

import (
	"testing"
	"time"
)

// drawsAt feeds q Draws for secs seconds at detail, every interval of
// fast length except one in each slowEvery (0: none), which is slow long;
// it returns the times Draw said to fall.
func drawsAt(q *Quality, from time.Duration, secs float64, detail int, fast, slow time.Duration, slowEvery int) (end time.Duration, falls []time.Duration) {
	now := from
	for i := 0; now < from+time.Duration(secs*float64(time.Second)); i++ {
		if slowEvery > 0 && i%slowEvery == slowEvery-1 {
			now += slow
		} else {
			now += fast
		}
		if q.Draw(now, detail) {
			falls = append(falls, now)
		}
	}
	return now, falls
}

// TestQualityFallsOnce: the larger picture is dropped when a tenth of the
// Draw intervals of 5 s are over 20 ms, and only then; it is said once a
// run; pauses, the smaller picture and short bad moments decide nothing.
func TestQualityFallsOnce(t *testing.T) {
	const ms = time.Millisecond
	cases := []struct {
		name      string
		secs      float64
		detail    int
		fast      time.Duration
		slow      time.Duration
		slowEvery int
		fall      bool
	}{
		{"smooth 60 fps", 20, 2, 16 * ms, 0, 0, false},
		{"every 12th slow (8%)", 20, 2, 16 * ms, 25 * ms, 12, false},
		{"every 8th slow (12%)", 20, 2, 16 * ms, 25 * ms, 8, true},
		{"steady 42 fps", 20, 2, 24 * ms, 0, 0, true},
		{"slow at k = 1", 20, 1, 24 * ms, 0, 0, false},
		{"slow but under 5 s", 4.5, 2, 24 * ms, 0, 0, false},
		{"just over 20 ms is slow", 20, 2, 21 * ms, 0, 0, true},
		{"exactly 20 ms is not", 20, 2, 20 * ms, 0, 0, false},
		{"pauses are not slowness", 20, 2, 16 * ms, 2 * time.Second, 20, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var q Quality
			_, falls := drawsAt(&q, time.Second, c.secs, c.detail, c.fast, c.slow, c.slowEvery)
			if got := len(falls) > 0; got != c.fall {
				t.Fatalf("fell %v (at %v), want %v", got, falls, c.fall)
			}
			if len(falls) > 1 {
				t.Errorf("said to fall %d times", len(falls))
			}
			if c.fall && falls[0] < time.Second+QualityWindow {
				t.Errorf("fell at %v, before the window was watched whole", falls[0])
			}
			if q.Fell() != c.fall {
				t.Errorf("Fell() = %v", q.Fell())
			}
		})
	}
}

// TestQualityForgetsTheOldWindow: a bad stretch that has left the window
// no longer counts, and once fallen nothing more is said, even if the
// player chooses the larger picture again and it is slow again.
func TestQualityForgetsTheOldWindow(t *testing.T) {
	const ms = time.Millisecond
	var q Quality
	// Two bad stretches of 0.6 s, 5.5 s apart: each is about 7% of a
	// window, both together would be 13%, but never in one window.
	var falls []time.Duration
	end := time.Duration(0)
	for _, part := range []struct {
		secs float64
		dt   time.Duration
	}{{0.6, 30 * ms}, {5, 16 * ms}, {0.6, 30 * ms}, {8, 16 * ms}} {
		var more []time.Duration
		end, more = drawsAt(&q, end, part.secs, 2, part.dt, 0, 0)
		falls = append(falls, more...)
	}
	if len(falls) != 0 {
		t.Fatalf("fell at %v for bad stretches that were never in one window", falls)
	}
	end, falls = drawsAt(&q, end, 6, 2, 30*ms, 0, 0)
	if len(falls) != 1 {
		t.Fatalf("a slow 6 s fell %d times, want once", len(falls))
	}
	_, falls = drawsAt(&q, end, 10, 2, 30*ms, 0, 0)
	if len(falls) != 0 {
		t.Errorf("said again after the menu brought k = 2 back: %v", falls)
	}
}

// TestQualityAllocatesNothing: a Draw costs no allocation.
func TestQualityAllocatesNothing(t *testing.T) {
	var q Quality
	now := time.Duration(0)
	if a := testing.AllocsPerRun(1000, func() { now += 17 * time.Millisecond; q.Draw(now, 2) }); a != 0 {
		t.Errorf("%.1f allocations a Draw", a)
	}
}

// TestQualityNewClock: a new match's screen counts its times from 0 again;
// after NewClock, slow Draws of the last match (not enough to fall) are no
// part of the new window, so smooth Draws in the new match never fall.
func TestQualityNewClock(t *testing.T) {
	var q Quality
	for at := time.Duration(0); at < 4900*time.Millisecond; at += 30 * time.Millisecond {
		if q.Draw(at, 2) {
			t.Fatal("fell before a whole window")
		}
	}
	q.NewClock()
	for at := time.Duration(0); at < 8*time.Second; at += 10 * time.Millisecond {
		if q.Draw(at, 2) {
			t.Fatalf("fell at %v of smooth Draws, from the last match's slow ones", at)
		}
	}
}
