package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// fxState plays the ability effects on the render clock: each EvCast
// starts its recipe's stage where the caster and target are drawn, each
// status a 社畜 shows brings its StatusFx, and a refused press flashes its
// HUD slot. The Model owns one (Model.fx) and calls event from its event
// handler and frame from Frame; it keeps its slices, so a warm frame
// allocates nothing.
type fxState struct {
	live    []fxLive
	campZ   []int                // this frame's zones of the camps' event looks (budget.go)
	since   [maxHeroID][]float64 // render-clock tick each StatusFx of each 社畜 began, or -1
	noTgt   [3]float64           // the own 社畜's last refused press per slot, or -1
	ready   [3]float64           // … when each slot last came off cooldown, or -1
	lastCD  [3]uint8
	flicker [2 * world.NBuildings]float64 // when each building's lights began to flicker out, or -1
	flagged uint8                         // bit id: 社畜 id is flagged (列管), from the picture's zones
	hg      *worldgen.HeightGrid          // the model's: thrown pieces arc over the roofs
	init    bool

	// Since M4 (fxzones.go): the markers and decoys the pictures show, and
	// where each 社畜 last stood in them; where 爆紅's last jump landed.
	zones   []fxZone
	chainAt [2]float64
	prevAt  [maxHeroID][2]float64 // each 社畜 as drawn the frame before (a warp's start)

	// walls are the smoother's (Model sets them; nil in bare tests): a
	// prop set beside a unit is moved off a wall (clearOf).
	walls walls

	// Since M5 (camps.go, fxcamp*.go, fxorient.go): the camps as pictured,
	// the creatures' pieces in flight, the area plate, what the alert
	// lines are about, the arrows' buffer, the world (from the first
	// event, else world.Get) and the frame being made between frame and
	// hud.
	camps   campTrack
	flights []campFlight
	plates  plateTrack
	tags    alertTags
	arrows  []Arrow
	w       *world.World
	f       *Frame
}

// fxLive is one stage of a cast in play.
type fxLive struct {
	rec    *FxRecipe
	stage  uint8
	a, b   uint16     // caster, target (0: none)
	team   world.Team // the caster's
	px, py float64    // the event's point: the point the cast locked
	sx, sy float64    // where the caster stood at the press
	lx, ly float64    // where the target was drawn at the press (else the event's point)
	yaw    float32    // the aim: toward the target, else the way the caster faced
	far    float32    // how far the target was, a share of FarPx (0..1)
	t0     float64    // render-clock tick it begins
	pins   [maxParts]fxPin
}

// fxPin is a part's anchor and arc origin as they were when it started.
type fxPin struct {
	ok           bool
	x, y         float64
	fromX, fromY float64
	to           [2]float64 // a pinned strip's far end
}

// Caps: the most stages in play (the oldest go first) and the most parts
// a stage may have (TestEveryAbilityHasAnFx holds the recipes to it).
const (
	MaxFx    = 48
	maxParts = 8
)

// reset readies the state on first use.
func (s *fxState) reset() {
	if s.init {
		return
	}
	s.init = true
	for i := range s.noTgt {
		s.noTgt[i], s.ready[i] = -1, -1
	}
	for i := range s.flicker {
		s.flicker[i] = -1
	}
	for i := range s.since {
		s.since[i] = make([]float64, len(statusList))
		for j := range s.since[i] {
			s.since[i][j] = -1
		}
	}
	s.zones = make([]fxZone, 0, maxLastZones)
}

// event takes an event at render-clock tick t, with the units as drawn;
// own is the own 社畜's unit id. It reports whether the event was only an
// effect's (EvCast, EvNoTarget): an EvShot of a pan also plays 甩鍋's
// throw but stays the shot's too.
func (s *fxState) event(e rules.Event, t float64, us []Unit, own uint16, w *world.World) bool {
	s.reset()
	if w != nil && w != s.w {
		s.useWorld(w)
	}
	s.fought(e, t, own)
	if s.campEvent(e, t, us) {
		return true
	}
	switch e.K {
	case rules.EvNoTarget:
		if uint16(e.A) == own && e.N >= 0 {
			s.noTgt[e.N%3] = t
		}
		return true
	case rules.EvCast:
		rec := RecipeOf(kit.CharID(e.N/3), int(e.N%3))
		if rec == nil || e.N < 0 {
			return true
		}
		if e.T > 0 {
			s.start(rec, CastWind, e, t, us, nil)
		}
		if l := s.start(rec, CastGo, e, t+float64(e.T), us, w); l != nil && rec.Chain {
			s.chainAt = [2]float64{l.lx, l.ly} // where the first jump leaves from
		}
		s.each(rec, e, t+float64(e.T), us)
		return true
	case rules.EvRecast:
		s.recast(e, t, us)
		return true
	case rules.EvLand:
		if rec := RecipeOf(kit.CharID(e.N/3), int(e.N%3)); rec != nil && e.N >= 0 {
			e.B = 0 // it lands at X/Y, not on anyone
			s.start(rec, CastLand, e, t, us, nil)
		}
		return true
	case rules.EvCancel:
		s.cancel(e, t)
		return true
	case rules.EvChain:
		s.chain(e, t, us)
		return true
	case rules.EvShot:
		switch e.T {
		case ShotFromPan:
			s.start(RecipeOf(kit.CharManager, 1), CastExtra, e, t, us, nil)
		case ShotFromAbility:
			s.land(e, t, us)
		}
	}
	return false
}

// cancel takes back a cast the sim cancelled (a stun or silence in its
// wind-up) or that fizzled (its target dead or 去開會 at the release): its
// wind-up and the effect still to come or just begun are dropped, and so
// is the building flicker that effect was to bring. Older casts of the
// same ability (a cooldown ago at least) stay.
func (s *fxState) cancel(e rules.Event, t float64) {
	s.reset()
	if e.N < 0 {
		return
	}
	rec := RecipeOf(kit.CharID(e.N/3), int(e.N%3))
	if rec == nil {
		return
	}
	from := t - cancelSlack
	s.drop(func(l *fxLive) bool {
		return l.rec == rec && l.a == uint16(e.A) && (l.stage == CastWind || (l.stage == CastGo || l.stage == CastEach) && l.t0 >= from)
	})
	if rec.Blackout > 0 {
		for i, t0 := range s.flicker {
			if t0 >= from {
				s.flicker[i] = -1
			}
		}
	}
}

// cancelSlack is how many render ticks before an EvCancel a cast's effect
// may have been scheduled and still be its (a guest plays a skipped
// tick's events a few ticks late).
const cancelSlack = 4

// start plays stage st of rec from render-clock tick t0 (t is when the
// event came: where the caster stands then is where it stood at the
// press, where the target stands is where the cast was locked). w, when
// given, is for the buildings a blackout reaches. It returns the stage
// begun (valid until the next start), or nil for a stage with no parts.
func (s *fxState) start(rec *FxRecipe, st uint8, e rules.Event, t0 float64, us []Unit, w *world.World) *fxLive {
	if len(rec.Stages[st]) == 0 {
		return nil
	}
	l := fxLive{rec: rec, stage: st, a: uint16(e.A), b: uint16(e.B), px: float64(e.X), py: float64(e.Y), t0: t0,
		team: world.TeamNeutral}
	l.sx, l.sy = l.px, l.py
	if u := drawnUnit(us, l.a); u != nil {
		l.team, l.sx, l.sy, l.yaw = u.Team, u.X, u.Y, u.Yaw
	}
	l.lx, l.ly = l.px, l.py
	if v := drawnUnit(us, l.b); v != nil && l.b != l.a {
		l.lx, l.ly = v.X, v.Y
		l.yaw = YawOf(l.sx, l.sy, v.X, v.Y)
		l.far = float32(min(math.Hypot(v.X-l.px, v.Y-l.py)/FarPx, 1))
	}
	if rec.Unique && st == CastGo {
		s.drop(func(o *fxLive) bool { return o.rec == rec && o.a == l.a && o.stage == st })
	}
	if len(s.live) >= MaxFx {
		copy(s.live, s.live[1:])
		s.live = s.live[:len(s.live)-1]
	}
	s.live = append(s.live, l)
	if rec.Blackout > 0 && w != nil && l.team != world.TeamNeutral {
		for i := range w.Buildings {
			b := &w.Buildings[i]
			if b.Team != l.team && boxDistPx(b.Box, l.sx, l.sy) <= rec.Blackout {
				s.flicker[i] = t0
			}
		}
	}
	return &s.live[len(s.live)-1]
}

// drop removes the stages gone says.
func (s *fxState) drop(gone func(*fxLive) bool) {
	n := 0
	for i := range s.live {
		if !gone(&s.live[i]) {
			s.live[n] = s.live[i]
			n++
		}
	}
	s.live = s.live[:n]
}

// frame adds what the effects show at render clock r to f: decals to
// f.Zones, flying pieces to f.Shots (after the shots already there),
// stamps to f.Stamps, and a flicker to the buildings blacked out.
func (s *fxState) frame(f *Frame, r float64) {
	s.reset()
	f.Zones, f.Stamps = f.Zones[:0], f.Stamps[:0]
	s.campZ = s.campZ[:0]
	s.drop(func(l *fxLive) bool {
		n0 := len(f.Zones)
		on := s.playLive(f, l, r)
		if isCreature(l.a) || isCampRecipe(l.rec) {
			for i := n0; i < len(f.Zones); i++ {
				s.campZ = append(s.campZ, i)
			}
		}
		return !on
	})
	s.statuses(f, r)
	s.lasting(f, r)
	for i, t0 := range s.flicker {
		if t0 < 0 {
			continue
		}
		age := (r - t0) / tps
		if age < 0 {
			continue // a wind-up still running: the lights go when it goes off
		}
		if age >= FlickerSecs {
			s.flicker[i] = -1
			continue
		}
		f.Bldg[i].Dark = math.Mod(age*FlickerHz, 1) < 0.5 || age > FlickerSecs*0.6
	}
	s.orientFrame(f, r)
}

// The building flicker of 全棟停電: lights stutter this long, then stay out
// (the sim's Dark keeps them out for the rest of the 4 s).
const (
	FlickerSecs = 0.7
	FlickerHz   = 12
)

// playLive adds one stage's parts at r and reports whether any part is
// still to come or showing.
func (s *fxState) playLive(f *Frame, l *fxLive, r float64) bool {
	parts := l.rec.Stages[l.stage]
	if len(parts) == 0 {
		return false
	}
	t := (r - l.t0) / tps
	alive := false
	caster, target := drawnUnit(f.Units, l.a), drawnUnit(f.Units, l.b)
	for i := range parts {
		p := &parts[i]
		pt := t - float64(p.Start)
		if p.Life <= 0 || pt < float64(p.Life) {
			alive = true
		}
		if pt < 0 || i >= maxParts {
			continue
		}
		e, ok := l.ends(p, &l.pins[i], caster, target)
		if !ok {
			continue
		}
		e.ax, e.ay = s.clearOf(p, e.ax-float64(p.Off[0]), e.ay-float64(p.Off[1]))
		e.hg = s.hg
		if pc, ok := p.at(pt, e); ok {
			emit(f, p, pc, l.team)
		}
	}
	return alive
}

// ends is where part p of stage l is anchored this frame. A pinned part
// keeps where it began; a part whose unit is not drawn falls back to the
// event's point (a target gone) or is not shown (its caster gone).
func (l *fxLive) ends(p *FxPart, pin *fxPin, caster, target *Unit) (fxEnds, bool) {
	cx, cy := l.sx, l.sy
	if caster != nil {
		cx, cy = caster.X, caster.Y
	} else if p.At == AtCaster || p.At == AtPath || p.At == AtLink {
		if !pin.ok {
			return fxEnds{}, false
		}
	}
	tx, ty := l.px, l.py
	if target != nil {
		tx, ty = target.X, target.Y
	}
	e := fxEnds{yaw: l.yaw, far: l.far}
	switch p.At {
	case AtCaster:
		e.ax, e.ay = cx, cy
	case AtTarget:
		e.ax, e.ay = tx, ty
	case AtPoint:
		e.ax, e.ay = l.sx, l.sy
	case AtLocked:
		e.ax, e.ay = l.lx, l.ly
	case AtPath:
		e.from, e.to = [2]float64{l.sx, l.sy}, [2]float64{cx, cy}
	case AtLink:
		e.from, e.to = [2]float64{cx, cy}, [2]float64{tx, ty}
	case AtAim:
		e.from = [2]float64{l.sx, l.sy}
	case AtHop:
		e.from, e.to = [2]float64{l.sx, l.sy}, [2]float64{tx, ty}
	case AtShove:
		if !pin.ok {
			*pin = fxPin{ok: true, x: tx, y: ty}
		}
		e.from, e.to = [2]float64{pin.x, pin.y}, [2]float64{tx, ty}
		return e, true
	}
	if p.Pin || p.Arc > 0 {
		if !pin.ok {
			*pin = fxPin{ok: true, x: e.ax, y: e.ay, fromX: cx, fromY: cy, to: e.to}
		}
		if p.Pin {
			e.ax, e.ay = pin.x, pin.y
			if p.At == AtHop || p.At == AtLink {
				e.to = pin.to
			}
		}
		if p.Arc > 0 {
			e.from = [2]float64{pin.fromX, pin.fromY}
		}
	}
	e.ax += float64(p.Off[0])
	e.ay += float64(p.Off[1])
	return e, true
}

// emit puts a posed piece where it is drawn.
func emit(f *Frame, p *FxPart, pc fxPiece, team world.Team) {
	col := pc.col
	if p.Team {
		col = teamCol(team)
	}
	if pc.stamp != "" {
		f.Stamps = append(f.Stamps, Stamp{Text: pc.stamp, X: pc.pose.X, Y: pc.pose.Y, H: pc.pose.H,
			Alpha: pc.pose.Alpha, Col: col, Big: p.Big, Small: p.Small})
	}
	switch {
	case pc.mesh == MeshNone:
	case pc.mesh < nDecals:
		if col.A == 0 {
			col = colWhiteFx
		}
		f.Zones = append(f.Zones, Zone{Mesh: pc.mesh, Pose: pc.pose, Col: col})
	default:
		f.Shots = append(f.Shots, Shot{Kind: ShotFromHero, Team: team, Char: -1, X: pc.pose.X, Y: pc.pose.Y,
			H: pc.pose.H, Mesh: pc.mesh, Pose: pc.pose})
	}
}

// drawnUnit is the drawn unit with id, not down, or nil.
func drawnUnit(us []Unit, id uint16) *Unit {
	if id == 0 {
		return nil
	}
	for i := range us {
		if us[i].ID == id && !us[i].Down {
			return &us[i]
		}
	}
	return nil
}

// boxDistPx is how far map point (x, y) is from box b, px (0 inside).
func boxDistPx(b world.Box, x, y float64) float64 {
	x0, y0 := float64(b.X0)/world.Sub, float64(b.Y0)/world.Sub
	x1, y1 := float64(b.X1)/world.Sub, float64(b.Y1)/world.Sub
	dx := max(x0-x, 0, x-x1)
	dy := max(y0-y, 0, y-y1)
	return math.Hypot(dx, dy)
}
