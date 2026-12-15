package main

import (
	"strings"
	"testing"
)

// TestBenchMisses: -bench is over budget (and exits non-zero) when any of
// architecture 8.5's budgets is missed, the frame time included. The M2
// teamfight rendered in 5 ms but showed frames at 30-40 ms, and the bench
// still said it fitted.
func TestBenchMisses(t *testing.T) {
	ok := result{Seconds: 63, Warmup: 3, Render: stats{P99: 5}, Frame: stats{P99: 9}, FramesOver16ms: 3,
		UploadMs: 60, ModelsMs: 130, WorldMs: 80}
	for _, c := range []struct {
		name string
		edit func(*result)
		want string // "" when it fits
	}{
		{"all inside", func(*result) {}, ""},
		{"render p99", func(r *result) { r.Render.P99 = 8.5 }, "render p99"},
		{"frame p99", func(r *result) { r.Frame.P99 = 39.8 }, "frame p99"},
		{"frames over 16.7 ms in 60 s", func(r *result) { r.FramesOver16ms = 4 }, "over 16.7 ms"},
		{"one frame over in 12 s", func(r *result) { r.Seconds, r.FramesOver16ms = 15, 1 }, "over 16.7 ms"},
		{"upload", func(r *result) { r.UploadMs = 301 }, "upload"},
		{"load", func(r *result) { r.ModelsMs = 1500 }, "load"},
	} {
		r := ok
		c.edit(&r)
		got := strings.Join(r.misses(), "; ")
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: misses %q, want %q", c.name, got, c.want)
		}
	}
}
