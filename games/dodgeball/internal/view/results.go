package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Results screen: three equal columns between side margins, and the
// framework's hint under them.
const (
	ResultsMarginX = 32.0
	ResultsGapX    = 24.0
	ResultsCols    = 3
	ResultsRowY    = 104.0 // first row
	ResultsPitch   = 18.0  // body rows (1× font)
	ResultsMaxRows = 13    // rows that fit above the hint
	ResultsHintY   = sim.ScreenH - 74.0
)

// ResultsColW is the width of one results column.
func ResultsColW() float64 {
	return math.Floor((sim.ScreenW - 2*ResultsMarginX - (ResultsCols-1)*ResultsGapX) / ResultsCols)
}

// ResultsColX is the left edge of results column idx.
func ResultsColX(idx int) float64 {
	return ResultsMarginX + float64(idx)*(ResultsColW()+ResultsGapX)
}
