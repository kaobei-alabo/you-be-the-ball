package screen

import (
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
)

// Perf is what cmd/devplay -bench reads of a view: one entry per 3D pass
// and per Draw that drew the world, and how long the assets took.
type Perf struct {
	Render []time.Duration // CPU time of each 3D pass
	Draw   []time.Duration // CPU time of each Draw that drew the world
	Upload time.Duration   // GPU upload in all
	// UploadDraws is how many Draws the upload was spread over.
	UploadDraws int
	// FirstFrame is the time from New to the first 3D picture.
	FirstFrame time.Duration
	// Assets are the generated assets' timings, once ready.
	ModelsTook, WorldTook time.Duration
	passes                int
}

// Measure starts recording this view's timings (devplay -bench).
func (v *View) Measure() *Perf {
	if v.perf == nil {
		v.perf = &Perf{}
	}
	return v.perf
}

// Reset forgets what was recorded so far, after the warm-up.
func (p *Perf) Reset() { p.Render, p.Draw = p.Render[:0], p.Draw[:0] }

// measure records one Draw that drew the world.
func (v *View) measure(t0 time.Time) {
	p := v.perf
	if p == nil || v.rend == nil {
		return
	}
	rp := v.rend.Perf()
	if rp.Passes != p.passes {
		if p.passes == 0 {
			p.FirstFrame = v.now()
		}
		p.passes = rp.Passes
		p.Render = append(p.Render, rp.Last)
	}
	p.Draw = append(p.Draw, time.Since(t0))
	p.Upload, p.UploadDraws = rp.Upload, rp.UploadDraw
	if a, err := v.pending.Get(); err == nil && a != nil {
		p.ModelsTook, p.WorldTook = a.ModelsTook, a.WorldTook
	}
}

// Renderer is the view's renderer once the assets are ready, for tools.
func (v *View) Renderer() *scene3d.Renderer { return v.rend }

// Ready is whether the 3D world is uploaded and drawn.
func (v *View) Ready() bool { return v.ready }

// Picture is a copy of the newest picture Update was given, for devplay's
// drivers that hold seat 0's keys in place of the keyboard. It is the
// view's own copy, valid until the next Update.
func (v *View) Picture() *rules.Picture { return &v.pic }
