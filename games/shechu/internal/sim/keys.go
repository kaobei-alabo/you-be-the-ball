package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Keys is the keys a seat holds, one bit each. The rules find presses as
// edges against the previous tick (architecture 4.3 step 0).
type Keys uint8

const (
	KeyUp Keys = 1 << iota
	KeyDown
	KeyLeft
	KeyRight
	KeyAttack
	KeyAb1
	KeyAb2
	KeyAb3
)

// DirNone is "no direction held".
const DirNone int8 = -1

// dirOfKeys is the direction held, indexed by the arrow bits (up, down,
// left, right): 0..7 from east counter-clockwise as seen on screen (y grows
// south, so 2 is north), or DirNone. Opposite keys cancel. It is the same
// mapping as view.DirOf, so the host walks the way the guest predicts.
var dirOfKeys = func() (t [16]int8) {
	for k := range t {
		dx, dy := 0, 0
		if k&int(KeyRight) != 0 {
			dx++
		}
		if k&int(KeyLeft) != 0 {
			dx--
		}
		if k&int(KeyDown) != 0 {
			dy++
		}
		if k&int(KeyUp) != 0 {
			dy--
		}
		t[k] = dirOf(dx, dy)
	}
	return t
}()

// dirOf is the Dir of a step (dx, dy) with each part in -1..1.
func dirOf(dx, dy int) int8 {
	switch {
	case dx == 0 && dy == 0:
		return DirNone
	case dy == 0:
		return int8(2 - 2*dx) // east 0, west 4
	case dx == 0:
		return int8(4 + 2*dy) // north 2, south 6
	case dy < 0:
		return int8(2 - dx) // north-east 1, north-west 3
	default:
		return int8(6 + dx) // south-west 5, south-east 7
	}
}

// Dir is the direction k holds, or DirNone.
func (k Keys) Dir() int8 { return dirOfKeys[k&(KeyUp|KeyDown|KeyLeft|KeyRight)] }

// unit8 is the unit vector of each Dir, written out so that a direction and
// its opposite are exact negatives (the map's half-turn symmetry), with y
// growing south.
var unit8 = [8][2]float64{
	{1, 0}, {math.Sqrt2 / 2, -math.Sqrt2 / 2}, {0, -1}, {-math.Sqrt2 / 2, -math.Sqrt2 / 2},
	{-1, 0}, {-math.Sqrt2 / 2, math.Sqrt2 / 2}, {0, 1}, {math.Sqrt2 / 2, math.Sqrt2 / 2},
}

// WalkStep is one tick of walking in direction d (0..7, or DirNone for no
// step) at speed px/s, in 1/16 px: the unit vector × speed × Sub / TPS,
// each axis rounded with math.Round. The guest's predictor makes the same
// step (view's walkStep), so prediction and host agree exactly; a test
// checks the two formulas give the same steps for every whole speed.
func WalkStep(d int8, speed float64) world.Pt {
	if d < 0 || d > 7 {
		return world.Pt{}
	}
	k := speed * world.Sub / TPS
	u := unit8[d]
	return world.Pt{X: int32(math.Round(u[0] * k)), Y: int32(math.Round(u[1] * k))}
}

// dirToward is the one of the 8 directions nearest to the way from p to q
// (as seen on screen: y grows south).
func dirToward(p, q world.Pt) int8 {
	a := math.Atan2(-float64(q.Y-p.Y), float64(q.X-p.X))
	return int8((int(math.Round(a/(math.Pi/4))) + 8) % 8)
}
