package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Cinematic timeline, as fractions of sim.CinematicTicks [spec 6.2].
const (
	PickupAt  = 0.45 // the dog's mouth reaches the victim
	fadeInEnd = 0.12 // screen finishes darkening
	fadeOutAt = 0.88 // screen starts to lighten again
)

// mouthDist is the distance from the dog's anchor to the carried body: half
// the dog's length, so it scales with the art.
const mouthDist = float64(art.DogW) / 2

// Pose is where everything is at one moment of the cinematic. Positions of
// Dog are the feet (bottom-centre, same Y reference as an actor's Pos).
type Pose struct {
	Dim          float64 // 0..1 darkness/caption strength
	Dog          sim.Vec
	DogFacesLeft bool
	Carrying     bool    // dog holds the victim (use Character.Carried)
	Victim       sim.Vec // victim body centre
}

// CinematicProgress converts the ticks left in PhaseCinematic to 0..1.
func CinematicProgress(ticksLeft int) float64 {
	p := 1 - float64(ticksLeft)/float64(sim.CinematicTicks)
	return math.Max(0, math.Min(1, p))
}

// NearestOutfield returns the outfield side closest to from, and the point
// on that outfield's path the victim is dragged to.
func NearestOutfield(from sim.Vec) (sim.Side, sim.Vec) {
	best, bestPt, bestD := sim.SideLeft, sim.Vec{}, math.Inf(1)
	for _, side := range []sim.Side{sim.SideLeft, sim.SideRight} {
		path := sim.Court.Out[side].Path
		pt := path.At(path.Nearest(from))
		if d := pt.Dist(from); d < bestD {
			best, bestPt, bestD = side, pt, d
		}
	}
	return best, bestPt
}

// CinematicPose computes the dog and victim for progress p (0..1). The dog
// enters from the screen edge opposite the target outfield, runs across,
// grabs the victim at PickupAt and keeps going until the victim reaches the
// outfield path.
func CinematicPose(p float64, victim sim.Vec) Pose {
	p = math.Max(0, math.Min(1, p))
	side, target := NearestOutfield(victim)
	dir, startX := -1.0, float64(sim.ScreenW+art.DogW)
	if side == sim.SideRight {
		dir, startX = 1, -art.DogW
	}
	pose := Pose{Dim: dimAt(p), DogFacesLeft: dir < 0, Victim: victim}
	pickupX := victim.X - dir*mouthDist
	if p < PickupAt {
		pose.Dog = sim.Vec{X: lerp(startX, pickupX, p/PickupAt), Y: victim.Y}
		return pose
	}
	t := (p - PickupAt) / (1 - PickupAt)
	endX := target.X - dir*mouthDist
	pose.Carrying = true
	pose.Dog = sim.Vec{X: lerp(pickupX, endX, t), Y: lerp(victim.Y, target.Y, t)}
	pose.Victim = sim.Vec{X: pose.Dog.X + dir*mouthDist, Y: pose.Dog.Y}
	return pose
}

func dimAt(p float64) float64 {
	return math.Max(0, math.Min(1, math.Min(p/fadeInEnd, (1-p)/(1-fadeOutAt))))
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
