package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// CameraPose is where the 3D camera looks: the focus on the ground (map
// px), the pitch (degrees down), the distance (units) and the vertical field
// of view (degrees).
type CameraPose struct{ FX, FY, Pitch, Dist, FovY float64 }

// CamInput is what the camera follows this frame. The Model fills it: in
// 去開會 and the 3-2-1 X and Y are the own 總公司 and the respawn point, so the
// camera itself knows nothing of the map.
type CamInput struct {
	X, Y       float64 // the own 社畜's drawn point, map px (or what to look at, above)
	Warped     bool    // its warp counter changed
	Dead       bool
	Meeting    bool // 去開會: the camera sits on the own 總公司
	Pan        Dir8 // keys while dead
	Recentre   bool // Attack while dead
	Facing     uint8
	EnemyX     float64 // the nearest enemy 社畜 within 400 px …
	EnemyY     float64
	EnemyNear  bool // … if any
	EndX, EndY float64
	Ending     bool // glide to the place the end reason names
}

// camMode is what the camera is doing; a change of mode is a cut or an ease.
type camMode uint8

const (
	camFollow camMode = iota
	camDead
	camMeeting
	camEnding
)

// Camera eases the pose after its input (architecture 6.3): an exponential
// follow of your drawn point plus an eased look-ahead, a short ease or a cut
// on a warp, a hold and then a free pan while dead, a glide in the Ending,
// and the focus always inside the clamp box so the view never leaves the
// map (the skirt fills what lies beyond the box's corners).
type Camera struct {
	init         bool
	mode         camMode
	fx, fy       float64 // the focus, clamped
	lookX, lookY float64 // the eased look-ahead, px

	// A timed move from (ax, ay) to the target: a warp ease or the end glide.
	timed      bool
	ax, ay     float64
	tT, tDur   float64
	deadT      float64 // seconds dead
	panX, panY float64 // where a dead player looks
}

// Step moves the camera on by dt seconds and returns its pose.
func (c *Camera) Step(dt float64, in CamInput) CameraPose {
	dt = min(max(dt, 0), maxFrameDt)
	mode := modeOf(in)
	tx, ty := c.target(dt, mode, in)
	switch {
	case !c.init:
		c.init, c.fx, c.fy = true, tx, ty
	case mode != c.mode || (in.Warped && mode == camFollow):
		c.change(mode, tx, ty)
	}
	c.mode = mode
	c.move(dt, tx, ty)
	return c.Pose()
}

// Pose is the camera's current pose.
func (c *Camera) Pose() CameraPose {
	return CameraPose{FX: c.fx, FY: c.fy, Pitch: CamPitchDeg, Dist: CamDist, FovY: CamFovYDeg}
}

func modeOf(in CamInput) camMode {
	switch {
	case in.Ending:
		return camEnding
	case in.Meeting:
		return camMeeting
	case in.Dead:
		return camDead
	}
	return camFollow
}

// change starts what a new mode or a warp asks for: the end glide, a hold
// where the camera is when you die (no move), else an ease within CamWarpNearPx and
// a cut beyond.
func (c *Camera) change(mode camMode, tx, ty float64) {
	c.timed = false
	switch {
	case mode == camEnding:
		c.startTimed(CamEndGlide)
	case mode == camDead:
		// hold where the camera is; deadTarget has set the pan point
	case math.Hypot(tx-c.fx, ty-c.fy) <= CamWarpNearPx:
		c.startTimed(CamWarpEase)
	default:
		c.fx, c.fy = tx, ty
	}
}

func (c *Camera) startTimed(dur float64) {
	c.timed, c.ax, c.ay, c.tT, c.tDur = true, c.fx, c.fy, 0, dur
}

// move takes the focus toward the target: along the timed move while one
// runs, else by the exponential follow.
func (c *Camera) move(dt, tx, ty float64) {
	if c.timed {
		c.tT += dt
		s := min(c.tT/c.tDur, 1)
		s = s * s * (3 - 2*s)
		c.fx, c.fy = c.ax+(tx-c.ax)*s, c.ay+(ty-c.ay)*s
		if c.tT >= c.tDur {
			c.timed = false
		}
		return
	}
	k := 1 - math.Exp(-dt/CamFollowTau)
	c.fx += (tx - c.fx) * k
	c.fy += (ty - c.fy) * k
}

// target is where the focus should be, clamped. In follow mode it is your
// point, the south bias and the eased look-ahead; dead, the pan point.
func (c *Camera) target(dt float64, mode camMode, in CamInput) (x, y float64) {
	bias := CamSouthBias * world.PxPerUnit
	switch mode {
	case camEnding:
		return clampFocus(in.EndX, in.EndY+bias)
	case camMeeting:
		return clampFocus(in.X, in.Y+bias)
	case camDead:
		return c.deadTarget(dt, in, bias)
	}
	wx, wy := lookAhead(in)
	k := 1 - math.Exp(-dt*LookRate)
	if !c.init {
		k = 1
	}
	c.lookX += (wx - c.lookX) * k
	c.lookY += (wy - c.lookY) * k
	return clampFocus(in.X+c.lookX, in.Y+bias+c.lookY)
}

// deadTarget holds for CamDeadHold, then pans with the keys; Attack
// recentres on your 社畜.
func (c *Camera) deadTarget(dt float64, in CamInput, bias float64) (x, y float64) {
	if c.mode != camDead { // first frame dead: change has not run yet
		c.deadT, c.panX, c.panY = 0, c.fx, c.fy
	}
	c.deadT += dt
	if c.deadT >= CamDeadHold {
		if in.Recentre {
			c.panX, c.panY = in.X, in.Y+bias
		}
		dx, dy := dirVec(in.Pan)
		c.panX += dx * CamPanPxS * dt
		c.panY += dy * CamPanPxS * dt
	}
	c.panX, c.panY = clampFocus(c.panX, c.panY)
	return c.panX, c.panY
}

// lookAhead is the wanted look-ahead offset: 35% of the way to the nearest
// enemy 社畜 within reach, capped per axis; else along the facing.
func lookAhead(in CamInput) (x, y float64) {
	if in.EnemyNear && math.Hypot(in.EnemyX-in.X, in.EnemyY-in.Y) <= LookEnemyPx {
		x = min(max((in.EnemyX-in.X)*LookEnemyShare, -LookCapX), LookCapX)
		y = min(max((in.EnemyY-in.Y)*LookEnemyShare, -LookCapY), LookCapY)
		return x, y
	}
	fx, fy := dirVec(Dir8(in.Facing % 8))
	return fx * LookFaceX, fy * LookFaceY
}

func clampFocus(x, y float64) (float64, float64) {
	return min(max(x, CamMinX), CamMaxX), min(max(y, CamMinY), CamMaxY)
}

// Ground is the ground the pose sees, as map-px corners far-left,
// far-right, near-right, near-left (a trapezoid, wider to the north), for
// an image of the given aspect. The minimap draws it; tests check that the
// documented area is framed.
func (p CameraPose) Ground(aspect float64) [4][2]float64 {
	pitch, half := p.Pitch*math.Pi/180, p.FovY*math.Pi/360
	h, back := p.Dist*math.Sin(pitch), p.Dist*math.Cos(pitch)
	far, near := pitch-half, pitch+half
	north := (h/math.Tan(far) - back) * world.PxPerUnit
	south := (back - h/math.Tan(near)) * world.PxPerUnit
	// The half-width at a row is its depth along the view axis (the slant
	// distance times the cosine of its angle off the axis, half) times the
	// horizontal half-angle's tangent: with the slant distance alone the
	// trapezoid was 1/cos(half), about 4%, too wide.
	wFar := h / math.Sin(far) * math.Cos(half) * math.Tan(half) * aspect * world.PxPerUnit
	wNear := h / math.Sin(near) * math.Cos(half) * math.Tan(half) * aspect * world.PxPerUnit
	return [4][2]float64{
		{p.FX - wFar, p.FY - north}, {p.FX + wFar, p.FY - north},
		{p.FX + wNear, p.FY + south}, {p.FX - wNear, p.FY + south},
	}
}
