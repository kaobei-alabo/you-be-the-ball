// Package courtgen paints the 768×432 court background procedurally from
// sim.Layout, so the art can never drift from the physics geometry
// [spec 4.3, 15.3, 16.3]. The look follows Gather Town's office art (32 px
// tiles, soft bright palette, finely detailed furniture with clean outlines
// and 3–4-tone shading) and the technique follows pokesurvivor's
// js/world/tiles.js: everything is painted at art resolution, materials use
// small tone ramps, and the desk counters are autotiled from their 8
// neighbours (outlines, seams, front faces, rounded and inner corners, soft
// drop shadows). Every sprite is drawn here; no outside art is used. It is
// plain image/color code (no ebiten) so tests and preview tools can use it
// directly. Output is deterministic.
package courtgen

import (
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// tile is the art grid size, the same as one desk band's thickness.
const tile = 32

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
	var bands []image.Rectangle
	for _, o := range l.Out {
		for _, d := range o.Desks {
			bands = append(bands, irect(d))
		}
	}
	c.paintPods(bands, inner)
	c.paintCarpet(inner)
	c.paintDesks(DeskLayout(l))
	c.paintMargins(l)
	c.paintPanel(irect(l.HUD))
	c.paintPanel(irect(l.Roster))
	return c.img
}
