package models

import "math"

// The animation clips every unit model may have, by name in the .glb.
const (
	ClipIdle, ClipWalk, ClipAttack, ClipCast, ClipHit, ClipStunned, ClipDie, ClipWin = "idle", "walk", "attack", "cast", "hit", "stunned", "die", "win"
)

// clip is one animation as code: its name, length and whether it loops,
// and the joint rotations at any moment. The root's height is not part of
// it: Build sets it per keyframe so the lowest vertex stands on the ground.
type clip struct {
	name   string
	length float64 // s
	loop   bool
	at     func(t float64) []v3 // rotation per joint, figure joint order
}

// keyTimes is when clip c is keyed: every 1/clipFPS s from 0 to its end.
func (c clip) keyTimes() []float64 {
	n := int(math.Round(c.length*clipFPS)) + 1
	ts := make([]float64, n)
	for k := range ts {
		ts[k] = c.length * float64(k) / float64(n-1)
	}
	return ts
}

// rotAt is the clip's rotations at t; a looping clip's end is exactly its
// start, so it loops without a jump.
func (c clip) rotAt(t float64) []v3 {
	if c.loop && t >= c.length {
		t = 0
	}
	return c.at(t)
}

// figureClips is the clips of the capsule figure (M1: idle and walk; the
// rest arrive with the real models in M2).
func figureClips() []clip {
	return []clip{
		{name: ClipIdle, length: idleLength, loop: true, at: idlePose},
		{name: ClipWalk, length: walkLength, loop: true, at: walkPose},
	}
}

// idlePose breathes: the chest rises a little, the head nods and the arms
// sway out and back, all on one slow cycle so it never looks frozen.
func idlePose(t float64) []v3 {
	b := math.Sin(2 * math.Pi * t / idleLength)
	r := make([]v3, figJoints)
	r[jSpine] = v3{0.025 * b, 0, 0}
	r[jHead] = v3{-0.03 * b, 0.05 * math.Sin(math.Pi*t/idleLength), 0}
	r[jArmL] = v3{0, 0, 0.03 + 0.02*b}
	r[jArmR] = v3{0, 0, -0.03 - 0.02*b}
	return r
}

// walkPose is one stride: legs swing opposite each other, each arm
// opposite its own leg, and the shoulders turn against the hips.
func walkPose(t float64) []v3 {
	p := 2 * math.Pi * t / walkLength
	s := math.Sin(p)
	r := make([]v3, figJoints)
	r[jHips] = v3{0, -spineTwist * s, 0}
	r[jSpine] = v3{0.04, 2 * spineTwist * s, 0}
	r[jHead] = v3{-0.04, -spineTwist * s, 0}
	r[jLegL] = v3{legsWalk * s, 0, 0}
	r[jLegR] = v3{-legsWalk * s, 0, 0}
	r[jArmL] = v3{-armsWalk * s, 0, 0.02}
	r[jArmR] = v3{armsWalk * s, 0, -0.02}
	return r
}
