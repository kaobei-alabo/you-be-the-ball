package scene3d

import (
	"math"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// eye is where the camera is and which way it looks, kept beside the Tetra3D
// camera so Project can tell what is behind it.
type eye struct {
	pos, fwd [3]float64
	near     float64
}

// poseCamera puts cam where the view's pose says (architecture 6.3): the
// focus on the ground, the camera Dist units back along the pitch, south of
// the focus, looking north and down.
func poseCamera(cam *tetra3d.Camera, p view.CameraPose) eye {
	fx, fz := unitXZ(p.FX, p.FY)
	pitch := p.Pitch * math.Pi / 180
	up, back := p.Dist*math.Sin(pitch), p.Dist*math.Cos(pitch)
	cam.SetPerspective(true)
	cam.SetFieldOfView(float32(p.FovY))
	cam.SetNear(float32(view.CamNear))
	cam.SetFar(float32(view.CamFar))
	cam.SetLocalPosition(float32(fx), float32(up), float32(fz+back))
	cam.SetLocalRotation(tetra3d.NewMatrix4Rotate(1, 0, 0, float32(-pitch)))
	return eye{pos: [3]float64{fx, up, fz + back}, fwd: [3]float64{0, -math.Sin(pitch), -math.Cos(pitch)}, near: view.CamNear}
}

// topDownCamera is the picture test's camera: orthographic, straight down
// over map point (x, y) px, MaskTileUnits across.
func topDownCamera(cam *tetra3d.Camera, x, y float64) eye {
	cx, cz := unitXZ(x, y)
	cam.SetPerspective(false)
	cam.SetOrthoScale(MaskTileUnits)
	cam.SetNear(0.5)
	cam.SetFar(maskCamHeight + 5)
	cam.SetLocalPosition(float32(cx), maskCamHeight, float32(cz))
	cam.SetLocalRotation(tetra3d.NewMatrix4Rotate(1, 0, 0, -math.Pi/2))
	return eye{pos: [3]float64{cx, maskCamHeight, cz}, fwd: [3]float64{0, -1, 0}, near: 0.5}
}

// project is map point (x, y) px at h units on cam's picture, in pixels.
func project(cam *tetra3d.Camera, e eye, x, y, h float64) (float64, float64, bool) {
	ux, uz := unitXZ(x, y)
	d := (ux-e.pos[0])*e.fwd[0] + (h-e.pos[1])*e.fwd[1] + (uz-e.pos[2])*e.fwd[2]
	if d <= e.near {
		return 0, 0, false
	}
	v := cam.WorldToScreenPixels(tetra3d.NewVector3(float32(ux), float32(h), float32(uz)))
	w, hh := cam.Size()
	ok := v.X > -64 && v.Y > -64 && v.X < float32(w+64) && v.Y < float32(hh+64)
	return float64(v.X), float64(v.Y), ok
}

// mapCentre is the middle of the map, where the camera looks before the
// first frame.
var mapCentre = view.CameraPose{FX: world.WorldW / 2, FY: world.WorldH / 2,
	Pitch: view.CamPitchDeg, Dist: view.CamDist, FovY: view.CamFovYDeg}
