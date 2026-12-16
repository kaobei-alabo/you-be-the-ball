package hud

import (
	"fmt"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestLineupFacesFitTheStage: the faces that stand in for the line-up's
// models until the studio has baked them stay inside the stage, for teams
// of one to three, without touching each other. A 3v3 once ran its
// outermost faces off both sides of the screen.
func TestLineupFacesFitTheStage(t *testing.T) {
	for n := 1; n <= 3; n++ {
		t.Run(fmt.Sprintf("%dv%d", n, n), func(t *testing.T) {
			var seats []view.PickSeat
			for i := range 2 * n {
				seats = append(seats, view.PickSeat{Team: world.Team(i % 2), Locked: true, Char: int8(i)})
			}
			rects := lineupFaceRects(seats)
			for i, r := range rects {
				if r.Empty() || !r.In(lineupStageR) {
					t.Errorf("seat %d's face %v is not inside the stage %v", i, r, lineupStageR)
				}
				for j := range i {
					if r.Overlaps(rects[j]) {
						t.Errorf("seats %d and %d's faces overlap", i, j)
					}
				}
			}
			if n < 3 && rects[0].Dx() != 2*faceSz {
				t.Errorf("a team of %d gets faces of %d px, want the full %d", n, rects[0].Dx(), 2*faceSz)
			}
		})
	}
}
