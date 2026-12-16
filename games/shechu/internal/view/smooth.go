package view

import (
	"log"
	"math"
	"sync/atomic"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Smoother keeps the last pictures with distinct ticks and lerps every
// unit between them at the render clock. A lerped point that is not free
// for its foot falls back to the newer pictured point, else the older; both
// are free (architecture 3.3, 6.4). It snaps instead of lerping across a
// warp, a jump of more than SnapJumpPx, or pictures more than SnapGap apart.
type Smoother struct {
	walls walls
	teams []world.Team
	pics  [KeepPictures]shot
	head  int // slot of the newest picture
	n     int
	first map[uint16]int64 // tick each unit was first pictured, for its fade-in
	dyn   []world.Box
	dead  []corpse // minions and creatures gone from the pictures, playing their death clip
}

// corpse is a unit gone from the pictures (a minion or creature that died):
// it is drawn where it was last pictured, down, until CorpseSecs have
// passed. That point was free, so the corpse is too.
type corpse struct {
	u     snap
	at    int64 // the tick of the first picture without it
	leave bool  // a 社畜 gone to its meeting (去開會): it fades out standing
}

// shot is one kept picture: its tick and every unit in it, copied so
// nothing aliases the framework's picture.
type shot struct {
	tick  uint32
	at    time.Duration
	units []snap
}

// snap is one unit as pictured, whatever its kind.
type snap struct {
	id      uint16
	kind    world.BodyKind
	team    world.Team
	char    int8
	x, y    int16 // whole map px
	warp    uint8
	facing  uint8
	hp, max int32
	lvl     uint8
	status  uint32
	act     uint8 // rules.AnimIdle, AnimWalk or AnimAttack
	animT   uint8 // a 社畜's ticks left of its swing pose
	down    bool  // a dead 社畜, lying where it fell until it respawns
	swing   int64 // tick of the picture its latest swing was first seen in, or -1
	downAt  int64 // tick of the picture it was first seen down in
	fade    bool  // a creature out of play after its camp's reset (M5), or a minion on its way out
	fadeAt  int64 // tick its fade was first seen in
	backAt  int64 // tick it was first seen back from a fade, or -1
}

// NewSmoother is a smoother over the walls of w for a match with these
// teams (seat order).
func NewSmoother(w *world.World, teams []world.Team) *Smoother {
	return newSmoother(newWalls(w), teams)
}

func newSmoother(ws walls, teams []world.Team) *Smoother {
	return &Smoother{walls: ws, teams: teams, first: make(map[uint16]int64)}
}

// Push adds a picture received at now. A picture whose tick is not newer
// than the newest kept one (a repeat, or one overtaken on the wire) is
// dropped: the kept ticks are always distinct and increasing.
func (s *Smoother) Push(p *rules.Picture, now time.Duration) {
	if s.n > 0 && p.Tick <= s.pics[s.head].tick {
		return
	}
	prev := s.n > 0
	s.head = (s.head + 1) % KeepPictures
	s.n = min(s.n+1, KeepPictures)
	sh := &s.pics[s.head]
	sh.tick, sh.at = p.Tick, now
	sh.units = s.collect(p, sh.units[:0])
	s.dyn = dynBoxes(p, s.dyn[:0])
	setDyn(s.walls, s.dyn)
	if prev {
		s.carry(sh, s.slot(s.n-2))
	} else {
		s.carry(sh, nil)
	}
	s.note(sh, prev)
}

// carry works out, for every unit of the new picture sh, when its swing
// and its fall began, from the picture before (old, nil for none): a swing
// starts where a unit is first seen attacking, or where a 社畜's swing pose
// starts over; a fall where it is first seen down.
func (s *Smoother) carry(sh, old *shot) {
	for i := range sh.units {
		u := &sh.units[i]
		u.swing, u.downAt = -1, int64(sh.tick)
		j := -1
		if old != nil {
			j = find(old.units, u.id, i)
		}
		if isCreatureKind(u.kind) || isMinionKind(u.kind) { // a minion's fade is its walk out
			var o *snap
			if j >= 0 {
				o = &old.units[j]
			}
			carryCreature(u, o, int64(sh.tick))
		}
		if j >= 0 {
			o := &old.units[j]
			u.swing = o.swing
			if u.kind == world.KindDecoy {
				u.max = max(u.max, o.max) // its full health, as first seen
			}
			if o.down && u.down {
				u.downAt = o.downAt
			}
			if u.act == rules.AnimAttack && (o.act != rules.AnimAttack || u.animT > o.animT) {
				u.swing = int64(sh.tick)
			}
		} else if u.act == rules.AnimAttack {
			u.swing = int64(sh.tick)
		}
	}
}

// collect appends every drawable unit of p to dst.
func (s *Smoother) collect(p *rules.Picture, dst []snap) []snap {
	for i, h := range p.Heroes {
		if h.Char < 0 || h.Flags&heroAway != 0 {
			continue // not picked yet, or at a meeting
		}
		team := world.TeamNeutral
		if i < len(s.teams) {
			team = s.teams[i]
		}
		dst = append(dst, snap{id: heroID(i), kind: world.KindHero, team: team, char: h.Char,
			x: h.X, y: h.Y, warp: h.Warp, facing: h.Facing, hp: int32(h.HP), max: int32(h.MaxHP),
			lvl: h.Lvl, status: h.Status, act: h.Anim, animT: h.AnimT, down: h.Flags&heroDead != 0})
	}
	for i := range p.NMinions() {
		dst = append(dst, recSnap(p.Minion(i)))
	}
	for i := range p.NCreatures() {
		dst = append(dst, recSnap(p.Creature(i)))
	}
	return s.decoys(p, dst)
}

// recSnap is a minion or creature record as a snap. Its HP is a fraction
// out of 255 (5.2); the head bar needs nothing more.
func recSnap(r rules.UnitRec) snap {
	return snap{id: r.ID, kind: r.Kind, team: r.Team, char: -1, x: r.X, y: r.Y, warp: r.Warp,
		hp: int32(r.HPFrac), max: 255, status: uint32(r.Status), act: r.Act, fade: r.Fade}
}

// note checks every new pictured point against the walls (a point not free
// is a rules bug, counted and logged once) and records which ids are new.
func (s *Smoother) note(sh *shot, prev bool) {
	for _, u := range sh.units {
		if !world.FixedKind(u.kind) && !s.walls.Free(layerOf(u.kind), world.FootOf(u.kind), picPt(u.x, u.y)) {
			if guardBad.Add(1) == 1 {
				log.Printf("shechu view: unit %d pictured inside a solid at (%d,%d), tick %d", u.id, u.x, u.y, sh.tick)
			}
		}
		if _, ok := s.first[u.id]; !ok {
			t := int64(sh.tick)
			if !prev { // the first picture of the match: everything is simply there
				t -= int64(math.Ceil(FadeIn.Seconds() * tps))
			}
			s.first[u.id] = t
		}
	}
	for id := range s.first {
		if find(sh.units, id, 0) < 0 {
			delete(s.first, id) // vanished
		}
	}
	if prev {
		s.bury(sh, s.slot(s.n-2))
	}
}

// bury keeps every minion and creature of the picture before (old) that
// is gone from sh as a corpse: it died (a 社畜 stays pictured while dead,
// and one at a meeting simply goes). A corpse whose id comes back, or
// whose time is up, is dropped.
func (s *Smoother) bury(sh, old *shot) {
	for i, u := range old.units {
		// A fallen 董事長立牌 leaves no corpse: it has no die clip (a flat
		// card falling would leave its foot), the effects lay it flat. Nor
		// does a fallen copier, whiteboard or clock: its solid box goes off
		// the moment it falls, so a body still drawn there would be a solid
		// thing 社畜 walk through (the effects show its fall, recFixedFall).
		if u.kind == world.KindDecoy || world.FixedKind(u.kind) || find(sh.units, u.id, i) >= 0 {
			continue
		}
		// A 社畜 stays pictured while dead, so one gone went to its
		// meeting: it fades out where it stood (a free point) instead of
		// popping out, unless it was lying dead already.
		leave := u.kind == world.KindHero
		if leave && u.down {
			continue
		}
		u.down = true
		s.dead = append(s.dead, corpse{u: u, at: int64(sh.tick), leave: leave})
	}
	keep := s.dead[:0]
	for _, c := range s.dead {
		life, _ := c.life()
		// The render clock runs behind the pictures: keep it until the
		// clock is surely past its end, so it fades out whole.
		if float64(int64(sh.tick)-c.at) <= life+corpseSlack && find(sh.units, c.u.id, 0) < 0 {
			keep = append(keep, c)
		}
	}
	s.dead = keep
}

// dynBoxes appends the solid boxes of the live copiers, whiteboards and
// clocks in p, in record order (copiers and clocks first, as the host's
// slots are). One fading after a reset is still solid: the host keeps its
// box on, because it never leaves its spot.
func dynBoxes(p *rules.Picture, dst []world.Box) []world.Box {
	for i := range p.NCreatures() {
		c := p.Creature(i)
		if world.FixedKind(c.Kind) && len(dst) < phys.MaxDynamic {
			dst = append(dst, world.FootOf(c.Kind).Box(picPt(c.X, c.Y)))
		}
	}
	return dst
}

// find is the index of id in us, trying index hint first (units keep their
// order from picture to picture), or -1.
func find(us []snap, id uint16, hint int) int {
	if hint >= 0 && hint < len(us) && us[hint].id == id {
		return hint
	}
	for i := range us {
		if us[i].id == id {
			return i
		}
	}
	return -1
}

// slot is the i-th kept picture, oldest first.
func (s *Smoother) slot(i int) *shot {
	return &s.pics[(s.head-(s.n-1)+i+KeepPictures)%KeepPictures]
}

// At appends every unit as drawn at render clock r (ticks) to out. It
// lerps between the two kept pictures around r; before the oldest it shows
// the oldest, past the newest the newest: it never guesses beyond what the
// host decided.
func (s *Smoother) At(r float64, out []Unit) []Unit {
	if s.n == 0 {
		return out
	}
	a, b := s.slot(0), s.slot(0)
	for i := 1; i < s.n; i++ {
		if float64(s.slot(i-1).tick) <= r {
			a, b = s.slot(i-1), s.slot(i)
		}
	}
	u := 0.0
	if b.tick > a.tick {
		u = min(max((r-float64(a.tick))/float64(b.tick-a.tick), 0), 1)
	}
	gapSnap := float64(b.tick-a.tick) > SnapGap.Seconds()*tps
	for i, ub := range b.units {
		j := find(a.units, ub.id, i)
		out = append(out, s.unit(r, a, b, j, ub, u, gapSnap))
	}
	for _, c := range s.dead {
		if u := s.corpseAt(r, c); u.Alpha > 0 {
			out = append(out, u)
		}
	}
	return out
}

// corpseAt is a corpse as drawn at render clock r: down where it was last
// pictured, playing its death clip, fading out over its last CorpseFade
// seconds.
func (s *Smoother) corpseAt(r float64, c corpse) Unit {
	x, y := picPt(c.u.x, c.u.y).PxF()
	age := max(r-float64(c.at), 0) / tps
	life, fade := c.life()
	alpha := min(max((life/tps-age)/(fade/tps), 0), 1)
	yaw := float32(c.u.facing%8) * math.Pi / 4
	if isCreatureKind(c.u.kind) {
		yaw = SouthYaw // as it stood (creatureYaw)
	}
	u := Unit{ID: c.u.id, Kind: c.u.kind, Team: c.u.team, X: x, Y: y,
		Yaw: yaw, Clip: clipDie, ClipT: float32(age), ClipSpeed: 1,
		MaxHP: c.u.max, Status: c.u.status, Alpha: float32(alpha), Down: true}
	if c.leave { // standing, no bar, no status looks
		u.Char, u.Level, u.Clip, u.Status = kit.CharID(max(c.u.char, 0)), c.u.lvl, clipIdle, 0
	}
	return u
}

// life is how many ticks a corpse lies and how many of them it fades.
func (c corpse) life() (life, fade float64) {
	if c.leave {
		n := math.Ceil(AwayFadeSecs * tps)
		return n, n
	}
	return corpseLife(c.u.kind)
}

// unit is ub drawn at fraction u of the way from its record a.units[j]
// (j < 0: not in a) to ub.
func (s *Smoother) unit(r float64, a, b *shot, j int, ub snap, u float64, gapSnap bool) Unit {
	p := picPt(ub.x, ub.y)
	moving := false
	var pa world.Pt
	if j >= 0 {
		ua := a.units[j]
		pa = picPt(ua.x, ua.y)
		moving = pa != p
		far := math.Hypot(float64(ub.x-ua.x), float64(ub.y-ua.y)) > snapJump(b.tick-a.tick)
		switch {
		case ua.warp != ub.warp || far || gapSnap || world.FixedKind(ub.kind) || ub.kind == world.KindDecoy:
			if u < 0.5 { // snap to the nearer picture in time; both are free
				p = pa
			}
		case moving:
			p = s.guard(ub.kind, pa, p, u)
		}
	}
	x, y := p.PxF()
	out := Unit{ID: ub.id, Kind: ub.kind, Char: kit.CharID(max(ub.char, 0)), Team: ub.team, X: x, Y: y,
		Yaw: float32(ub.facing%8) * math.Pi / 4, ClipSpeed: 1,
		HP: ub.hp, MaxHP: ub.max, Level: ub.lvl, Status: ub.status, Alpha: s.alpha(ub.id, r), Down: ub.down}
	out.Clip, out.ClipT = clipOf(r, ub, moving)
	if leaving(ub) {
		out.Leaving = true
	}
	if isMinionKind(ub.kind) {
		out.Alpha *= leaveAlpha(ub, r)
	}
	if isCreatureKind(ub.kind) {
		out.Yaw = creatureYaw(pa, picPt(ub.x, ub.y), moving)
		out.Alpha *= creatureAlpha(ub, r)
		if out.Clip == clipIdle || out.Clip == clipWalk {
			out.Clip, out.ClipT, out.ClipSpeed = creatureClip(r, ub, moving)
		}
	}
	return out
}

// corpseSlack is how many ticks a corpse is kept past its life, for the
// render clock's delay behind the newest picture.
var corpseSlack = math.Ceil((RenderDelay + ClockJump).Seconds() * tps)

// snapJump is how far a unit may move between two pictures gap ticks
// apart and still be lerped: SnapJumpPx in one tick, and for every tick
// more what the fastest move that is not a warp covers (a dash, a
// knockback: MaxMovePxS). A guest that skipped pictures to catch up so
// still draws a dash as a dash; only what no move can do snaps.
func snapJump(gap uint32) float64 {
	return SnapJumpPx + MaxMovePxS*float64(max(gap, 1)-1)/tps
}

// clipOf is the clip a unit plays at render clock r, and how far into it:
// down, its death clip from the fall (scene3d holds the last pose); in a
// swing, the attack clip from the swing's start; else walking or idle,
// looping on the render clock.
func clipOf(r float64, u snap, moving bool) (string, float32) {
	switch {
	case u.down:
		return clipDie, float32(max(r-float64(u.downAt), 0) / tps)
	case u.swing >= 0 && r >= float64(u.swing) && r-float64(u.swing) < AttackClipSecs*tps:
		return clipAttack, float32((r - float64(u.swing)) / tps)
	case moving:
		return clipWalk, float32(r / tps)
	}
	return clipIdle, float32(r / tps)
}

// guard is the point u of the way from pa to pb if it is free for the
// kind's foot; else pb, else pa (architecture 6.4). The lerp is rounded to
// a Pt first, so the point tested is exactly the point drawn.
func (s *Smoother) guard(k world.BodyKind, pa, pb world.Pt, u float64) world.Pt {
	ax, ay := pa.PxF()
	bx, by := pb.PxF()
	p := world.PX(ax+(bx-ax)*u, ay+(by-ay)*u)
	l, f := layerOf(k), world.FootOf(k)
	if s.walls.Free(l, f, p) {
		return p
	}
	guardFallbacks.Add(1)
	if s.walls.Free(l, f, pb) || !s.walls.Free(l, f, pa) {
		return pb
	}
	return pa
}

// alpha is how far a unit has faded in at render clock r.
func (s *Smoother) alpha(id uint16, r float64) float32 {
	t, ok := s.first[id]
	if !ok {
		return 1
	}
	return float32(min(max((r-float64(t))/(FadeIn.Seconds()*tps), 0), 1))
}

// checkDrawn tests every point about to be drawn, after the lerp, the
// prediction and its ease, against the walls the smoother knows (the
// masks and this picture's dynamic boxes). It is the last line of the
// hard rule on a guest: a point that is not free is counted and logged
// once (DrawnCount), so tools such as devplay can fail on it. Copiers and
// clocks stand in their own box and are not tested.
func (s *Smoother) checkDrawn(units []Unit) {
	for i := range units {
		u := &units[i]
		if world.FixedKind(u.Kind) {
			continue
		}
		p := world.PX(u.X, u.Y)
		if s.walls.Free(layerOf(u.Kind), world.FootOf(u.Kind), p) {
			continue
		}
		if guardDrawn.Add(1) == 1 {
			log.Printf("shechu view: unit %d drawn inside a solid at (%.2f,%.2f)", u.ID, u.X, u.Y)
		}
	}
}

// The guard's counters, process-wide test hooks.
var guardFallbacks, guardBad, guardDrawn atomic.Int64

// DrawnCount is how many drawn points were not free (must stay 0).
func DrawnCount() int { return int(guardDrawn.Load()) }

// GuardCount is how often a lerped point was not free and fell back, and
// how often a pictured point itself was not free (a rules bug: must stay 0).
func GuardCount() (lerpFallbacks, badStates int) {
	return int(guardFallbacks.Load()), int(guardBad.Load())
}
