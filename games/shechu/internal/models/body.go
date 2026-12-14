package models

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// LOD is how detailed a model is.
type LOD uint8

const (
	LODPlay  LOD = iota // in the match
	LODClose            // the studio: pick, line-up, MVP close-ups
)

// Spec names one model to build. Char matters only for KindHero; Team
// recolours only the shirt and suit.
type Spec struct {
	Kind world.BodyKind
	Char kit.CharID
	LOD  LOD
	Team world.Team
}

// Model is a built model: the .glb bytes and what the tests and the
// renderer need to know without parsing them.
//
// The model stands on the origin, Y up, facing +Z (its left is +X), in
// units (32 px a unit), so the renderer only places and turns it.
type Model struct {
	GLB    []byte
	Tris   int
	Clips  []string
	Height float32 // units
	Radius float32 // units, the widest horizontal reach in any pose
}

// Name is the spec as a short stable ASCII name, used for the model's
// nodes in the .glb and for file names in exports.
func (s Spec) Name() string {
	team := [...]string{"blue", "red", "neutral"}[min(int(s.Team), 2)]
	lod := [...]string{"play", "close"}[min(int(s.LOD), 1)]
	kind := [...]string{"hero", "dispatch", "temp", "decoy", "copier", "mug", "board", "note", "clock"}
	k := fmt.Sprintf("kind%d", s.Kind)
	if int(s.Kind) < len(kind) {
		k = kind[s.Kind]
	}
	if s.Kind == world.KindHero {
		k = fmt.Sprintf("hero%02d", s.Char)
	}
	return k + "_" + team + "_" + lod
}

// Build makes the model s names. It is deterministic: the same spec gives
// the same bytes on every run and machine. It fails rather than return a
// model that would poke out of its foot in some pose, or that is over its
// triangle budget.
func Build(s Spec) (Model, error) {
	if err := s.valid(); err != nil {
		return Model{}, err
	}
	z := sizeOf(s.Kind)
	sk := figureSkeleton(z)
	m := figureMesh(z, detailOf(s), paletteOf(s.Kind, s.Team))
	clips := figureClips()
	keyed := make([]keyedClip, len(clips))
	var ext extent
	for k, c := range clips {
		var e extent
		keyed[k], e = groundClip(c, sk, m)
		ext.high, ext.reach = max(ext.high, e.high), max(ext.reach, e.reach)
	}
	if ext.reach > z.r+1e-9 {
		return Model{}, fmt.Errorf("models: %s reaches %.4f units, its foot allows %.4f", s.Name(), ext.reach, z.r)
	}
	if lim := s.maxTris(); m.tris() > lim {
		return Model{}, fmt.Errorf("models: %s has %d triangles, over its %d", s.Name(), m.tris(), lim)
	}
	glb, err := writeGLB(s.Name(), m, sk, keyed)
	if err != nil {
		return Model{}, err
	}
	names := make([]string, len(clips))
	for k, c := range clips {
		names[k] = c.name
	}
	return Model{GLB: glb, Tris: m.tris(), Clips: names, Height: float32(ext.high), Radius: float32(ext.reach)}, nil
}

// valid refuses a spec no model exists for.
func (s Spec) valid() error {
	if _, ok := heights[s.Kind]; !ok {
		return fmt.Errorf("models: unknown body kind %d", s.Kind)
	}
	if s.LOD > LODClose || s.Team > world.TeamNeutral {
		return fmt.Errorf("models: bad spec %+v", s)
	}
	if s.Kind == world.KindHero && s.Char >= kit.NChars {
		return fmt.Errorf("models: unknown 社畜 %d", s.Char)
	}
	return nil
}

// maxTris is the spec's triangle budget.
func (s Spec) maxTris() int {
	if s.Kind == world.KindHero && s.LOD == LODClose {
		return MaxCloseTris
	}
	return MaxTris[s.Kind]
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
// rather than sinking a foot. It also reports the clip's extent.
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
