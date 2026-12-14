package models

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The capsule figure's joints, in skeleton order (parents first).
const (
	jHips = iota
	jSpine
	jHead
	jArmL
	jArmR
	jLegL
	jLegR
	figJoints
)

// detail is how round the figure's parts are: segments around each part
// and latitude bands in each rounded end.
type detail struct{ limb, limbLats, body, bodyLats, head, headLats int }

// detailOf picks the detail for a spec.
func detailOf(s Spec) detail {
	switch {
	case s.Kind != world.KindHero:
		return detailSmall
	case s.LOD == LODClose:
		return detailClose
	}
	return detailPlay
}

// size is a figure's scale: h its height and r the horizontal reach its
// foot allows, both in units.
type size struct{ h, r float64 }

// sizeOf is the figure size of kind k: its height from the heights table
// and its reach from world.FootOf, half the foot's short side less
// footMargin (architecture 3.7, layer 4).
func sizeOf(k world.BodyKind) size {
	f := world.FootOf(k)
	half := float64(min(f.HW, f.HH)) / world.Sub
	return size{h: heights[k], r: (half - footMargin) / world.PxPerUnit}
}

// figureSkeleton is the 7 joints of the capsule figure at size z.
func figureSkeleton(z size) skeleton {
	y := func(f float64) float64 { return f * z.h }
	return skeleton{
		jHips:  {"hips", -1, v3{0, y(hipY), 0}},
		jSpine: {"spine", jHips, v3{0, y(spineY), 0}},
		jHead:  {"head", jSpine, v3{0, y(neckY), 0}},
		jArmL:  {"arm_L", jSpine, v3{armX * z.r, y(shoulderY), 0}},
		jArmR:  {"arm_R", jSpine, v3{-armX * z.r, y(shoulderY), 0}},
		jLegL:  {"leg_L", jHips, v3{legX * z.r, y(hipY), 0}},
		jLegR:  {"leg_R", jHips, v3{-legX * z.r, y(hipY), 0}},
	}
}

// figureMesh is the capsule figure: two legs, a torso, two arms and a
// head, each a closed round part, all in one mesh.
func figureMesh(z size, d detail, c colours) *mesh {
	m := &mesh{}
	flat := func(col rgb) func(v3, float64) rgb { return func(v3, float64) rgb { return col } }
	for _, side := range []struct {
		leg, arm int
		x        float64
	}{{jLegL, jArmL, 1}, {jLegR, jArmR, -1}} {
		addLeg(m, z, d, side.leg, side.x, flat(c.trousers))
		addArm(m, z, d, side.arm, side.x, c)
	}
	addTorso(m, z, d, c)
	addHead(m, z, d, c)
	m.smoothNormals()
	return m
}

// addLeg is a capsule from the ground into the bottom of the torso. Its
// top bends with the hips so the join does not open when the leg swings.
func addLeg(m *mesh, z size, d detail, j int, side float64, col func(v3, float64) rgb) {
	top := (hipY + 0.03) * z.h
	bendFrom := (hipY - 0.06) * z.h
	r := legR * z.r
	wAt := func(y float64) weights {
		if y <= bendFrom {
			return one(j)
		}
		return blend(j, jHips, 0.5*(y-bendFrom)/(top-bendFrom))
	}
	m.lathe(side*legX*z.r, 0, capsule(0, top, r, r, d.limbLats, wAt), d.limb, col)
}

// addArm is a capsule hanging from the shoulder, the hand end in skin.
func addArm(m *mesh, z size, d detail, j int, side float64, c colours) {
	r := armR * z.r
	y0, y1 := handY*z.h, shoulderY*z.h+r
	hand := y0 + 0.25*(y1-y0)
	col := func(_ v3, y float64) rgb {
		if y < hand {
			return c.skin
		}
		return c.shirt
	}
	m.lathe(side*armX*z.r, 0, capsule(y0, y1, r, r, d.limbLats, func(float64) weights { return one(j) }), d.limb, col)
}

// addTorso is an oval capsule, trousers below the belt and shirt above,
// bending from the hips into the spine.
func addTorso(m *mesh, z size, d detail, c colours) {
	y0, y1 := torsoBot*z.h, torsoTop*z.h
	lo, hi := hipY*z.h, spineY*z.h
	belt := (hipY + 0.02) * z.h
	wAt := func(y float64) weights { return blend(jHips, jSpine, (y-lo)/(hi-lo)) }
	col := func(_ v3, y float64) rgb {
		if y < belt {
			return c.trousers
		}
		return c.shirt
	}
	m.lathe(0, 0, capsule(y0, y1, torsoRX*z.r, torsoRZ*z.r, d.bodyLats, wAt), d.body, col)
}

// addHead is an ellipsoid with hair on top and at the back and a dark eye
// band in front, so the camera can tell which way a unit faces.
func addHead(m *mesh, z size, d detail, c colours) {
	rxz := headRXZ * z.r
	col := func(dir v3, _ float64) rgb {
		switch {
		case dir[1] > hairFrom, dir[2] < -0.45 && dir[1] > -0.35:
			return c.hair
		case dir[2] > faceBand && dir[1] > -0.05 && dir[1] < 0.3:
			return c.face
		}
		return c.skin
	}
	m.lathe(0, 0, ellipsoid(headCY*z.h, rxz, headRY*z.h, rxz, d.headLats, one(jHead)), d.head, col)
}
