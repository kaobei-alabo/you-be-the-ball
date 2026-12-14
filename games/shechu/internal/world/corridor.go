package world

import (
	"fmt"
	"math"
)

// SteerOff is how far off the lane at distance d a body with foot f may
// steer and still stand on open cells: MinionOff (68 px) on the axis
// streets, less on the 45° ramps. There a square foot's corner reaches √2
// times as far across, and the cells at a diagonal kerb are closed up to
// one cell diagonal short of it (the mask is conservative), so a 24 px foot
// may be 80 − 12·√2 − 4·√2 ≈ 57 px off. Minion steering must clamp to this,
// not to a flat 68 (architecture 4.4 says 68).
func (l *Lane) SteerOff(d float64, f Foot) float64 {
	_, t := l.At(d)
	tx, ty := math.Abs(t[0]), math.Abs(t[1])
	support := (float64(f.HW)*ty + float64(f.HH)*tx) / Sub
	quant := 0.0
	if tx > 1e-9 && ty > 1e-9 {
		quant = MaskCell * (tx + ty)
	}
	return min(MinionOff, LaneHalfW-support-quant)
}

// checkCorridors (TestMinionCorridorIsFree): on MinionLane, a minion's foot
// is free everywhere within SteerOff of each lane line (outside the two
// 總公司 boxes, the only solid things in a lane), and a minion steering by
// the rule of architecture 4.4 walks every lane from each wave slot to the
// enemy 總公司 without getting stuck.
func (w *World) checkCorridors() []error {
	var e errList
	f := FootOf(KindDispatch)
	m := &w.Masks[LayerMinionLane]
	for li := range w.Lanes {
		ln := &w.Lanes[li]
		for d := 0.0; d <= ln.Len; d += 2 {
			lim := ln.SteerOff(d, f)
			for off := -lim; off <= lim+1e-9; off += min(4, lim) {
				p := ln.Offset(d, off)
				if w.inHQ(f.Box(p)) {
					continue
				}
				if !m.FreeBox(f.Box(p)) {
					e.add("lane %d: a minion at d %.0f, %.0f px off the line (%v px) is not free", li, d, off, ptPx(p))
				}
			}
		}
	}
	var walk errList // its own list, so free-cell reports cannot crowd it out
	for t := range 2 {
		for li := range 3 {
			for s, p := range w.WaveSlots[t][li] {
				if msg := w.walkMinion(Team(t), li, p); msg != "" {
					walk.add("team %d lane %d slot %d: %s", t, li, s, msg)
				}
			}
		}
	}
	return append(e.errs, walk.errs...)
}

func (w *World) inHQ(b Box) bool {
	return overlaps(b, w.Buildings[HQ(TeamBlue)].Box) || overlaps(b, w.Buildings[HQ(TeamRed)].Box)
}

// walkMinion walks one minion of team t down lane li from p with the
// steering rule: aim MinionAhead px ahead of its projection at its own
// offset, clamped to SteerOff; if that point is not free, shift it right
// of travel 8 px at a time, up to 64. It moves minionStepPx a tick and
// slides along walls. It returns "" when the foot comes within 30 px of
// the enemy 總公司, else what went wrong.
func (w *World) walkMinion(t Team, li int, p Pt) string {
	ln := &w.Lanes[li]
	m := &w.Masks[LayerMinionLane]
	f := FootOf(KindDispatch)
	dir := 1.0 // +1 walks from the blue end
	enemy := w.Buildings[HQ(TeamRed)].Box
	if t == TeamRed {
		dir, enemy = -1, w.Buildings[HQ(TeamBlue)].Box
	}
	_, slotOff := ln.Project(p)
	best, since := math.Inf(-1), 0
	for tick := 0; tick < int(4*ln.Len/minionStepPx); tick++ {
		if DistToBoxPx(p, enemy) <= float64(f.HW)/Sub+30 {
			return ""
		}
		d, _ := ln.Project(p)
		if prog := d * dir; prog > best+1 {
			best, since = prog, 0
		} else if since++; since > 120 {
			return "stuck at " + fmtPx(p)
		}
		goal := w.steerGoal(ln, m, f, d+dir*MinionAhead, slotOff, dir)
		if DistPx(goal, p) < 1 {
			// On the inside of a right-angle bend, a minion MinionAhead/2
			// off the line projects onto the first leg while its goal on
			// the second leg is where it stands: the rule of architecture
			// 4.4 has a fixed point there. Looking twice as far ahead
			// breaks it; the rules' steering needs the same escape.
			goal = w.steerGoal(ln, m, f, d+2*dir*MinionAhead, slotOff, dir)
		}
		p = slideStep(m, f, p, goal)
	}
	return "never arrived; last at " + fmtPx(p)
}

// steerGoal is the point a minion steers to at distance d along the lane.
func (w *World) steerGoal(ln *Lane, m *Mask, f Foot, d, off, dir float64) Pt {
	d = max(0, min(ln.Len, d))
	lim := ln.SteerOff(d, f)
	off = max(-lim, min(lim, off))
	g := ln.Offset(d, off)
	for k := 1; k <= 8 && !m.FreeBox(f.Box(g)) && !w.inHQ(f.Box(g)); k++ {
		g = ln.Offset(d, off+dir*float64(8*k)) // right of this minion's travel
	}
	return g
}

// slideStep moves p toward goal by at most minionStepPx, trying the whole
// step, then x alone, then y alone, keeping the foot free. Steps are under
// a cell, so nothing can be stepped over.
func slideStep(m *Mask, f Foot, p, goal Pt) Pt {
	dx, dy := float64(goal.X-p.X), float64(goal.Y-p.Y)
	n := math.Hypot(dx, dy)
	if n < 1 {
		return p
	}
	s := min(n, minionStepPx*Sub) / n
	step := Pt{int32(math.Round(dx * s)), int32(math.Round(dy * s))}
	for _, q := range []Pt{p.Add(step), {p.X + step.X, p.Y}, {p.X, p.Y + step.Y}} {
		if q != p && m.FreeBox(f.Box(q)) {
			return q
		}
	}
	return p
}

func fmtPx(p Pt) string {
	x, y := p.PxF()
	return fmt.Sprintf("(%.0f,%.0f) px", x, y)
}
