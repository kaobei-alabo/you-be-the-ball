package models

import (
	"errors"
	"fmt"
	"sync"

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
// recolours only the team slots (a minion's suit and cap, a 社畜's company
// lanyard and badge).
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

var errTooManyVerts = errors.New("models: too many vertices for 16-bit indices")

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
// the same bytes on every run and machine. A clip that would carry the
// model out of its foot is damped until it fits; Build fails rather than
// return a model that still leaves its foot or is over its triangle budget.
func Build(s Spec) (Model, error) {
	m, _, err := buildModel(s)
	return m, err
}

// built is what build learned on the way, for the tests: how much each
// clip had to be damped to fit the foot (1 = not at all).
type builtInfo struct {
	damp     map[string]float64
	propKept float64
}

func buildModel(s Spec) (Model, builtInfo, error) {
	if err := s.valid(); err != nil {
		return Model{}, builtInfo{}, err
	}
	f, err := fittedFor(s)
	if err != nil {
		return Model{}, builtInfo{}, err
	}
	r := f.r
	glb, err := writeGLB(s.Name(), r.m, r.pal.forTeam(s.Team), r.height, r.sk, f.keyed)
	if err != nil {
		return Model{}, f.info, err
	}
	return Model{GLB: glb, Tris: r.m.tris(), Clips: clipNames(r.clips), Height: float32(f.ext.high), Radius: float32(f.ext.reach)}, f.info, nil
}

// fitted is a model's geometry fitted to its foot and keyed: everything
// but the team's colours.
type fitted struct {
	r     *rigged
	keyed []keyedClip
	ext   extent
	info  builtInfo
}

// The last fitted geometry, so the red build right after the blue one
// (Needed's order) only recolours: fitting is most of the work. One entry,
// so it holds a model's worth of memory, not the cast's.
var (
	lastMu   sync.Mutex
	lastSpec Spec
	lastFit  *fitted
)

// fittedFor is the fitted geometry of s, reused from the last call when
// only the team differs. The result is read-only.
func fittedFor(s Spec) (*fitted, error) {
	geom := s
	geom.Team = world.TeamNeutral
	lastMu.Lock()
	if lastFit != nil && lastSpec == geom {
		f := lastFit
		lastMu.Unlock()
		return f, nil
	}
	lastMu.Unlock()
	f, err := fit(s)
	if err != nil {
		return nil, err
	}
	lastMu.Lock()
	lastSpec, lastFit = geom, f
	lastMu.Unlock()
	return f, nil
}

// fit builds s's geometry and fits its clips and props to its foot.
func fit(s Spec) (*fitted, error) {
	r, err := rigFor(s)
	if err != nil {
		return nil, err
	}
	reach := reachOf(s.Kind)
	r.m.smoothNormals()
	keyed, ext, damp, kept, err := r.fitAll(reach)
	if err != nil {
		return nil, fmt.Errorf("models: %s: %w", s.Name(), err)
	}
	f := &fitted{r: r, keyed: keyed, ext: ext, info: builtInfo{damp: damp, propKept: kept}}
	switch lo, hi := s.trisRange(); {
	case ext.reach > reach+1e-9:
		return nil, fmt.Errorf("models: %s reaches %.4f units, its foot allows %.4f", s.Name(), ext.reach, reach)
	case ext.low < -groundTol:
		return nil, fmt.Errorf("models: %s sinks %.4f units into the ground between keys", s.Name(), -ext.low)
	case r.m.tris() > hi || r.m.tris() < lo:
		return nil, fmt.Errorf("models: %s has %d triangles, want %d to %d", s.Name(), r.m.tris(), lo, hi)
	}
	return f, nil
}

// rigFor builds the unwritten model of a spec.
func rigFor(s Spec) (*rigged, error) {
	switch s.Kind {
	case world.KindHero:
		return buildHero(s.Char, heroDetailOf(s.LOD))
	case world.KindDispatch, world.KindTemp:
		return buildMinion(s.Kind), nil
	case world.KindDecoy:
		return buildFigure(s.Kind), nil
	}
	return buildCreature(s.Kind), nil
}

// reachOf is how far from its centre any part of a kind may ever be, in
// units: half its foot's short side less footMargin (3.7, layer 4).
func reachOf(k world.BodyKind) float64 {
	f := world.FootOf(k)
	return (float64(min(f.HW, f.HH))/world.Sub - footMargin) / world.PxPerUnit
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
	_, hi := s.trisRange()
	return hi
}

// trisRange is the fewest and most triangles the spec's model may have
// (6.6): a 社畜 in play 700-950, a minion 130-160.
func (s Spec) trisRange() (lo, hi int) {
	switch {
	case s.Kind == world.KindHero && s.LOD == LODClose:
		return MinHeroTris, MaxCloseTris
	case s.Kind == world.KindHero:
		return MinHeroTris, MaxTris[s.Kind]
	case s.Kind == world.KindDispatch || s.Kind == world.KindTemp:
		return MinUnitTris, MaxTris[s.Kind]
	}
	return 1, MaxTris[s.Kind]
}
