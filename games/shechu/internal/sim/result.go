package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Result is how the match ended, as the record keeps it (architecture
// 4.14). package rules sends it as JSON.
type Result struct {
	Winner  string       `json:"winner"` // "blue", "red" or "" on a draw
	Reason  string       `json:"reason"` // "hq", "lights", "forfeit" or "draw"
	Seconds int          `json:"seconds"`
	Teams   []string     `json:"teams"` // by seat
	Seats   []SeatResult `json:"seats"`
	MVP     int          `json:"mvp"` // the seat of 本月最佳員工
}

// SeatResult is one seat's line on the result card.
type SeatResult struct {
	Seat           int     `json:"seat"`
	Char           int     `json:"char"`
	Team           string  `json:"team"`
	Kills          int     `json:"kills"`
	Deaths         int     `json:"deaths"`
	Assists        int     `json:"assists"`
	Damage         float64 `json:"damage"`
	BuildingDamage float64 `json:"building_damage"`
	Healing        float64 `json:"healing"`
	XP             int     `json:"xp"`
	Level          int     `json:"level"`
}

// Over reports whether the Ending has finished, and the result. Before
// that it returns false and a zero Result.
func (s *State) Over() (bool, Result) {
	if !s.over {
		return false, Result{}
	}
	return true, s.result()
}

// teamNames are the teams as the result names them.
var teamNames = [3]string{world.TeamBlue: "blue", world.TeamRed: "red", world.TeamNeutral: ""}

// reasonNames are the end reasons as the result names them.
var reasonNames = [...]string{EndNone: "", EndHQ: "hq", EndLights: "lights", EndForfeit: "forfeit", EndDraw: "draw"}

// result is the record of the match as it stands: each seat's counts, and
// 本月最佳員工 (MVP).
func (s *State) result() Result {
	r := Result{
		Reason:  reasonNames[s.End.Reason],
		Seconds: int(s.End.Clock / TPS),
		MVP:     s.MVP(),
	}
	if l := s.End.Loser; l <= world.TeamRed {
		r.Winner = teamNames[1-l]
	}
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		team := teamNames[h.Team]
		st := &h.Stats
		r.Teams = append(r.Teams, team)
		r.Seats = append(r.Seats, SeatResult{
			Seat: i, Char: int(h.Char), Team: team,
			Kills: int(st.Kills), Deaths: int(st.Deaths), Assists: int(st.Assists),
			Damage: math.Round(st.Damage), BuildingDamage: math.Round(st.BldgDamage), Healing: math.Round(st.Healing),
			XP: int(math.Floor(h.XP + xpEps)), Level: int(h.Level),
		})
	}
	return r
}

// MVP is the seat of 本月最佳員工 as things stand: the best mvpScore on the
// winning side (overall on a draw or before the end; the lower seat on a
// tie), or -1 when nobody there scored above 0 (a draw with all at zero
// names nobody: 本月從缺). The Picture names it during the Ending, so the result card drawn
// inside the Ending agrees with the result that follows.
func (s *State) MVP() int {
	mvp, best := -1, 0.0
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if l := s.End.Loser; s.End.Reason != EndNone && l <= world.TeamRed && h.Team == l {
			continue
		}
		if sc := mvpScore(&h.Stats); sc > best { // nobody above 0: 本月從缺
			mvp, best = i, sc
		}
	}
	return mvp
}

// mvpScore is the weighted score 本月最佳員工 is chosen by.
func mvpScore(st *Stats) float64 {
	return mvpKill*float64(st.Kills) + mvpAssist*float64(st.Assists) + mvpDeath*float64(st.Deaths) +
		(mvpDamage*st.Damage+mvpBldg*st.BldgDamage+mvpHeal*st.Healing)/100
}
