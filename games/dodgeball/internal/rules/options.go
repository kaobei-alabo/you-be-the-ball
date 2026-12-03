package rules

import (
	"fmt"
	"strings"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Option keys [spec Q17]: the difficulty stands for a ball speed and a
// slowdown; changing either by hand makes it 「自訂」.
const (
	OptDifficulty = "difficulty"
	OptBallSpeed  = "ball_speed"
	OptSlowdown   = "slowdown"
)

// Rule steps the options offer [spec 18.3].
const (
	ballSpeedStep = 0.5
	slowdownStep  = 0.25
)

var (
	ballSpeeds = steps(sim.MinBallSpeed, sim.MaxBallSpeed, ballSpeedStep)
	slowdowns  = steps(0, sim.MaxBallSlowdown, slowdownStep)
)

// difficulties are the difficulty option's choices, in sim.Difficulty order.
var difficulties = []string{"簡單", "普通", "困難", "自訂"}

func steps(from, to, by float64) []float64 {
	var out []float64
	for i := 0; from+float64(i)*by <= to; i++ { // exact: the steps are binary fractions
		out = append(out, from+float64(i)*by)
	}
	return out
}

func labels(vs []float64, format func(float64) string) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = format(v)
	}
	return out
}

// speedText is a ball speed with one decimal; slowdownText keeps quarters
// (1.0, 0.5, 1.25).
func speedText(v float64) string    { return fmt.Sprintf("%.1f", v) }
func slowdownText(v float64) string { return strings.TrimSuffix(fmt.Sprintf("%.2f", v), "0") }

// nearest is the index of the value in vs closest to v.
func nearest(vs []float64, v float64) int {
	best := 0
	for i, x := range vs {
		if abs(x-v) < abs(vs[best]-v) {
			best = i
		}
	}
	return best
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func options() []game.Option {
	def := sim.DefaultRules()
	return []game.Option{
		{Key: OptDifficulty, Label: "難度", Choices: difficulties, Default: int(sim.DiffNormal)},
		{Key: OptBallSpeed, Label: "球速", Choices: labels(ballSpeeds, speedText), Default: nearest(ballSpeeds, def.BallSpeed)},
		{Key: OptSlowdown, Label: "減速", Choices: labels(slowdowns, slowdownText), Default: nearest(slowdowns, def.BallSlowdown)},
	}
}

// RulesOf is the rules o stands for; o is resolved first.
func RulesOf(o game.Options) sim.Rules {
	o = Info.Resolve(o)
	return sim.Rules{BallSpeed: ballSpeeds[o[OptBallSpeed]], BallSlowdown: slowdowns[o[OptSlowdown]]}
}

// OptionsOf is the options for r, its difficulty included.
func OptionsOf(r sim.Rules) game.Options {
	return game.Options{
		OptDifficulty: int(sim.DifficultyOf(r)),
		OptBallSpeed:  nearest(ballSpeeds, r.BallSpeed),
		OptSlowdown:   nearest(slowdowns, r.BallSlowdown),
	}
}

// Adjust implements game.Adjuster: a difficulty sets the speed and the
// slowdown it stands for (「自訂」 keeps them); a speed or a slowdown set by
// hand names the difficulty they make, 「自訂」 if none.
func (Game) Adjust(o game.Options, changed string) game.Options {
	o = Info.Resolve(o)
	switch changed {
	case OptDifficulty:
		if d := sim.Difficulty(o[OptDifficulty]); d != sim.DiffCustom {
			r := sim.Preset(d)
			o[OptBallSpeed], o[OptSlowdown] = nearest(ballSpeeds, r.BallSpeed), nearest(slowdowns, r.BallSlowdown)
		}
	case OptBallSpeed, OptSlowdown:
		o[OptDifficulty] = int(sim.DifficultyOf(RulesOf(o)))
	}
	return o
}
