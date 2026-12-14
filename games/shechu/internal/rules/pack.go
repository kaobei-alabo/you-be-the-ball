package rules

import (
	"encoding/binary"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Record sizes of the packed parts of a Picture (map.md section 11).
const (
	unitRecBytes = 8 // id 2, x/y 12+12 bits, HP fraction 1, flags 1, act/status 1
	bldRecBytes  = 4 // HP 2, flags 1, shot cooldown 1
)

// posMax is the largest whole pixel 12 bits hold; the map is 2560 wide.
const posMax = 1<<12 - 1

// NMinions is how many minion records p holds.
func (p *Picture) NMinions() int { return len(p.Minions) / unitRecBytes }

// Minion unpacks minion record i.
func (p *Picture) Minion(i int) UnitRec { return unpackUnit(p.Minions[i*unitRecBytes:]) }

// NCreatures is how many creature records p holds.
func (p *Picture) NCreatures() int { return len(p.Creatures) / unitRecBytes }

// Creature unpacks creature record i.
func (p *Picture) Creature(i int) UnitRec { return unpackUnit(p.Creatures[i*unitRecBytes:]) }

// Building unpacks the record of building i (world.Buildings order). A
// picture without building records (M1) reads as every building whole and
// unlocked, which draws the same as no damage yet.
func (p *Picture) Building(i int) BldRec {
	if (i+1)*bldRecBytes > len(p.Bldg) {
		return BldRec{HP: 1<<16 - 1}
	}
	return unpackBldg(p.Bldg[i*bldRecBytes:])
}

// AppendUnit packs r onto dst (8 bytes) and returns the longer slice. A
// record holds a minion or a creature, never a 社畜 or the decoy (they
// travel as HeroPic and ZonePic): Kind is stored as Kind-1 in 3 bits, so
// KindDispatch..KindClock fit. Positions are clamped to 0..4095, the warp
// counter is kept mod 4, Act to 3 bits and Status to 5.
func AppendUnit(dst []byte, r UnitRec) []byte {
	x, y := uint32(clampPos(r.X)), uint32(clampPos(r.Y))
	flags := uint8(r.Team&3) | uint8((r.Kind-1)&7)<<2 | (r.Warp&3)<<5
	if r.Fade {
		flags |= 1 << 7
	}
	dst = binary.LittleEndian.AppendUint16(dst, r.ID)
	xy := x | y<<12
	dst = append(dst, byte(xy), byte(xy>>8), byte(xy>>16), r.HPFrac, flags, r.Act&7|(r.Status&31)<<3)
	return dst
}

func unpackUnit(b []byte) UnitRec {
	xy := uint32(b[2]) | uint32(b[3])<<8 | uint32(b[4])<<16
	f := b[6]
	return UnitRec{
		ID: binary.LittleEndian.Uint16(b), X: int16(xy & posMax), Y: int16(xy >> 12 & posMax),
		HPFrac: b[5], Team: world.Team(f & 3), Kind: world.BodyKind(f>>2&7 + 1), Warp: f >> 5 & 3, Fade: f>>7 != 0,
		Act: b[7] & 7, Status: b[7] >> 3,
	}
}

// AppendBldg packs r onto dst (4 bytes) and returns the longer slice.
func AppendBldg(dst []byte, r BldRec) []byte {
	var f uint8
	for i, on := range [...]bool{r.Locked, r.Fallen, r.Dark, r.Protected, r.HitRecent} {
		if on {
			f |= 1 << i
		}
	}
	dst = binary.LittleEndian.AppendUint16(dst, r.HP)
	return append(dst, f, r.ShotT)
}

func unpackBldg(b []byte) BldRec {
	f := b[2]
	return BldRec{
		HP: binary.LittleEndian.Uint16(b), Locked: f&1 != 0, Fallen: f&2 != 0, Dark: f&4 != 0,
		Protected: f&8 != 0, HitRecent: f&16 != 0, ShotT: b[3],
	}
}

func clampPos(v int16) int16 { return max(0, min(v, posMax)) }
