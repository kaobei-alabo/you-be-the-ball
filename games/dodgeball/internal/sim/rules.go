package sim

import (
	"fmt"
	"math"
)

// Rules are the per-match difficulty values chosen in the lobby [spec 18].
// They travel inside Setup (and later from the host to every peer), so all
// copies of a match play by the same numbers.
type Rules struct {
	// BallSpeed is the base launch speed in px/tick (6 = 360 px/s).
	BallSpeed float64
	// BallSlowdown: launches slow as the share of non-boss players in the
	// outfield grows, towards ×1/(1+BallSlowdown) as the last employees
	// fall, so a crowded outfield does not snowball [17.4]. 0 = never slows.
	BallSlowdown float64
}

// Accepted rule ranges.
const (
	MinBallSpeed    = 2.0
	MaxBallSpeed    = 16.0
	MaxBallSlowdown = 4.0
)

// DefaultRules is 「普通」: the tuned values with an AI-vs-AI inner win rate
// of about 1/3 to 1/2 for 5–19 employees [17.4].
func DefaultRules() Rules { return Rules{BallSpeed: 6.0, BallSlowdown: 1.0} }

// Validate reports a rule outside its accepted range.
func (r Rules) Validate() error {
	if math.IsNaN(r.BallSpeed) || r.BallSpeed < MinBallSpeed || r.BallSpeed > MaxBallSpeed {
		return fmt.Errorf("sim: ball speed %v outside [%v, %v]", r.BallSpeed, MinBallSpeed, MaxBallSpeed)
	}
	if math.IsNaN(r.BallSlowdown) || r.BallSlowdown < 0 || r.BallSlowdown > MaxBallSlowdown {
		return fmt.Errorf("sim: ball slowdown %v outside [0, %v]", r.BallSlowdown, MaxBallSlowdown)
	}
	return nil
}

// Difficulty is a named Rules preset; DiffCustom is anything else.
type Difficulty int

const (
	DiffEasy Difficulty = iota
	DiffNormal
	DiffHard
	DiffCustom
)

// Preset returns the Rules of a named difficulty; DiffNormal is
// DefaultRules(). Easy/Hard values come from cmd/balance sweeps
// [spec 18.3]. Preset(DiffCustom) returns DefaultRules().
func Preset(d Difficulty) Rules {
	switch d {
	case DiffEasy:
		return easyRules
	case DiffHard:
		return hardRules
	default:
		return DefaultRules()
	}
}

// DifficultyOf names r's preset, or DiffCustom if it matches none.
func DifficultyOf(r Rules) Difficulty {
	for _, d := range []Difficulty{DiffEasy, DiffNormal, DiffHard} {
		if r == Preset(d) {
			return d
		}
	}
	return DiffCustom
}

// Difficulty presets [spec 18.3], chosen with cmd/balance sweeps
// (150 games, 13 employees): easy 66% inner wins, hard 17%.
var (
	easyRules = Rules{BallSpeed: 5.0, BallSlowdown: 1.5}
	hardRules = Rules{BallSpeed: 8.0, BallSlowdown: 1.0}
)
