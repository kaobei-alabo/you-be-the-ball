package phys

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// Push is the soft-separation nudge for a body with foot f at p away from
// a body with foot g at q (architecture 4.4): half the overlap of the two
// feet along the axis where they overlap least, away from q, at most
// 0.5 px (sepMax, under any walking step). Units never block each other;
// they only drift apart, and because the
// caller adds the push to the body's walk before Slide, a push can never
// carry a body into a wall.
//
// Feet that do not overlap give no push. Two bodies on exactly the same
// spot give none either: any fixed way to split them would break the map's
// mirror symmetry, and the next step of either one parts them. The push is
// exact under the half-turn: Push of the twins is minus the push.
func Push(f world.Foot, p world.Pt, g world.Foot, q world.Pt) world.Pt {
	dx, dy := p.X-q.X, p.Y-q.Y
	ox := f.HW + g.HW - abs32(dx)
	oy := f.HH + g.HH - abs32(dy)
	if ox <= 0 || oy <= 0 {
		return world.Pt{}
	}
	// Push along the axis of the smaller overlap; if the centres do not
	// differ along it, along the other one.
	alongX := ox <= oy
	if (alongX && dx == 0) || (!alongX && dy == 0) {
		alongX = !alongX
	}
	if alongX && dx != 0 {
		return world.Pt{X: sign32(dx) * min(int32(float64(ox)*sepShare), sepMax)}
	}
	if !alongX && dy != 0 {
		return world.Pt{Y: sign32(dy) * min(int32(float64(oy)*sepShare), sepMax)}
	}
	return world.Pt{}
}

// ClampPush limits a summed push to at most 0.5 px on each axis, the most
// separation may move a body in one tick.
func ClampPush(d world.Pt) world.Pt {
	return world.Pt{X: max(-sepMax, min(d.X, sepMax)), Y: max(-sepMax, min(d.Y, sepMax))}
}

func sign32(v int32) int32 {
	if v < 0 {
		return -1
	}
	return 1
}
