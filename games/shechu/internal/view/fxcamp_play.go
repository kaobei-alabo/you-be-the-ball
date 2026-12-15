package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The creatures' thrown pieces in flight and their lasting looks, each
// frame.

// ShotFromCreature is Shot.Kind of a creature's thrown piece (sim's
// ShotCreature): the view draws it as the creature's own piece.
const ShotFromCreature = rules.ShotCreature

// fly starts a creature's thrown piece from where it is drawn toward its
// target, arcing over any roof between.
func (s *fxState) fly(e rules.Event, t float64, us []Unit) {
	k := s.kindOf(uint16(e.A), us)
	if _, ok := creatureShots[k]; !ok {
		return
	}
	fl := campFlight{from: uint16(e.A), to: uint16(e.B), kind: k, x0: float64(e.X), y0: float64(e.Y),
		t0: t, n: max(float64(e.N), 1)}
	if u := drawnUnit(us, fl.from); u != nil {
		fl.x0, fl.y0 = u.X, u.Y
	}
	fl.tx, fl.ty = fl.x0, fl.y0
	if v := drawnUnit(us, fl.to); v != nil {
		fl.tx, fl.ty = v.X, v.Y
	}
	fl.apex = ShotApexH
	if s.hg != nil && s.hg.W > 0 {
		fl.apex = max(fl.apex, float64(s.hg.MaxAlong(fl.x0, fl.y0, fl.tx, fl.ty))+ShotOverRoof)
	}
	if len(s.flights) >= MaxCampFlights {
		copy(s.flights, s.flights[1:])
		s.flights = s.flights[:len(s.flights)-1]
	}
	s.flights = append(s.flights, fl)
}

// dropFlightsAt removes the pieces flying at a unit that died.
func (s *fxState) dropFlightsAt(id uint16) {
	n := 0
	for _, fl := range s.flights {
		if fl.to != id {
			s.flights[n] = fl
			n++
		}
	}
	s.flights = s.flights[:n]
}

// campFlights adds every creature piece in the air at r to f.Shots and
// plays the landing of those that arrived.
func (s *fxState) campFlights(f *Frame, r float64) {
	n := 0
	for _, fl := range s.flights {
		if v := drawnUnit(f.Units, fl.to); v != nil {
			fl.tx, fl.ty = v.X, v.Y
		}
		u := (r - fl.t0) / fl.n
		if u >= 1 {
			rec := &recNoteLand
			if fl.kind == world.KindCopier {
				rec = &recCopierLand
			}
			s.start(rec, CastGo, eventAt(fl.from, fl.to, fl.tx, fl.ty), fl.t0+fl.n, f.Units, nil)
			continue
		}
		s.flights[n] = fl
		n++
		f.Shots = append(f.Shots, flightShot(&fl, max(u, 0)))
	}
	s.flights = s.flights[:n]
}

// flightShot is piece fl drawn u of the way: on an arc from the
// creature's hand to its target's chest, never lower than CreatureShotMin
// (its mesh reaches at most 0.45 from its middle, so all of it stays over
// the flying height), tumbling.
func flightShot(fl *campFlight, u float64) Shot {
	base := CreatureShotH + (ShotChestH-CreatureShotH)*u
	h := max(base+max(fl.apex-base, 0)*4*u*(1-u), CreatureShotMin)
	x, y := fl.x0+(fl.tx-fl.x0)*u, fl.y0+(fl.ty-fl.y0)*u
	t := u * fl.n / tps
	mesh := creatureShots[fl.kind]
	pose := FxPose{X: x, Y: y, H: h, Yaw: YawOf(fl.x0, fl.y0, fl.tx, fl.ty),
		Tilt: float32(2 * math.Pi * 1.2 * t), Spin: float32(2 * math.Pi * 1.8 * t), SX: 1, SY: 1, SZ: 1, Alpha: 1}
	return Shot{Kind: ShotFromCreature, Team: world.TeamNeutral, Char: -1, X: x, Y: y, H: h,
		TX: fl.tx, TY: fl.ty, Apex: fl.apex, T: float32(t), Mesh: mesh, Pose: pose}
}

// campLooks adds the lasting looks of every drawn creature at r: the idle
// marker over an idle camp (the mugs' gossip on one mug at a time), the
// copier's jam, the whiteboard's halving while its notes live.
func (s *fxState) campLooks(f *Frame, r float64) {
	sec := r / tps
	gossip := int(sec / GossipSecs)
	for i := range f.Units {
		u := &f.Units[i]
		if u.Kind < world.KindCopier || u.Down || u.Alpha <= 0 {
			continue
		}
		c := s.camps.creature(u.ID)
		if c == nil {
			continue
		}
		e := fxEnds{ax: u.X, ay: u.Y}
		switch {
		case !s.camps.awake(c.camp):
			if !idleNear(f, c.camp) {
				continue
			}
			if u.Kind != world.KindMug || s.mugTurn(c, gossip) {
				s.looks(f, lookIdle[u.Kind], sec, e)
			}
		case u.Kind == world.KindCopier:
			if age := s.camps.jammed(c.camp, r); age >= 0 {
				s.looks(f, lookJam, age, e)
			}
		case u.Kind == world.KindBoard:
			s.notesLook(f, u, c, sec)
		}
	}
}

// idleNear is whether an idle camp's marker shows: only while the own
// 社畜 is within IdleMarkPx of the camp's home (or there is none drawn),
// so idle markers do not float over the blocks seen from a lane, and the
// effect budget is not spent on camps nobody is at.
func idleNear(f *Frame, camp int8) bool {
	if f.Own < 0 || f.Own >= len(f.Units) || camp < 0 {
		return true
	}
	u := &f.Units[f.Own]
	h := world.Get().Camps[camp].Home
	x, y := h.PxF()
	return math.Hypot(u.X-x, u.Y-y) <= IdleMarkPx
}

// mugTurn is whether mug c is the one of its camp whose turn it is to
// gossip (the n-th mug of the camp in picture order).
func (s *fxState) mugTurn(c *creatureSeen, turn int) bool {
	var ids [4]uint16
	n := 0
	for i := range s.camps.n {
		if o := &s.camps.seen[i]; o.camp == c.camp && o.kind == world.KindMug && n < len(ids) {
			ids[n] = o.id
			n++
		}
	}
	return n > 0 && ids[turn%n] == c.id
}

// notesLook is the whiteboard's 「待辦事項未結」 while any note of its camp
// lives: a line from each note to it, its ring and the words.
func (s *fxState) notesLook(f *Frame, board *Unit, c *creatureSeen, sec float64) {
	notes := 0
	for i := range f.Units {
		n := &f.Units[i]
		if n.Kind != world.KindNote || n.Down || n.Alpha <= 0 || math.Hypot(n.X-board.X, n.Y-board.Y) > BoardNotesPx {
			continue
		}
		if nc := s.camps.creature(n.ID); nc == nil || nc.camp != c.camp {
			continue
		}
		notes++
		e := fxEnds{from: [2]float64{n.X, n.Y}, to: [2]float64{board.X, board.Y}}
		if pc, ok := lookNoteLink.at(sec, e); ok {
			emit(f, &lookNoteLink, pc, world.TeamNeutral)
		}
	}
	if notes > 0 {
		s.looks(f, lookNotes, sec, fxEnds{ax: board.X, ay: board.Y})
	}
}

// looks emits parts at t seconds with anchors e (each moved by its Off).
func (s *fxState) looks(f *Frame, parts []FxPart, t float64, e fxEnds) {
	for i := range parts {
		pe := e
		pe.ax, pe.ay = e.ax+float64(parts[i].Off[0]), e.ay+float64(parts[i].Off[1])
		if pc, ok := parts[i].at(t, pe); ok {
			emit(f, &parts[i], pc, world.TeamNeutral)
		}
	}
}
