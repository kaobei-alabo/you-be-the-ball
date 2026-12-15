package models

import "math"

// The animation clips every unit model may have, by name in the .glb.
const (
	ClipIdle, ClipWalk, ClipAttack, ClipCast, ClipHit, ClipStunned, ClipDie, ClipWin = "idle", "walk", "attack", "cast", "hit", "stunned", "die", "win"
)

// attackStyle is how a 社畜 swings its normal attack.
type attackStyle uint8

const (
	attackChop  attackStyle = iota // overhead and down across the body: a report, a briefcase
	attackJab                      // a quick stab forward: a straw, a magnifying glass
	attackThrow                    // a throw from beside the head: a bug, a receipt, a memo
)

// heroIdle breathes: chest, head and arms on one slow cycle (the spike's
// idle, with the arms closer in so a 社畜 fits its 24 px foot).
func heroIdle(t float64) []v3 {
	q := 2 * math.Pi * t / idleLength
	b := math.Sin(q)
	r := make([]v3, heroJoints)
	r[hHips] = v3{0, 0, 0.012 * b}
	r[hSpine] = v3{0.03 + 0.022*b, 0, -0.012 * b}
	r[hHead] = v3{-0.10 - 0.02*b, 0.06 * math.Sin(q*0.5), 0}
	r[hUpperArmL] = v3{0.03 * b, 0, armOut + 0.015*b}
	r[hLowerArmL] = v3{-0.15 - 0.03*b, 0, 0}
	r[hUpperArmR] = v3{0.03 * b, 0, -armOut - 0.015*b}
	r[hLowerArmR] = v3{-0.15 - 0.03*b, 0, 0}
	r[hUpperLegL] = v3{0, 0, -0.012 * b}
	r[hUpperLegR] = v3{0, 0, -0.012 * b}
	r[hLowerLegL] = v3{0.02, 0, 0}
	r[hLowerLegR] = v3{0.02, 0, 0}
	return r
}

// heroWalk is one stride: legs opposite, each arm opposite its leg, the
// shoulders turning against the hips and the back knee bending as it
// swings through.
func heroWalk(t float64) []v3 { return heroWalkSwing(t, 1, 1) }

// heroWalkSwing is the stride with the arms swinging by swingL and
// swingR of the full swing: an arm holding a prop swings less, so the prop
// stays in the foot.
func heroWalkSwing(t, swingL, swingR float64) []v3 {
	p := 2 * math.Pi * t / walkLength
	s, c := math.Sin(p), math.Cos(p)
	r := make([]v3, heroJoints)
	r[hHips] = v3{0, -0.10 * s, 0}
	r[hSpine] = v3{0.03, 0.12 * s, 0}
	r[hHead] = v3{-0.10, -0.05 * s, 0}
	r[hUpperArmL] = v3{0.22 * s * swingL, 0, armOut}
	r[hLowerArmL] = v3{-0.15 - (0.15+0.15*max(0, -s))*swingL, 0, 0}
	r[hUpperArmR] = v3{-0.22 * s * swingR, 0, -armOut}
	r[hLowerArmR] = v3{-0.15 - (0.15+0.15*max(0, s))*swingR, 0, 0}
	r[hUpperLegL] = v3{-walkLeg * s, 0, 0}
	r[hLowerLegL] = v3{0.08 + 0.55*math.Pow(max(0, c), 1.5), 0, 0}
	r[hUpperLegR] = v3{walkLeg * s, 0, 0}
	r[hLowerLegR] = v3{0.08 + 0.55*math.Pow(max(0, -c), 1.5), 0, 0}
	return r
}

// heroAttackKeys is the gesture of a style, from rest to rest in
// attackLength: wind-up, strike, a short hold, back.
func heroAttackKeys(st attackStyle) func(float64) []v3 {
	rest := map[int]v3{}
	for j, v := range heroIdle(0) {
		rest[j] = v
	}
	var prep, wind, hit map[int]v3 // prep folds the forearm first, so the hand never sweeps out
	legs := map[int]v3{hUpperLegL: {-0.10, 0, 0}, hLowerLegL: {0.12, 0, 0}, hUpperLegR: {0.06, 0, 0}}
	// Every gesture keeps the hand within about 0.3 units of the body's
	// axis: a turn of the spine moves it round the axis for free, but a
	// hand out at arm's length would leave the 24 px foot.
	switch st {
	case attackJab: // fist drawn back to the ribs, then a stab forward and in
		wind = map[int]v3{hSpine: {0, -0.30, 0}, hUpperArmR: {0.35, 0.2, 0}, hLowerArmR: {-1.9, 0, 0}}
		hit = map[int]v3{hSpine: {0.04, 0.30, 0}, hHead: {-0.10, -0.25, 0}, hUpperArmR: {-0.6, 0.8, 0.1}, hLowerArmR: {-0.8, 0, 0}}
	case attackThrow: // the hand up by the ear, then flung forward and across
		prep = map[int]v3{hSpine: {0, -0.15, 0}, hUpperArmR: {0.25, 0.6, 0}, hLowerArmR: {-2.1, 0, 0}}
		wind = map[int]v3{hSpine: {-0.04, -0.35, 0}, hHead: {-0.1, 0.25, 0}, hUpperArmR: {-1.3, 0.6, 0}, hLowerArmR: {-2.2, 0, 0}}
		hit = map[int]v3{hSpine: {0.05, 0.35, 0}, hHead: {-0.10, -0.25, 0}, hUpperArmR: {-0.5, 1.0, 0}, hLowerArmR: {-1.3, 0, 0}}
	default: // the forearm swung across the front like a door: a slap, seen best from above
		wind = map[int]v3{hSpine: {0, -0.35, 0}, hHead: {-0.1, 0.2, 0}, hUpperArmR: {0.15, 0.35, 0}, hLowerArmR: {-2.0, 0, 0}}
		hit = map[int]v3{hSpine: {0.05, 0.40, 0}, hHead: {-0.10, -0.2, 0}, hUpperArmR: {-0.2, 1.1, 0}, hLowerArmR: {-1.35, 0, 0}}
	}
	for j, v := range legs {
		wind[j], hit[j] = v.mul(-0.5), v
	}
	for _, k := range []map[int]v3{prep, wind, hit} {
		for j, v := range rest {
			if _, ok := k[j]; !ok && k != nil {
				k[j] = v
			}
		}
	}
	L := attackLength
	keys := []key{{0, rest}, {0.28 * L, wind}, {0.52 * L, hit}, {0.68 * L, hit}, {L, rest}}
	if prep != nil {
		keys = append([]key{{0, rest}, {0.12 * L, prep}}, keys[1:]...)
	}
	return keyed(heroJoints, keys)
}

// heroDie is the down clip: the knees give, the 社畜 sinks to a kneel,
// sways back with the head dropped and the arms hanging, and stays there. It is short
// and compact, because the whole body must stay inside its foot: lying
// flat would put the head a body's length into whatever is next to it.
func heroDie() func(float64) []v3 {
	sag := map[int]v3{hSpine: {0.05, 0, 0.05}, hHead: {0.2, 0, 0.05}, hUpperArmL: {0.05, 0, 0.12}, hLowerArmL: {-0.2, 0, 0},
		hUpperArmR: {0.05, 0, -0.12}, hLowerArmR: {-0.2, 0, 0}, hUpperLegL: {-0.35, 0, 0.03}, hLowerLegL: {0.75, 0, 0}, hUpperLegR: {-0.30, 0, -0.03}, hLowerLegR: {0.7, 0, 0}}
	down := map[int]v3{hSpine: {-0.12, 0, 0.12}, hHead: {0.45, 0.25, 0.12}, hUpperArmL: {0.12, 0, 0.10}, hLowerArmL: {-0.1, 0, 0},
		hUpperArmR: {0.1, 0, -0.10}, hLowerArmR: {-0.1, 0, 0}, hUpperLegL: {-0.75, 0, 0.05}, hLowerLegL: {1.9, 0, 0}, hUpperLegR: {-0.65, 0, -0.05}, hLowerLegR: {1.8, 0, 0}}
	rest := map[int]v3{}
	for j, v := range heroIdle(0) {
		rest[j] = v
	}
	L := dieLength
	return keyed(heroJoints, []key{{0, rest}, {0.30 * L, sag}, {0.70 * L, down}, {L, down}})
}

// heroCast is an ability's gesture, the same for all 14 so a cast reads
// the same whoever makes it: the free hand comes up to the shoulder, the
// elbow rises with the forearm folded, and the hand goes up over the head
// (straight up, never forward: a hand held out at arm's length would
// leave the 24 px foot, and so would an arm swung up straight) while the
// head leans away from it, so the hand stands clear of the big head; it
// holds, and comes down the same way. It is the right hand unless that one holds
// a prop and the left does not (left): a prop raised over the head would
// have to be shrunk for every clip to fit the foot.
func heroCast(left bool) func(float64) []v3 {
	rest := map[int]v3{}
	for j, v := range heroIdle(0) {
		rest[j] = v
	}
	up, lo, m := hUpperArmR, hLowerArmR, 1.0
	if left {
		up, lo, m = hUpperArmL, hLowerArmL, -1
	}
	pose := func(over map[int]v3) map[int]v3 {
		k := map[int]v3{}
		for j, v := range rest {
			k[j] = v
		}
		for j, v := range over {
			k[j] = v
		}
		return k
	}
	prep := pose(map[int]v3{hSpine: {0, -0.08 * m, 0}, up: {0.1, 0.25 * m, -armOut * m}, lo: {-2.0, 0, 0}})
	lift := pose(map[int]v3{hSpine: {0.02, -0.12 * m, 0}, hHead: {-0.12, 0.08 * m, 0},
		up: {-1.3, 0.15 * m, -0.10 * m}, lo: {-2.4, 0, 0}})
	raise := pose(map[int]v3{hSpine: {0.04, 0.15 * m, 0}, hHead: {-0.16, -0.05 * m, -0.16 * m},
		up: {-2.9, 0, -0.24 * m}, lo: {-0.15, 0, 0},
		hUpperLegL: {-0.06, 0, 0}, hLowerLegL: {0.14, 0, 0}, hUpperLegR: {0.05, 0, 0}})
	L := castLength
	return keyed(heroJoints, []key{{0, rest}, {0.12 * L, prep}, {0.26 * L, lift}, {0.42 * L, raise},
		{0.68 * L, raise}, {0.80 * L, lift}, {0.90 * L, prep}, {L, rest}})
}

// heroClips is the clips of a 社畜 holding its prop with hold (radians
// added per joint): idle and walk carry the hold throughout; the attack
// and the cast fade it to holdAtk at the strike so the striking arm is
// free; down lets go of it.
func heroClips(st attackStyle, hold []v3, holdAtk float64) []clip {
	fadeOver := func(L float64) func(float64) float64 {
		return func(t float64) float64 {
			if t < 0.52*L {
				return 1 + (holdAtk-1)*smooth(0, 0.52*L, t)
			}
			return holdAtk + (1-holdAtk)*smooth(0.68*L, L, t)
		}
	}
	fade := fadeOver(attackLength)
	let := func(t float64) float64 { return 1 - smooth(0, 0.5*dieLength, t) }
	swing := func(j int) float64 { // an arm holding something swings a quarter
		if hold[j] != (v3{}) {
			return 0.25
		}
		return 1
	}
	sl, sr := swing(hLowerArmL), swing(hLowerArmR)
	walk := func(t float64) []v3 { return heroWalkSwing(t, sl, sr) }
	base := heroBase(hold)
	return []clip{
		{name: ClipIdle, length: idleLength, loop: true, at: steadyProps(plus(heroIdle, hold, nil), base)},
		{name: ClipWalk, length: walkLength, loop: true, at: steadyProps(plus(walk, hold, nil), base)},
		{name: ClipAttack, length: attackLength, at: steadyProps(plus(heroAttackKeys(st), hold, fade), base)},
		{name: ClipCast, length: castLength, at: steadyProps(plus(heroCast(sr < 1 && sl == 1), hold, fadeOver(castLength)), base)},
		{name: ClipDie, length: dieLength, at: steadyProps(plus(heroDie(), hold, let), base)},
	}
}

// steadyProps turns each prop joint against its arm's pitch away from
// base, so a held prop keeps pointing the way it is held while the arm
// swings: the hand carries it about, but it does not sweep out like the
// end of a stick.
func steadyProps(f func(float64) []v3, base []v3) func(float64) []v3 {
	return func(t float64) []v3 {
		r := f(t)
		for _, s := range [][3]int{{hUpperArmL, hLowerArmL, hPropL}, {hUpperArmR, hLowerArmR, hPropR}} {
			up, lo := r[s[0]].sub(base[s[0]]), r[s[1]].sub(base[s[1]])
			r[s[2]] = v3{-(up[0] + lo[0]), 0, 0}
		}
		return r
	}
}

// heroBase is the pose a 社畜's props are modelled in and every clip is
// damped towards: the first idle frame with the hold.
func heroBase(hold []v3) []v3 { return plus(heroIdle, hold, nil)(0) }
