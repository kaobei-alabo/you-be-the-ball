package view

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// guestLink is a guest's side of the network for the view tests: the host
// makes a picture every tick; each reaches the guest after delay plus up
// to jitter, in order (TCP); the guest's Update takes them from its queue
// the way framework/realtime's Guest.Frame does (paceOf, a copy of its
// pacing), shows the newest taken with the events of all taken, and Draws
// draws times an Update, now and then a Draw taking stall (a skipped
// frame).
type guestLink struct {
	delay, jitter time.Duration
	draws         int
	stallEvery    int // one Update in stallEvery takes stall (0: never)
	stall         time.Duration
}

// paceOf is framework/realtime's pace (paceBuffer 1, paceCatchUp 4): how
// many queued frames a guest takes this Update. It is copied, not
// imported, because it is unexported there; TestWholeMatches in rules runs
// the real one.
func paceOf(queued int) int {
	switch {
	case queued > 4:
		return queued - 1
	case queued > 2:
		return 2
	case queued > 1:
		return 1
	}
	return 0
}

// netSeen is what a guest's frames showed over a link.
type netSeen struct {
	frames      int
	worstStep   [world.KindDecoy + 1]float64 // the largest move of a unit kind between two Draws, warps aside
	jumps       int                          // moves over SnapJumpPx with no warp in the pictures
	backwards   int                          // render clock steps back
	popIn       int                          // units new to a frame drawn at full alpha, after the start
	popOut      int                          // units gone from a frame that were drawn at more than half alpha
	ownOff      float64                      // the own 社畜's largest distance from its newest picture
	warpsSeen   int
	unitsDrawn  int
	ownDrawn    int
	ghostsDrawn int // 社畜 drawn fading out to a meeting
	ownWarp     uint8
	ownWarpAt   int
}

// playLink feeds run to m over link as seat me and returns what it showed.
func playLink(t *testing.T, m *Model, me game.SeatID, run []recorded, link guestLink, seed uint64) netSeen {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 11))
	var seen netSeen
	type inFlight struct {
		i       int
		arrives time.Duration
	}
	var wire, queue []inFlight
	last := time.Duration(0)
	sent := 0
	prev := map[uint16]Unit{}
	cur := map[uint16]Unit{}
	prevR := -1.0
	now := 7 * time.Millisecond // the guest's frames are not in step with the host's ticks
	const update = time.Second / 60
	for u := 0; ; u++ {
		for ; sent < len(run) && tickAt(uint32(sent)) <= now; sent++ {
			arr := max(tickAt(uint32(sent))+link.delay+time.Duration(r.Int64N(int64(link.jitter)+1)), last)
			last = arr
			wire = append(wire, inFlight{sent, arr})
		}
		for len(wire) > 0 && wire[0].arrives <= now {
			queue, wire = append(queue, wire[0]), wire[1:]
		}
		if n := paceOf(len(queue)); n > 0 || (u == 0 && len(queue) > 0) {
			n = max(n, 1)
			var evs []rules.Event
			for _, q := range queue[:n] {
				evs = append(evs, run[q.i].evs...)
			}
			shown := queue[n-1].i
			queue = queue[n:]
			m.Push(run[shown].pic, evs, now)
		}
		// The player holds now what the host applies once it arrives.
		in := run[min(int((now+link.delay).Seconds()*tps), len(run)-1)].in[me]
		m.Held(DirOf(in.Up, in.Down, in.Left, in.Right), false)
		for d := range link.draws {
			at := now + time.Duration(d)*update/time.Duration(link.draws)
			f := m.Frame(at)
			if f.R < prevR {
				seen.backwards++
			}
			prevR = f.R
			seen.look(f, prev, cur, run)
			seen.lookOwn(f, m.ownPic())
			prev, cur = cur, prev
		}
		now += update
		if link.stallEvery > 0 && u%link.stallEvery == link.stallEvery-1 {
			now += link.stall
		}
		if sent == len(run) && len(wire) == 0 && len(queue) <= 1 { // the framework holds one back
			return seen
		}
	}
}

// look counts what one frame shows against the frame before (prev, by id;
// cur is filled with this frame's units).
func (s *netSeen) look(f *Frame, prev, cur map[uint16]Unit, run []recorded) {
	clear(cur)
	s.frames++
	tick := min(int(f.R), len(run)-1)
	for _, u := range f.Units {
		cur[u.ID] = u
		s.unitsDrawn++
		if u.Kind == world.KindHero && u.Down && u.Clip == clipIdle {
			s.ghostsDrawn++
		}
		p, ok := prev[u.ID]
		if !ok {
			if s.frames > 30 && u.Alpha >= 1 && !u.Down {
				s.popIn++
			}
			continue
		}
		step := math.Hypot(u.X-p.X, u.Y-p.Y)
		if warped(run, u.ID, tick) {
			s.warpsSeen++
			continue
		}
		if int(u.Kind) < len(s.worstStep) {
			s.worstStep[u.Kind] = max(s.worstStep[u.Kind], step)
		}
		if step > SnapJumpPx {
			s.jumps++
		}
	}
	for id, p := range prev {
		// A 董事長立牌 leaves no body by design: the effects lay it flat.
		if _, ok := cur[id]; !ok && p.Alpha > 0.5 && s.frames > 30 && p.Kind != world.KindDecoy {
			s.popOut++
		}
	}
}

// lookOwn measures the own 社畜 drawn in f against its newest picture h,
// unless a warp of the last frames snapped it there.
func (s *netSeen) lookOwn(f *Frame, h rules.HeroPic) {
	if h.Warp != s.ownWarp || h.Flags&rules.HeroForced != 0 {
		s.ownWarp, s.ownWarpAt = h.Warp, s.frames
	}
	if f.Own < 0 || s.frames-s.ownWarpAt < 30 {
		return
	}
	s.ownDrawn++
	s.ownOff = max(s.ownOff, math.Hypot(f.Units[f.Own].X-float64(h.X), f.Units[f.Own].Y-float64(h.Y)))
}

// warped is whether unit id changed its warp counter, or appeared, in the
// pictures from WarpLook ticks before tick to WarpLook after it: a snap
// there is what the rules asked for.
func warped(run []recorded, id uint16, tick int) bool {
	const look = 8
	w0, ok0 := warpOf(&run[max(tick-look, 0)].pic, id)
	for i := max(tick-look, 0) + 1; i <= min(tick+look, len(run)-1); i++ {
		w, ok := warpOf(&run[i].pic, id)
		if ok != ok0 || w != w0 {
			return true
		}
	}
	return false
}

// warpOf is unit id's warp counter in p, and whether p pictures it.
func warpOf(p *rules.Picture, id uint16) (uint8, bool) {
	if int(id) >= 1 && int(id) <= len(p.Heroes) {
		// A forced move (a dash, a pull, a knockback) goes as fast as the
		// host moves it, some faster than any walk: it counts as a warp.
		h := p.Heroes[id-1]
		w := h.Warp
		if h.Flags&rules.HeroForced != 0 {
			w = uint8(p.Tick)
		}
		return w, h.Char >= 0 && h.Flags&heroAway == 0
	}
	for i := range p.NMinions() {
		if r := p.Minion(i); r.ID == id {
			return r.Warp, true
		}
	}
	for i := range p.NCreatures() {
		if r := p.Creature(i); r.ID == id {
			return r.Warp, true
		}
	}
	if id >= firstDecoyID {
		for _, z := range p.Zones {
			if z.Kind == rules.ZoneKindDecoy && firstDecoyID+uint16(z.Owner) == id {
				return uint8(z.X ^ z.Y), true // a decoy set elsewhere is a placement
			}
		}
	}
	return 0, false
}

// TestAGuestSeesItSmoothly (architecture 6.4, M6): a recorded 6-seat
// match drawn by guests over links from a calm LAN to a bad Wi-Fi, with
// pictures that jitter, come in bursts and are skipped, at 60 and 120
// Draws a second with stalled frames. On every link no unit is drawn
// inside a solid; the render clock never steps back; no unit moves more
// than its fastest pictured speed allows between two Draws except across
// a warp; nothing pops in or out at full strength (fade-ins, corpses, a
// meeting's fade); and the own 社畜 stays near its pictures.
func TestAGuestSeesItSmoothly(t *testing.T) {
	realWalls(t)
	secs := 90
	if testing.Short() {
		secs = 50
	}
	setup, run := recordMatch(t, 3, secs*int(tps))
	teams := rules.TeamsOf(setup)
	links := []struct {
		name string
		l    guestLink
	}{
		{"LAN 120 Hz", guestLink{delay: 10 * time.Millisecond, jitter: 5 * time.Millisecond, draws: 2}},
		{"Wi-Fi 60 Hz", guestLink{delay: 30 * time.Millisecond, jitter: 30 * time.Millisecond, draws: 1, stallEvery: 40, stall: 25 * time.Millisecond}},
		{"bad Wi-Fi 120 Hz", guestLink{delay: 60 * time.Millisecond, jitter: 80 * time.Millisecond, draws: 2, stallEvery: 15, stall: 40 * time.Millisecond}},
	}
	d0 := DrawnCount()
	_, bad0 := GuardCount()
	for _, lc := range links {
		t.Run(lc.name, func(t *testing.T) {
			for _, me := range []game.SeatID{1, 4} {
				m := NewModel(me, teams, world.Get(), worldgen.HeightGrid{}, Config{Detail: 1})
				s := playLink(t, m, me, run, lc.l, uint64(me))
				t.Logf("seat %d: %d frames, %d units; worst step 社畜 %.1f, minion %.1f/%.1f, creature %.1f px; %d warps; own off ≤ %.1f px; %d ghost frames",
					me, s.frames, s.unitsDrawn, s.worstStep[world.KindHero], s.worstStep[world.KindDispatch], s.worstStep[world.KindTemp],
					maxCreatureStep(s), s.warpsSeen, s.ownOff, s.ghostsDrawn)
				checkSeen(t, s)
			}
		})
	}
	if d := DrawnCount() - d0; d != 0 {
		t.Errorf("%d points drawn inside a solid", d)
	}
	if _, bad := GuardCount(); bad != bad0 {
		t.Errorf("%d pictured points inside a solid", bad-bad0)
	}
}

// maxCreatureStep is the largest step of any creature kind.
func maxCreatureStep(s netSeen) float64 {
	w := 0.0
	for k := world.KindCopier; k < world.KindDecoy; k++ {
		w = max(w, s.worstStep[k])
	}
	return w
}

// checkSeen holds a guest's frames to TestAGuestSeesItSmoothly's rules.
func checkSeen(t *testing.T, s netSeen) {
	t.Helper()
	if s.ownDrawn == 0 || s.unitsDrawn == 0 {
		t.Fatal("the guest drew nothing")
	}
	if s.backwards > 0 {
		t.Errorf("the render clock went back %d times", s.backwards)
	}
	if s.jumps > 0 {
		t.Errorf("%d moves over %d px without a warp", s.jumps, SnapJumpPx)
	}
	// The fastest a unit goes without a warp is a dash at 600 px/s; one
	// Draw may span a stalled frame (66 ms) at the clock's fast rate.
	if lim := 600 * 0.066 * (1 + ClockRate); s.worstStep[world.KindHero] > lim {
		t.Errorf("a 社畜 moved %.1f px between two Draws, want ≤ %.1f", s.worstStep[world.KindHero], lim)
	}
	if s.popIn > 0 || s.popOut > 0 {
		t.Errorf("%d units popped in and %d out at full strength", s.popIn, s.popOut)
	}
	if lim := 90*PredictMaxTks/tps + SnapJumpPx; s.ownOff > lim {
		t.Errorf("the own 社畜 drawn %.1f px from its picture, want ≤ %.1f", s.ownOff, lim)
	}
}

// TestAMeetingFadesOut: a 社畜 that goes 去開會 (its player dropped) fades
// out standing where it was last pictured, with no bar and no status
// looks, over AwayFadeSecs, then is gone; when the player is back it
// appears at its respawn point (a warp: no lerp across the map) and fades
// in, never drawn between.
func TestAMeetingFadesOut(t *testing.T) {
	s := newSmoother(fakeField(), teams2())
	other := hp(200, 100, 0)
	walk := hp(300, 300, 0)
	walk.Status = StatusSlow
	for tk := uint32(10); tk < 20; tk++ {
		walk.X++
		s.Push(picOf(tk, walk, other), 0)
	}
	away := hp(100, 100, 1) // the meeting Places it at its respawn point
	away.Flags = heroAway
	fadeTks := AwayFadeSecs * tps
	prevAlpha := float32(2)
	for tk := uint32(20); tk < 40; tk++ {
		s.Push(picOf(tk, away, other), 0)
		for _, r := range []float64{float64(tk) - 2.5, float64(tk) - 2} {
			g := anyByID(s.At(r, nil), heroID(0))
			switch {
			case r < 20 && (g == nil || g.Alpha < 1):
				t.Fatalf("r %.1f: not drawn whole before the meeting", r)
			case r < 20:
			case r >= 20+fadeTks && g != nil:
				t.Fatalf("r %.1f: still drawn %+v after the fade", r, *g)
			case r >= 20+fadeTks:
			case g == nil:
				t.Fatalf("r %.1f: gone before its fade ended", r)
			case g.X != 310 || g.Y != 300:
				t.Errorf("r %.1f: drawn at (%v,%v), want its last pictured point (310,300)", r, g.X, g.Y)
			case !g.Down || g.Clip != clipIdle || g.Status != 0 || g.Alpha > prevAlpha:
				t.Errorf("r %.1f: fading %+v, want down (no bar), idle, no status, alpha falling", r, *g)
			default:
				prevAlpha = g.Alpha
			}
		}
	}
	back := hp(100, 100, 2)
	s.Push(picOf(60, back, other), 0)
	s.Push(picOf(61, back, other), 0)
	for _, r := range []float64{60, 60.5, 61} {
		g := anyByID(s.At(r, nil), heroID(0))
		if g == nil || g.X != 100 || g.Y != 100 || g.Alpha >= 1 {
			t.Errorf("r %.1f: back drawn %+v, want at (100,100) fading in", r, g)
		}
	}
}

// anyByID is the unit with id in us, down or not, or nil.
func anyByID(us []Unit, id uint16) *Unit {
	for i := range us {
		if us[i].ID == id {
			return &us[i]
		}
	}
	return nil
}
