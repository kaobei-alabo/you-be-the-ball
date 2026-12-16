package view

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// lagWire is a guest's link as the predictor feels it: the keys take up to
// the host, the pictures down to the guest, each with its own delay, the
// pictures' jittered but in order (TCP), and some superseded before the
// guest reads them (a skipped frame).
type lagWire struct {
	up, down, jitter time.Duration
	skip             int // one picture in skip is never read (0: none)
}

// lagRun is what a walk over a lagWire measured.
type lagRun struct {
	maxStep  float64 // the largest move from one drawn frame to the next, px
	maxOff   float64 // the largest distance drawn from where the host will have the 社畜 now
	late     int     // presses that did not move the drawn 社畜 in their first frame
	presses  int
	lag      float64 // the predictor's lag estimate at the end, ticks
	notFree  int
	walkedPx float64
}

// walkOverLag walks a 社畜 from start for secs seconds of seeded key changes
// over wire: the host steps 60 times a second with the keys that reached
// it, the guest draws 120 frames a second.
func walkOverLag(ws walls, start world.Pt, wire lagWire, secs int, seed uint64) lagRun {
	r := rand.New(rand.NewPCG(seed, 7))
	h := &host{ws: ws, pos: start, speed: 90}
	facing := uint8(0)
	keys := keyScript(r, secs)
	pr := newPredictor(ws)
	var run lagRun
	type sent struct {
		pic     rules.HeroPic
		tick    uint32
		arrives time.Duration
	}
	var wireQ []sent
	lastArr := time.Duration(0)
	px, py := math.NaN(), math.NaN()
	var press pressCheck
	const frame = time.Second / 120
	tick := uint32(0)
	for f := 0; f < secs*120; f++ {
		now := time.Duration(f) * frame
		for tickAt(tick) <= now { // the host's ticks due by now
			d := keys(tickAt(tick) - wire.up)
			if d != DirNone {
				facing = uint8(d)
			}
			before := h.pos
			h.step(d)
			run.walkedPx += math.Hypot(float64(h.pos.X-before.X), float64(h.pos.Y-before.Y)) / world.Sub
			p := h.pic()
			p.Facing = facing
			arr := max(tickAt(tick)+wire.down+time.Duration(r.Int64N(int64(wire.jitter)+1)), lastArr)
			lastArr = arr
			wireQ = append(wireQ, sent{p, tick, arr})
			tick++
		}
		for len(wireQ) > 0 && wireQ[0].arrives <= now {
			s := wireQ[0]
			wireQ = wireQ[1:]
			if wire.skip > 0 && r.IntN(wire.skip) == 0 && len(wireQ) > 0 && wireQ[0].arrives <= now {
				continue
			}
			pr.Push(s.pic, s.tick, nil, now)
		}
		held := keys(now)
		x, y := pr.At(held, now)
		if !pr.Ready() {
			continue
		}
		if !ws.Free(world.LayerWalk, heroFoot, world.PX(x, y)) {
			run.notFree++
		}
		if !math.IsNaN(px) {
			run.maxStep = max(run.maxStep, math.Hypot(x-px, y-py))
			if held != DirNone && keys(now-frame) != held && now > time.Second {
				run.presses++
				press = pressCheck{x: px, y: py, d: held, due: f + pressFrames}
			}
			if press.due == f && held == press.d && press.late(ws, x, y) {
				run.late++
			}
		}
		if now > time.Second { // where the host will have it once the keys held until now reach it
			hx, hy := h.ahead(keys, tick, wire.up, now).PxF()
			run.maxOff = max(run.maxOff, math.Hypot(x-hx, y-hy))
		}
		px, py = x, y
	}
	run.lag = pr.Lag()
	return run
}

// ahead is where the host will walk the 社畜 from its current position,
// tick from on, with every key held up to now: tick t steps with the keys
// held up before it.
func (h *host) ahead(keys func(time.Duration) Dir8, from uint32, up, now time.Duration) world.Pt {
	c := *h
	for t := from; tickAt(t)-up <= now; t++ {
		c.step(keys(tickAt(t) - up))
	}
	return c.pos
}

// keyScript is a player's keys over secs seconds: a direction (or none)
// held 0.15 to 0.9 s at a time.
func keyScript(r *rand.Rand, secs int) func(time.Duration) Dir8 {
	var at []time.Duration
	var ds []Dir8
	for t := time.Duration(0); t < time.Duration(secs+1)*time.Second; {
		at, ds = append(at, t), append(ds, Dir8(r.IntN(9))-1)
		t += 150*time.Millisecond + time.Duration(r.Int64N(int64(750*time.Millisecond)))
	}
	return func(t time.Duration) Dir8 {
		d := DirNone
		for i := range at {
			if at[i] > t {
				break
			}
			d = ds[i]
		}
		return d
	}
}

// TestPredictionUnderLag: over links from a calm LAN to a bad Wi-Fi, the
// own 社畜 answers a key in the frame it is pressed, never moves more than
// a little over its walking speed between two frames (no visible jump, so
// every correction is eased), stays within a few px of where the host will
// have it, measures the lag it covers, and is never drawn inside a wall,
// on the test field and on the real map.
func TestPredictionUnderLag(t *testing.T) {
	wires := []struct {
		name string
		w    lagWire
	}{
		{"LAN", lagWire{up: 8 * time.Millisecond, down: 12 * time.Millisecond, jitter: 4 * time.Millisecond}},
		{"Wi-Fi 60 ms", lagWire{up: 30 * time.Millisecond, down: 30 * time.Millisecond, jitter: 20 * time.Millisecond, skip: 4}},
		{"bad Wi-Fi", lagWire{up: 50 * time.Millisecond, down: 60 * time.Millisecond, jitter: 50 * time.Millisecond, skip: 3}},
	}
	fields := []struct {
		name  string
		ws    func(*testing.T) walls
		start world.Pt
	}{
		{"field", func(*testing.T) walls { return fakeField() }, world.PX(300, 300)},
		{"map", realWalls, world.Get().Respawn[world.TeamBlue]},
	}
	secs := 30
	if testing.Short() {
		secs = 10
	}
	for _, fl := range fields {
		for _, wc := range wires {
			t.Run(fl.name+"/"+wc.name, func(t *testing.T) {
				ws := fl.ws(t)
				run := walkOverLag(ws, fl.start, wc.w, secs, 1)
				trueLag := float64(wc.w.up+wc.w.down)/float64(time.Second)*tps + 1
				t.Logf("walked %.0f px; worst step %.2f px, worst off %.2f px; %d of %d presses late; lag %.1f ticks (wire %.1f)",
					run.walkedPx, run.maxStep, run.maxOff, run.late, run.presses, run.lag, trueLag)
				checkLagRun(t, run, trueLag, wc.w)
			})
		}
	}
}

// checkLagRun holds a lagRun to the rules of TestPredictionUnderLag.
func checkLagRun(t *testing.T, run lagRun, trueLag float64, w lagWire) {
	t.Helper()
	walk := 90.0 / 120 // px a frame at 120 Hz
	if run.notFree > 0 {
		t.Errorf("%d drawn points inside a wall", run.notFree)
	}
	if run.walkedPx < 500 || run.presses < 10 {
		t.Fatalf("walked %.0f px with %d presses: the walk proves nothing", run.walkedPx, run.presses)
	}
	// A correction eases over EaseOwn (12 frames); one of EaseOwnPx is taken at once.
	if lim := 2*walk + EaseOwnPx; run.maxStep > lim {
		t.Errorf("drawn 社畜 moved %.2f px in one frame, want ≤ %.2f (no visible jump)", run.maxStep, lim)
	}
	if run.late > run.presses/10 {
		t.Errorf("%d of %d presses did not move the drawn 社畜 at once", run.late, run.presses)
	}
	jitTicks := float64(w.jitter) / float64(time.Second) * tps
	if run.lag < trueLag-1.5 || run.lag > trueLag+jitTicks+2 {
		t.Errorf("lag measured %.1f ticks, the wire's is %.1f (+%.1f jitter)", run.lag, trueLag, jitTicks)
	}
	if lim := 90*(jitTicks+2)/tps + 2*EaseOwnPx; run.maxOff > lim {
		t.Errorf("drawn up to %.1f px from where the host will have it, want ≤ %.1f", run.maxOff, lim)
	}
}

// TestHeldLog: the log answers what was held at any time, before its first
// entry with the first direction, and keeps only changes.
func TestHeldLog(t *testing.T) {
	var l heldLog
	if l.at(0) != DirNone {
		t.Fatal("an empty log holds a direction")
	}
	steps := []struct {
		d  Dir8
		at time.Duration
	}{{2, 100}, {2, 110}, {DirNone, 200}, {5, 300}}
	for _, s := range steps {
		l.add(s.d, s.at)
	}
	if l.n != 3 {
		t.Errorf("%d entries kept, want 3 (a repeat is not a change)", l.n)
	}
	for _, c := range []struct {
		at   time.Duration
		want Dir8
	}{{0, 2}, {100, 2}, {199, 2}, {200, DirNone}, {299, DirNone}, {300, 5}, {1000, 5}} {
		if got := l.at(c.at); got != c.want {
			t.Errorf("at %d: %d, want %d", c.at, got, c.want)
		}
	}
	for i := range 2 * HeldLogLen { // overflow: the oldest go
		l.add(Dir8(i%2), time.Duration(1000+i))
	}
	if got := l.at(time.Duration(1000 + 2*HeldLogLen - 1)); got != 1 {
		t.Errorf("newest after overflow %d, want 1", got)
	}
}

// pressFrames is how many 120 Hz frames a press may take to show: the host
// takes the keys at its next tick, so a tick already begun goes on the
// old way (two frames), and the frame after shows the new one.
const pressFrames = 3

// pressCheck is a press waiting to be seen: where the 社畜 was drawn the
// frame before, the direction, and the frame by which it must have moved.
type pressCheck struct {
	x, y float64
	d    Dir8
	due  int
}

// late is whether the 社畜, drawn at (x, y), has not gone the pressed way
// though the way is open.
func (c pressCheck) late(ws walls, x, y float64) bool {
	vx, vy := dirVec(c.d)
	open := ws.SlideFrom(world.LayerWalk, heroFoot, world.PX(x, y), walkStep(c.d, 90)) != world.PX(x, y)
	return open && (x-c.x)*vx+(y-c.y)*vy <= 0
}
