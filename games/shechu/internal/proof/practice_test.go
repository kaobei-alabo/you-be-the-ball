package proof

import (
	"os"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// The practice mode's whole matches, at both 電腦強度: one scripted person
// (who picks 工程師 on the pick screen, then walks 中路 holding Attack)
// and five computer seats, from the Gather through the Pick, the Lineup
// and the fight to the result, Run checking the hard rule on the host
// state and on every picture. Under -short the fight starts at 18:00, so
// a match is two minutes of fight (the late waves and the computer seats'
// siege; it ends by a fallen 總公司 or at 大樓熄燈); otherwise at 0:00, the
// whole twenty minutes.

// practiceBudget is the wall-clock limit of one -short practice match
// under SHECHU_BUDGET=1 (plain build, no -race).
const practiceBudget = 2 * time.Second

func TestPracticeMatches(t *testing.T) {
	cases := []struct {
		name     string
		strength int
		seed     uint64
	}{
		{"簡單", bot.StrengthEasy, 21},
		{"普通", bot.StrengthNormal, 22},
	}
	start, fight := time.Duration(0), sim.LightsOut
	if testing.Short() {
		start = 18 * time.Minute
		fight -= 18 * 60
	}
	// The work-count check: Gather, the Pick, the Lineup and the 3-2-1
	// last well under 90 s; the fight at most until 大樓熄燈; the Ending.
	limit := int(90+fight+sim.EndingTime+5) * sim.TPS
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t0 := time.Now()
			rep := Run(t, RunConfig{Seats: 6, Bots: 5, Wrap: practiceRules, Seed: c.seed, Ticks: limit, Start: start,
				Options: game.Options{rules.OptStrength: c.strength},
				Drivers: func(game.SeatID) devdrive.Driver { return pickThen(kit.CharEngineer, devdrive.Lane(1)) }})
			took := time.Since(t0)
			checkPractice(t, rep, limit)
			t.Logf("%d ticks in %v: %s", len(rep.Hashes), took.Round(time.Millisecond), rep.Result)
			if os.Getenv("SHECHU_BUDGET") == "1" && testing.Short() && !raceOn && took > practiceBudget {
				t.Errorf("a practice match took %v, budget %v", took, practiceBudget)
			}
		})
	}
}

// practiceRules are the rules as the app runs them: with bot's computer
// players (a proof test may import bot; proof itself may not).
func practiceRules(g Game) Game { return bot.Wrap(g) }

// checkPractice: the match ended within limit ticks with a result of six
// seats, the person on 工程師 and the five computer seats each on a
// different 社畜, and the computer seats cast abilities.
func checkPractice(t *testing.T, rep Report, limit int) {
	t.Helper()
	if rep.Result == nil {
		t.Fatalf("no result within %d ticks", limit)
	}
	r, err := rules.DecodeResult(rep.Result)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Seats) != 6 || r.Seats[0].Char != int(kit.CharEngineer) {
		t.Fatalf("result %+v", r)
	}
	seen := map[int]bool{}
	for i, s := range r.Seats {
		if seen[s.Char] {
			t.Errorf("seat %d plays %d, already taken", i, s.Char)
		}
		seen[s.Char] = true
	}
	if rep.Casts == 0 {
		t.Error("nobody cast an ability")
	}
}
