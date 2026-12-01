// Command balance plays many AI-vs-AI matches and prints how they went: the
// inner (employee) win rate, how many survive, and whether outfielders throw
// independently or in lockstep. Use it to tune sim/ai constants:
//
//	go run ./games/dodgeball/cmd/balance -games 200 -employees 13 -speed 6 -slowdown 1
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"sort"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ai"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// syncWindow is how close two throws by different outfielders must be to
// count as "at the same time".
const syncWindow = sim.TPS / 10 // 0.1 s

type stats struct {
	games, innerWins, survivors, daysLeft int
	launches, synced                      int
	openThrows, segments                  int     // throws started in the first 0.5 s of a segment
	outerTicks                            int     // outfielder ticks in Playing
	playTicks                             int     // Playing ticks
	chance                                float64 // expected synced throws if throws were independent
}

func main() {
	games := flag.Int("games", 100, "matches to play")
	employees := flag.Int("employees", 13, "employees besides the boss")
	def := sim.DefaultRules()
	speed := flag.Float64("speed", def.BallSpeed, "Rules.BallSpeed")
	slowdown := flag.Float64("slowdown", def.BallSlowdown, "Rules.BallSlowdown")
	flag.Parse()
	rules := sim.Rules{BallSpeed: *speed, BallSlowdown: *slowdown}
	if err := rules.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var st stats
	for seed := 1; seed <= *games; seed++ {
		if err := play(uint64(seed), *employees, rules, &st); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	report(st)
}

func play(seed uint64, employees int, rules sim.Rules, st *stats) error {
	roles := []sim.Role{sim.RoleBoss}
	for i := 0; i < employees; i++ {
		roles = append(roles, sim.RoleEmployee)
	}
	s, err := sim.New(sim.Setup{Seed: seed, Roles: roles, P1: 1, Rules: rules})
	if err != nil {
		return err
	}
	brains := make([]*ai.Brain, len(roles))
	for i := range brains {
		brains[i] = ai.New(sim.ActorID(i), seed*100+uint64(i)+1)
	}
	limit := sim.GameTicks + (employees+1)*(sim.CountdownTicks+sim.HitStopTicks+sim.CinematicTicks+2)
	var launches []launch
	goTick, gamePlay := 0, 0
	for tick := 0; tick < limit && s.Phase != sim.PhaseOver; tick++ {
		inputs := make([]sim.Input, len(brains))
		for i, b := range brains {
			inputs[i] = b.Next(s)
		}
		if s.Phase == sim.PhasePlaying {
			st.playTicks++
			gamePlay++
			for _, a := range s.Actors {
				if a.Zone == sim.ZoneOuter {
					st.outerTicks++
				}
			}
		}
		var evs []sim.Event
		s, evs = sim.Step(s, sim.Frame{Inputs: inputs})
		for _, e := range evs {
			switch e := e.(type) {
			case sim.EvGo:
				goTick = s.Tick
				st.segments++
			case sim.EvWindUp:
				launches = append(launches, launch{s.Tick, e.Actor})
				if s.Tick-goTick <= sim.TPS/2 {
					st.openThrows++
				}
			}
		}
	}
	if s.Phase != sim.PhaseOver {
		return fmt.Errorf("seed %d: no result within %d ticks", seed, limit)
	}
	st.games++
	if s.Result == sim.ResultInnerWin {
		st.innerWins++
	}
	st.survivors += s.InnerCount()
	st.daysLeft += s.DaysLeft()
	st.launches += len(launches)
	st.synced += countSynced(launches)
	// Independent throwers at the game's mean rate λ would see another throw
	// within ±syncWindow with probability 1 − e^(−2·window·λ).
	if gamePlay > 0 && len(launches) > 1 {
		lambda := float64(len(launches)-1) / float64(gamePlay)
		st.chance += float64(len(launches)) * (1 - math.Exp(-2*syncWindow*lambda))
	}
	return nil
}

type launch struct {
	tick  int
	actor sim.ActorID
}

// countSynced counts throws (wind-up starts) with another outfielder's throw within syncWindow.
func countSynced(ls []launch) int {
	sort.Slice(ls, func(i, j int) bool { return ls[i].tick < ls[j].tick })
	n := 0
	for i, l := range ls {
		for j := range ls {
			if j != i && ls[j].actor != l.actor && abs(ls[j].tick-l.tick) <= syncWindow {
				n++
				break
			}
		}
	}
	return n
}

func report(st stats) {
	g := float64(st.games)
	p := float64(st.innerWins) / g
	ci := 1.96 * math.Sqrt(p*(1-p)/g)
	fmt.Printf("inner wins %3d/%d = %4.1f%% ±%.1f | survivors %.1f | days left %.1f\n",
		st.innerWins, st.games, 100*p, 100*ci, float64(st.survivors)/g, float64(st.daysLeft)/g)
	fmt.Printf("throws/outfielder/s %.2f | synced throws %4.1f%% (chance %4.1f%%) | throws started in first 0.5 s of a round %.2f per round\n",
		float64(st.launches)/(float64(st.outerTicks)/sim.TPS), 100*float64(st.synced)/math.Max(1, float64(st.launches)), 100*st.chance/math.Max(1, float64(st.launches)),
		float64(st.openThrows)/math.Max(1, float64(st.segments)))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
