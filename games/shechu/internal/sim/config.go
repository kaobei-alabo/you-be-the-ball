package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TPS is how many ticks the match runs a second. Every duration elsewhere is
// in seconds and converted with Ticks, so 30 is a one-line fallback
// (architecture 5.4).
const TPS = 60

// Ticks is s in ticks, rounded to the nearest: 0.15 s = 9, 0.25 s = 15.
func Ticks(s kit.Sec) int32 { return int32(math.Round(float64(s) * TPS)) }

// Every number of the rules lives here, in seconds and px (design.md and
// map.md). M1 needs only the phases, walking and the 20:00 end.
const (
	MaxSeats = 6 // 1v1, 2v2 or 3v3

	GatherMax      kit.Sec = 10 // Gather waits at most this long for every human
	LineupTime     kit.Sec = 3
	CountdownTime  kit.Sec = 3
	EndingTime     kit.Sec = 10 // 4 s glide + 6 s result card (architecture 4.2)
	WavePeriodStd  kit.Sec = 20
	WavePeriodFast kit.Sec = 14      // 節奏 加班
	FirstWave      kit.Sec = 10      // the first wave leaves at 0:10
	LightsOut      kit.Sec = 20 * 60 // 20:00 大樓熄燈 ends the match

	// waveInCap is the most Picture.WaveIn can say, in 0.1 s.
	waveInCap = 255

	// seedSalt is mixed into setup.Seed (architecture 4.15).
	seedSalt = 0x73686563
)

// fixedPick is each seat's 社畜 until the Pick phase lands (M2): one per
// seat, all different (a 社畜 is once per match), so every match of M1 has
// a known cast with a spread of walking speeds (94 to 76 px/s).
var fixedPick = [MaxSeats]kit.CharID{
	kit.CharSales, kit.CharIntern, kit.CharService,
	kit.CharGeneral, kit.CharMarketing, kit.CharLegal,
}

// homeSpread is each teammate's offset from the team's respawn point by
// its place in the team (blue's; red's are the half-turn): across the
// way the 社畜 face (north-east), 28 px apart on each axis, more than a
// 24 px foot.
var homeSpread = [3]world.Pt{
	{},
	{X: -28 * world.Sub, Y: -28 * world.Sub},
	{X: 28 * world.Sub, Y: 28 * world.Sub},
}

// homeFacing is the way a 社畜 faces when it spawns: toward the enemy
// corner (blue's base is south-west, so north-east, Dir 1; red south-west).
var homeFacing = [2]uint8{world.TeamBlue: 1, world.TeamRed: 5}
