package view

import (
	"fmt"
	"strings"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

// Lobby layout [spec 18.4] on the 768×432 screen: seat cards on top (one row
// up to lobbyOneRowMax seats, else two), then the setting rows, the buttons
// and a hint line.
const (
	LobbyTitleY      = 8.0
	LobbyPortraitPx  = 80.0 // the 40×40 portrait at 2×
	lobbyCardW       = 96.0
	lobbyCardH       = 114.0
	lobbyCardGapX    = 10.0
	lobbyCardGapY    = 6.0
	lobbyCardsTop    = 40.0
	lobbyOneRowMax   = 7
	lobbyCardPadY    = 4.0
	lobbyLineGap     = 2.0
	LobbyCardsBottom = 276.0 // end of the card area
	LobbyRowCount    = 4     // 總人數, 難度, 球速, 後期減速
	LobbyRowPitch    = 18.0
	lobbyRowsTop     = 284.0
	LobbyButtonY     = 366.0 // top of the 2× button row (24 px high)
	LobbyHintY       = 408.0
	LobbyLabelX      = 216.0 // left edge of the row labels
	LobbyValueCX     = 500.0 // centre of the row values
)

// LobbyCard is one seat card's geometry.
type LobbyCard struct {
	Rect     sim.Rect
	Portrait sim.Vec  // top-left of the scaled portrait (LobbyPortraitPx square)
	Label    sim.Rect // "P1" / "電腦"
	Name     sim.Rect // Chinese name
}

// LobbyCards lays out n seat cards, rows centred on the screen. The first
// ceil(n/2) cards (when n > 7) form the top row.
func LobbyCards(n int) []LobbyCard {
	if n <= 0 {
		return nil
	}
	perRow := n
	rows := 1
	if n > lobbyOneRowMax {
		perRow, rows = (n+1)/2, 2
	}
	blockH := float64(rows)*lobbyCardH + float64(rows-1)*lobbyCardGapY
	top := lobbyCardsTop + float64(int((LobbyCardsBottom-lobbyCardsTop-blockH)/2))
	cards := make([]LobbyCard, 0, n)
	for i := 0; i < n; i++ {
		row, col := i/perRow, i%perRow
		inRow := min(perRow, n-row*perRow)
		rowW := float64(inRow)*lobbyCardW + float64(inRow-1)*lobbyCardGapX
		x := float64(int((sim.ScreenW-rowW)/2)) + float64(col)*(lobbyCardW+lobbyCardGapX)
		y := top + float64(row)*(lobbyCardH+lobbyCardGapY)
		cards = append(cards, newLobbyCard(x, y))
	}
	return cards
}

func newLobbyCard(x, y float64) LobbyCard {
	labelY := y + lobbyCardPadY + LobbyPortraitPx + lobbyLineGap
	return LobbyCard{
		Rect:     sim.Rect{X: x, Y: y, W: lobbyCardW, H: lobbyCardH},
		Portrait: sim.Vec{X: x + (lobbyCardW-LobbyPortraitPx)/2, Y: y + lobbyCardPadY},
		Label:    sim.Rect{X: x, Y: labelY, W: lobbyCardW, H: FontPx},
		Name:     sim.Rect{X: x, Y: labelY + FontPx, W: lobbyCardW, H: FontPx},
	}
}

// LobbyRowY is the top Y of setting row i (0..LobbyRowCount-1).
func LobbyRowY(i int) float64 { return lobbyRowsTop + float64(i)*LobbyRowPitch }

// Rule steps of the lobby rows [spec 18.3].
const (
	ballSpeedStep    = 0.5
	ballSlowdownStep = 0.25
)

// StepBallSpeed moves BallSpeed one step in dir (±1). ok is false when it
// is already at its limit (r is then unchanged).
func StepBallSpeed(r sim.Rules, dir int) (sim.Rules, bool) {
	v := min(sim.MaxBallSpeed, max(sim.MinBallSpeed, r.BallSpeed+float64(dir)*ballSpeedStep))
	if v == r.BallSpeed {
		return r, false
	}
	r.BallSpeed = v
	return r, true
}

// StepSlowdown moves BallSlowdown one step in dir (±1); see StepBallSpeed.
func StepSlowdown(r sim.Rules, dir int) (sim.Rules, bool) {
	v := min(sim.MaxBallSlowdown, max(0, r.BallSlowdown+float64(dir)*ballSlowdownStep))
	if v == r.BallSlowdown {
		return r, false
	}
	r.BallSlowdown = v
	return r, true
}

// NextPreset steps the difficulty row. Easy, Normal and Hard are the
// selectable stops; Custom is only reached by tuning the numbers, and
// stepping left from it lands on Hard.
func NextPreset(cur lobby.Difficulty, dir int) (lobby.Difficulty, bool) {
	next := cur + lobby.Difficulty(dir)
	if next < lobby.DiffEasy || next > lobby.DiffHard {
		return cur, false
	}
	return next, true
}

// SpeedText formats a ball speed: one decimal.
func SpeedText(v float64) string { return fmt.Sprintf("%.1f", v) }

// SlowdownText formats a slowdown: 1.0, 0.5, 1.25 (steps are quarters).
func SlowdownText(v float64) string {
	return strings.TrimSuffix(fmt.Sprintf("%.2f", v), "0")
}

// SeatLabel is the player tag on a card: P1, P2… or 電腦.
func SeatLabel(p lobby.PlayerNo) string {
	if p == 0 {
		return ui.SeatNPC
	}
	return fmt.Sprintf(ui.SeatPlayerFmt, int(p))
}
