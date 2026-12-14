package main

import (
	"image"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The picture's colours. Team colours are only for buildings and spawns.
var (
	colClosed   = color.NRGBA{38, 38, 44, 255}
	colWalk     = color.NRGBA{255, 255, 255, 255}
	colMinion   = color.NRGBA{255, 236, 160, 255}
	colLot      = color.NRGBA{110, 110, 124, 255}
	colLane     = color.NRGBA{120, 200, 220, 255}
	colObstacle = color.NRGBA{255, 0, 0, 255}
	colSolid    = color.NRGBA{40, 170, 70, 255}
	colOverhead = color.NRGBA{200, 60, 200, 255}
	colFlat     = color.NRGBA{235, 160, 30, 255}
	colTeam     = [2]color.NRGBA{{50, 90, 220, 255}, {210, 50, 50, 255}}
	colAnchor   = color.NRGBA{0, 0, 0, 255}
)

// canvas is the picture with a scale of s pixels per 4 px cell.
type canvas struct {
	img *image.NRGBA
	s   int
}

// px is a map pixel position in picture pixels.
func (c *canvas) px(x, y float64) (int, int) {
	f := float64(c.s) / world.MaskCell
	return int(math.Floor(x * f)), int(math.Floor(y * f))
}

func (c *canvas) pt(p world.Pt) (int, int) { return c.px(p.PxF()) }

// picture draws the masks, then buildings, obstacles, lots, the lane lines,
// props and points on top.
func picture(w *world.World, s int) *image.NRGBA {
	c := &canvas{img: image.NewNRGBA(image.Rect(0, 0, world.MaskW*s, world.MaskH*s)), s: s}
	for j := range world.MaskH {
		for i := range world.MaskW {
			col := colClosed
			switch {
			case w.Masks[world.LayerMinionLane].Open(i, j):
				col = colMinion
			case w.Masks[world.LayerWalk].Open(i, j):
				col = colWalk
			}
			c.fill(i*s, j*s, (i+1)*s, (j+1)*s, col)
		}
	}
	for i := range w.Lots {
		c.poly(w.Lots[i].Poly, colLot)
	}
	for i := range w.Buildings {
		b := &w.Buildings[i]
		x0, y0 := c.pt(world.Pt{X: b.Box.X0, Y: b.Box.Y0})
		x1, y1 := c.pt(world.Pt{X: b.Box.X1, Y: b.Box.Y1})
		c.fill(x0, y0, x1, y1, colTeam[b.Team])
	}
	for i := range w.Obstacles {
		o := &w.Obstacles[i]
		x0, y0 := c.pt(world.Pt{X: o.Box.X0, Y: o.Box.Y0})
		x1, y1 := c.pt(world.Pt{X: o.Box.X1, Y: o.Box.Y1})
		c.fill(x0, y0, x1, y1, colObstacle)
	}
	for l := range w.Lanes {
		pts := w.Lanes[l].Points
		for k := 1; k < len(pts); k++ {
			c.line(pts[k-1], pts[k], colLane)
		}
	}
	c.props(w)
	c.points(w)
	return c.img
}

// props draws a dot per solid or flat prop and an outline per overhead.
func (c *canvas) props(w *world.World) {
	for i := range w.Props {
		p := &w.Props[i]
		switch p.Class {
		case world.PropOverhead:
			f := p.Foot
			c.poly([]world.Pt{{X: f.X0, Y: f.Y0}, {X: f.X0, Y: f.Y1}, {X: f.X1, Y: f.Y1}, {X: f.X1, Y: f.Y0}}, colOverhead)
		case world.PropFlat:
			c.dot(p.At, colFlat)
		case world.PropOnSolid:
			c.dot(p.At, colSolid)
		default:
			c.dot(p.At, colObstacle)
		}
	}
}

// points marks the respawns, the wave slots, camp homes and landmark and
// area anchors.
func (c *canvas) points(w *world.World) {
	for t, r := range w.Respawn {
		c.cross(r, colTeam[t], 3)
		for l := range w.WaveSlots[t] {
			for _, p := range w.WaveSlots[t][l] {
				c.dot(p, colTeam[t])
			}
		}
	}
	for i := range w.Camps {
		c.cross(w.Camps[i].Home, colSolid, 3)
	}
	for _, lm := range w.Landmarks {
		c.cross(lm.At, colAnchor, 2)
	}
}

func (c *canvas) fill(x0, y0, x1, y1 int, col color.NRGBA) {
	b := c.img.Bounds()
	for y := max(y0, b.Min.Y); y < min(y1, b.Max.Y); y++ {
		for x := max(x0, b.Min.X); x < min(x1, b.Max.X); x++ {
			c.img.SetNRGBA(x, y, col)
		}
	}
}

func (c *canvas) dot(p world.Pt, col color.NRGBA) {
	x, y := c.pt(p)
	c.fill(x-1, y-1, x+1, y+1, col)
}

func (c *canvas) cross(p world.Pt, col color.NRGBA, r int) {
	x, y := c.pt(p)
	c.fill(x-r, y, x+r+1, y+1, col)
	c.fill(x, y-r, x+1, y+r+1, col)
}

func (c *canvas) poly(pts []world.Pt, col color.NRGBA) {
	for k := range pts {
		c.line(pts[k], pts[(k+1)%len(pts)], col)
	}
}

// line draws from a to b one picture pixel at a time.
func (c *canvas) line(a, b world.Pt, col color.NRGBA) {
	ax, ay := c.pt(a)
	bx, by := c.pt(b)
	n := max(abs(bx-ax), abs(by-ay), 1)
	for k := 0; k <= n; k++ {
		x := ax + (bx-ax)*k/n
		y := ay + (by-ay)*k/n
		if image.Pt(x, y).In(c.img.Bounds()) {
			c.img.SetNRGBA(x, y, col)
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
