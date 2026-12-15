package bot

import (
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The lanes as a computer player thinks of them: progress is how far
// along a lane from its own team's end (blue walks from a lane's start,
// red from its end), so one rule serves both halves. The tables here are
// worked out once from the static map, which every guest has too.

// geo is the lane tables, built once.
type geo struct {
	// cell is the lane each 16 px cell of the map lies on (within
	// laneBand of its line), or -1; laneAt then projects on that lane only.
	cell [flowW * flowH]int8
	// zone[t][l][i] is the stretch of lane l, as team t's progress, whose
	// line is inside enemy building i's range: from enter to exit (enter
	// past the lane's end when it never comes into range). A lane may pass
	// another lane's building at a corner, so a stretch can end again.
	zone [2][3][2 * world.NBuildings]stretch
	// own[i] is building i's progress for its own team along its lane
	// (a 總公司: 0 on every lane).
	own [2 * world.NBuildings]float64
}

var theGeo = sync.OnceValue(buildGeo)

func buildGeo() *geo {
	w := world.Get()
	g := &geo{}
	for j := range flowH {
		for i := range flowW {
			g.cell[j*flowW+i] = nearestLane(w, cellCentre(i, j))
		}
	}
	for i := range w.Buildings {
		b := &w.Buildings[i]
		if b.Lane >= 0 {
			d, _ := w.Lanes[b.Lane].Project(boxCentre(b.Box))
			g.own[i] = progOf(b.Team, int(b.Lane), d)
		}
		for t := range world.Team(2) {
			for l := range 3 {
				g.zone[t][l][i] = inRange(w, t, l, b)
			}
		}
	}
	return g
}

// nearestLane is the lane whose line passes nearest p, if within laneBand.
func nearestLane(w *world.World, p world.Pt) int8 {
	best, bd := int8(-1), laneBand
	for l := range w.Lanes {
		if _, dist := lineDist(&w.Lanes[l], p); dist < bd {
			best, bd = int8(l), dist
		}
	}
	return best
}

// lineDist is how far along lane ln p projects (from the blue end) and
// how far p is from that point of the line. Project's offset is only the
// part across the nearest segment, which past a segment's end (beyond a
// corner) can be small for a point far away.
func lineDist(ln *world.Lane, p world.Pt) (d, dist float64) {
	d, _ = ln.Project(p)
	at, _ := ln.At(d)
	return d, world.DistPx(p, at)
}

// stretch is a part of a lane, as progress.
type stretch struct{ enter, exit float64 }

// never is a stretch no lane point is in.
var never = stretch{enter: 1e9, exit: -1e9}

// inRange is the stretch of lane l, as team t's progress, inside enemy
// building b's range, walking out from the own end in 4 px steps.
func inRange(w *world.World, t world.Team, l int, b *world.Building) stretch {
	ln := &w.Lanes[l]
	out := never
	if b.Team == t {
		return out
	}
	for p := 0.0; p <= ln.Len; p += 4 {
		at, _ := ln.At(dOf(t, l, p))
		if world.DistToBoxPx(at, b.Box) < b.Range {
			out.enter, out.exit = min(out.enter, p), max(out.exit, p)
		}
	}
	return out
}

// boxCentre is the middle of b.
func boxCentre(b world.Box) world.Pt { return world.Pt{X: (b.X0 + b.X1) / 2, Y: (b.Y0 + b.Y1) / 2} }

// progOf is distance d along lane l (from the blue end) as team t's
// progress.
func progOf(t world.Team, l int, d float64) float64 {
	if t == world.TeamRed {
		return world.Get().Lanes[l].Len - d
	}
	return d
}

// dOf is team t's progress p along lane l as a distance from the blue end.
func dOf(t world.Team, l int, p float64) float64 { return progOf(t, l, p) }

// laneAt is the lane p lies on and how far along it (from the blue end),
// or -1 when p is on no lane.
func laneAt(p world.Pt) (int8, float64) {
	i, j := cellOf(p)
	l := theGeo().cell[j*flowW+i]
	if l < 0 {
		return -1, 0
	}
	d, _ := world.Get().Lanes[l].Project(p)
	return l, d
}

// waitProg is where on lane l a seat of team t waits with no wave of its
// own: just behind its outermost standing building there, else at the
// gate.
func (s *sight) waitProg(t world.Team, l int) float64 {
	w, g := world.Get(), theGeo()
	best := gateProg
	for i := range w.Buildings {
		b := &w.Buildings[i]
		if b.Team == t && int(b.Lane) == l && !s.bldg[i].Fallen {
			best = max(best, g.own[i]-waitBack)
		}
	}
	return best
}

// laneLen is lane l's length, px.
func laneLen(l int) float64 { return world.Get().Lanes[l].Len }
