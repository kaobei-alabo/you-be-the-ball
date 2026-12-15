package worldgen

import (
	"image"
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The minimap's static layer (architecture 6.7): MinimapW x MinimapH, one
// pixel per 20 x 20 map px, painted from the Walk mask so it shows exactly
// where one can walk, with the game buildings in team colours on top. The
// HUD draws dots and the view outline over it.

var (
	// miniHalf tints the blocks by half: cool on blue's, warm on red's,
	// never the team colours themselves (they mean the buildings).
	miniHalf = [3]color.NRGBA{rgb(0x222634), rgb(0x2e2426), rgb(0x26242c)}
	miniKind = map[world.ShapeKind]color.NRGBA{
		world.ShapePlaza:       rgb(0x8a8ca2),
		world.ShapeStreet:      rgb(0x9c9caa),
		world.ShapeRamp:        rgb(0x9c9caa),
		world.ShapeClearing:    rgb(0x6c7a66),
		world.ShapeAlley:       rgb(0x6a6674),
		world.ShapeMarket:      rgb(0xb89a5a),
		world.ShapeMarketPlaza: rgb(0xb89a62),
		world.ShapeRoundabout:  rgb(0xb0a8c8),
	}
)

// paintMinimap paints the minimap from the cell looks and the buildings.
func paintMinimap(w *world.World, c *cellLooks) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, MinimapW, MinimapH))
	sx, sy := world.MaskW/MinimapW, world.MaskH/MinimapH
	for my := range MinimapH {
		for mx := range MinimapW {
			var count [16]int
			open := 0
			for j := my * sy; j < (my+1)*sy; j++ {
				for i := mx * sx; i < (mx+1)*sx; i++ {
					if lk := c.at(i, j); lk >= lookOpen {
						count[lk-lookOpen]++
						open++
					}
				}
			}
			col := miniHalf[min(int(c.half[(my*sy+sy/2)*world.MaskW+mx*sx+sx/2]), 2)]
			if 2*open >= sx*sy {
				best := 0
				for k := range count {
					if count[k] > count[best] {
						best = k
					}
				}
				col = miniKind[world.ShapeKind(best)]
			}
			img.SetNRGBA(mx, my, col)
		}
	}
	px := float64(world.WorldW) / MinimapW
	for k := range w.Buildings {
		b := &w.Buildings[k]
		x0, y0, x1, y1 := footPx(b.Box)
		for my := int(y0 / px); float64(my)*px < y1 && my < MinimapH; my++ {
			for mx := int(x0 / px); float64(mx)*px < x1 && mx < MinimapW; mx++ {
				img.SetNRGBA(mx, my, teamCol[min(int(b.Team), 1)])
			}
		}
	}
	return img
}
