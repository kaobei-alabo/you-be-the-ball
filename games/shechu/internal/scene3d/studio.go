package scene3d

import (
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Studio is the second small scene (architecture 6.1): the 社畜 in their
// close-up models (models.LODClose) under a brighter light, for the
// portraits baked once per app run, the pick screen's turntable, the
// line-up and the 本月最佳員工 close-up. Only one scene renders per frame:
// the screen draws the studio instead of the world, never both.
//
// The close-up models are built on one goroutine started once the
// match's own generation is done (so at most MaxWorkers goroutines work at
// any time), and loaded and baked on the game goroutine, StudioJobs a
// Prepare call, so no Draw waits on them. Like the world's upload, the
// studio lives in the package and is kept for rematches.
type Studio struct {
	mu    sync.Mutex
	built []closeModel // from the build goroutine, in closeSpecs order
	err   error        // a close-up model could not be built

	started bool
	scene   *tetra3d.Scene
	cams    [nShots]*tetra3d.Camera
	tmpls   map[models.Spec]*template
	loaded  int // how many of built are loaded
	faces   map[kit.CharID]*ebiten.Image
	baked   int
	actors  []*actor // the stage, reused shot to shot
	half    *ebiten.Image
	// lineupHalf is the small line-up, halved from twice its size.
	lineupHalf *ebiten.Image

	calls, jobs, most int           // Prepare calls, jobs done, the most in one call
	slowest           time.Duration // the longest Prepare call that did work
}

// closeModel is one built close-up model, or why it could not be.
type closeModel struct {
	spec models.Spec
	m    models.Model
	err  error
}

// The studio's shots, each with its own camera so none is resized every
// frame.
type studioShot uint8

const (
	shotPortrait studioShot = iota
	shotPick
	shotLineup
	shotMVP
	nShots
)

var theStudio = &Studio{tmpls: map[models.Spec]*template{}}

// TheStudio is the run's studio. It allocates nothing until Prepare.
func TheStudio() *Studio { return theStudio }

// Studio is the run's studio (the renderer's view of it).
func (r *Renderer) Studio() *Studio { return theStudio }

// Portraits are the 56 x 56 portraits baked from the close-up models,
// nil until all 14 are baked.
func (r *Renderer) Portraits() map[kit.CharID]*ebiten.Image { return theStudio.Portraits() }

// closeSpecs is every close-up model the studio builds, in order: the 14
// without a team first (the portraits), then each in blue and in red (the
// line-up and close-ups show the team's lanyard).
func closeSpecs() []models.Spec {
	var out []models.Spec
	for _, t := range []world.Team{world.TeamNeutral, world.TeamBlue, world.TeamRed} {
		for c := range kit.CharID(kit.NChars) {
			out = append(out, models.Spec{Kind: world.KindHero, Char: c, LOD: models.LODClose, Team: t})
		}
	}
	return out
}

// Prepare does the studio's next slice of work and reports whether all is
// done: once p's generation is done it starts building the close-up
// models, then each call loads one built model or bakes one portrait
// (StudioJobs), never more, whatever budget allows. It never blocks.
func (s *Studio) Prepare(p *Pending) (done bool) {
	if !s.started {
		if p == nil || !p.Ready() {
			return false
		}
		if _, err := p.Get(); err != nil {
			return false
		}
		s.started = true
		go s.build()
	}
	t0 := time.Now()
	n := 0
	for n < StudioJobs && s.job() {
		n++
	}
	s.calls++
	if n > 0 {
		s.jobs += n
		s.most = max(s.most, n)
		s.slowest = max(s.slowest, time.Since(t0))
	}
	return s.Done()
}

// build makes every close-up model, off the game goroutine.
func (s *Studio) build() {
	for _, sp := range closeSpecs() {
		m, err := models.Build(sp)
		s.mu.Lock()
		s.built = append(s.built, closeModel{spec: sp, m: m, err: err})
		if err != nil && s.err == nil {
			s.err = err
		}
		s.mu.Unlock()
		if err != nil {
			return
		}
	}
}

// job does one piece of work and says whether there was one: the scene
// first, then a portrait whose model is loaded, else the next built model.
func (s *Studio) job() bool {
	if s.scene == nil {
		s.setup()
		return true
	}
	if s.baked < kit.NChars {
		if t := s.tmpls[closeSpec(kit.CharID(s.baked), world.TeamNeutral)]; t != nil {
			s.bake(kit.CharID(s.baked), t)
			s.baked++
			return true
		}
	}
	s.mu.Lock()
	var next *closeModel
	if s.loaded < len(s.built) {
		next = &s.built[s.loaded]
	}
	s.mu.Unlock()
	if next == nil || next.err != nil {
		return false
	}
	t, err := loadTemplate(next.spec, next.m)
	if err != nil {
		s.mu.Lock()
		s.err = err
		s.mu.Unlock()
		return false
	}
	s.tmpls[next.spec] = t
	s.loaded++
	return true
}

// closeSpec is 社畜 c's close-up model in team t's colours.
func closeSpec(c kit.CharID, t world.Team) models.Spec {
	return models.Spec{Kind: world.KindHero, Char: c, LOD: models.LODClose, Team: t}
}

// setup makes the studio's scene and lights.
func (s *Studio) setup() {
	s.scene = tetra3d.NewScene("studio")
	w := s.scene.World
	w.FogOn, w.LightingOn = false, true
	w.AmbientLight.SetColor(tetra3d.NewColor4(studioAmbient[0], studioAmbient[1], studioAmbient[2], 1))
	w.AmbientLight.SetEnergy(studioAmbientEnergy)
	sun := tetra3d.NewDirectionalLight("key", studioSun[0], studioSun[1], studioSun[2], studioSunEnergy)
	sun.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, studioSunYaw).Rotated(1, 0, 0, studioSunPitch))
	fill := tetra3d.NewDirectionalLight("fill", studioFill[0], studioFill[1], studioFill[2], studioFillEnergy)
	fill.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, studioFillYaw).Rotated(1, 0, 0, studioFillPitch))
	s.scene.Root.AddChildren(sun, fill)
}

// Done is whether every close-up model is loaded and every portrait baked
// (or a model failed: what was made is kept, the rest stays name cards).
func (s *Studio) Done() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return true
	}
	return s.baked == kit.NChars && s.loaded == len(closeSpecs())
}

// Err is why a close-up model could not be made, if one could not.
func (s *Studio) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// Portraits are the baked portraits by 社畜, nil until all 14 are baked.
func (s *Studio) Portraits() map[kit.CharID]*ebiten.Image {
	if s.baked < kit.NChars {
		return nil
	}
	return s.faces
}

// StudioWork is what the studio's slicing did so far, for the tests and
// devplay -bench: Prepare calls, jobs, the most jobs in one call and the
// longest call that did work.
type StudioWork struct {
	Calls, Jobs, Most int
	Slowest           time.Duration
}

// Work is the studio's work so far.
func (s *Studio) Work() StudioWork {
	return StudioWork{Calls: s.calls, Jobs: s.jobs, Most: s.most, Slowest: s.slowest}
}
