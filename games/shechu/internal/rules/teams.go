package rules

import (
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// teamsSalt seeds the 隨機 shuffle, apart from the match's own generator.
const teamsSalt = 0x7465616d // "team"

// TeamsOf is each seat's team under the 分隊 option. The view calls it too,
// so host and guests agree without sending it:
//   - 輪流 (the default): even seats blue, odd seats red;
//   - 前後: the first half of the seats blue, the rest red;
//   - 隨機: a balanced shuffle seeded by setup.Seed, so every player
//     works out the same teams.
//
// An odd count gets its extra seat on blue; NewMatch refuses odd counts
// anyway.
func TeamsOf(setup game.MatchSetup) []world.Team {
	n := len(setup.Seats)
	out := make([]world.Team, n)
	switch Info.Resolve(setup.Options)[OptTeams] {
	case TeamsHalves:
		for i := range out {
			if i >= (n+1)/2 {
				out[i] = world.TeamRed
			}
		}
	case TeamsRandom:
		order := rand.New(rand.NewPCG(setup.Seed, teamsSalt)).Perm(n)
		for i, seat := range order {
			if i >= (n+1)/2 {
				out[seat] = world.TeamRed
			}
		}
	default:
		for i := range out {
			out[i] = world.Team(i % 2)
		}
	}
	return out
}
