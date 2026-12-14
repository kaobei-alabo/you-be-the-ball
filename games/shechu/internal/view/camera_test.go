package view

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

const camDt = 1.0 / 60

// settle steps the camera for secs seconds with in and returns the pose.
func settle(c *Camera, in CamInput, secs float64) CameraPose {
	var p CameraPose
	for range int(math.Round(secs / camDt)) {
		p = c.Step(camDt, in)
	}
	return p
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// TestCameraFrames: the pose's ground is the documented area: 24 units
// across at the focus, 8.0 units north of it and 5.35 south, and with the
// 1-unit bias 224 px north and 203 px south of you.
func TestCameraFrames(t *testing.T) {
	var c Camera
	p := c.Step(camDt, CamInput{X: 1280, Y: 720})
	if p.Pitch != CamPitchDeg || p.Dist != CamDist || p.FovY != CamFovYDeg {
		t.Errorf("pose %+v", p)
	}
	p = settle(&c, CamInput{X: 1280, Y: 720, Facing: 0}, 3)
	p.FX = 1280 // the facing look-ahead aside
	g := p.Ground(CamAspect)
	north, south := p.FY-g[0][1], g[2][1]-p.FY
	if !near(north, 8.0*world.PxPerUnit, 2) || !near(south, 5.35*world.PxPerUnit, 2) {
		t.Errorf("ground %.1f px north and %.1f south of the focus, want 256 and 171", north, south)
	}
	if youN, youS := 720-g[0][1], g[2][1]-720; !near(youN, 224, 2) || !near(youS, 203, 2) {
		t.Errorf("you see %.1f px north and %.1f south, want 224 and 203", youN, youS)
	}
	// Width at the focus: halfway in slant terms is the focus row itself.
	vert := 2 * CamDist * math.Tan(CamFovYDeg*math.Pi/360)
	if w := vert * CamAspect; !near(w, 24.0, 0.05) {
		t.Errorf("%.2f units across at the focus, want 24", w)
	}
}

// TestCameraClamps: at every edge and corner of the map the focus stays in
// the clamp box, and the ground in view stays on the map north, south and
// (at the focus row) east and west.
func TestCameraClamps(t *testing.T) {
	edges := [][2]float64{{0, 0}, {2560, 0}, {2560, 1440}, {0, 1440}, {120, 720}, {2440, 720}, {1280, 110}, {1280, 1330}}
	for _, e := range edges {
		var c Camera
		for f := uint8(0); f < 8; f++ {
			p := settle(&c, CamInput{X: e[0], Y: e[1], Facing: f}, 1)
			if p.FX < CamMinX || p.FX > CamMaxX || p.FY < CamMinY || p.FY > CamMaxY {
				t.Fatalf("at %v facing %d the focus (%.1f,%.1f) left the clamp box", e, f, p.FX, p.FY)
			}
			g := p.Ground(CamAspect)
			half := 12.0 * world.PxPerUnit
			if g[0][1] < -1 || g[2][1] > world.WorldH+1 || p.FX-half < -1 || p.FX+half > world.WorldW+1 {
				t.Errorf("at %v facing %d the view shows (%.0f..%.0f, %.0f..%.0f) off the map",
					e, f, p.FX-half, p.FX+half, g[0][1], g[2][1])
			}
		}
	}
}

// TestCameraFollows: an exponential follow with τ = CamFollowTau, plus
// the look-ahead toward a near enemy, capped.
func TestCameraFollows(t *testing.T) {
	var c Camera
	settle(&c, CamInput{X: 1000, Y: 700, Facing: 0}, 2)
	in := CamInput{X: 1100, Y: 700, Facing: 0}
	p := settle(&c, in, CamFollowTau)
	want := 1048 + 100*(1-math.Exp(-1)) // the focus already led by the facing look-ahead
	if !near(p.FX, want, 3) {
		t.Errorf("after τ the focus is at x %.1f, want about %.1f", p.FX, want)
	}
	tests := []struct {
		name         string
		ex, ey       float64
		wantX, wantY float64
	}{
		{"enemy east", 1400, 700, 1100 + 0.35*300, 700 + 32},
		{"enemy far south-east: capped", 1300, 1000, 1100 + 0.35*200, 700 + 32 + 96},
		{"enemy beyond 400 px: facing", 1600, 700, 1100 + 48, 700 + 32},
	}
	for _, tc := range tests {
		in := in
		in.EnemyNear, in.EnemyX, in.EnemyY = true, tc.ex, tc.ey
		p := settle(&c, in, 3)
		if !near(p.FX, tc.wantX, 1) || !near(p.FY, tc.wantY, 1) {
			t.Errorf("%s: focus (%.1f,%.1f), want (%.1f,%.1f)", tc.name, p.FX, p.FY, tc.wantX, tc.wantY)
		}
	}
}

// TestCameraWarps: a warp within CamWarpNearPx eases over CamWarpEase; a
// farther one cuts.
func TestCameraWarps(t *testing.T) {
	var c Camera
	settle(&c, CamInput{X: 1000, Y: 700, Facing: 6}, 2)
	p := c.Step(camDt, CamInput{X: 1200, Y: 700, Facing: 6, Warped: true})
	if p.FX > 1010 {
		t.Errorf("a near warp cut to x %.1f", p.FX)
	}
	p = settle(&c, CamInput{X: 1200, Y: 700, Facing: 6}, CamWarpEase)
	if !near(p.FX, 1200, 0.5) {
		t.Errorf("after the warp ease the focus is at x %.1f, want 1200", p.FX)
	}
	p = c.Step(camDt, CamInput{X: 2000, Y: 700, Facing: 6, Warped: true})
	if p.FX != 2000 {
		t.Errorf("a far warp eased to x %.1f instead of cutting", p.FX)
	}
}

// TestCameraDeadMeetingEnding: dead it holds, then pans with the keys and
// recentres on Attack; at a meeting it sits where it is told; the Ending
// glides there in CamEndGlide.
func TestCameraDeadMeetingEnding(t *testing.T) {
	var c Camera
	settle(&c, CamInput{X: 1000, Y: 700, Facing: 6}, 2)
	held := c.Pose()
	p := settle(&c, CamInput{X: 1000, Y: 700, Dead: true, Pan: 0}, CamDeadHold-0.05)
	if !near(p.FX, held.FX, 0.01) || !near(p.FY, held.FY, 0.01) {
		t.Errorf("dead: moved from (%.1f,%.1f) to (%.1f,%.1f) during the hold", held.FX, held.FY, p.FX, p.FY)
	}
	p = settle(&c, CamInput{X: 1000, Y: 700, Dead: true, Pan: 0}, 1.05)
	if !near(p.FX, held.FX+CamPanPxS, 0.15*CamPanPxS) {
		t.Errorf("dead: panned to x %.1f after a second, want about %.1f", p.FX, held.FX+CamPanPxS)
	}
	p = settle(&c, CamInput{X: 1000, Y: 700, Dead: true, Pan: DirNone, Recentre: true}, 1)
	if !near(p.FX, 1000, 1) || !near(p.FY, 732, 1) {
		t.Errorf("dead: Attack recentred to (%.1f,%.1f), want (1000,732)", p.FX, p.FY)
	}
	p = c.Step(camDt, CamInput{X: 300, Y: 1200, Meeting: true})
	if p.FX != 384 || p.FY != 1232 {
		t.Errorf("meeting: focus (%.1f,%.1f), want the cut to (384,1232)", p.FX, p.FY)
	}
	end := CamInput{Ending: true, EndX: 2200, EndY: 300}
	p = c.Step(camDt, end)
	if p.FX > 400 {
		t.Errorf("ending: cut to x %.1f instead of gliding", p.FX)
	}
	p = settle(&c, end, CamEndGlide)
	if !near(p.FX, CamMaxX, 0.5) || !near(p.FY, 332, 0.5) {
		t.Errorf("ending: after the glide (%.1f,%.1f), want (%d,332)", p.FX, p.FY, CamMaxX)
	}
}
