package proof

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// RunConfig is one proof run.
type RunConfig struct {
	Seats   int
	Seed    uint64
	Ticks   int
	Drivers func(game.SeatID) devdrive.Driver // nil, or nil for a seat: devdrive.Stand
	Options game.Options
	Start   time.Duration // the fight clock at its start
}

// Report is what a run measured.
type Report struct {
	Hashes                        []uint64 // sim's Hash after every tick
	Result                        []byte   // the result, if the match ended within Ticks
	MaxFrameBytes, MeanFrameBytes int      // gob per frame through one persistent encoder (the first frame, with the type descriptions, left out)
}

// Run plays c through the framework's game helper (gametest, the same
// calls the realtime host makes), each seat's keys from its driver looking
// at the newest Picture. After every frame it checks the hard rule twice:
// sim's CheckSolid on the host state, and on the Picture what a guest
// draws (every pictured point free for its foot, and two pictures in a row
// with the same warp joined by a free hull). It fails t at the first
// violation, naming the tick, the body and its position. It stops early
// once the match is over.
func Run(t testing.TB, c RunConfig) Report {
	t.Helper()
	setup := gametest.Setup(rules.Info.ID, seatNames(c.Seats), 0)
	setup.Seed, setup.Options = c.Seed, c.Options
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(rules.StartAt(c.Start)), setup)
	s := rules.StateOf(r.Match)
	ds := map[game.SeatID]devdrive.Driver{}
	for i := range c.Seats {
		var d devdrive.Driver
		if c.Drivers != nil {
			d = c.Drivers(game.SeatID(i))
		}
		if d == nil {
			d = devdrive.Stand()
		}
		ds[game.SeatID(i)] = d
	}
	var rep Report
	var meter frameMeter
	var p, prev *rules.Picture
	g := newGuard(s.Space)
	for tick := range c.Ticks {
		evs := r.Step(devdrive.Inputs(ds, p))
		if canary.host != nil {
			canary.host(tick, s)
		}
		if err := s.CheckSolid(); err != nil {
			t.Fatalf("proof: seed %d: %v", c.Seed, err)
		}
		pic := r.State
		if canary.pic != nil {
			canary.pic(tick, &pic)
		}
		p, prev = &pic, p
		if err := g.check(prev, p); err != nil {
			t.Fatalf("proof: seed %d: %v", c.Seed, err)
		}
		rep.Hashes = append(rep.Hashes, s.Hash())
		meter.add(t, pic, evs)
		if done, res := r.Match.Over(); done {
			rep.Result = res
			break
		}
	}
	rep.MaxFrameBytes, rep.MeanFrameBytes = meter.max, meter.mean()
	return rep
}

// canary breaks a run on purpose, for proof's own tests only: host
// changes the host state after a Step (before CheckSolid), pic the
// Picture before the picture check. They show that Run's checks fire, so
// the soak and the fuzzer cannot silently stop guarding the rule.
var canary struct {
	host func(tick int, s *sim.State)
	pic  func(tick int, p *rules.Picture)
}

// seatNames are n players' names.
func seatNames(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("p%d", i)
	}
	return out
}

// guard checks pictures as a guest would draw them.
type guard struct {
	sp   *phys.Space
	foot world.Foot
}

func newGuard(sp *phys.Space) guard { return guard{sp: sp, foot: world.FootOf(world.KindHero)} }

// check is the picture-level hard rule (architecture 8.2) for the 社畜 in
// play in p, against the one before it.
func (g guard) check(prev, p *rules.Picture) error {
	for i, h := range p.Heroes {
		if h.Char < 0 || h.Flags&rules.HeroAway != 0 {
			continue
		}
		at := pxPt(h.X, h.Y)
		if !g.sp.Free(world.LayerWalk, g.foot, at) {
			return fmt.Errorf("tick %d: seat %d pictured at (%d, %d) px, not free", p.Tick, i, h.X, h.Y)
		}
		if prev == nil || i >= len(prev.Heroes) {
			continue
		}
		q := prev.Heroes[i]
		if q.Char >= 0 && q.Flags&rules.HeroAway == 0 && q.Warp == h.Warp && !g.sp.FreeHull(world.LayerWalk, g.foot, pxPt(q.X, q.Y), at) {
			return fmt.Errorf("tick %d: seat %d lerps (%d, %d) → (%d, %d) px through a solid", p.Tick, i, q.X, q.Y, h.X, h.Y)
		}
	}
	return nil
}

func pxPt(x, y int16) world.Pt { return world.Pt{X: int32(x) * world.Sub, Y: int32(y) * world.Sub} }

// wireFrame is a replica of framework/realtime's frame: what the host
// sends a guest each frame through one persistent gob encoder.
type wireFrame struct {
	State  rules.Picture
	Events []rules.Event
	Over   bool
	Result []byte
	Hold   struct {
		Paused    bool
		Countdown int
	}
}

// frameMeter measures frames through one persistent encoder.
type frameMeter struct {
	buf         bytes.Buffer
	enc         *gob.Encoder
	n, sum, max int
}

func (m *frameMeter) add(t testing.TB, p rules.Picture, evs []rules.Event) {
	t.Helper()
	if m.enc == nil {
		m.enc = gob.NewEncoder(&m.buf)
	}
	m.buf.Reset()
	if err := m.enc.Encode(wireFrame{State: p, Events: evs}); err != nil {
		t.Fatalf("proof: encode a frame: %v", err)
	}
	if m.n++; m.n == 1 {
		return // the type descriptions go once per link
	}
	m.sum += m.buf.Len()
	m.max = max(m.max, m.buf.Len())
}

func (m *frameMeter) mean() int {
	if m.n < 2 {
		return 0
	}
	return m.sum / (m.n - 1)
}

// FrameBytes is the gob size of each of frames (picture and events) sent
// one after another through one persistent encoder, the first one's type
// descriptions included only in its own size. The size tests use it on
// Worst and Typical.
func FrameBytes(t testing.TB, frames []rules.Picture, evs [][]rules.Event) []int {
	t.Helper()
	var m frameMeter
	out := make([]int, len(frames))
	for i, p := range frames {
		var e []rules.Event
		if i < len(evs) {
			e = evs[i]
		}
		m.add(t, p, e)
		out[i] = m.buf.Len()
	}
	return out
}
