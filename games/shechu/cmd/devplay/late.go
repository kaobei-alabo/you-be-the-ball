package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"time"
)

// Late frames (M6): the bench's frame p99 was over budget while the
// median was well inside it, so what matters is what the late frames have
// in common, not the average. -bench therefore keeps, for every frame it
// measures, what happened inside it (the window's Updates, its Draw, a
// garbage collection, a 3D pass) and says of each frame over 16.7 ms
// which of them it had.

// memProfile is where -bench writes a heap profile at its end, to see
// what one player's view holds (the ground, atlases, models, Tetra3D's
// buffers).
var memProfile = flag.String("memprofile", "", "with -bench: write a heap profile here at the end")

// lateFrame is what one Draw-to-Draw interval held.
type lateFrame struct {
	update time.Duration // CPU time of the Updates since the last Draw
	draw   time.Duration // CPU time of the Draw that ended it
	gcs    uint64        // garbage collections that ended inside it
	passes int           // 3D passes inside it
}

// lateCauses counts the late frames by what they held. A frame can have
// several; "none" is a late frame with none of them over its limit, where
// the time went to the GPU, the present or another process.
type lateCauses struct {
	N, GC, Update, Draw, Pass, None int
	WithPass                        int     // late frames holding a 3D pass (at 120 Hz every other frame has one)
	Gap, GapN                       int     // the commonest number of frames between two late ones, and how often
	UpdatesInLate                   float64 // mean Updates' CPU in a late frame, ms
	DrawInLate                      float64 // mean Draw CPU in a late frame, ms
	GCs                             uint64  // collections over the measured part
	GCPauseMs                       float64 // their stop-the-world pauses in all
	AllocMBs                        float64 // heap allocation rate, MB a second
}

// lateLimits are the per-frame CPU times above which a late frame is put
// down to its Updates or its Draw.
const (
	lateUpdate = 6 * time.Millisecond
	lateDraw   = 8 * time.Millisecond
	lateFrameD = 16700 * time.Microsecond
)

// frameClock samples the runtime's cheap counters (no stop-the-world, as
// runtime.ReadMemStats would be in the middle of the frames measured).
type frameClock struct {
	s []metrics.Sample
}

func newFrameClock() *frameClock {
	return &frameClock{s: []metrics.Sample{{Name: "/gc/cycles/total:gc-cycles"}, {Name: "/gc/heap/allocs:bytes"},
		{Name: "/sched/pauses/total/gc:seconds"}}}
}

// read is the collections so far, the bytes allocated so far and the GC
// pauses' histogram.
func (c *frameClock) read() (gcs, alloc uint64, pauses *metrics.Float64Histogram) {
	metrics.Read(c.s)
	return c.s[0].Value.Uint64(), c.s[1].Value.Uint64(), c.s[2].Value.Float64Histogram()
}

// pauseSum is an estimate of the total seconds in histogram h (each
// bucket's count at its lower bound).
func pauseSum(h *metrics.Float64Histogram) float64 {
	sum := 0.0
	for i, n := range h.Counts {
		if lo := h.Buckets[i]; n > 0 && lo > 0 {
			sum += float64(n) * lo
		}
	}
	return sum
}

// causes sorts the late frames of fs (intervals ds) by what they held.
func causes(ds []time.Duration, fs []lateFrame) lateCauses {
	var c lateCauses
	var upd, drw time.Duration
	gaps, prev := map[int]int{}, -1
	for i, d := range ds {
		if d <= lateFrameD || i >= len(fs) {
			continue
		}
		f := fs[i]
		c.N++
		if prev >= 0 {
			gaps[i-prev]++
		}
		prev = i
		if f.passes > 0 {
			c.WithPass++
		}
		upd, drw = upd+f.update, drw+f.draw
		any := false
		if f.gcs > 0 {
			c.GC, any = c.GC+1, true
		}
		if f.update > lateUpdate {
			c.Update, any = c.Update+1, true
		}
		if f.draw > lateDraw {
			c.Draw, any = c.Draw+1, true
		}
		if f.passes > 1 {
			c.Pass, any = c.Pass+1, true
		}
		if !any {
			c.None++
		}
	}
	for g, n := range gaps {
		if n > c.GapN || (n == c.GapN && g < c.Gap) {
			c.Gap, c.GapN = g, n
		}
	}
	if c.N > 0 {
		c.UpdatesInLate, c.DrawInLate = ms(upd)/float64(c.N), ms(drw)/float64(c.N)
	}
	return c
}

// printLate prints the late frames' causes.
func printLate(c lateCauses) {
	fmt.Printf("  late    %d frames over 16.7 ms: %d with a GC, %d with Updates over %v, %d with a Draw over %v, %d with two 3D passes, %d with none (GPU, present, other processes)\n",
		c.N, c.GC, c.Update, lateUpdate, c.Draw, lateDraw, c.Pass, c.None)
	fmt.Printf("          %d of them held a 3D pass; the commonest gap between two late frames is %d frames (%d times)\n", c.WithPass, c.Gap, c.GapN)
	fmt.Printf("          in a late frame the Updates took %.2f ms and the Draw %.2f ms on average; %d GCs measured, pauses %.2f ms in all, %.0f MB/s allocated\n",
		c.UpdatesInLate, c.DrawInLate, c.GCs, c.GCPauseMs, c.AllocMBs)
}

// writeHeap writes -memprofile, after a collection so it shows what is
// live.
func writeHeap() {
	if *memProfile == "" {
		return
	}
	runtime.GC()
	f, err := os.Create(*memProfile)
	if err != nil {
		fmt.Println("devplay -bench:", err)
		return
	}
	defer f.Close()
	if err := pprof.Lookup("heap").WriteTo(f, 0); err != nil {
		fmt.Println("devplay -bench:", err)
	}
}
