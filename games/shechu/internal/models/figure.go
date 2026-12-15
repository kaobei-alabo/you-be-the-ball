package models

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The capsule figure of M1: legs, a torso, arms and a head in the team's
// colour. Since M2 only the decoy (秘書's cardboard chairman, M4) still
// uses it; it keeps the writer and tests honest for a kind with no art yet.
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

// The figure's proportions: vertical numbers are fractions of its height,
// horizontal ones fractions of the reach its foot allows.
const (
	figHip, figSpine, figShoulder, figNeck = 0.49, 0.60, 0.75, 0.80
	figLegX, figLegR, figArmX, figArmR     = 0.24, 0.19, 0.62, 0.14
	figTorsoRX, figTorsoRZ, figHeadR       = 0.47, 0.35, 0.42
)

// buildFigure is the capsule figure of kind k, with idle and walk.
func buildFigure(k world.BodyKind) *rigged {
	h, r := heights[k], reachOf(k)
	y := func(f float64) float64 { return f * h }
	sk := skeleton{
		jHips:  {"hips", -1, v3{0, y(figHip), 0}},
		jSpine: {"spine", jHips, v3{0, y(figSpine), 0}},
		jHead:  {"head", jSpine, v3{0, y(figNeck), 0}},
		jArmL:  {"arm_L", jSpine, v3{figArmX * r, y(figShoulder), 0}},
		jArmR:  {"arm_R", jSpine, v3{-figArmX * r, y(figShoulder), 0}},
		jLegL:  {"leg_L", jHips, v3{figLegX * r, y(figHip), 0}},
		jLegR:  {"leg_R", jHips, v3{-figLegX * r, y(figHip), 0}},
	}
	p := newPalette()
	m := &mesh{}
	trousers, skin, hair := p.h(0x30364a), p.h(0xf2c6a2), p.h(0x2a1e18)
	for _, s := range []struct {
		leg, arm int
		x        float64
	}{{jLegL, jArmL, 1}, {jLegR, jArmR, -1}} {
		m.tube([]ring{{c: v3{s.x * figLegX * r, 0.02, 0}, rx: figLegR * r, rz: figLegR * r, w: one(s.leg)},
			{c: v3{s.x * figLegX * r, y(figHip + 0.03), 0}, rx: figLegR * r, rz: figLegR * r, w: blend(s.leg, jHips, 0.5)}},
			even(5), 0.02, -1, false, solid(trousers))
		m.tube([]ring{{c: v3{s.x * figArmX * r, y(0.47), 0}, rx: figArmR * r, rz: figArmR * r, w: one(s.arm)},
			{c: v3{s.x * figArmX * r, y(figShoulder), 0}, rx: figArmR * r, rz: figArmR * r, w: one(s.arm)}},
			even(5), 0.02, 0.02, false, solid(slotTeam))
	}
	m.tube([]ring{{c: v3{0, y(0.44), 0}, rx: figTorsoRX * r, rz: figTorsoRZ * r, w: one(jHips)},
		{c: v3{0, y(figSpine), 0}, rx: figTorsoRX * r, rz: figTorsoRZ * r, w: blend(jHips, jSpine, 0.5)},
		{c: v3{0, y(figNeck), 0}, rx: figTorsoRX * r * 0.9, rz: figTorsoRZ * r * 0.9, w: one(jSpine)}},
		even(8), 0, 0.03, false, solid(slotTeam))
	hc := v3{0, y(0.895), 0}
	m.sphere(hc, v3{figHeadR * r, 0.105 * h, figHeadR * r}, even(8), polarRows(5), one(jHead), nil, func(c v3) slot {
		if c[1] > hc[1]+0.03 {
			return hair
		}
		return skin
	})
	idle := func(t float64) []v3 {
		b := math.Sin(2 * math.Pi * t / idleLength)
		rot := make([]v3, figJoints)
		rot[jSpine] = v3{0.025 * b, 0, 0}
		return rot
	}
	walk := func(t float64) []v3 {
		s := math.Sin(2 * math.Pi * t / walkLength)
		rot := make([]v3, figJoints)
		rot[jLegL], rot[jLegR] = v3{0.26 * s, 0, 0}, v3{-0.26 * s, 0, 0}
		rot[jArmL], rot[jArmR] = v3{-0.26 * s, 0, 0}, v3{0.26 * s, 0, 0}
		return rot
	}
	return &rigged{sk: sk, m: m, pal: p, height: h, clips: []clip{
		{name: ClipIdle, length: idleLength, loop: true, at: idle},
		{name: ClipWalk, length: walkLength, loop: true, at: walk},
	}}
}
