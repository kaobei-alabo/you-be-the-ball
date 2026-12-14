package view

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"

// HUDModel is what the screen HUD shows (the top and bottom bars). Its
// fields grow from M2.
type HUDModel struct {
	Clock     uint16 // 0.1 s
	Kills     [2]uint8
	HP, MaxHP int32
	XPPct     uint8
	Level     uint8
	CD        [3]uint8
	Char      kit.CharID
}

// BldShow is how one building is drawn.
type BldShow struct {
	State  uint8 // intact, hurt, low, ruin
	Locked bool
	Dark   bool
	HitAt  float64 // render clock of the last hit, for the minimap ring
}

// PickModel is the pick screen (M2).
type PickModel struct {
	Cursor [6]int8
	Locked [6]bool
	Char   [6]int8
	Left   float64 // seconds
}

// EndModel is the Ending (M2).
type EndModel struct {
	T      float64 // seconds into the Ending
	Reason uint8
	Loser  uint8
}
