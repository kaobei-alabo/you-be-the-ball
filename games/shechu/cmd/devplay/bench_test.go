package main

import (
	"strings"
	"testing"
	"time"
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

// TestLateCauses: a late frame is put down to each thing it held, and one
// with none of them to none; frames in time are not counted.
func TestLateCauses(t *testing.T) {
	ms := time.Millisecond
	ds := []time.Duration{8 * ms, 20 * ms, 25 * ms, 18 * ms, 30 * ms}
	fs := []lateFrame{{gcs: 1}, {gcs: 1}, {update: 7 * ms, draw: 9 * ms}, {}, {passes: 2}}
	got := causes(ds, fs)
	want := lateCauses{N: 4, GC: 1, Update: 1, Draw: 1, Pass: 1, None: 1, WithPass: 1, Gap: 1, GapN: 3, UpdatesInLate: 1.75, DrawInLate: 2.25}
	if got != want {
		t.Errorf("causes %+v, want %+v", got, want)
	}
}
