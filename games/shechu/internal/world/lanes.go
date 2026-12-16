package world

import "math"

// Lane is one of the three lanes as a polyline from the blue base to the
// red one. Minions steer along it.
type Lane struct {
	ID     int
	Street string
	Points []Pt
	Len    float64 // px
}

// lanes is the lane table of map.md section 3: 0 上路, 1 中路, 2 下路.
func lanes() [3]Lane {
	mk := func(id int, street string, xy ...int32) Lane {
		l := Lane{ID: id, Street: street}
		for k := 0; k+1 < len(xy); k += 2 {
			l.Points = append(l.Points, pxPt(xy[k], xy[k+1]))
		}
		for k := 1; k < len(l.Points); k++ {
			l.Len += DistPx(l.Points[k-1], l.Points[k])
		}
		return l
	}
	return [3]Lane{
		mk(0, "責任制路", 176, 1264, 176, 176, 2384, 176),
		mk(1, "爆肝大道", 176, 1264, 464, 976, 1008, 976, 1008, 720, 1552, 720, 1552, 464, 2096, 464, 2384, 176),
		mk(2, "共體時艱路", 176, 1264, 2384, 1264, 2384, 176),
	}
}

// At is the point and unit tangent at distance d (px) from the blue end.
// d is clamped to the lane; the tangent points toward red.
func (l *Lane) At(d float64) (Pt, [2]float64) {
	d = max(0, d)
	for k := 1; k < len(l.Points); k++ {
		ax, ay := l.Points[k-1].PxF()
		bx, by := l.Points[k].PxF()
		n := math.Hypot(bx-ax, by-ay)
		if d <= n || k == len(l.Points)-1 {
			t := min(d, n) / n
			return PX(ax+(bx-ax)*t, ay+(by-ay)*t), [2]float64{(bx - ax) / n, (by - ay) / n}
		}
		d -= n
	}
	return l.Points[0], [2]float64{1, 0}
}

// Project is p's distance along the lane and its signed offset from it
// (right of travel is +), both in px. The nearest segment wins; on a tie
// the earlier one.
func (l *Lane) Project(p Pt) (d, off float64) {
	px, py := p.PxF()
	best, acc := math.Inf(1), 0.0
	for k := 1; k < len(l.Points); k++ {
		ax, ay := l.Points[k-1].PxF()
		bx, by := l.Points[k].PxF()
		sx, sy := bx-ax, by-ay
		n := math.Hypot(sx, sy)
		t := max(0, min(1, ((px-ax)*sx+(py-ay)*sy)/(n*n)))
		qx, qy := ax+t*sx, ay+t*sy
		if dist := math.Hypot(px-qx, py-qy); dist < best {
			best, d = dist, acc+t*n
			// Right of travel on screen (y down) is the tangent turned
			// a quarter clockwise: (-ty, tx).
			off = ((px-qx)*(-sy) + (py-qy)*sx) / n
		}
		acc += n
	}
	return d, off
}

// Offset is the point at distance d along the lane, off px to the right of
// travel (negative is left).
func (l *Lane) Offset(d, off float64) Pt {
	p, t := l.At(d)
	x, y := p.PxF()
	return PX(x-t[1]*off, y+t[0]*off)
}

// Duan is the address 段 of distance d along a lane, numbered from the blue
// end like a real street (map.md section 2): 一段 to the blue 營業所, 二段
// to 宵夜街, 三段 to the red 營業所, 四段 into the red base. Flavour only.
func Duan(lane int, d float64) string {
	b := duanCuts[lane]
	switch {
	case d < b[0]:
		return "一段"
	case d < b[1]:
		return "二段"
	case d < b[2]:
		return "三段"
	}
	return "四段"
}

// duanCuts is where each lane's 段 change, in px along it: the blue
// 營業所, the middle on 宵夜街, the red 營業所 (the d column of map.md's
// building table).
var duanCuts = [3][3]float64{
	{960, 1648, 3296 - 1000},
	{1079, 2959.0 / 2, 2959 - 1079},
	{1000, 1648, 3296 - 960},
}
