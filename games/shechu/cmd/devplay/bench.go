package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"syscall"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/screen"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The budgets -bench checks (architecture 6.6, 8.5).
const (
	budgetRenderP99 = 8 * time.Millisecond
	budgetFrameP99  = 10 * time.Millisecond
	budgetLoad      = 1500 * time.Millisecond
	budgetUpload    = 300 * time.Millisecond
	budgetOver16    = 3   // frames over 16.7 ms in a 60 s run
	budgetRSSMB     = 900 // while playing (architecture 6.6)
)

// cpuProfile is where -bench writes a CPU profile of the measured part,
// to see where a slow frame's time goes outside the 3D pass (Ebitengine's
// flush and present run on the same goroutine).
var cpuProfile = flag.String("cpuprofile", "", "with -bench: write a CPU profile of the measured part here")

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
	heroes    int // the most 社畜 and minions near the centre while measuring
	minions   int
	sumH      int // … summed over the frames measured, for the mean
	sumM      int
	nIn       int
	updates   []time.Duration // CPU time of each Update (every seat's frame: the host's Step, the guests')
	prof      *os.File        // -cpuprofile, while measuring
	late      []lateFrame     // what each measured frame held (late.go)
	cur       lateFrame       // … the frame going on
	clock     *frameClock
	lastGC    uint64
	lastPass  int
	gc0       uint64 // the counters when measuring began
	alloc0    uint64
	pause0    float64
	tMeasure  time.Time
	fell      int // times the screen fell to the smaller picture and was put back (-detail)
}

// startProfile starts -cpuprofile, if asked for.
func (b *bench) startProfile() {
	if *cpuProfile == "" || b.prof != nil {
		return
	}
	f, err := os.Create(*cpuProfile)
	if err != nil {
		fmt.Println("devplay -bench:", err)
		return
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		fmt.Println("devplay -bench:", err)
		_ = f.Close()
		return
	}
	b.prof = f
}

// update records one Update's time.
func (b *bench) update(d time.Duration) {
	if b.measuring {
		b.updates = append(b.updates, d)
	}
	b.cur.update += d
}

// drawn records the CPU time of the window's Draw.
func (b *bench) drawn(d time.Duration) { b.cur.draw += d }

// gatherR is how near the map's centre a unit counts as in the scene: the
// camera sees about 384 px either side and 224 north, 203 south.
const gatherR = 320

// gathered is whether the scene is on: every 社畜 and nearly the whole
// minion cap near the centre (teamfight), or every 社畜 and at least two
// of the camp's creatures near the camp (campfight, M5).
func gathered(p *rules.Picture, scene string) bool {
	if p == nil || p.Phase != rules.PhaseFight || inView(p, scene, true) < len(p.Heroes) {
		return false
	}
	if scene == "campfight" {
		return inView(p, scene, false) >= 2
	}
	return inView(p, scene, false) >= 48
}

// sceneCentre is where a scene's fight is: the camp of -scene campfight,
// else the map's centre.
func sceneCentre(scene string) (float64, float64) {
	if scene == "campfight" {
		return world.Get().Camps[campfightCamp].Home.PxF()
	}
	return float64(world.WorldW) / 2, float64(world.WorldH) / 2
}

// inView counts the 社畜 (heroes) or the minions within gatherR of the
// scene's centre; for campfight the creatures instead of the minions.
func inView(p *rules.Picture, scene string, heroes bool) int {
	cx, cy := sceneCentre(scene)
	near := func(x, y int16) bool { return math.Hypot(float64(x)-cx, float64(y)-cy) <= gatherR }
	n := 0
	if heroes {
		for _, h := range p.Heroes {
			if h.Char >= 0 && h.Flags&(rules.HeroAway|rules.HeroDead) == 0 && near(h.X, h.Y) {
				n++
			}
		}
		return n
	}
	if scene == "campfight" {
		for i := range p.NCreatures() {
			if r := p.Creature(i); near(r.X, r.Y) {
				n++
			}
		}
		return n
	}
	for i := range p.NMinions() {
		if r := p.Minion(i); near(r.X, r.Y) {
			n++
		}
	}
	return n
}

// step starts, resets and ends the measurement; true when done. With a
// set scene the clock starts only once the scene has gathered in view
// (gathered), so the warm-up and the measured part both see the fight.
func (b *bench) step(v *screen.View) bool {
	if b.perf == nil {
		if b.o.scene != "" && !gathered(v.Picture(), b.o.scene) {
			return false
		}
		b.perf, b.t0, b.v = v.Measure(), time.Now(), v
	}
	if p := v.Picture(); b.measuring {
		h, m := inView(p, b.o.scene, true), inView(p, b.o.scene, false)
		b.heroes, b.minions = max(b.heroes, h), max(b.minions, m)
		b.sumH, b.sumM, b.nIn = b.sumH+h, b.sumM+m, b.nIn+1
	}
	el := time.Since(b.t0)
	if !b.measuring && el >= b.o.warmup {
		b.perf.Reset()
		b.frames, b.measuring, b.last = b.frames[:0], true, time.Time{}
		b.late, b.lastPass, b.clock = b.late[:0], 0, newFrameClock()
		var pause float64
		b.gc0, b.alloc0, pause = b.counters()
		b.lastGC, b.pause0, b.tMeasure = b.gc0, pause, time.Now()
		b.startProfile()
		b.updates = b.updates[:0]
	}
	return el >= b.o.seconds
}

// frame records one Draw interval.
func (b *bench) frame() {
	now := time.Now()
	if b.measuring && !b.last.IsZero() {
		b.frames = append(b.frames, now.Sub(b.last))
		gcs, _, _ := b.clock.read()
		b.cur.gcs, b.lastGC = gcs-b.lastGC, gcs
		b.cur.passes, b.lastPass = len(b.perf.Render)-b.lastPass, len(b.perf.Render)
		b.late = append(b.late, b.cur)
	}
	b.cur = lateFrame{}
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
	Update          stats
	Frame           stats
	FramesOver16ms  int
	Late            lateCauses
	UploadMs        float64
	UploadDraws     int
	ModelsMs        float64
	WorldMs         float64
	FirstFrameMs    float64
	Scene           string
	HeroesInView    int // the most seen near the centre while measuring
	MinionsInView   int
	HeroesMean      float64 // … and on average
	MinionsMean     float64
	RSSMB           float64 // the process's peak resident set (getrusage), MB
	HeapMB          float64 // Go heap in use at the end, MB
	Fits            bool
}

// report prints the result, writes -out and is the exit code: 4 when a
// budget is missed.
func (b *bench) report() int {
	if b.prof != nil {
		pprof.StopCPUProfile()
		_ = b.prof.Close()
	}
	if b.perf == nil {
		fmt.Println("devplay -bench: the 3D world was never drawn")
		return 4
	}
	r := result{Size: b.size, Seats: b.o.seats, Self: b.o.self, Drive: b.o.drive,
		Seconds: b.o.seconds.Seconds(), Warmup: b.o.warmup.Seconds(),
		Render: statsOf(b.perf.Render), Draw: statsOf(b.perf.Draw), Frame: statsOf(b.frames), Update: statsOf(b.updates),
		UploadMs: ms(b.perf.Upload), UploadDraws: b.perf.UploadDraws,
		ModelsMs: ms(b.perf.ModelsTook), WorldMs: ms(b.perf.WorldTook), FirstFrameMs: ms(b.perf.FirstFrame),
		Scene: b.o.scene, HeroesInView: b.heroes, MinionsInView: b.minions}
	r.RSSMB, r.HeapMB = memMB()
	if b.nIn > 0 {
		r.HeroesMean, r.MinionsMean = float64(b.sumH)/float64(b.nIn), float64(b.sumM)/float64(b.nIn)
	}
	for _, f := range b.frames {
		if f > 16700*time.Microsecond {
			r.FramesOver16ms++
		}
	}
	r.Late = b.lateCauses()
	writeHeap()
	misses := r.misses()
	r.Fits = len(misses) == 0
	fmt.Printf("devplay -bench %dx%d, %d seats (%s / %s), %d 3D passes over %.0f s after %.0f s warm-up\n",
		r.Size[0], r.Size[1], r.Seats, r.Self, r.Drive, r.Render.N, r.Seconds-r.Warmup, r.Warmup)
	if r.Scene != "" {
		what := "minions"
		if r.Scene == "campfight" {
			what = "creatures" // MinionsInView counts the camp's creatures there
		}
		fmt.Printf("  scene %s: up to %d 社畜 and %d %s within %d px of the centre while measuring (mean %.1f and %.1f)\n",
			r.Scene, r.HeroesInView, r.MinionsInView, what, gatherR, r.HeroesMean, r.MinionsMean)
	}
	fmt.Printf("  render  median %.3f ms  p95 %.3f  p99 %.3f  max %.3f   (budget p99 %v)\n", r.Render.Median, r.Render.P95, r.Render.P99, r.Render.Max, budgetRenderP99)
	fmt.Printf("  draw    median %.3f ms  p99 %.3f  (3D pass + HUD, CPU)\n", r.Draw.Median, r.Draw.P99)
	fmt.Printf("  update  median %.3f ms  p99 %.3f  (every seat's frame in this one process: the host's Step and Picture, %d guests)\n", r.Update.Median, r.Update.P99, r.Seats-1)
	fmt.Printf("  frame   median %.3f ms  p99 %.3f  over 16.7 ms: %d of %d (frame p99 budget %v, vsync %v)\n", r.Frame.Median, r.Frame.P99, r.FramesOver16ms, r.Frame.N, budgetFrameP99, b.o.vsync)
	printLate(r.Late)
	if b.fell > 0 {
		fmt.Printf("  quality the screen fell to the smaller picture %d time(s); -detail %d put it back\n", b.fell, b.o.detail)
	}
	fmt.Printf("  load    models %.1f ms + world %.1f ms; upload %.1f ms over %d draws; first 3D frame %.0f ms after New\n", r.ModelsMs, r.WorldMs, r.UploadMs, r.UploadDraws, r.FirstFrameMs)
	fmt.Printf("  memory  peak RSS %.0f MB (budget %d), Go heap in use %.0f MB\n", r.RSSMB, budgetRSSMB, r.HeapMB)
	if b.o.out != "" {
		j, _ := json.MarshalIndent(r, "", "  ")
		if err := os.WriteFile(b.o.out, append(j, '\n'), 0o644); err != nil {
			fmt.Println("devplay -bench:", err)
		}
	}
	if !r.Fits {
		for _, m := range misses {
			fmt.Println("  OVER BUDGET:", m)
		}
		return 4
	}
	return 0
}

// misses is every budget of architecture 8.5 the run missed: the 3D pass's
// render p99, the frame p99 and the frames over 16.7 ms (at most 3 in 60 s,
// so as many in proportion to the measured time), the upload and the load.
// The frame time is what the player sees, so a run that renders quickly but
// shows frames late is over budget too.
func (r *result) misses() []string {
	var out []string
	if r.Render.P99 > ms(budgetRenderP99) {
		out = append(out, fmt.Sprintf("render p99 %.2f ms > %v", r.Render.P99, budgetRenderP99))
	}
	if r.Frame.P99 > ms(budgetFrameP99) {
		out = append(out, fmt.Sprintf("frame p99 %.2f ms > %v", r.Frame.P99, budgetFrameP99))
	}
	if allowed := int(budgetOver16 * (r.Seconds - r.Warmup) / 60); r.FramesOver16ms > allowed {
		out = append(out, fmt.Sprintf("%d frames over 16.7 ms, at most %d in %.0f s", r.FramesOver16ms, allowed, r.Seconds-r.Warmup))
	}
	if r.UploadMs > ms(budgetUpload) {
		out = append(out, fmt.Sprintf("upload %.1f ms > %v", r.UploadMs, budgetUpload))
	}
	if r.RSSMB > budgetRSSMB {
		out = append(out, fmt.Sprintf("peak RSS %.0f MB > %d MB", r.RSSMB, budgetRSSMB))
	}
	if r.ModelsMs+r.WorldMs > ms(budgetLoad) {
		out = append(out, fmt.Sprintf("load %.1f ms > %v", r.ModelsMs+r.WorldMs, budgetLoad))
	}
	return out
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// memMB is the process's peak resident set and the Go heap in use, in MB.
// The peak is the whole devplay process: the host, every guest and the
// window's match together, so it is an upper bound on one player's.
func memMB() (rss, heap float64) {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) == nil {
		rss = float64(ru.Maxrss) / (1 << 20) // bytes on darwin
		if runtime.GOOS == "linux" {
			rss = float64(ru.Maxrss) / (1 << 10) // kilobytes there
		}
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return rss, float64(m.HeapInuse) / (1 << 20)
}

// counters is the collections, bytes allocated and GC pause seconds so far.
func (b *bench) counters() (gcs, alloc uint64, pause float64) {
	if b.clock == nil {
		b.clock = newFrameClock()
	}
	gcs, alloc, h := b.clock.read()
	return gcs, alloc, pauseSum(h)
}

// lateCauses is what the measured late frames held, and the collections
// over the measured part.
func (b *bench) lateCauses() lateCauses {
	if !b.measuring {
		return lateCauses{}
	}
	c := causes(b.frames, b.late)
	gcs, alloc, pause := b.counters()
	c.GCs, c.GCPauseMs = gcs-b.gc0, (pause-b.pause0)*1000
	if s := time.Since(b.tMeasure).Seconds(); s > 0 {
		c.AllocMBs = float64(alloc-b.alloc0) / (1 << 20) / s
	}
	return c
}
