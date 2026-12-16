package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Hash is FNV-64a over a canonical encoding of the state, for the
// determinism and golden replay tests: every field that decides what
// happens next, written in a fixed order and byte layout (little-endian,
// floats as their IEEE bits), so two states hash equal exactly when they
// would play on the same. The queued events are not part of it.
//
// When a milestone adds state, it adds it here too; TestHashSeesEveryField
// changes each hashed field once to prove it counts.
func (s *State) Hash() uint64 {
	e := hashEnc{b: make([]byte, 0, 512)}
	e.u32(s.Tick)
	e.u8(uint8(s.Phase))
	e.i32(s.PhaseT)
	e.i32(s.Clock)
	e.u64(s.RNG.pcgState())
	e.u8(uint8(s.NHeroes))
	for i := range s.NHeroes {
		e.hero(&s.Heroes[i])
	}
	for i := range s.Bldg {
		e.bldg(&s.Bldg[i])
	}
	e.u32(uint32(len(s.Minions)))
	for i := range s.Minions {
		m := &s.Minions[i]
		e.core(&m.Core)
		e.u8(uint8(m.Lane))
		e.f64(m.Grow)
		e.i32(m.AtkT)
		e.f64(m.Off)
		e.bool(m.Out)
	}
	e.camps(s)
	e.u32(uint32(len(s.Missiles)))
	for i := range s.Missiles {
		e.missile(&s.Missiles[i])
	}
	e.lasting(s)
	for i := range s.NHeroes {
		ps := &s.Pick[i]
		e.u8(uint8(ps.Cursor))
		e.bool(ps.Locked)
		e.u8(uint8(ps.Char))
	}
	e.u32(uint32(s.Kills[0]))
	e.u32(uint32(s.Kills[1]))
	e.u32(s.pairs)
	e.u8(uint8(s.End.Reason))
	e.u8(uint8(s.End.Loser))
	e.i32(s.End.Clock)
	e.bool(s.over)
	h := fnv.New64a()
	_, _ = h.Write(e.b) // a hash.Hash never fails to write
	return h.Sum64()
}

// hero writes one 社畜.
func (e *hashEnc) hero(h *Hero) {
	e.core(&h.Core)
	e.u8(uint8(h.Seat))
	e.u8(uint8(h.Char))
	e.i32(h.Level)
	e.f64(h.XP)
	e.i32(h.AtkT)
	e.i32(h.AtkN)
	e.u16(uint16(h.Combo.Target))
	e.i32(h.Combo.N)
	e.u8(h.Walked)
	e.bool(h.Dead)
	e.i32(h.Respawn)
	e.i32(h.Regen)
	e.i32(h.Hurt)
	for j := range h.Touched {
		e.i32(h.Touched[j])
		e.i32(h.Helped[j])
	}
	e.i32(h.Stats.Kills)
	e.i32(h.Stats.Deaths)
	e.i32(h.Stats.Assists)
	e.f64(h.Stats.Damage)
	e.f64(h.Stats.BldgDamage)
	e.f64(h.Stats.Healing)
	for _, cd := range h.CD {
		e.i32(cd)
	}
	c := &h.Cast
	e.bool(c.On)
	e.u8(uint8(c.Slot))
	e.i32(c.Left)
	e.u16(uint16(c.Target))
	e.pt(c.At)
	e.pt(c.From)
	e.pt(h.Recast.Marker)
	e.i32(h.Recast.Left)
	e.i32(h.Free.Left)
	e.u16(uint16(h.Flag.On))
	e.i32(h.Flag.Left)
	for _, v := range h.DealtQ {
		e.u32(math.Float32bits(v))
	}
	e.u8(uint8(h.Keys))
	e.u8(uint8(h.Prev))
	e.bool(h.PrevOK)
	e.bool(h.Away)
	e.bool(h.Meeting)
	e.i32(h.AwayFor)
	e.u8(uint8(h.Short))
}

// core writes what every unit has.
func (e *hashEnc) core(c *Core) {
	e.u16(uint16(c.ID))
	e.u8(uint8(c.Kind))
	e.u8(uint8(c.BK))
	e.u8(uint8(c.Team))
	e.body(&c.Body)
	e.f64(c.HP)
	e.f64(c.MaxHP)
	e.u8(c.Facing)
	e.u8(uint8(c.Act))
	e.i32(c.ActT)
	e.u16(uint16(c.Target))
	e.u32(c.Spawn)
	e.u8(c.St.N)
	for i := range int(c.St.N) {
		a := &c.St.A[i]
		e.u8(uint8(a.Kind))
		e.u8(uint8(a.Class))
		e.u16(uint16(a.Src))
		e.u8(a.Abil)
		e.i32(a.Left)
		e.f64(a.Mag)
		e.f64(a.Aux)
	}
	e.i32(c.St.ccEnd)
	for _, span := range c.St.ccLog {
		e.i32(span[0])
		e.i32(span[1])
	}
	e.u8(c.St.ccAt)
	f := &c.Forced
	e.pt(f.Move)
	e.i32(f.N)
	e.i32(f.Left)
	e.u8(f.Kind)
	e.u8(uint8(f.Slot))
	e.bool(f.HitHero)
	e.u8(f.NHit)
	for _, id := range f.Hit {
		e.u16(uint16(id))
	}
	e.u16(uint16(f.Target))
	e.u16(uint16(f.From))
	e.pt(f.Dest)
	e.pt(f.Via)
}

// lasting writes the zones on the ground, the decoys, the areas waiting
// to land, the effects held back and the frying pans in the air.
func (e *hashEnc) lasting(s *State) {
	e.u32(uint32(len(s.Zones)))
	for i := range s.Zones {
		e.zone(&s.Zones[i])
	}
	for t := range s.Decoy {
		d := &s.Decoy[t]
		e.core(&d.Core)
		e.u16(uint16(d.Owner))
		e.i32(d.Left)
	}
	e.u32(uint32(len(s.Drops)))
	for i := range s.Drops {
		d := &s.Drops[i]
		e.u16(uint16(d.Owner))
		e.u8(uint8(d.Char))
		e.u8(uint8(d.Slot))
		e.pt(d.At)
		e.u16(uint16(d.Target))
		e.i32(d.Left)
		e.i32(d.N)
	}
	e.u32(uint32(len(s.Later)))
	for i := range s.Later {
		l := &s.Later[i]
		e.u16(uint16(l.To))
		e.u16(uint16(l.Src))
		e.u8(uint8(l.Slot))
		e.u8(uint8(l.Lvl))
		e.i32(l.Left)
		e.u8(uint8(l.E.Op))
		e.f64(l.E.Pct)
		e.f64(l.E.Base)
		e.f64(float64(l.E.Dur))
	}
	e.u32(uint32(len(s.pans)))
	for i := range s.pans {
		p := &s.pans[i]
		e.u16(uint16(p.From))
		e.u16(uint16(p.To))
		e.f64(p.Dmg)
	}
}

// camps writes the neutral camps and their creatures (M5).
func (e *hashEnc) camps(s *State) {
	for i := range s.Creatures {
		c := &s.Creatures[i]
		e.core(&c.Core)
		e.u8(uint8(c.Camp))
		e.u8(uint8(c.Member))
		e.f64(c.Grow)
		e.i32(c.AtkT)
		e.i32(c.Fade)
		e.i32(c.Shots)
		e.i32(c.Jam)
		e.i32(c.Ring)
	}
	for i := range s.Camps {
		c := &s.Camps[i]
		e.bool(c.Up)
		e.bool(c.Awake)
		e.i32(c.Next)
		e.i32(c.WakeAt)
		e.i32(c.LastHurt)
		e.i32(c.LastDealt)
		e.i32(c.RootAt)
		e.u16(uint16(c.Target))
		for _, t := range c.Hitters {
			e.i32(t)
		}
	}
	e.bool(s.noCamps)
}

// zone writes one lasting area.
func (e *hashEnc) zone(z *Zone) {
	e.u16(uint16(z.Owner))
	e.u8(uint8(z.Seat))
	e.u8(uint8(z.Team))
	e.u8(uint8(z.Char))
	e.u8(uint8(z.Slot))
	e.pt(z.At)
	e.i32(z.Left)
	e.i32(z.Next)
	e.i32(z.N)
}

// pt writes a point.
func (e *hashEnc) pt(p world.Pt) {
	e.i32(p.X)
	e.i32(p.Y)
}

// bldg writes one building's state.
func (e *hashEnc) bldg(b *Building) {
	e.f64(b.HP)
	e.f64(b.MaxHP)
	e.bool(b.Locked)
	e.bool(b.Fallen)
	e.bool(b.Protected)
	e.i32(b.Dark)
	e.i32(b.ShotT)
	e.u16(uint16(b.Target))
	for _, a := range b.Aggro {
		e.i32(a)
	}
	e.i32(b.HitAt)
}

// missile writes one shot in flight (its riders are kit data, named by
// its shooter).
func (e *hashEnc) missile(m *Missile) {
	e.u16(uint16(m.From))
	e.u16(uint16(m.To))
	e.i32(m.At.X)
	e.i32(m.At.Y)
	e.f64(m.Speed)
	e.f64(m.Dmg)
	e.u8(uint8(m.Kind))
	e.u8(uint8(len(m.Ride)))
	e.u8(uint8(m.Ab))
	e.f64(m.Dist)
}

// body writes a body through its getters (phys keeps the fields).
func (e *hashEnc) body(b *phys.Body) {
	p, l := b.Pos(), b.Last()
	e.i32(p.X)
	e.i32(p.Y)
	e.i32(l.X)
	e.i32(l.Y)
	e.u8(b.WarpN())
	e.bool(b.Live())
	e.u8(uint8(b.Layer()))
}

// hashEnc appends the canonical bytes.
type hashEnc struct{ b []byte }

func (e *hashEnc) u8(v uint8)   { e.b = append(e.b, v) }
func (e *hashEnc) u16(v uint16) { e.b = binary.LittleEndian.AppendUint16(e.b, v) }
func (e *hashEnc) u32(v uint32) { e.b = binary.LittleEndian.AppendUint32(e.b, v) }
func (e *hashEnc) u64(v uint64) { e.b = binary.LittleEndian.AppendUint64(e.b, v) }
func (e *hashEnc) i32(v int32)  { e.u32(uint32(v)) }
func (e *hashEnc) f64(v float64) {
	e.u64(math.Float64bits(v))
}
func (e *hashEnc) bool(v bool) {
	if v {
		e.u8(1)
	} else {
		e.u8(0)
	}
}
