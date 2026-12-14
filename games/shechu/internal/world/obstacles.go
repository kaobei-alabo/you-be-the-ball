package world

// Obstacle is something solid that stands on open ground: a circle (C, R)
// or a box. The mechanism exists so one can be switched on later (owner
// question 2); version 1 has none.
type Obstacle struct {
	Name   string
	Circle bool
	C      Pt
	R      int32
	Box    Box
}

// obstacles is the obstacle list: empty in version 1.
func obstacles() []Obstacle { return nil }

// holds is whether p is inside the obstacle.
func (o *Obstacle) holds(p Pt) bool {
	if !o.Circle {
		return o.Box.Contains(p)
	}
	dx, dy := int64(p.X-o.C.X), int64(p.Y-o.C.Y)
	return dx*dx+dy*dy < int64(o.R)*int64(o.R)
}

// bounds is the smallest box holding the obstacle.
func (o *Obstacle) bounds() Box {
	if !o.Circle {
		return o.Box
	}
	return Box{o.C.X - o.R, o.C.Y - o.R, o.C.X + o.R, o.C.Y + o.R}
}
