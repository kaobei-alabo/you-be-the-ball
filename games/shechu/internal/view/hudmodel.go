package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The plain structs the HUD draws from (hud package). The view's Model
// fills them from the pictures; the HUD reads nothing else of the match,
// so every element can be drawn and tested from example values alone
// (SampleFrame in hudsample.go).

// HUDModel is what the screen HUD shows of the match and of your own 社畜:
// the top bar's clock and kills, the bottom bar's portrait, bars and attack
// slot, and the 15:00 train strip.
type HUDModel struct {
	Clock     uint16 // match clock, 0.1 s (the 14:00, 15:00 and 19:00 states come from it)
	Kills     [2]uint8
	HP, MaxHP int32
	XPPct     uint8 // share of the way to the next level, 0..100
	Level     uint8 // 1..8; 0 before the 社畜 is in play
	CD        [3]uint8
	Char      kit.CharID

	Name     string     // your player name, as the room shows it
	Team     world.Team // your team (TeamNeutral before teams are known)
	Picked   bool       // Char is a real pick (the bottom bar is empty before)
	Dead     bool       // waiting to respawn: the slots give way to the countdown
	Respawn  float32    // seconds left to respawn while Dead
	Away     bool       // 去開會
	AtkWait  float32    // share of the attack interval still to wait, 0 ready .. 1
	AtkHeld  bool       // Space or Enter held: the attack slot is lit
	Train    float32    // the 末班捷運 strip: 0 none, else how far across, (0, 1]
	LightOff float32    // the 大樓熄燈 notice: 0 none, else its age in seconds, (0, NoticeSecs]
	Count    uint8      // the 3-2-1: 3, 2 or 1 during the Countdown, else 0
	Go       bool       // the fight has just begun: 「開工！」 (GoSecs)
}

// The match clock's moments the top bar marks (map.md section 8), in 0.1 s.
const (
	ClockTrainWarn = 14 * 600 // orange, with 「末班捷運 倒數」
	ClockTrain     = 15 * 600 // red, 「末班捷運」
	ClockLightWarn = 19 * 600 // 「熄燈倒數」
	ClockLights    = 20 * 600 // the match ends
)

// NoticeSecs is how long the 大樓熄燈 notice shows; TrainSecs how long the
// train takes to cross (architecture 6.7: 3 s).
const (
	NoticeSecs = 4.0
	TrainSecs  = 3.0
)

// BldShow is how one building is drawn, in world.Buildings order.
type BldShow struct {
	State  uint8   // BldIntact, BldHurt, BldLow or BldRuin (the art's damage states)
	HP     float32 // share of its full HP left, 0..1
	Locked bool    // cannot be damaged yet: padlock plate, hollow minimap icon, padlock pip
	Dark   bool    // lights out (silenced, or 20:00)
	Hit    bool    // hit in the last 2 s (rules.BldRec.HitRecent): the minimap ring on your own
	Top    float64 // units: its roof height, where plates and bars float (0: the tier default)
}

// The values of BldShow.State.
const (
	BldIntact uint8 = iota
	BldHurt
	BldLow
	BldRuin
)

// Fallen is whether the building is down.
func (b BldShow) Fallen() bool { return b.State == BldRuin }

// PickModel is the pick screen: a cursor per seat on the 7 x 2 grid of the
// 14 社畜 (architecture 4.2).
type PickModel struct {
	Seats    []PickSeat // seat order
	Me       int        // your seat
	Left     float64    // seconds left to pick
	Solo     bool       // a 1v1: the 「需要隊友」 社畜 are marked
	Portrait bool       // the baked portraits are ready (name cards until then)
}

// PickSeat is one seat on the pick screen.
type PickSeat struct {
	Name   string
	Team   world.Team
	Cursor int8 // the card hovered, 0..13
	Locked bool // the pick is final
	Char   int8 // the 社畜 locked, or -1
}

// PickCols and PickRows are the shape of the pick grid; card i is at
// column i % PickCols, row i / PickCols (design.md order).
const (
	PickCols = 7
	PickRows = 2
)

// EndModel is the Ending: the end glide for EndGlideSecs, then the result
// card until it ends (architecture 4.2).
type EndModel struct {
	T      float64 // seconds into the Ending
	Reason uint8   // rules.EndHQ …
	Loser  uint8   // the losing team, or world.TeamNeutral on a draw
	Card   *ResultCard
}

// EndGlideSecs is when the result card comes up inside the Ending.
const EndGlideSecs = 4.0

// ResultCard is the result card's content, shared by the Ending and the
// result screen.
type ResultCard struct {
	Winner  world.Team // TeamNeutral on a draw
	Reason  uint8      // rules.EndHQ …
	Seconds int
	Rows    []ResultRow // seat order
	MVP     int         // the seat of 本月最佳員工, or -1
	Me      int         // your seat, or -1
}

// ResultRow is one player's line.
type ResultRow struct {
	Seat                  int
	Name                  string
	Char                  kit.CharID
	Team                  world.Team
	Kills, Deaths, Assist int
	Level                 int
}

// CardOf is the result card of a finished match. names are the players by
// seat (a missing one shows blank); me is your seat.
func CardOf(r rules.Result, names []string, me int) ResultCard {
	c := ResultCard{Winner: teamOf(r.Winner), Reason: reasonOf(r.Reason), Seconds: r.Seconds, MVP: r.MVP, Me: me}
	if len(r.Seats) == 0 {
		c.MVP = -1
	}
	for _, s := range r.Seats {
		row := ResultRow{Seat: s.Seat, Char: kit.CharID(max(0, min(s.Char, kit.NChars-1))), Team: teamOf(s.Team),
			Kills: s.Kills, Deaths: s.Deaths, Assist: s.Assists, Level: s.Level}
		if s.Seat >= 0 && s.Seat < len(names) {
			row.Name = names[s.Seat]
		}
		c.Rows = append(c.Rows, row)
	}
	return c
}

// teamOf reads the result's team names.
func teamOf(s string) world.Team {
	switch s {
	case "blue":
		return world.TeamBlue
	case "red":
		return world.TeamRed
	}
	return world.TeamNeutral
}

// reasonOf reads the result's end reasons.
func reasonOf(s string) uint8 {
	switch s {
	case "hq":
		return rules.EndHQ
	case "lights":
		return rules.EndLights
	case "forfeit":
		return rules.EndForfeit
	case "draw":
		return rules.EndDraw
	}
	return rules.EndNone
}
