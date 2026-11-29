// Package courtgen paints the 384×216 court background procedurally from
// sim.Layout, so the art can never drift from the physics geometry
// [spec 4.3, 15.3]. The technique follows pokesurvivor's js/world/tiles.js:
// everything is painted at art resolution on a 16 px tile grid, every
// material uses a 3-tone ramp, and solid regions (the desk runs) are
// autotiled from their 8 neighbours (rims, front faces, rounded and inner
// corners, drop shadows). It is plain image/color code (no ebiten) so tests
// and preview tools can use it directly. Output is deterministic.
package courtgen

import (
	"image"

	"you-be-the-ball-cpn/internal/sim"
)

const tile = 16

// Generate renders the background for layout l at the screen size.
func Generate(l sim.Layout) *image.RGBA {
	c := newCanvas(sim.ScreenW, sim.ScreenH)
	g := BuildGrid(l)
	c.paintFloor(c.img.Bounds())
	for r := 0; r < g.Rows; r++ {
		for col := 0; col < g.Cols; col++ {
			if cell, _ := g.At(col, r); cell.Kind == KindWall {
				c.paintWall(cell.Rect)
			}
		}
	}
	inner := irect(l.Inner)
	for _, gap := range l.Gaps {
		c.paintGap(irect(gap), inner)
	}
	c.paintCarpet(inner)
	c.paintDesks(l, g)
	c.paintMargins(l)
	c.paintPanel(irect(l.HUD))
	c.paintPanel(irect(l.Roster))
	return c.img
}
