package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The kinds of effect the ranged 社畜 brought (M4) beyond a cast's own
// stages: a stage on every ally a cast reaches, 爆紅's jumps, a flying
// ability landing, the 限時動態 return, 爆肝 after 通宵加班, and what the
// picture's zones say: the 限時動態 marker and the 董事長立牌 (set,
// standing, knocked flat).

// each plays rec's CastEach stage on every allied 社畜 drawn within its
// reach of the caster, the caster too (尾牙紅包's envelopes, 死線提前's
// banner).
func (s *fxState) each(rec *FxRecipe, e rules.Event, t0 float64, us []Unit) {
	c := drawnUnit(us, uint16(e.A))
	if rec.Allies <= 0 || c == nil || len(rec.Stages[CastEach]) == 0 {
		return
	}
	for i := range us {
		u := &us[i]
		if u.Kind != world.KindHero || u.Down || u.Alpha <= 0 || u.Team != c.Team || math.Hypot(u.X-c.X, u.Y-c.Y) > rec.Allies {
			continue
		}
		ev := e
		setID(&ev.B, u.ID)
		s.start(rec, CastEach, ev, t0, us, nil)
	}
}

// chain plays one jump of 爆紅 (EvChain: A the unit it leaves, B the one
// it reaches, N the jump, 1..4, all in the tick of the first hit, which
// its EvCast shows): the icon flies from A, or from where the last jump
// landed if A is gone (the hit may have felled it), the jumps drawn
// ChainGapSecs apart.
func (s *fxState) chain(e rules.Event, t float64, us []Unit) {
	rec := RecipeOf(kit.CharMarketing, 2)
	l := s.start(rec, CastExtra, e, t+float64(max(e.N, 0))*ChainGapSecs*tps, us, nil)
	if l == nil {
		return
	}
	if drawnUnit(us, l.a) == nil {
		l.sx, l.sy = s.chainAt[0], s.chainAt[1]
	}
	s.chainAt = [2]float64{l.lx, l.ly}
}

// land schedules the CastLand stage of an ability that flies as the sim's
// shot (觸及率's post) for when the shot arrives, N ticks after it leaves.
func (s *fxState) land(e rules.Event, t float64, us []Unit) {
	u := drawnUnit(us, uint16(e.A))
	if u == nil || u.Kind != world.KindHero {
		return
	}
	for slot := range 3 {
		if rec := RecipeOf(u.Char, slot); rec != nil && rec.Missile {
			s.start(rec, CastLand, e, t+float64(max(e.N, 0)), us, nil)
		}
	}
}

// setID sets an event's unit id field (rules does not name sim's UnitID
// type, which view may not import).
func setID[T ~uint16](dst *T, id uint16) { *dst = T(id) }

// fxZone is a marker or decoy the pictures show, for its lasting look:
// its kind and owner's seat, where it is, its time left at the last
// picture (0.1 s), the render tick it was first pictured and the one it
// was gone at (−1 while it is shown).
type fxZone struct {
	kind, owner uint8
	x, y        float64
	left        uint8
	since, gone float64
}

// maxLastZones is the most markers and decoys kept: one of each per seat.
const maxLastZones = 2 * maxHeroID

// lastingRec is the recipe whose Lasting is drawn at zones of kind k, or
// nil (a lasting zone's kind is not an ability's).
func lastingRec(k uint8) *FxRecipe {
	for c := range kit.CharID(kit.NChars) {
		for slot := range 3 {
			if r := RecipeOf(c, slot); len(r.Lasting) > 0 && r.LastKind == k {
				return r
			}
		}
	}
	return nil
}

// push takes what the newest picture says about effects that statuses do
// not carry: which 社畜 are flagged (its 列管 ZonePics), and the markers
// and decoys, so a new decoy is seen set and a decoy gone is seen fall.
func (s *fxState) push(p *rules.Picture) {
	s.reset()
	s.camps.push(p, s.world())
	s.flagged = 0
	now := float64(p.Tick)
	for i := range s.zones {
		if s.zones[i].gone < 0 {
			s.zones[i].gone = -2 // not seen yet in this picture
		}
	}
	for _, z := range p.Zones {
		if z.Kind == zoneKindFlag && z.HP >= 1 && int(z.HP) <= maxHeroID {
			s.flagged |= 1 << z.HP
		}
		if lastingRec(z.Kind) != nil {
			s.seen(z, now)
		}
	}
	for i := range s.zones {
		if z := &s.zones[i]; z.gone == -2 {
			z.gone = now
			s.ended(z, now)
		}
	}
}

// zoneKindFlag is the ZonePic of a 列管 flag, HP the flagged 社畜's id.
const zoneKindFlag = rules.ZoneKindFlag

// seen updates the zone z of a picture at tick now, or begins it (a decoy
// begins with its CastLand).
func (s *fxState) seen(z rules.ZonePic, now float64) {
	x, y := float64(z.X), float64(z.Y)
	for i := range s.zones {
		if o := &s.zones[i]; o.gone == -2 && o.kind == z.Kind && o.owner == z.Owner {
			o.x, o.y, o.left, o.gone = x, y, z.Left, -1
			return
		}
	}
	if len(s.zones) >= maxLastZones {
		copy(s.zones, s.zones[1:])
		s.zones = s.zones[:len(s.zones)-1]
	}
	s.zones = append(s.zones, fxZone{kind: z.Kind, owner: z.Owner, x: x, y: y, left: z.Left, since: now, gone: -1})
	if z.Kind == rules.ZoneKindDecoy {
		s.zoneStage(&s.zones[len(s.zones)-1], CastLand, now)
	}
}

// ended plays what a zone gone from the pictures at tick now leaves: a
// decoy falls flat, whether knocked down or run out. (A marker's end is
// the sim's EvRecast, or it just goes.)
func (s *fxState) ended(z *fxZone, now float64) {
	if z.kind == rules.ZoneKindDecoy {
		s.zoneStage(z, CastBack, now)
	}
}

// recast plays the 限時動態 return (EvRecast: A the caster, X/Y the marker
// it warps to): a streak from where she was drawn the frame before (the
// warp snaps her) to the marker, a burst at each end.
func (s *fxState) recast(e rules.Event, t float64, us []Unit) {
	rec := RecipeOf(kit.CharID(e.N/3), int(e.N%3))
	if rec == nil || e.N < 0 {
		return
	}
	l := s.start(rec, CastBack, e, t, us, nil)
	if id := int(e.A); l != nil && id >= 1 && id <= maxHeroID && s.prevAt[id-1] != [2]float64{} {
		l.sx, l.sy = s.prevAt[id-1][0], s.prevAt[id-1][1]
	}
}

// zoneStage begins stage st of zone z's recipe at tick now, at the zone's
// point, its owner the caster.
func (s *fxState) zoneStage(z *fxZone, st uint8, now float64) *fxLive {
	rec := lastingRec(z.kind)
	if rec == nil {
		return nil
	}
	e := rules.Event{X: int16(z.x), Y: int16(z.y)}
	setID(&e.A, heroID(int(z.owner)))
	return s.start(rec, st, e, now, nil, nil)
}

// lasting adds the lasting look of every marker and decoy pictured at
// render clock r (from the tick it was first pictured to the one it was
// gone at), blinking in its last LastBlinkSecs.
func (s *fxState) lasting(f *Frame, r float64) {
	n := 0
	for _, z := range s.zones {
		if z.gone >= 0 && r >= z.gone {
			continue
		}
		s.zones[n] = z
		n++
		t := (r - z.since) / tps
		rec := lastingRec(z.kind)
		if t < 0 || rec == nil {
			continue
		}
		if float64(z.left) < LastBlinkSecs*10 && math.Mod(t*LastBlinkHz, 1) >= 0.5 {
			continue
		}
		for i := range rec.Lasting {
			p := &rec.Lasting[i]
			ax, ay := s.clearOf(p, z.x, z.y)
			e := fxEnds{ax: ax, ay: ay}
			if pc, ok := p.at(t, e); ok {
				emit(f, p, pc, world.TeamNeutral)
			}
		}
	}
	s.zones = s.zones[:n]
}

// A marker or decoy about to run out blinks this long, this fast.
const (
	LastBlinkSecs = 1.5
	LastBlinkHz   = 4
)
