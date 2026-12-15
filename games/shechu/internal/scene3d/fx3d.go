package scene3d

import (
	"image/color"
	"math"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The effects of the 3D pass (architecture 3.5, 6.7): shots and the flying
// pieces of abilities (a pan, a pie, a 「查」 seal) in one draw, and every
// flat piece on the ground (rings, puddles, streaks) in another. Tetra3D
// pays about three full-picture passes per separate draw whatever its size,
// so the pieces are pooled models in two dynamic batches rather than a
// draw each. Inside one batch Tetra3D does not depth-test pieces against
// each other: decals are flat and blended, so their order only decides
// which tint is on top where two overlap; flying pieces are small, apart
// and sorted back to front, each a closed solid drawn with its back faces
// culled. Everything is hidden in mask mode. The meshes are view's
// (fxmesh.go), under the effect-mesh rule: a flying piece never comes
// below 0.5 units, a decal never above 0.05.

// shotLook is how one kind of plain shot is drawn.
type shotLook struct {
	size  float32 // units across
	flat  float32 // its height as a share of its size: paper is flat
	spin  float32 // turns a second
	col   color.NRGBA
	teamy bool // the paper's back in the team colour
}

var shotLooks = [3]shotLook{
	view.ShotFromHero:   {size: 0.36, flat: 0.22, spin: 2.2, col: color.NRGBA{0xf4, 0xf2, 0xea, 0xff}, teamy: true},
	view.ShotFromBldg:   {size: 0.5, flat: 0.6, spin: 1.1, col: color.NRGBA{0xff, 0x9a, 0x3c, 0xff}},
	view.ShotFromMinion: {size: 0.26, flat: 0.2, spin: 3, col: color.NRGBA{0xe8, 0xe8, 0xe0, 0xff}, teamy: true},
}

// ShotMinH is the lowest a plain shot is drawn (the rule's flying height);
// a thrown pan or seal is drawn thrownScale times its mesh, its middle at
// thrownMinH or higher.
const (
	ShotMinH    = view.FxFlyMinH
	thrownScale = 1.6
	thrownMinH  = 1.3
)

// A ranged 社畜's attack (a bug, a receipt, a heart …) flies head first
// at attackScale times its mesh, leaned attackTilt toward the camera, its
// middle attackMinH up or higher; flat paper flutters (attackSpin turns a
// second). 觸及率's post grows from postFrom to postTo times its mesh over
// its first postGrowSecs, so a post from far away lands bigger: it hits
// harder from afar.
const (
	attackScale  = 1.3
	attackTilt   = 0.35
	attackMinH   = 0.85
	attackSpin   = 1.5
	postFrom     = 0.9
	postTo       = 1.7
	postGrowSecs = 0.55
)

// shotPool is the renderer's effect pieces: pooled models in two batches,
// made as they are first needed and reused frame after frame.
type shotPool struct {
	air, ground       *tetra3d.Model // the batch owners
	airMat, groundMat *tetra3d.Material
	shots             map[[2]int]*tetra3d.Mesh // plain shots by kind and team
	fx                [view.NMeshes]*tetra3d.Mesh
	airs, grounds     []*tetra3d.Model
}

func newShotPool(root tetra3d.INode) *shotPool {
	am := tetra3d.NewMaterial("fx_air")
	am.Shadeless, am.Fogless, am.UseTexture = true, true, false
	am.BackfaceCulling = true // closed solids and two-sided plates, wound outward
	am.TriangleSortMode = tetra3d.TriangleSortModeBackToFront
	gm := tetra3d.NewMaterial("fx_ground")
	gm.Shadeless, gm.Fogless, gm.UseTexture, gm.BackfaceCulling = true, true, false, false
	gm.TransparencyMode = tetra3d.TransparencyModeTransparent
	gm.TriangleSortMode = tetra3d.TriangleSortModeNone // in index order: what is painted on comes after
	p := &shotPool{airMat: am, groundMat: gm, shots: map[[2]int]*tetra3d.Mesh{}}
	owner := func(name string, m *tetra3d.Mesh) *tetra3d.Model {
		o := tetra3d.NewModel(name, m)
		o.FrustumCulling = false
		o.SetVisible(false, false)
		root.AddChildren(o)
		return o
	}
	p.air = owner("fx_air", p.mesh(int(view.ShotFromBldg), world.TeamNeutral))
	p.ground = owner("fx_ground", p.fxMesh(view.MeshRing))
	return p
}

// place shows the frame's shots and flying pieces, none of its decals
// (placeFrame shows both) and hides the rest of the pool.
func (p *shotPool) place(shots []view.Shot, mask bool) {
	p.placeAll(shots, nil, mask)
}

// placeFrame shows every effect piece of frame f (nil: none).
func (p *shotPool) placeFrame(f *view.Frame, mask bool) {
	if f == nil {
		p.placeAll(nil, nil, mask)
		return
	}
	p.placeAll(f.Shots, f.Zones, mask)
}

// placeAll poses a pooled model for each shot and zone and hides the rest.
func (p *shotPool) placeAll(shots []view.Shot, zones []view.Zone, mask bool) {
	na, ng := 0, 0
	if !mask {
		for i := range shots {
			m := p.take(&p.airs, p.air, na)
			p.putShot(m, &shots[i])
			na++
		}
		for i := range zones {
			z := &zones[i]
			if z.Mesh == view.MeshNone || z.Mesh >= view.NMeshes || view.Meshes()[z.Mesh].Class != view.FxDecal {
				continue
			}
			m := p.take(&p.grounds, p.ground, ng)
			m.SetMesh(p.fxMesh(z.Mesh))
			pose(m, z.Pose)
			c := z.Col
			m.Color = tetra3d.NewColor4(float32(c.R)/255, float32(c.G)/255, float32(c.B)/255,
				float32(c.A)/255*min(max(z.Pose.Alpha, 0), 1))
			ng++
		}
	}
	hide(p.airs[na:])
	hide(p.grounds[ng:])
	p.air.SetVisible(na > 0, false)
	p.ground.SetVisible(ng > 0, false)
}

// take is pooled model i of a batch, made and added to it on first use.
func (p *shotPool) take(pool *[]*tetra3d.Model, owner *tetra3d.Model, i int) *tetra3d.Model {
	if i == len(*pool) {
		m := tetra3d.NewModel("fx", owner.Mesh())
		_ = owner.DynamicBatchAdd(owner.Mesh().MeshParts[0], m)
		*pool = append(*pool, m)
	}
	m := (*pool)[i]
	m.SetVisible(true, false)
	return m
}

func hide(ms []*tetra3d.Model) {
	for _, m := range ms {
		m.SetVisible(false, false)
	}
}

// putShot poses model m as shot s: a plain shot's paper tumbling toward
// its target, a pan or a seal the sim throws (view.ShotMesh) tumbling the
// same way, or an ability's flying piece in its pose. A tumbling piece
// turns every way, so its middle is kept at least thrownMinH up: its
// farthest point (the pan's handle, 0.48 × thrownScale) stays over the
// flying height (TestThrownStaysUp).
func (p *shotPool) putShot(m *tetra3d.Model, s *view.Shot) {
	if s.Mesh != view.MeshNone && s.Mesh < view.NMeshes && view.Meshes()[s.Mesh].Class == view.FxFlyer {
		m.SetMesh(p.fxMesh(s.Mesh))
		pose(m, s.Pose)
		return
	}
	if id := view.ShotMesh(s.Kind, s.Char); id != view.MeshNone { // a pan, a seal, a bug: flying as itself
		m.SetMesh(p.fxMesh(id))
		pose(m, thrownPose(s, id))
		return
	}
	kind := int(min(s.Kind, view.ShotFromMinion))
	m.SetMesh(p.mesh(kind, s.Team))
	x, z := unitXZ(s.X, s.Y)
	m.SetLocalPosition(float32(x), float32(max(s.H, ShotMinH)), float32(z))
	turn := float32(2*math.Pi) * shotLooks[kind].spin * s.T
	head := float32(math.Atan2(s.TY-s.Y, s.TX-s.X))
	m.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, -head).Rotated(0, 0, 1, turn))
	m.SetLocalScale(1, 1, 1)
}

// thrownPose is how shot s flies as mesh id: a ranged attack head first,
// 觸及率's post facing the camera and growing, a pan or seal tumbling.
func thrownPose(s *view.Shot, id view.MeshID) view.FxPose {
	t := float64(s.T)
	yaw := view.YawOf(s.X, s.Y, s.TX, s.TY)
	switch {
	case s.Kind == view.ShotFromHero:
		var spin float32
		if flutters(id) {
			spin = float32(2 * math.Pi * attackSpin * t)
		}
		return view.FxPose{X: s.X, Y: s.Y, H: max(s.H, attackMinH), Yaw: yaw, Tilt: attackTilt, Spin: spin,
			SX: attackScale, SY: attackScale, SZ: attackScale}
	case id == view.MeshPost:
		k := float32(postFrom + (postTo-postFrom)*min(t/postGrowSecs, 1))
		return view.FxPose{X: s.X, Y: s.Y, H: max(s.H, thrownMinH), Tilt: view.FaceCam, SX: k, SY: k, SZ: k}
	}
	return view.FxPose{X: s.X, Y: s.Y, H: max(s.H, thrownMinH), Yaw: yaw,
		Tilt: float32(2 * math.Pi * 1.5 * t), Spin: float32(2 * math.Pi * 2 * t), SX: thrownScale, SY: thrownScale, SZ: thrownScale}
}

// flutters is whether an attack's piece is flat paper that spins as it
// flies (a receipt, a sticky note, a folder) rather than going head first.
func flutters(id view.MeshID) bool {
	return id == view.MeshPaper || id == view.MeshNote || id == view.MeshFolder
}

// pose puts model m in pose q: its rotation from q.Basis (Tetra3D's
// matrices are row-major, a row the image of an axis), then its scale and
// place, so it lands exactly where view's Apply says.
func pose(m *tetra3d.Model, q view.FxPose) {
	b := q.Basis()
	rot := tetra3d.NewMatrix4()
	for i, ax := range b {
		rot[i][0], rot[i][1], rot[i][2] = ax.X, ax.Y, ax.Z
	}
	x, z := unitXZ(q.X, q.Y)
	m.SetLocalPosition(float32(x), float32(q.H), float32(z))
	m.SetLocalRotation(rot)
	m.SetLocalScale(q.SX, q.SY, q.SZ)
	m.Color = tetra3d.NewColor4(1, 1, 1, 1)
}
