package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// An ability going off (architecture 4.7 step 5): on release the row runs
// its Self effects, then lays its zone, sets its decoy or its recast
// marker, then either starts the caster's own Move (its hits come when the
// move ends, forced.go) or delivers its hits now, by a flying thing, or
// later where it was cast (a Drop). A target dead or 去開會 by the release
// fizzles: nothing happens and the cooldown stays spent.

// release is ability job.Slot of h going off.
func (s *State) release(h *Hero, job CastJob) {
	a := &kit.Get(h.Char).Ab[job.Slot]
	kind := int16(abilityKind(h.Char, job.Slot))
	if job.Target != 0 && job.Target != h.ID && !s.live(job.Target) {
		s.emit(Event{K: EvCancel, A: h.ID, N: kind})
		return
	}
	ctx := s.ctxOf(h, job.Slot, job.Target)
	ctx.centre = job.From
	if a.Area.Kind == kit.AreaCircleAtTarget || a.Area.Kind == kit.AreaLine {
		ctx.centre = job.At // a line runs from the caster toward the locked point
	}
	ctx.dist = world.DistPx(job.From, job.At)
	for _, e := range a.Self {
		s.apply(&ctx, e, h.ID)
	}
	if a.Zone != nil {
		s.addZone(h, job, a)
	}
	if a.Summon != nil {
		if s.holdOff { // it stands once every release of the tick has gone off
			s.held = append(s.held, heldFx{to: h.ID, job: job})
		} else {
			s.summon(h, job, a)
		}
	}
	if a.Recast != nil {
		h.Recast.Marker, h.Recast.Left = h.Body.Pos(), Ticks(a.Recast.Life)
	}
	switch {
	case a.Move != nil:
		s.startMove(h, job, a)
	case a.Deliver.Kind == kit.DeliverMissile:
		s.launch(Missile{From: h.ID, Seat: h.Seat, Team: h.Team, To: job.Target, At: h.Body.Pos(),
			Speed: a.Deliver.Speed, Kind: ShotAbility, Hit: HitAbility, Ab: job.Slot + 1, Dist: ctx.dist})
	case a.Deliver.Kind == kit.DeliverDelay || a.Deliver.Kind == kit.DeliverGrow:
		n := Ticks(a.Deliver.Delay)
		s.Drops = append(s.Drops, Drop{Owner: h.ID, Seat: h.Seat, Char: h.Char, Slot: job.Slot, At: ctx.centre,
			Target: job.Target, Left: n, N: n})
	default:
		s.deliver(&ctx, a, job.Target)
	}
}

// ctxOf is the context of h's ability slot aimed at target.
func (s *State) ctxOf(h *Hero, slot int8, target UnitID) castCtx {
	return castCtx{h: h, slot: slot, lvl: int(h.Level), centre: h.Body.Pos(), target: target}
}

// deliver runs a row's hits: every effect, in the row's order, on every
// unit of its area that matches the effect's Who. An effect on the caster
// (WhoSelf) runs once; a building disable looks for buildings itself.
//
// A chain's units come in jump order: each jump is told with an EvChain
// (A the unit it leaves, B the one it reaches, X/Y where, N the jump),
// and its damage falls off by the row's Falloff a jump (爆紅: 15%).
func (s *State) deliver(ctx *castCtx, a *kit.Ability, target UnitID) {
	units := s.areaUnits(ctx, a, target)
	chain := a.Area.Kind == kit.AreaChain
	if chain {
		s.tellChain(units)
	}
	for _, e := range a.Hits {
		switch {
		case e.Who == kit.WhoSelf:
			s.apply(ctx, e, ctx.h.ID)
		case e.Op == kit.OpBuildingDisable:
			s.disableBuildings(ctx, e)
		default:
			ctx.mul = 0
			for j, id := range units {
				if chain {
					ctx.mul = math.Pow(1-a.Area.Falloff, float64(j))
				}
				if s.who(ctx, e.Who, id, target) {
					s.apply(ctx, e, id)
				}
			}
			ctx.mul = 0
		}
	}
}

// tellChain emits an EvChain for every jump of a chain (units in order).
func (s *State) tellChain(units []UnitID) {
	for j := 1; j < len(units); j++ {
		p, _ := s.pointOf(units[j], world.Pt{})
		x, y := pxOf(p)
		s.emit(Event{K: EvChain, A: units[j-1], B: units[j], X: x, Y: y, N: int16(j)})
	}
}

// drops is step 9's part for the areas that land later (Drop): each counts
// down in step 3 (dropTicks) and lands here when its time is up, at the
// point locked at the press, on whoever is inside then (the target it was
// cast on need not be: an area wind-up does not follow anyone). A caster
// who died since still lands it; one gone 去開會 does not (the same rule as
// an ability's missile).
func (s *State) drops() {
	if len(s.Drops) == 0 {
		return
	}
	keep := s.Drops[:0]
	for _, d := range s.Drops {
		if d.Left > 0 {
			keep = append(keep, d)
			continue
		}
		h := s.heroOf(d.Owner)
		if gone(h) {
			// Its caster went 去開會: like an ability's missile
			// (missileLands), it never lands; the screen drops its circle.
			s.emit(Event{K: EvCancel, A: d.Owner, N: int16(abilityKind(d.Char, d.Slot))})
			continue
		}
		ctx := s.ctxOf(h, d.Slot, d.Target)
		ctx.centre = d.At
		x, y := pxOf(d.At)
		s.emit(Event{K: EvLand, A: h.ID, X: x, Y: y, N: int16(abilityKind(d.Char, d.Slot))})
		s.deliver(&ctx, &kit.Get(d.Char).Ab[d.Slot], d.Target)
	}
	clear(s.Drops[len(keep):])
	s.Drops = keep
}

// dropTicks counts every Drop down a tick (step 3).
func (s *State) dropTicks() {
	for i := range s.Drops {
		s.Drops[i].Left--
	}
}

// missileLands is an ability's flying stamp reaching its target
// (Missile.Ab), the row's hits delivered to it then.
func (s *State) missileLands(m *Missile) {
	h := s.heroOf(m.From)
	if gone(h) {
		return // its caster went 去開會 since the press
	}
	slot := m.Ab - 1
	ctx := s.ctxOf(h, slot, m.To)
	ctx.dist = m.Dist
	s.deliver(&ctx, &kit.Get(h.Char).Ab[slot], m.To)
}

// gone is whether h has left the match's play for a meeting (去開會):
// what it had in flight or waiting to land is called off then, as its
// marker and its held-back effects are (leavePlay). A caster who died in
// between still lands it, as a normal attack's shot already thrown does
// (architecture question 20 has the reading).
func gone(h *Hero) bool { return h == nil || h.Meeting }

// disableBuildings is 全棟停電's darkness: every enemy building whose box
// is within e.R of the area's centre stops shooting for e.Dur (a locked
// one too: the disable is the one aim that may pick it).
func (s *State) disableBuildings(ctx *castCtx, e kit.Effect) {
	w := world.Get()
	for i := range s.Bldg {
		b := &s.Bldg[i]
		if w.Buildings[i].Team == enemy(ctx.h.Team) && !b.Fallen && boxDist(ctx.centre, w.Buildings[i].Box) <= e.R {
			b.Dark = max(b.Dark, Ticks(e.Dur))
		}
	}
}

// The kinds of a forced move (Forced.Kind).
const (
	forcedNone   uint8 = iota
	forcedDash         // an own dash to a point (陌生開發, 準時下班)
	forcedCharge       // an own charge that stops at the first enemy touched (送水來了)
	forcedRun          // an own run that hits every enemy on its path (跑腿)
	forcedKnock        // a knockback
	forcedPull         // a pull
	forcedWarp         // a placed move: a blink, a warp, either half of a swap
)

// startMove sets h's own move for ability a: swept for a dash, charge,
// run-through or dash-away, placed for a blink or a warp. The target's
// point is read now; a target on the caster's own point, or none, means
// the caster's facing.
func (s *State) startMove(h *Hero, job CastJob, a *kit.Ability) {
	m := a.Move
	from := h.Body.Pos()
	to, has := s.pointOf(job.Target, from)
	has = has && job.Target != h.ID
	if !has {
		to = job.At
	}
	dir := to.Sub(from)
	if dir == (world.Pt{}) {
		dir = walkPoint(h, 1).Sub(from)
	}
	d := world.DistPx(from, to)
	f := Forced{Slot: job.Slot, Target: job.Target}
	length := m.Dist
	switch m.Kind {
	case kit.MoveDash:
		f.Kind = forcedDash
		if has {
			length = max(0, d-StopBeside)
		}
	case kit.MoveCharge:
		f.Kind = forcedCharge
	case kit.MoveRunThrough:
		f.Kind, length = forcedRun, max(m.Dist, d+m.Past)
	case kit.MoveAway:
		f.Kind = forcedDash
		if has {
			dir = world.Pt{X: -dir.X, Y: -dir.Y}
		}
	case kit.MoveBlink:
		f.Kind, f.Dest, f.Via = forcedWarp, to.Sub(scaleTo(dir, StopBeside)), from
	case kit.MoveWarpPast:
		f.Kind, f.Dest, f.Via = forcedWarp, to.Add(scaleTo(dir, m.Past)), to
	}
	if f.Kind == forcedWarp {
		f.N = 1
	} else {
		f.Move, f.N = scaleTo(dir, length), ticksFor(length, m.Speed)
	}
	f.Left = f.N
	h.Forced = f
	if dir != (world.Pt{}) {
		h.Facing = uint8(dirToward(from, from.Add(dir)))
		h.Walked = h.Facing
	}
}

// knockMul is how much farther a knockback carries c: the largest
// KnockbackMul of the zones it stands in whose owner is its enemy (小心地滑
// doubles it), else 1.
func (s *State) knockMul(c *Core) float64 {
	mul := 1.0
	for i := range s.Zones {
		z := &s.Zones[i]
		if zr := zoneRow(z); zr.KnockbackMul > 0 && z.Team != c.Team && world.DistPx(z.At, c.Body.Pos()) <= zr.R {
			mul = max(mul, zr.KnockbackMul)
		}
	}
	return mul
}

// scaleTo is the vector of length px along dir (1/16 px, each axis
// rounded half away from zero, so a way and its opposite give opposite
// vectors and the halves stay mirrors).
func scaleTo(dir world.Pt, px float64) world.Pt {
	n := math.Hypot(float64(dir.X), float64(dir.Y))
	if n == 0 {
		return world.Pt{}
	}
	k := px * world.Sub / n
	return world.Pt{X: int32(math.Round(float64(dir.X) * k)), Y: int32(math.Round(float64(dir.Y) * k))}
}

// ticksFor is how many ticks a move of px takes at speed px/s (at least
// one).
func ticksFor(px, speed float64) int32 {
	if speed <= 0 {
		return 1
	}
	return max(1, int32(math.Ceil(px*TPS/speed-1e-9)))
}
