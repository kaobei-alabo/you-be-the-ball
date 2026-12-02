package rules

import (
	"sort"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Who won [spec 3.4].
const (
	WinnerInner = "inner" // the deadline came with employees left
	WinnerOuter = "outer" // every employee was hit
)

// Result is what a match's record keeps [spec D11]: characters by id.
type Result struct {
	Winner    string   `json:"winner"`
	Survivors []string `json:"survivors"`
	Out       []Out    `json:"out"`  // earliest hit first
	Hits      []Hits   `json:"hits"` // most hits first
}

// Out is an employee who was hit, and the days left when it happened.
type Out struct {
	Char     string `json:"char"`
	DaysLeft int    `json:"days_left"`
}

// Hits is how many employees one actor hit as the ball.
type Hits struct {
	Char string `json:"char"`
	Hits int    `json:"hits"`
}

func resultOf(s sim.State, chars []string) Result {
	r := Result{Winner: WinnerInner, Survivors: []string{}, Out: []Out{}, Hits: []Hits{}}
	if s.Result == sim.ResultOuterWin {
		r.Winner = WinnerOuter
	}
	for i, a := range s.Actors {
		switch {
		case a.Zone == sim.ZoneInner:
			r.Survivors = append(r.Survivors, chars[i])
		case a.Role == sim.RoleEmployee:
			r.Out = append(r.Out, Out{chars[i], a.OutDay})
			r.Hits = append(r.Hits, Hits{chars[i], a.Hits})
		default:
			r.Hits = append(r.Hits, Hits{chars[i], a.Hits})
		}
	}
	sort.SliceStable(r.Out, func(i, j int) bool { return r.Out[i].DaysLeft > r.Out[j].DaysLeft })
	sort.SliceStable(r.Hits, func(i, j int) bool { return r.Hits[i].Hits > r.Hits[j].Hits })
	return r
}
