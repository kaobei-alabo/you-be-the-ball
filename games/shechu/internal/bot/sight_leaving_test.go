package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestLeavingMinionsInSight: a minion the picture marks as still walking
// out of its 總公司 counts for where its own wave is (front: a computer
// player walks out with its first wave at 0:10, and stood 12 s at its
// gate when it did not), and for nothing about foes: not the enemy front,
// not a crowd worth an area, not cover under a building, not a threat to
// one.
func TestLeavingMinionsInSight(t *testing.T) {
	w := world.Get()
	mid := int(world.LaneMid)
	at := func(d float64) world.Pt { p, _ := w.Lanes[mid].At(d); return p }
	pic := func(out bool) *rules.Picture {
		p := &rules.Picture{Phase: rules.PhaseFight}
		for _, m := range []struct {
			team world.Team
			d    float64
		}{{world.TeamBlue, 150}, {world.TeamRed, w.Lanes[mid].Len - 150}} {
			q := at(m.d)
			p.Minions = rules.AppendUnit(p.Minions, rules.UnitRec{ID: 64 + uint16(m.team), X: int16(q.X / world.Sub), Y: int16(q.Y / world.Sub),
				HPFrac: 255, Team: m.team, Kind: world.KindTemp, Fade: out})
		}
		return p
	}
	hq := world.HQ(world.TeamRed)
	for _, out := range []bool{false, true} {
		var s sight
		s.read(pic(out), nil)
		if _, ok := s.front(world.TeamBlue, mid); !ok {
			t.Errorf("out %v: blue's own wave is not its front", out)
		}
		redAt := s.minions[1].at
		_, foe := s.foeFront(world.TeamBlue, mid)
		crowd := s.minionsNear(world.TeamRed, redAt, 50) > 0
		threat := s.foeNearBox(world.TeamRed, w.Buildings[world.HQ(world.TeamBlue)].Box, 400)
		cover := s.covered(world.TeamRed, hq) > 0 || s.covered(world.TeamBlue, world.HQ(world.TeamBlue)) > 0
		for name, got := range map[string]bool{"the enemy front": foe, "a crowd": crowd, "a foe by a 總公司": threat} {
			if got == out {
				t.Errorf("out %v: %s is %v, want %v", out, name, got, !out)
			}
		}
		if out && cover {
			t.Errorf("a minion on its way out covers a building")
		}
	}
}
