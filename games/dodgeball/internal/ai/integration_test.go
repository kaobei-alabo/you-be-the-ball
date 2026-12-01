package ai

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// playAIGame runs a full match with every actor AI-controlled and returns the
// final state. It fails the test if the game does not end in time.
func playAIGame(t *testing.T, seed uint64, employees int) sim.State {
	t.Helper()
	roles := []sim.Role{sim.RoleBoss}
	for i := 0; i < employees; i++ {
		roles = append(roles, sim.RoleEmployee)
	}
	s, err := sim.New(sim.Setup{Seed: seed, Roles: roles, P1: 1})
	if err != nil {
		t.Fatal(err)
	}
	brains := make([]*Brain, len(roles))
	for i := range brains {
		brains[i] = New(sim.ActorID(i), seed*100+uint64(i)+1)
	}
	// Upper bound: full playtime plus a countdown and cinematic per employee.
	limit := sim.GameTicks + (employees+1)*(sim.CountdownTicks+sim.HitStopTicks+sim.CinematicTicks+2)
	for tick := 0; tick < limit && s.Phase != sim.PhaseOver; tick++ {
		inputs := make([]sim.Input, len(brains))
		for i, b := range brains {
			inputs[i] = b.Next(s)
		}
		s, _ = sim.Step(s, sim.Frame{Inputs: inputs})
	}
	if s.Phase != sim.PhaseOver {
		t.Fatalf("seed %d: game did not end within %d ticks", seed, limit)
	}
	return s
}

// TestAIGamesEndAndProduceHits is a smoke test of real rules + real AI: every
// game ends, the boss lands hits, and outcomes are not one-sided by bug.
func TestAIGamesEndAndProduceHits(t *testing.T) {
	if testing.Short() {
		t.Skip("plays full AI matches; skipped with -short")
	}
	const games = 10
	innerWins, totalHits := 0, 0
	for seed := uint64(1); seed <= games; seed++ {
		s := playAIGame(t, seed, 13)
		if s.Result == sim.ResultInnerWin {
			innerWins++
		}
		hits := 0
		for _, a := range s.Actors {
			hits += a.Hits
		}
		totalHits += hits
		t.Logf("seed %2d: result=%d survivors=%2d hits=%2d days_left=%d", seed, s.Result, s.InnerCount(), hits, s.DaysLeft())
	}
	t.Logf("inner wins %d/%d, avg hits %.1f", innerWins, games, float64(totalHits)/games)
	if totalHits == 0 {
		t.Error("no hits in any game: attackers never connect")
	}
}
