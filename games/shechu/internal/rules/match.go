package rules

import (
	"encoding/json"
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// match is one running match on the host: the framework's calls turned into
// sim steps.
type match struct {
	s     *sim.State
	setup game.MatchSetup
}

// wavePeriods are the 節奏 choices; the 選角時間 ones are pickTimes in
// options.go, next to their labels.
var wavePeriods = [...]kit.Sec{sim.WavePeriodStd, sim.WavePeriodFast}

func newMatch(c config, setup game.MatchSetup) (*match, error) {
	if err := setup.Validate(); err != nil {
		return nil, fmt.Errorf("shechu: %w", err)
	}
	for _, seat := range setup.Seats {
		if seat.Bot {
			return nil, fmt.Errorf("shechu: seat %d is a computer's; 社畜亂打 has no computer players", seat.ID)
		}
	}
	o := Info.Resolve(setup.Options)
	cfg := sim.Config{
		Seats:      len(setup.Seats),
		Team:       TeamsOf(setup),
		Seed:       setup.Seed,
		PickTicks:  sim.Ticks(pickTimes[o[OptPick]]),
		WavePeriod: wavePeriods[o[OptPace]],
		StartAt:    kit.Sec(c.startAt.Seconds()),
	}
	return &match{s: sim.New(cfg), setup: setup}, nil
}

// Step turns the inputs into keys (seats read 0..5, the map never ranged
// over), steps the sim and builds the Picture. A seat with no input this
// frame keeps holding what it held (sim repeats it).
func (m *match) Step(inputs map[game.SeatID]Input) (Picture, []Event) {
	var keys [6]sim.Keys
	var present [6]bool
	for seat := range m.s.NHeroes {
		if in, ok := inputs[game.SeatID(seat)]; ok {
			keys[seat], present[seat] = in.keys(), true
		}
	}
	evs := m.s.Step(&keys, &present)
	return pictureOf(m.s), evs
}

// Away: the seat's 社畜 goes 去開會.
func (m *match) Away(seat game.SeatID) { m.s.Away(int(seat)) }

// Back: the seat is back.
func (m *match) Back(seat game.SeatID) { m.s.Back(int(seat)) }

// Over is sim's Over with the result as JSON.
func (m *match) Over() (bool, []byte) {
	done, r := m.s.Over()
	if !done {
		return false, nil
	}
	b, err := json.Marshal(r)
	if err != nil {
		panic(fmt.Sprintf("shechu: the result does not encode: %v", err)) // plain structs always do
	}
	return true, b
}

// StateOf is the host's sim state behind a match NewMatch made, or nil for
// any other match. Only tests and proof use it, to check the hard rule and
// hash the state after every frame; the screen never sees a State.
func StateOf(m game.RealtimeMatch[Picture, Input, Event]) *sim.State {
	if mm, ok := m.(*match); ok {
		return mm.s
	}
	return nil
}

// WalkStep is sim.WalkStep: one tick of walking in direction d (0..7 from
// east counter-clockwise, -1 for none) at speed px/s, in 1/16 px. The
// view's predictor uses it so a guest walks exactly as the host does.
func WalkStep(d int8, speed float64) world.Pt { return sim.WalkStep(d, speed) }
