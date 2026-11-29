package courtgen

import (
	"image"
	"image/color"
)

// paintFloor lays 16 px vinyl tiles over r: each tile takes one of the
// floor ramp's three tones, grout on its top and left edge, a light bevel
// just inside, and a sparse speckle (pokesurvivor's paintFloor recipe).
func (c *canvas) paintFloor(r image.Rectangle) {
	tones := []color.RGBA{Floor.Mid, Floor.Light, Floor.Dark}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			tx, ty, lx, ly := x/tile, y/tile, x%tile, y%tile
			t := noise(tx, ty, 1)
			col := tones[0]
			switch {
			case t < 0.25:
				col = tones[1]
			case t > 0.78:
				col = tones[2]
			}
			n := noise(x, y, 2)
			switch {
			case lx == 0 || ly == 0:
				col = Floor.Edge
			case lx == 1 || ly == 1:
				col = Floor.Light
			case n < 0.025:
				col = FloorSpeck
			}
			c.set(x, y, col)
		}
	}
}

// paintWall draws the back-wall skirting in r: a lit top rail, the wall
// face and a dark base line.
func (c *canvas) paintWall(r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		col := Wall.Mid
		switch {
		case y == r.Max.Y-1:
			col = Wall.Edge
		case y == r.Min.Y:
			col = Wall.Light
		}
		c.fill(image.Rect(r.Min.X, y, r.Max.X, y+1), col)
	}
}

// paintPanel draws a dark UI box with a bevel: dark outer frame, a light
// rim on the top and left, a shadow rim on the bottom and right, and a body
// that is a touch lighter in its upper half.
func (c *canvas) paintPanel(r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			col := Panel.Mid
			if y >= r.Min.Y+r.Dy()/2 {
				col = Panel.Dark
			}
			switch {
			case x == r.Min.X || x == r.Max.X-1 || y == r.Min.Y || y == r.Max.Y-1:
				col = Panel.Edge
			case y == r.Min.Y+1 || x == r.Min.X+1:
				col = Panel.Light
			case y == r.Max.Y-2 || x == r.Max.X-2:
				col = Panel.Edge
			}
			c.set(x, y, col)
		}
	}
}

// paintGap marks an out-of-bounds opening: bare floor, a door mat in the
// middle and yellow-black hazard tape along the side facing the court.
func (c *canvas) paintGap(g, inner image.Rectangle) {
	towardCourtIsDown := g.Max.Y <= inner.Min.Y
	tape := image.Rect(g.Min.X, g.Min.Y, g.Max.X, g.Min.Y+4)
	if towardCourtIsDown {
		tape = image.Rect(g.Min.X, g.Max.Y-4, g.Max.X, g.Max.Y)
	}
	mat := image.Rect(g.Min.X+g.Dx()/2-20, g.Min.Y+2, g.Min.X+g.Dx()/2+20, g.Max.Y-6)
	if !towardCourtIsDown {
		mat = image.Rect(mat.Min.X, g.Min.Y+6, mat.Max.X, g.Max.Y-2)
	}
	c.paintMat(mat)
	for y := tape.Min.Y; y < tape.Max.Y; y++ {
		for x := tape.Min.X; x < tape.Max.X; x++ {
			col := HazardY
			if ((x+y)/3)%2 == 1 {
				col = HazardK
			}
			if (towardCourtIsDown && y == tape.Min.Y) || (!towardCourtIsDown && y == tape.Max.Y-1) {
				col = HazardK
			}
			c.set(x, y, col)
		}
	}
}

// paintMat draws a ribbed entrance mat with an outline and a lit top edge.
func (c *canvas) paintMat(r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			col := Mat.Mid
			if (y-r.Min.Y)%2 == 0 {
				col = Mat.Dark
			}
			switch {
			case x == r.Min.X || x == r.Max.X-1 || y == r.Min.Y || y == r.Max.Y-1:
				col = Mat.Edge
			case y == r.Min.Y+1:
				col = Mat.Light
			}
			c.set(x, y, col)
		}
	}
}
