package main

import (
	"fmt"
	"strings"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The picture level of the ghost check (architecture 3.7, layer 5, and
// 8.2): every unit the host pictures, of every kind, is tested the way a
// guest will draw it, against the one world definition: its whole-pixel
// point free for its foot on its layer, and, when its warp counter did not
// change, the box spanning its last and its new foot free too (exactly
// what a guest lerps across). The host's CheckSolid covers the exact
// positions; this covers what is sent.

// picGuard remembers the last pictured point of every unit. Since M5 the
// solid boxes of the picture's copiers, whiteboards and clocks (solid
// while they live, a reset included) are walls too: no other unit's foot,
// nor the box a guest lerps it across, may overlap one.
type picGuard struct {
	w     *world.World
	solid []world.Box // this picture's standing creatures' boxes
	last  map[uint16]picAt
	kinds [world.KindClock + 1]int // unit-pictures checked, by kind
	// decoyMoves counts decoys set anew somewhere else, as their warp: a
	// placement is never lerped across.
	decoyMoves [2]uint8
	// cast counts the presses that locked each of the 42 abilities
	// (EvCast, char*3+slot) and returns counts the 限時動態 returns, so a
	// run's summary shows that the abilities really were used.
	cast    [3 * kit.NChars]int
	returns int
}

// casts tallies the ability presses and returns among evs.
func (g *picGuard) casts(evs []rules.Event) {
	for _, e := range evs {
		switch {
		case e.K == rules.EvCast && e.N >= 0 && int(e.N) < len(g.cast):
			g.cast[e.N]++
		case e.K == rules.EvRecast:
			g.returns++
		}
	}
}

type picAt struct {
	x, y int16
	warp uint8
	tick uint32
}

func newPicGuard() *picGuard { return &picGuard{w: world.Get(), last: map[uint16]picAt{}} }

// check tests every unit of p; the first unit not free is the error.
func (g *picGuard) check(p *rules.Picture) error {
	g.solid = g.solid[:0]
	for i := range p.NCreatures() {
		if r := p.Creature(i); world.FixedKind(r.Kind) {
			g.solid = append(g.solid, world.FootOf(r.Kind).Box(world.Pt{X: int32(r.X) * world.Sub, Y: int32(r.Y) * world.Sub}))
		}
	}
	for i, h := range p.Heroes {
		if h.Char >= 0 && h.Flags&rules.HeroDead != 0 && h.Flags&rules.HeroAway == 0 {
			// A body every guest draws lying where it fell: no solid creature
			// may stand over it (the hull is not tested: it does not move).
			delete(g.last, uint16(i+1))
			pt := world.Pt{X: int32(h.X) * world.Sub, Y: int32(h.Y) * world.Sub}
			if g.inCreature(world.FootOf(world.KindHero).Box(pt)) {
				return fmt.Errorf("tick %d: seat %d's body pictured inside a solid creature at (%d,%d)", p.Tick, i, h.X, h.Y)
			}
			continue
		}
		if h.Char < 0 || h.Flags&(rules.HeroAway|rules.HeroDead) != 0 {
			delete(g.last, uint16(i+1))
			continue
		}
		if err := g.unit(uint16(i+1), world.KindHero, h.X, h.Y, h.Warp, p.Tick); err != nil {
			return err
		}
	}
	for i := range p.NMinions() {
		r := p.Minion(i)
		if err := g.unit(r.ID, r.Kind, r.X, r.Y, r.Warp, p.Tick); err != nil {
			return err
		}
	}
	for i := range p.NCreatures() {
		r := p.Creature(i)
		if err := g.unit(r.ID, r.Kind, r.X, r.Y, r.Warp, p.Tick); err != nil {
			return err
		}
	}
	return g.decoys(p)
}

// decoys tests every 董事長立牌 of p (a zone record: M4). The host places
// one through phys and never moves it; a new one replaces the old, which
// is a placement, a warp: so only its point is tested, never a hull
// between two placements.
func (g *picGuard) decoys(p *rules.Picture) error {
	for _, z := range p.Zones {
		if z.Kind != rules.ZoneKindDecoy {
			continue
		}
		t := z.Owner % 2 // the owner's team in the default 輪流
		id := uint16(decoyFirstID) + uint16(t)
		if last, ok := g.last[id]; ok && (last.x != z.X || last.y != z.Y) {
			g.decoyMoves[t]++
		}
		if err := g.unit(id, world.KindDecoy, z.X, z.Y, g.decoyMoves[t], p.Tick); err != nil {
			return err
		}
	}
	return nil
}

// decoyFirstID is blue's decoy id (sim.DecoyID).
const decoyFirstID = 48

// unit tests one pictured unit and remembers it.
func (g *picGuard) unit(id uint16, k world.BodyKind, x, y int16, warp uint8, tick uint32) error {
	layer := world.LayerWalk
	if k == world.KindDispatch || k == world.KindTemp {
		layer = world.LayerMinionLane
	}
	f := world.FootOf(k)
	pt := world.Pt{X: int32(x) * world.Sub, Y: int32(y) * world.Sub}
	m := &g.w.Masks[layer]
	if !world.FixedKind(k) && (!m.FreeBox(f.Box(pt)) || g.inCreature(f.Box(pt))) { // a copier or clock stands in its own box
		return fmt.Errorf("tick %d: unit %d (%s) pictured inside a solid at (%d,%d)", tick, id, kindName(k), x, y)
	}
	if last, ok := g.last[id]; ok && last.warp == warp && last.tick+1 == tick {
		a, b := f.Box(world.Pt{X: int32(last.x) * world.Sub, Y: int32(last.y) * world.Sub}), f.Box(pt)
		hull := world.Box{X0: min(a.X0, b.X0), Y0: min(a.Y0, b.Y0), X1: max(a.X1, b.X1), Y1: max(a.Y1, b.Y1)}
		if !world.FixedKind(k) && (!m.FreeBox(hull) || g.inCreature(hull)) {
			return fmt.Errorf("tick %d: unit %d (%s) pictured crossing a solid from (%d,%d) to (%d,%d)", tick, id, kindName(k), last.x, last.y, x, y)
		}
	}
	g.last[id] = picAt{x, y, warp, tick}
	g.kinds[k]++
	return nil
}

// inCreature is whether box b overlaps a standing creature's box of this
// picture (touching is not overlapping, as phys has it).
func (g *picGuard) inCreature(b world.Box) bool {
	for _, s := range g.solid {
		if b.X0 < s.X1 && s.X0 < b.X1 && b.Y0 < s.Y1 && s.Y0 < b.Y1 {
			return true
		}
	}
	return false
}

// forget drops the units gone from the pictures (every so often, so the
// map does not grow over a match).
func (g *picGuard) forget(tick uint32) {
	for id, a := range g.last {
		if tick-a.tick > 2 {
			delete(g.last, id)
		}
	}
}

// summary is the count of unit-pictures checked, by kind.
func (g *picGuard) summary() string {
	var parts []string
	for k, n := range g.kinds {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", kindName(world.BodyKind(k)), n))
		}
	}
	used, n := 0, 0
	for _, c := range g.cast {
		if c > 0 {
			used++
		}
		n += c
	}
	out := strings.Join(parts, ", ")
	if n > 0 {
		out += fmt.Sprintf("; abilities cast %d times, %d of the 42 kinds, %d 限時動態 returns", n, used, g.returns)
	}
	return out
}

// kindName names a body kind for devplay's messages.
func kindName(k world.BodyKind) string {
	names := [...]string{"社畜", "派遣人員", "工讀生", "董事長立牌", "影印機", "馬克杯", "白板怪", "便利貼", "打卡鐘"}
	if int(k) < len(names) {
		return names[k]
	}
	return fmt.Sprintf("kind %d", k)
}
