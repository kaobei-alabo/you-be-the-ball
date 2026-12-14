package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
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
	e.i32(h.XP)
	e.u8(uint8(h.Keys))
	e.u8(uint8(h.Prev))
	e.bool(h.PrevOK)
	e.bool(h.Away)
	e.bool(h.Meeting)
	e.i32(h.AwayFor)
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
