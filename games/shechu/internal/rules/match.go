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
	later []Event // events past a frame's share, sent with the next frames (pace)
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
			return nil, fmt.Errorf("shechu: seat %d is a computer's; the rules play no computer seat (bot.Wrap does)", seat.ID)
		}
	}
	if err := checkPicks(c.picks, len(setup.Seats)); err != nil {
		return nil, err
	}
	o := Info.Resolve(setup.Options)
	cfg := sim.Config{
		Seats:      len(setup.Seats),
		Team:       TeamsOf(setup),
		Seed:       setup.Seed,
		PickTicks:  sim.Ticks(pickTimes[o[OptPick]]),
		WavePeriod: wavePeriods[o[OptPace]],
		StartAt:    kit.Sec(c.startAt.Seconds()),
		Picks:      c.picks,
	}
	return &match{s: sim.New(cfg), setup: setup}, nil
}

// checkPicks refuses a Picks list that is not one 社畜 per seat, each
// once (a 社畜 is taken once per match).
func checkPicks(picks []kit.CharID, seats int) error {
	if picks == nil {
		return nil
	}
	if len(picks) != seats {
		return fmt.Errorf("shechu: %d picks for %d seats", len(picks), seats)
	}
	var seen [kit.NChars]bool
	for i, c := range picks {
		if c >= kit.NChars || seen[c] {
			return fmt.Errorf("shechu: seat %d: 社畜 %d is unknown or taken", i, c)
		}
		seen[c] = true
	}
	return nil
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
	return pictureOf(m.s), m.pace(sent(evs))
}

// MaxFrameEvents is the most events one frame carries (architecture 5.5):
// with the fullest picture they keep a frame within its 1.7 KB. One area
// ability into a crowd can make many more in a tick (an EvHit for every
// unit it hits, with the tick's attacks and deaths), so the rest wait for
// the following frames, in order: at 60 frames a second a burst of 60
// shows within 50 ms, which no one sees, and no event is lost. The last
// frame of a match carries all that is left.
const MaxFrameEvents = 20

// pace is the events this frame sends: those waiting from earlier frames
// first, then this tick's, at most MaxFrameEvents. The slice returned is
// the caller's.
func (m *match) pace(evs []Event) []Event {
	if len(m.later) == 0 && len(evs) <= MaxFrameEvents {
		return evs
	}
	all := append(m.later, evs...)
	n := MaxFrameEvents
	if done, _ := m.s.Over(); done || len(all) <= n {
		n = len(all)
	}
	out := append([]Event(nil), all[:n]...)
	m.later = append(m.later[:0], all[n:]...)
	return out
}

// sent drops, in place, the events no screen shows: a minion's blow on a
// minion (only blows on or by a 社畜, on a building, or a 0 are drawn, and
// a minion's death comes as EvDeath). In a lane clash they were most of
// the events sent. The sim keeps them for its own tests.
func sent(evs []Event) []Event {
	out := evs[:0]
	for _, e := range evs {
		if e.K == EvHit && !isHeroID(e.A) && !isHeroID(e.B) && e.B >= sim.IDMinion {
			continue
		}
		out = append(out, e)
	}
	return out
}

// isHeroID is whether id is a seat's 社畜.
func isHeroID(id sim.UnitID) bool { return id >= sim.IDHero && id < sim.IDHero+sim.MaxSeats }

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
