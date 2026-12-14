package view

import (
	"math"
	"testing"
	"time"
)

// TestRenderClock drives the clock at 60 frames a second against pictures
// that arrive in different rhythms. Always: it never runs backwards and
// never passes the newest tick. Once settled in a steady rhythm it sits
// RenderDelay behind the newest picture's arrival, within ClockSlack plus a
// frame.
func TestRenderClock(t *testing.T) {
	const frame = time.Second / 60
	tests := []struct {
		name string
		// arrivals is how many pictures arrive before frame i.
		arrivals func(i int) int
		// steady is whether the clock must sit RenderDelay behind at the end.
		steady bool
	}{
		{"steady", func(int) int { return 1 }, true},
		{"0/1/2 pictures per Update", func(i int) int { return []int{0, 2, 1}[i%3] }, true},
		{"bursts of 4", func(i int) int { return map[bool]int{true: 4}[i%4 == 0] }, false},
		{"stall then burst", func(i int) int {
			switch {
			case i >= 100 && i < 130: // 0.5 s with nothing
				return 0
			case i == 130:
				return 31
			}
			return 1
		}, true},
		{"duplicate ticks", func(int) int { return 1 }, true}, // every picture also repeated
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			var clk RenderClock
			var tick uint32 = 1000
			prev := -1.0
			jumps := 0
			for i := range 300 {
				now := time.Duration(i) * frame
				for range c.arrivals(i) {
					tick++
					clk.Observe(tick, now)
					if c.name == "duplicate ticks" {
						clk.Observe(tick, now)
						clk.Observe(tick-1, now)
					}
				}
				dt := frame.Seconds()
				if i == 0 {
					dt = 0 // Advance takes the time since the last frame
				}
				r := clk.Advance(dt)
				if prev >= 0 && r < prev {
					t.Fatalf("frame %d: clock ran back from %.3f to %.3f", i, prev, r)
				}
				if r > float64(tick) {
					t.Fatalf("frame %d: clock %.3f past the newest tick %d", i, r, tick)
				}
				if prev >= 0 && r-prev > 1.2 {
					jumps++
				}
				if step := r - prev; c.steady && c.name != "stall then burst" && i > 30 &&
					(step < 1-ClockRate-1e-9 || step > 1+ClockRate+1e-9) {
					t.Errorf("frame %d: the clock stepped %.3f ticks, want 1 ± %.2f", i, step, ClockRate)
				}
				prev = r
			}
			behind := float64(tick) - prev // the last picture arrived this frame
			t.Logf("%.2f ticks behind, %d jumps", behind, jumps)
			want := RenderDelay.Seconds() * tps
			if c.steady && math.Abs(behind-want) > (ClockSlack.Seconds()+frame.Seconds())*tps {
				t.Errorf("settled %.2f ticks behind the newest, want about %.2f", behind, want)
			}
			if c.name == "steady" && jumps > 0 {
				t.Errorf("%d jumps in a steady rhythm", jumps)
			}
		})
	}
}

// TestRenderClockStart: the first picture sets the clock RenderDelay behind
// it, and nothing moves before any picture.
func TestRenderClockStart(t *testing.T) {
	var clk RenderClock
	if r := clk.Advance(0.1); r != 0 {
		t.Errorf("before any picture: %v", r)
	}
	clk.Observe(600, 10*time.Second)
	if r, want := clk.Advance(0), 600-RenderDelay.Seconds()*tps; math.Abs(r-want) > 1e-9 {
		t.Errorf("after the first picture %v, want %v", r, want)
	}
}
