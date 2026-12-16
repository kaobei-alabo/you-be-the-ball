package main

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The -cast frames (M4): every 社畜 standing together on 宵夜圓環 from the
// game camera, seven a row in two rows, the 董事長立牌 of each team at the
// ends of the back row, so the whole cast can be told apart at the size a
// match draws them. Blue and red alternate, so both lanyard colours show.

// castAt is where the line-up stands (宵夜圓環's centre, map px), how far
// apart its places are and how far behind the front row the back one is.
const (
	castX, castY = world.WorldW / 2, world.WorldH / 2
	castGap      = 64.0
	castRow      = 72.0
	castPerRow   = 7
)

// castSpots are the -cast frames: standing, the hand raised to cast, mid
// walk, and from behind.
func castSpots() []spot {
	south, north := float32(3*math.Pi/2), float32(math.Pi/2)
	return []spot{
		{name: "cast14-idle", x: castX, y: castY, cast: true, clip: "idle", clipT: 0.4, yaw: south},
		{name: "cast14-cast", x: castX, y: castY, cast: true, clip: "cast", clipT: 0.3, yaw: south},
		{name: "cast14-walk", x: castX, y: castY, cast: true, clip: "walk", clipT: 0.25, yaw: south},
		{name: "cast14-back", x: castX, y: castY, cast: true, clip: "idle", clipT: 0.4, yaw: north},
	}
}

// lineUp puts the 14 社畜 and both decoys round s's point.
func (t *tool) lineUp(s spot) {
	for i := range kit.NChars {
		row, col := i/castPerRow, i%castPerRow
		x := s.x + (float64(col)-float64(castPerRow-1)/2)*castGap
		y := s.y + (0.5-float64(row))*castRow
		px, py := freeNear(x, y)
		team := world.Team(i % 2)
		t.frame.Units = append(t.frame.Units, view.Unit{ID: uint16(i + 1), Kind: world.KindHero, Char: kit.CharID(i),
			Team: team, X: px, Y: py, Yaw: s.yaw, Clip: s.clip, ClipT: s.clipT, ClipSpeed: 1, HP: 600, MaxHP: 600,
			Level: 1, Alpha: 1, Mine: i == 0, Ally: team == world.TeamBlue})
	}
	for tm, side := range [2]float64{-1, 1} {
		px, py := freeNear(s.x+side*(float64(castPerRow+1)/2)*castGap, s.y-0.5*castRow)
		team := world.Team(tm)
		t.frame.Units = append(t.frame.Units, view.Unit{ID: uint16(48 + tm), Kind: world.KindDecoy, Team: team,
			X: px, Y: py, Yaw: s.yaw, Clip: "idle", ClipT: s.clipT, ClipSpeed: 1, HP: 350, MaxHP: 350, Alpha: 1,
			Ally: team == world.TeamBlue})
	}
}
