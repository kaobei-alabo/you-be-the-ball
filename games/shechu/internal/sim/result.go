package sim

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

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

// result is the record of the match as it stands. M1 has no kills,
// damage or experience, so every count is 0, every 社畜 is level 1 and
// 本月最佳員工 is the first seat of the winning side (seat 0 on a draw).
func (s *State) result() Result {
	r := Result{
		Reason:  reasonNames[s.End.Reason],
		Seconds: int(s.End.Clock / TPS),
		MVP:     -1,
	}
	if l := s.End.Loser; l <= world.TeamRed {
		r.Winner = teamNames[1-l]
	}
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		team := teamNames[h.Team]
		r.Teams = append(r.Teams, team)
		r.Seats = append(r.Seats, SeatResult{Seat: i, Char: int(h.Char), Team: team, XP: int(h.XP), Level: int(h.Level)})
		if r.MVP < 0 && (r.Winner == "" || r.Winner == team) {
			r.MVP = i
		}
	}
	return r
}
