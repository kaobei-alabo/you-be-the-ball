package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The parts of a Frame that come from the match's state rather than from
// moving units: the buildings, the pick screen, the Ending and the HUD's
// own-社畜 lines. Push reads the newest picture into them, because the
// picture's packed records and slices alias the framework's and are not
// kept; Frame then fills in what depends on the render clock.

// pushMatch reads the parts of p that are not units (Push, once per new
// picture).
func (m *Model) pushMatch(p *rules.Picture) {
	t := m.clock.R()
	for i := range m.frame.Bldg {
		rec := p.Building(i)
		if float64(rec.HP) > m.bldMax[i] && len(p.Bldg) > 0 {
			m.bldMax[i] = float64(rec.HP) // buildings start whole: the most seen is the full HP
		}
		m.frame.Bldg[i] = bldShow(rec, m.bldMax[i])
		m.hitAlert(i, rec, t)
	}
	if p.Phase == rules.PhaseEnding && p.End>>2 == rules.EndLights {
		for i := range m.frame.Bldg {
			m.frame.Bldg[i].Dark = true // 大樓熄燈
		}
	}
	m.pick = append(m.pick[:0], p.Pick...)
	m.score = append(m.score[:0], p.Score...)
	if p.Phase == rules.PhaseEnding && m.endAt < 0 {
		m.endAt = float64(p.Tick)
	}
	m.trackSwing(p)
	m.shortAlert(p, t)
}

// falls marks the fallen 總公司 of an Ending by its fall with how far its
// collapse has gone (BldShow.Fall), on the render clock like the glide;
// every other building, and every building outside such an Ending, has 0.
func (m *Model) falls(f *Frame) {
	for t := range 2 {
		f.Bldg[world.HQ(world.Team(t))].Fall = 0
	}
	if e := f.End; e != nil && e.Reason == rules.EndHQ && e.Loser < 2 {
		f.Bldg[world.HQ(world.Team(e.Loser))].Fall = float32(max(e.T, fallMinT))
	}
}

// fallMinT keeps Fall above 0 on the Ending's first frame, so 0 means
// only "not falling".
const fallMinT = 1e-3

// bldShow is how a building record is drawn: its damage state from the
// share of its HP left, fallen as a ruin.
func bldShow(rec rules.BldRec, full float64) BldShow {
	b := BldShow{HP: 1, Locked: rec.Locked, Dark: rec.Dark, Hit: rec.HitRecent}
	if full > 0 {
		b.HP = float32(min(float64(rec.HP)/full, 1))
	}
	switch {
	case rec.Fallen:
		b.State, b.HP = BldRuin, 0
	case b.HP < BldLowBelow:
		b.State = BldLow
	case b.HP < BldHurtBelow:
		b.State = BldHurt
	}
	return b
}

// trackSwing notes when your own 社畜 last swung, for the attack slot's
// wait fan: a swing is a new attack pose (AnimT starting over).
func (m *Model) trackSwing(p *rules.Picture) {
	me := int(m.me)
	if me < 0 || me >= len(p.Heroes) {
		return
	}
	h := p.Heroes[me]
	if h.Anim == rules.AnimAttack && (m.ownAct != rules.AnimAttack || h.AnimT > m.ownAnimT) {
		m.swingAt = float64(p.Tick)
	}
	m.ownAct, m.ownAnimT = h.Anim, h.AnimT
}

// SetSeats gives the model the players' names by seat, for the pick
// screen's line-ups and the result card.
func (m *Model) SetSeats(names []string) { m.names = names }

// HeldAttack is whether Space or Enter is held (from screen.Input, every
// frame): the attack slot lights, and a dead player's camera recentres.
func (m *Model) HeldAttack(on bool) { m.atk = on }

// hudOf is the HUD's numbers at render clock r.
func (m *Model) hudOf(r float64) HUDModel {
	h := m.ownPic()
	out := HUDModel{Clock: m.pic.Clock, Kills: m.pic.Kills, HP: int32(h.HP), MaxHP: int32(h.MaxHP),
		XPPct: h.XPPct, Level: h.Lvl, CD: h.CD, Char: kit.CharID(max(h.Char, 0)),
		Name: m.nameOf(int(m.me)), Team: m.myTeam(), Picked: h.Char >= 0,
		Dead: h.Flags&heroDead != 0, Away: h.Flags&heroAway != 0, AtkHeld: m.atk, Train: m.trainAt(r)}
	if out.Dead {
		out.Respawn = float32(h.Respawn)
	}
	if h.Char >= 0 && m.swingAt >= 0 {
		gap := float64(kit.Get(kit.CharID(h.Char)).Atk.Interval) * tps
		out.AtkWait = float32(min(max(1-(r-m.swingAt)/gap, 0), 1))
	}
	if m.pic.Phase == rules.PhaseCountdown {
		out.Count = uint8(min((int(m.pic.PhaseLeft)+int(tps)-1)/int(tps), 3))
	}
	if m.goAt >= 0 && m.pic.Phase == rules.PhaseFight && r-m.goAt < GoSecs*tps {
		out.Go = true
	}
	if e := m.frame.End; e != nil && e.Reason == rules.EndLights {
		out.LightOff = float32(min(max(e.T, 0.001), NoticeSecs))
	}
	return out
}

// nameOf is the player in seat i, or "".
func (m *Model) nameOf(i int) string {
	if i >= 0 && i < len(m.names) {
		return m.names[i]
	}
	return ""
}

// pickOf is the pick screen during Pick and Lineup, else nil.
func (m *Model) pickOf() *PickModel {
	ph := m.pic.Phase
	if (ph != rules.PhasePick && ph != rules.PhaseLineup) || len(m.pick) == 0 {
		return nil
	}
	pm := &m.pickModel
	pm.Seats = pm.Seats[:0]
	for i, pp := range m.pick {
		team := world.TeamNeutral
		if i < len(m.teams) {
			team = m.teams[i]
		}
		pm.Seats = append(pm.Seats, PickSeat{Name: m.nameOf(i), Team: team, Cursor: pp.Cursor, Locked: pp.Locked, Char: pp.Char})
	}
	pm.Me, pm.Solo, pm.Portrait, pm.Lineup = int(m.me), len(m.pick) == 2, m.portraits, ph == rules.PhaseLineup
	pm.Left = 0
	if ph == rules.PhasePick {
		pm.Left = float64(m.pic.PhaseLeft) / tps
	}
	return pm
}

// endOf is the Ending at render clock r, else nil: the end glide, then the
// result card from the picture's score.
func (m *Model) endOf(r float64) *EndModel {
	if m.pic.Phase != rules.PhaseEnding || m.endAt < 0 {
		return nil
	}
	e := &m.endModel
	e.T = max(r-m.endAt, 0) / tps
	e.Reason, e.Loser = m.pic.End>>2, m.pic.End&3
	e.Card = nil
	if len(m.score) > 0 {
		m.rcard = m.cardOf(e)
		e.Card = &m.rcard
	}
	return e
}

// cardOf is the result card as the Ending's picture tells it.
func (m *Model) cardOf(e *EndModel) ResultCard {
	c := ResultCard{Winner: winnerOf(e.Loser), Reason: e.Reason, Seconds: int(m.pic.Clock) / 10, MVP: -1, Me: int(m.me),
		Rows: m.rcard.Rows[:0]}
	for i, s := range m.score {
		row := ResultRow{Seat: i, Name: m.nameOf(i), Kills: int(s.Kills), Deaths: int(s.Deaths), Assist: int(s.Assists),
			Team: world.TeamNeutral}
		if i < len(m.teams) {
			row.Team = m.teams[i]
		}
		if i < len(m.heroes) {
			row.Char, row.Level = kit.CharID(max(m.heroes[i].Char, 0)), int(m.heroes[i].Lvl)
		}
		if s.MVP {
			c.MVP = i
		}
		c.Rows = append(c.Rows, row)
	}
	return c
}

// winnerOf is the team that did not lose, or TeamNeutral on a draw.
func winnerOf(loser uint8) world.Team {
	switch world.Team(loser) {
	case world.TeamBlue:
		return world.TeamRed
	case world.TeamRed:
		return world.TeamBlue
	}
	return world.TeamNeutral
}

// SetPortraits says whether the baked portraits are ready (the pick
// screen shows name cards until they are).
func (m *Model) SetPortraits(ready bool) { m.portraits = ready }
