package models

import (
	"fmt"
	"math"
)

// rigged is a model before it is written: skeleton, mesh, palette and
// clips, as every builder (社畜, minion, creature, capsule) returns it.
type rigged struct {
	sk    skeleton
	m     *mesh
	pal   *palette
	clips []clip
	// hold is the pose every clip is damped towards when it would leave
	// the foot: the arms holding the prop (nil: the rest pose).
	hold []v3
	// height is the figure's nominal height, for the baked shading.
	height float64
	// props are the hand-held parts of a 社畜 (fitProps).
	props []propPart
}

// bodyOnly is the mesh without its props, for damping the clips to the
// body alone before the props are fitted to the damped clips.
func (r *rigged) bodyOnly() *mesh {
	if len(r.props) == 0 {
		return r.m
	}
	in := make([]bool, len(r.m.v))
	for _, p := range r.props {
		for k := p.from; k < p.to; k++ {
			in[k] = true
		}
	}
	out := &mesh{}
	for k, v := range r.m.v {
		if !in[k] {
			out.v = append(out.v, v)
		}
	}
	return out
}

// fitAll damps each clip so the body fits the foot, then shrinks the
// props to fit the damped clips, then keys every clip on the whole mesh.
// It returns the keys, the extent (its reach and low include the poses
// drawn between keys), each clip's damping and the least share of its
// size a prop kept.
func (r *rigged) fitAll(reach float64) ([]keyedClip, extent, map[string]float64, float64, error) {
	body := r.bodyOnly()
	damp := map[string]float64{}
	clips := make([]clip, len(r.clips))
	for k, c := range r.clips {
		_, _, d, err := fitClip(c, r.hold, r.sk, body, reach)
		if err != nil {
			return nil, extent{}, nil, 0, err
		}
		clips[k], damp[c.name] = c.damped(r.hold, d), d
	}
	kept := 1.0
	if len(r.props) > 0 {
		kept = fitProps(r, clips, reach*(1-fitMargin))
	}
	keyed := make([]keyedClip, len(clips))
	ext := extent{low: math.Inf(1)}
	for k, c := range clips {
		kc, e := groundClip(c, r.sk, r.m)
		b := r.sk.between(kc, r.m)
		keyed[k] = kc
		ext.high, ext.reach = max(ext.high, e.high), max(ext.reach, e.reach, b.reach)
		ext.low = min(ext.low, b.low)
	}
	return keyed, ext, damp, kept, nil
}

// clip is one animation as code: its name, length and whether it loops,
// and the joint rotations at any moment (Euler radians per joint, in
// skeleton order). The root's height is not part of it: the keying sets it
// so the lowest vertex stands on the ground.
type clip struct {
	name   string
	length float64 // s
	loop   bool
	at     func(t float64) []v3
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

// damped is c with every joint's motion away from base scaled by k: the
// same gesture, smaller. k = 1 is c itself.
func (c clip) damped(base []v3, k float64) clip {
	if k >= 1 {
		return c
	}
	at := c.at
	c.at = func(t float64) []v3 {
		r := at(t)
		for j := range r {
			var b v3
			if j < len(base) {
				b = base[j]
			}
			r[j] = b.add(r[j].sub(b).mul(k))
		}
		return r
	}
	return c
}

// keyedClip is a clip sampled at its key times, ready to write.
type keyedClip struct {
	name  string
	loop  bool
	times []float64
	poses []pose
}

// groundClip keys clip c and sets the root's height at every key so the
// lowest vertex stands exactly on the ground: a swinging leg lifts the hips
// rather than sinking a foot, and a falling body comes down to the floor.
// It also reports the clip's extent.
func groundClip(c clip, sk skeleton, m *mesh) (keyedClip, extent) {
	kc := keyedClip{name: c.name, loop: c.loop, times: c.keyTimes()}
	var all extent
	for _, t := range kc.times {
		p := pose{rot: c.rotAt(t)}
		e := sk.extentOf(m, p)
		p.root[1] = -e.low
		kc.poses = append(kc.poses, p)
		all.high, all.reach = max(all.high, e.high-e.low), max(all.reach, e.reach)
	}
	return kc, all
}

// fitClip keys c so that it stays inside reach: as it is if it fits,
// else damped towards base by the largest k (found by halving) that
// fits with fitMargin to spare, because poses between keys are
// interpolated and may reach a little further than the keys. It returns
// the keys, the extent and the k used.
func fitClip(c clip, base []v3, sk skeleton, m *mesh, reach float64) (keyedClip, extent, float64, error) {
	limit := reach * (1 - fitMargin)
	kc, e := groundClip(c, sk, m)
	if e.reach <= limit {
		return kc, e, 1, nil
	}
	if _, e0 := groundClip(c.damped(base, 0), sk, m); e0.reach > limit {
		return kc, e, 0, fmt.Errorf("clip %s: even its base pose reaches %.4f units, the foot allows %.4f", c.name, e0.reach, limit)
	}
	lo, hi := 0.0, 1.0
	for range fitSteps {
		k := (lo + hi) / 2
		if _, ek := groundClip(c.damped(base, k), sk, m); ek.reach <= limit {
			lo = k
		} else {
			hi = k
		}
	}
	kc, e = groundClip(c.damped(base, lo), sk, m)
	return kc, e, lo, nil
}

// clipNames is the names of clips in order.
func clipNames(cs []clip) []string {
	out := make([]string, len(cs))
	for k, c := range cs {
		out[k] = c.name
	}
	return out
}

// key is one pose of a keyed gesture: at time t, these joint rotations.
type key struct {
	t   float64
	rot map[int]v3
}

// keyed is a pose function easing (smoothstep) from key to key, with n
// joints; joints a key does not name are at rest in it. Lifted from the
// spike's anims.
func keyed(n int, keys []key) func(t float64) []v3 {
	return func(t float64) []v3 {
		k := 0
		for k+2 < len(keys) && t > keys[k+1].t {
			k++
		}
		a, b := keys[k], keys[k+1]
		u := smooth(a.t, b.t, t)
		r := make([]v3, n)
		for j := range r {
			r[j] = a.rot[j].mul(1 - u).add(b.rot[j].mul(u))
		}
		return r
	}
}

// plus is the pose function f with offs added to every joint it names,
// scaled by s(t) (nil: 1): how a held prop's arm pose rides on top of a
// walk, and fades while the arm strikes.
func plus(f func(float64) []v3, offs []v3, s func(float64) float64) func(float64) []v3 {
	return func(t float64) []v3 {
		r := f(t)
		k := 1.0
		if s != nil {
			k = s(t)
		}
		for j := range r {
			if j < len(offs) {
				r[j] = r[j].add(offs[j].mul(k))
			}
		}
		return r
	}
}
