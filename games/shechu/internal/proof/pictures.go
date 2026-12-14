package proof

import (
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The caps of architecture 5.5: the most of each a picture can hold.
const (
	capHeroes    = 6
	capMinions   = 54 // 9 per lane per team
	capCreatures = 16
	capZones     = 13
	typMinions   = 36
	typCreatures = 12
	typZones     = 4
)

// Worst is a picture with every cap full (6 社畜, 54 minions, 16 creatures,
// 14 buildings, 13 zones) and every field busy, for the 1.7 KB frame
// budget. The values are seeded noise in their real ranges, so gob cannot
// shrink them more than it would in play.
func Worst(seed uint64) rules.Picture {
	return picture(seed, capMinions, capCreatures, capZones)
}

// Typical is a mid-match picture (36 minions, 12 creatures, 4 zones), for
// the 1.25 KB budget; the size test adds a few events.
func Typical(seed uint64) rules.Picture {
	return picture(seed, typMinions, typCreatures, typZones)
}

// BurstEvents is n events of a busy tick (shots, hits and numbers) for
// the size tests.
func BurstEvents(seed uint64, n int) []rules.Event {
	r := rand.New(rand.NewPCG(seed, 0x65767473))
	out := make([]rules.Event, n)
	for i := range out {
		out[i] = rules.Event{
			K: rules.EvKind(r.IntN(int(rules.EvEnd) + 1)), A: sim.UnitID(1 + r.IntN(120)), B: sim.UnitID(1 + r.IntN(120)),
			X: int16(r.IntN(world.WorldW)), Y: int16(r.IntN(world.WorldH)), N: int16(r.IntN(400)), T: uint8(r.IntN(60)),
		}
	}
	return out
}

// picture is a fight picture with these counts, seeded.
func picture(seed uint64, minions, creatures, zones int) rules.Picture {
	r := rand.New(rand.NewPCG(seed, 0x70696374))
	p := rules.Picture{
		V: rules.PictureV, Tick: uint32(30000 + r.IntN(30000)), Phase: rules.PhaseFight,
		Clock: uint16(r.IntN(12000)), WaveIn: uint8(r.IntN(200)), Kills: [2]uint8{uint8(r.IntN(30)), uint8(r.IntN(30))},
	}
	for i := range capHeroes {
		p.Heroes = append(p.Heroes, rules.HeroPic{
			Char: int8(i * 2), X: int16(r.IntN(world.WorldW)), Y: int16(r.IntN(world.WorldH)),
			HP: int16(r.IntN(2000)), MaxHP: int16(1000 + r.IntN(1000)), Shield: int16(r.IntN(300)),
			Lvl: uint8(1 + r.IntN(8)), XPPct: uint8(r.IntN(100)), Anim: uint8(r.IntN(8)), AnimT: uint8(r.IntN(256)),
			Warp: uint8(r.IntN(256)), Respawn: uint8(r.IntN(30)), Speed: uint8(kit.Get(kit.CharID(i * 2)).Speed),
			CD: [3]uint8{uint8(r.IntN(140)), uint8(r.IntN(140)), uint8(r.IntN(255))}, Status: r.Uint32(),
			Flags: uint8(r.IntN(16)), Facing: uint8(r.IntN(8)),
		})
	}
	for i := range minions {
		p.Minions = rules.AppendUnit(p.Minions, unit(r, uint16(64+i), world.Team(i%2), world.BodyKind(1+r.IntN(2))))
	}
	for i := range creatures {
		p.Creatures = rules.AppendUnit(p.Creatures, unit(r, uint16(32+i), world.TeamNeutral, world.BodyKind(4+r.IntN(5))))
	}
	for range 2 * world.NBuildings {
		p.Bldg = rules.AppendBldg(p.Bldg, rules.BldRec{HP: uint16(r.IntN(1 << 16)), Locked: r.IntN(2) == 0,
			Protected: r.IntN(2) == 0, HitRecent: r.IntN(2) == 0, ShotT: uint8(r.IntN(60))})
	}
	for range zones {
		p.Zones = append(p.Zones, rules.ZonePic{Kind: uint8(r.IntN(48)), Owner: uint8(r.IntN(6)),
			X: int16(r.IntN(world.WorldW)), Y: int16(r.IntN(world.WorldH)), R: uint8(r.IntN(200)), Left: uint8(r.IntN(100)), HP: int16(r.IntN(500))})
	}
	return p
}

// unit is one seeded minion or creature record.
func unit(r *rand.Rand, id uint16, t world.Team, k world.BodyKind) rules.UnitRec {
	return rules.UnitRec{ID: id, X: int16(r.IntN(world.WorldW)), Y: int16(r.IntN(world.WorldH)), HPFrac: uint8(r.IntN(256)),
		Team: t, Kind: k, Warp: uint8(r.IntN(4)), Fade: r.IntN(8) == 0, Act: uint8(r.IntN(8)), Status: uint8(r.IntN(32))}
}
