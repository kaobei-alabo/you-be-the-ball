package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The 董事長立牌 (秘書's ability 3) is a unit on screen like any other, so
// the cardboard chairman stands where the host placed it, in its team's
// variant, with a ring and a bar like the 社畜 the enemy takes it for. The
// picture sends it as a zone record (rules.ZoneKindDecoy: X/Y its point,
// HP its health, Owner the 秘書's seat), not as a unit record, so the
// Smoother turns each into a snap here.
//
// The host places a decoy through phys on free ground and never moves it,
// so it is drawn exactly where pictured: a new decoy that replaces the old
// one snaps there (a placement is a warp), never slides.

// decoys appends every decoy of p to dst.
func (s *Smoother) decoys(p *rules.Picture, dst []snap) []snap {
	for _, z := range p.Zones {
		if z.Kind != rules.ZoneKindDecoy {
			continue
		}
		team := world.TeamNeutral
		if int(z.Owner) < len(s.teams) {
			team = s.teams[z.Owner]
		}
		if team > world.TeamRed {
			continue // no team: not a decoy any seat could have set
		}
		hp := int32(max(z.HP, 0))
		dst = append(dst, snap{id: decoyID(team), kind: world.KindDecoy, team: team, char: -1,
			x: z.X, y: z.Y, facing: decoyFacing, hp: hp, max: hp, act: rules.AnimIdle})
	}
	return dst
}

// decoyID is team t's decoy's unit id (sim.DecoyID).
func decoyID(t world.Team) uint16 { return firstDecoyID + uint16(t) }

// decoyFacing is how a decoy stands, as a picture's facing (0..7 from
// east, counter-clockwise): south, toward the camera, so its printed front
// is what everyone sees (the picture sends no facing for it).
const decoyFacing = 6
