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
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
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
	// Picks is each seat's 社畜 (rules.Picks: the Pick phase is skipped);
	// nil runs the Pick phase, the drivers choosing or the timer.
	Picks []kit.CharID
	// Scene, if set, is called on the host state before every frame's
	// Step (frame counts from 0), to stage a fight: it must move bodies
	// through phys only, in a tick of their own (s.Tick++ first), as the
	// sim tests do, so the hard rule is checked on what it does too.
	Scene func(frame int, s *sim.State)
	// Drops, if set, says before every frame which seats drop (Away)
	// and which come back (Back), as the realtime host calls them when a
	// guest's link goes and when it claims its seat again; an away seat
	// sends no input.
	Drops func(frame int) (away, back []game.SeatID)
	// Bots is how many of the last seats are computer seats, as the
	// lobby's 電腦補位 makes them, and Wrap the rules that play them
	// (bot.Wrap: proof may not import bot, whose tests import proof).
	// Drivers is asked only for the people's seats; the host state is
	// found behind the wrapper's match (its Unwrap), and the hard rule
	// is checked as for any run. The strength is Options' 電腦強度.
	Bots int
	Wrap func(Game) Game
}

// Game is the rules as Run plays them.
type Game = game.RealtimeGame[rules.Picture, rules.Input, rules.Event]

// Match is one match as Run plays it.
type Match = game.RealtimeMatch[rules.Picture, rules.Input, rules.Event]

// Report is what a run measured.
type Report struct {
	Hashes                        []uint64 // sim's Hash after every tick
	Result                        []byte   // the result, if the match ended within Ticks
	MaxFrameBytes, MeanFrameBytes int      // gob per frame through one persistent encoder (the first frame, with the type descriptions, left out)
	MaxEvents, MaxMinions         int      // the most events in one frame, the most minion records in one picture
	Casts, Forced                 int      // abilities cast (EvCast), and 社畜-frames pictured on a forced move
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
	r, s := start(t, c)
	ds := map[game.SeatID]devdrive.Driver{}
	for i := range c.Seats - c.Bots {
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
	var p *rules.Picture
	g := newGuard(s.Space)
	gone := map[game.SeatID]bool{}
	for tick := range c.Ticks {
		if c.Scene != nil {
			c.Scene(tick, s)
		}
		in := devdrive.Inputs(ds, p)
		if c.Drops != nil {
			drop(r.Match, c.Drops, tick, gone)
			for seat := range gone {
				delete(in, seat)
			}
		}
		evs := r.Step(in)
		pic := checkFrame(t, c, tick, s, r.State, g, p)
		p = &pic
		rep.Hashes = append(rep.Hashes, s.Hash())
		rep.MaxEvents, rep.MaxMinions = max(rep.MaxEvents, len(evs)), max(rep.MaxMinions, pic.NMinions())
		rep.count(pic, evs)
		meter.add(t, pic, evs)
		if done, res := r.Match.Over(); done {
			rep.Result = res
			break
		}
	}
	rep.MaxFrameBytes, rep.MeanFrameBytes = meter.max, meter.mean()
	return rep
}

// start makes c's match through the framework helper, the rules wrapped
// by c.Wrap when c has computer seats, and finds the host state.
func start(t testing.TB, c RunConfig) (*gametest.Realtime[rules.Picture, rules.Input, rules.Event], *sim.State) {
	t.Helper()
	setup := gametest.Setup(rules.Info.ID, seatNames(c.Seats-c.Bots), c.Bots)
	setup.Seed, setup.Options = c.Seed, c.Options
	opts := []rules.Option{rules.StartAt(c.Start)}
	if c.Picks != nil {
		opts = append(opts, rules.Picks(c.Picks...))
	}
	var g Game = rules.New(opts...)
	if c.Bots > 0 {
		if c.Wrap == nil {
			t.Fatal("proof: computer seats need RunConfig.Wrap (bot.Wrap)")
		}
		g = c.Wrap(g)
	}
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, g, setup)
	m := r.Match
	if u, ok := m.(interface{ Unwrap() Match }); ok {
		m = u.Unwrap()
	}
	s := rules.StateOf(m)
	if s == nil {
		t.Fatal("proof: no host state behind the match")
	}
	return r, s
}

// drop tells m which seats dropped and came back before frame (Drops),
// keeping gone, the seats away now.
func drop(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], f func(int) (away, back []game.SeatID), frame int, gone map[game.SeatID]bool) {
	away, back := f(frame)
	for _, seat := range away {
		m.Away(seat)
		gone[seat] = true
	}
	for _, seat := range back {
		m.Back(seat)
		delete(gone, seat)
	}
}

// checkFrame is Run's two checks of the hard rule after a frame (with the
// canaries' breakage first): CheckSolid on the host state, then the
// picture as a guest draws it against the one before (prev). It returns
// the picture checked.
func checkFrame(t testing.TB, c RunConfig, tick int, s *sim.State, pic rules.Picture, g guard, prev *rules.Picture) rules.Picture {
	t.Helper()
	if canary.host != nil {
		canary.host(tick, s)
	}
	if err := s.CheckSolid(); err != nil {
		t.Fatalf("proof: seed %d: %v", c.Seed, err)
	}
	if canary.pic != nil {
		canary.pic(tick, &pic)
	}
	if err := g.check(prev, &pic); err != nil {
		t.Fatalf("proof: seed %d: %v", c.Seed, err)
	}
	return pic
}

// count adds a frame's casts and forced moves to the report.
func (r *Report) count(p rules.Picture, evs []rules.Event) {
	for _, e := range evs {
		if e.K == rules.EvCast {
			r.Casts++
		}
	}
	for _, h := range p.Heroes {
		if h.Flags&rules.HeroForced != 0 {
			r.Forced++
		}
	}
}

// canary breaks a run on purpose, for proof's own tests only: host
// changes the host state after a Step (before CheckSolid), pic the
// Picture before the picture check. They show that Run's checks fire, so
// the soak and the fuzzer cannot silently stop guarding the rule.
var canary struct {
	host func(tick int, s *sim.State)
	pic  func(tick int, p *rules.Picture)
}

// Cast is n different 社畜 for RunConfig.Picks, a spread of melee and
// ranged: 業務, 實習生, 客服, 總務, 行銷, 法務 by seat.
func Cast(n int) []kit.CharID {
	return []kit.CharID{kit.CharSales, kit.CharIntern, kit.CharService, kit.CharGeneral, kit.CharMarketing, kit.CharLegal}[:n]
}

// MeleeCast is n of the six melee 社畜 for RunConfig.Picks: 主管, 客服,
// 業務, 總務, 實習生, 稽核 by seat, so a 1v1 is 主管 against 客服 and a 3v3
// has every melee ability.
func MeleeCast(n int) []kit.CharID {
	return []kit.CharID{kit.CharManager, kit.CharService, kit.CharSales, kit.CharGeneral, kit.CharIntern, kit.CharAuditor}[:n]
}

// CastOf is n different 社畜 for RunConfig.Picks, taken from all 14 in
// turn from seed: seed k starts at 社畜 k×n mod 14, so seeds 0..6 of a 3v3
// field each 社畜 three times and every ability is in the soak.
func CastOf(seed uint64, n int) []kit.CharID {
	out := make([]kit.CharID, n)
	for i := range out {
		out[i] = kit.CharID((int(seed)*n + i) % kit.NChars)
	}
	return out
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
// play, the decoys, the creatures and the minions in p, against the one
// before it.
func (g guard) check(prev, p *rules.Picture) error {
	if err := g.checkHeroes(prev, p); err != nil {
		return err
	}
	if err := g.checkDecoys(p); err != nil {
		return err
	}
	if err := g.checkCreatures(prev, p); err != nil {
		return err
	}
	return g.checkMinions(prev, p)
}

// checkDecoys is the picture-level rule for the 董事長立牌 records
// (Picture.Zones of kind rules.ZoneKindDecoy): each pictured point free
// for the decoy's foot on the Walk layer. A decoy is placed, never moved,
// and the screen snaps it (a warp), so there is no lerp to check.
func (g guard) checkDecoys(p *rules.Picture) error {
	f := world.FootOf(world.KindDecoy)
	for _, z := range p.Zones {
		if z.Kind == rules.ZoneKindDecoy && !g.sp.Free(world.LayerWalk, f, pxPt(z.X, z.Y)) {
			return fmt.Errorf("tick %d: decoy of seat %d pictured at (%d, %d) px, not free", p.Tick, z.Owner, z.X, z.Y)
		}
	}
	return nil
}

// checkHeroes is the picture-level rule for the 社畜.
func (g guard) checkHeroes(prev, p *rules.Picture) error {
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

// checkMinions is the picture-level rule for the minion records: each
// pictured point free for its foot on the MinionLane layer, and the same
// minion in two pictures in a row with the same warp (mod 4, as packed)
// joined by a free hull. A minion on its way out of its 總公司 is whole
// (nothing can hurt it) and never goes back to leaving once it was
// pictured ordinary. Records are in id order in both pictures.
func (g guard) checkMinions(prev, p *rules.Picture) error {
	j, nPrev := 0, 0
	if prev != nil {
		nPrev = prev.NMinions()
	}
	for i := range p.NMinions() {
		m := p.Minion(i)
		at := pxPt(m.X, m.Y)
		f := world.FootOf(m.Kind)
		if !g.sp.Free(world.LayerMinionLane, f, at) {
			return fmt.Errorf("tick %d: minion %d pictured at (%d, %d) px, not free", p.Tick, m.ID, m.X, m.Y)
		}
		if m.Leaving() && m.HPFrac != 255 {
			return fmt.Errorf("tick %d: minion %d on its way out took damage (%d/255)", p.Tick, m.ID, m.HPFrac)
		}
		for j < nPrev && prev.Minion(j).ID < m.ID {
			j++
		}
		if j >= nPrev {
			continue
		}
		if q := prev.Minion(j); q.ID == m.ID && m.Leaving() && !q.Leaving() {
			return fmt.Errorf("tick %d: minion %d went back to leaving its 總公司", p.Tick, m.ID)
		}
		if q := prev.Minion(j); q.ID == m.ID && q.Warp == m.Warp && !g.sp.FreeHull(world.LayerMinionLane, f, pxPt(q.X, q.Y), at) {
			return fmt.Errorf("tick %d: minion %d lerps (%d, %d) → (%d, %d) px through a solid", p.Tick, m.ID, q.X, q.Y, m.X, m.Y)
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
