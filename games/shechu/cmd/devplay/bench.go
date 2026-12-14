package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/screen"
)

// The budgets -bench checks (architecture 6.6, 8.5).
const (
	budgetRenderP99 = 8 * time.Millisecond
	budgetFrameP99  = 10 * time.Millisecond
	budgetLoad      = 1500 * time.Millisecond
	budgetUpload    = 300 * time.Millisecond
)

// bench measures the window's 3D passes once the world is drawn: -warmup
// is thrown away, the rest of -seconds is kept.
type bench struct {
	o         opts
	perf      *screen.Perf
	t0        time.Time
	measuring bool
	last      time.Time
	frames    []time.Duration // Draw to Draw
	size      [2]int
	v         *screen.View
}

// step starts, resets and ends the measurement; true when done.
func (b *bench) step(v *screen.View) bool {
	if b.perf == nil {
		b.perf, b.t0, b.v = v.Measure(), time.Now(), v
	}
	el := time.Since(b.t0)
	if !b.measuring && el >= b.o.warmup {
		b.perf.Reset()
		b.frames, b.measuring, b.last = b.frames[:0], true, time.Time{}
	}
	return el >= b.o.seconds
}

// frame records one Draw interval.
func (b *bench) frame() {
	now := time.Now()
	if b.measuring && !b.last.IsZero() {
		b.frames = append(b.frames, now.Sub(b.last))
	}
	b.last = now
	if b.v != nil && b.v.Renderer() != nil {
		b.size = [2]int{b.v.Detail() * 768, b.v.Detail() * 432}
	}
}

// stats is the percentiles of a run.
type stats struct {
	N                          int
	Median, P95, P99, Max, Avg float64 // ms
}

func statsOf(ds []time.Duration) stats {
	if len(ds) == 0 {
		return stats{}
	}
	s := slices.Clone(ds)
	slices.Sort(s)
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	at := func(q float64) float64 { return ms(s[min(len(s)-1, int(q*float64(len(s))))]) }
	var sum time.Duration
	for _, d := range s {
		sum += d
	}
	return stats{N: len(s), Median: at(0.5), P95: at(0.95), P99: at(0.99), Max: ms(s[len(s)-1]), Avg: ms(sum / time.Duration(len(s)))}
}

// result is the JSON -out writes.
type result struct {
	Size            [2]int
	Seats           int
	Self, Drive     string
	Seconds, Warmup float64
	Render, Draw    stats
	Frame           stats
	FramesOver16ms  int
	UploadMs        float64
	UploadDraws     int
	ModelsMs        float64
	WorldMs         float64
	FirstFrameMs    float64
	Fits            bool
}

// report prints the result, writes -out and is the exit code: 4 when a
// budget is missed.
func (b *bench) report() int {
	if b.perf == nil {
		fmt.Println("devplay -bench: the 3D world was never drawn")
		return 4
	}
	r := result{Size: b.size, Seats: b.o.seats, Self: b.o.self, Drive: b.o.drive,
		Seconds: b.o.seconds.Seconds(), Warmup: b.o.warmup.Seconds(),
		Render: statsOf(b.perf.Render), Draw: statsOf(b.perf.Draw), Frame: statsOf(b.frames),
		UploadMs: ms(b.perf.Upload), UploadDraws: b.perf.UploadDraws,
		ModelsMs: ms(b.perf.ModelsTook), WorldMs: ms(b.perf.WorldTook), FirstFrameMs: ms(b.perf.FirstFrame)}
	for _, f := range b.frames {
		if f > 16700*time.Microsecond {
			r.FramesOver16ms++
		}
	}
	r.Fits = r.Render.P99 <= ms(budgetRenderP99) && b.perf.Upload <= budgetUpload &&
		b.perf.ModelsTook+b.perf.WorldTook <= budgetLoad
	fmt.Printf("devplay -bench %dx%d, %d seats (%s / %s), %d 3D passes over %.0f s after %.0f s warm-up\n",
		r.Size[0], r.Size[1], r.Seats, r.Self, r.Drive, r.Render.N, r.Seconds-r.Warmup, r.Warmup)
	fmt.Printf("  render  median %.3f ms  p95 %.3f  p99 %.3f  max %.3f   (budget p99 %v)\n", r.Render.Median, r.Render.P95, r.Render.P99, r.Render.Max, budgetRenderP99)
	fmt.Printf("  draw    median %.3f ms  p99 %.3f  (3D pass + HUD, CPU)\n", r.Draw.Median, r.Draw.P99)
	fmt.Printf("  frame   median %.3f ms  p99 %.3f  over 16.7 ms: %d of %d (frame p99 budget %v, vsync %v)\n", r.Frame.Median, r.Frame.P99, r.FramesOver16ms, r.Frame.N, budgetFrameP99, b.o.vsync)
	fmt.Printf("  load    models %.1f ms + world %.1f ms; upload %.1f ms over %d draws; first 3D frame %.0f ms after New\n", r.ModelsMs, r.WorldMs, r.UploadMs, r.UploadDraws, r.FirstFrameMs)
	if b.o.out != "" {
		j, _ := json.MarshalIndent(r, "", "  ")
		if err := os.WriteFile(b.o.out, append(j, '\n'), 0o644); err != nil {
			fmt.Println("devplay -bench:", err)
		}
	}
	if !r.Fits {
		fmt.Println("  OVER BUDGET")
		return 4
	}
	return 0
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
