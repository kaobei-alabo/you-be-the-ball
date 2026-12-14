package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The parts of Model.Frame, one helper each.

// myTeam is the own seat's team.
func (m *Model) myTeam() world.Team {
	if me := int(m.me); me >= 0 && me < len(m.teams) {
		return m.teams[me]
	}
	return world.TeamNeutral
}

// ownPic is the own 社畜 in the newest picture, or a zero one.
func (m *Model) ownPic() rules.HeroPic {
	if me := int(m.me); me >= 0 && me < len(m.heroes) {
		return m.heroes[me]
	}
	return rules.HeroPic{Char: -1}
}

// mark sets Mine and Ally on every unit and returns the own 社畜's index,
// or -1 when it is not drawn (not picked, at a meeting, dead).
func (m *Model) mark(us []Unit) int {
	own, team, id := -1, m.myTeam(), heroID(int(m.me))
	for i := range us {
		u := &us[i]
		u.Ally = u.Team == team
		u.Mine = u.Kind == world.KindHero && u.ID == id
		if u.Mine {
			own = i
		}
	}
	return own
}

// camInput is what the camera follows this frame (architecture 6.3).
func (m *Model) camInput(f *Frame) CamInput {
	h := m.ownPic()
	in := CamInput{X: m.lastX, Y: m.lastY, Facing: h.Facing, Pan: m.held, Dead: h.Flags&heroDead != 0}
	if f.Own >= 0 {
		in.X, in.Y = f.Units[f.Own].X, f.Units[f.Own].Y
		in.Warped = h.Warp != m.warp
		m.lastX, m.lastY, m.warp = in.X, in.Y, h.Warp
	}
	team := m.myTeam()
	switch {
	case f.Phase == rules.PhaseEnding:
		in.Ending = true
		in.EndX, in.EndY = m.endPlace()
	case h.Flags&heroAway != 0 && team < world.TeamNeutral:
		in.Meeting = true
		in.X, in.Y = boxCentre(m.w.Buildings[world.HQ(team)].Box)
	case f.Phase < rules.PhaseFight && team < world.TeamNeutral:
		in.X, in.Y = m.w.Respawn[team].PxF() // the 3-2-1 and before: on your respawn
	}
	if i := m.nearestEnemy(f.Units, in.X, in.Y); i >= 0 {
		in.EnemyNear, in.EnemyX, in.EnemyY = true, f.Units[i].X, f.Units[i].Y
	}
	return in
}

// endPlace is where the Ending looks: the loser's 總公司, or the map's
// centre on a draw (End is reason<<2 | loser, loser 2 for none).
func (m *Model) endPlace() (x, y float64) {
	if l := m.pic.End & 3; l < 2 {
		return boxCentre(m.w.Buildings[world.HQ(world.Team(l))].Box)
	}
	return world.WorldW / 2, world.WorldH / 2
}

func boxCentre(b world.Box) (x, y float64) {
	return float64(b.X0+b.X1) / 2 / world.Sub, float64(b.Y0+b.Y1) / 2 / world.Sub
}

// nearestEnemy is the index of the nearest enemy 社畜 within LookEnemyPx
// of (x, y), or -1.
func (m *Model) nearestEnemy(us []Unit, x, y float64) int {
	best, bd := -1, float64(LookEnemyPx)
	for i, u := range us {
		if u.Kind != world.KindHero || u.Ally {
			continue
		}
		if d := math.Hypot(u.X-x, u.Y-y); d <= bd {
			best, bd = i, d
		}
	}
	return best
}

// hud is the HUD's numbers from the newest picture.
func (m *Model) hud() HUDModel {
	h := m.ownPic()
	return HUDModel{Clock: m.pic.Clock, Kills: m.pic.Kills, HP: int32(h.HP), MaxHP: int32(h.MaxHP),
		XPPct: h.XPPct, Level: h.Lvl, CD: h.CD, Char: kit.CharID(max(h.Char, 0))}
}

// dots appends the minimap's dots for the drawn units.
func (m *Model) dots(dst []MiniDot, us []Unit) []MiniDot {
	for _, u := range us {
		dst = append(dst, MiniDot{X: u.X, Y: u.Y, Team: uint8(u.Team), Kind: uint8(u.Kind), Mine: u.Mine})
	}
	return dst
}

// dropPlayed removes the events the render clock has reached. M2 turns
// them into shots, numbers and cues here; M1 has none to show.
func (m *Model) dropPlayed(r float64) {
	n := 0
	for _, q := range m.evq {
		if float64(q.tick) > r {
			m.evq[n] = q
			n++
		}
	}
	m.evq = m.evq[:n]
}
