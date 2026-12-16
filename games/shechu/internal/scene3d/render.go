package scene3d

import (
	"errors"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
)

// Renderer is one match's 3D pass: its own camera and unit instances over
// the run's uploaded world (upload.go).
type Renderer struct {
	assets *Assets
	chars  []kit.CharID
	detail int
	g      *gpuWorld
	cam    *tetra3d.Camera
	eye    eye
	units  tetra3d.INode // this renderer's units and shots, under the scene root
	insts  map[uint16]*inst
	shots  *shotPool
	marks  *markBatch
	bodies *bodyLayers
	studio *Studio
	mask   MaskMode

	noSolids   bool    // the picture test's units-alone pass
	asUnits    bool    // the picture test's standing creatures drawn as units, not solids
	topDown    bool    // the picture test's camera instead of the follow camera
	topX, topY float64 // where it looks, map px
	ready      bool
	last       time.Duration // now at the last pass
	passes     int
	took       time.Duration // the last pass
}

// Perf is what devplay -bench reads.
type Perf struct {
	Passes     int           // 3D passes so far
	Last       time.Duration // CPU time of the last pass (Clear + RenderScene + placing units)
	Upload     time.Duration // upload time in all
	UploadDraw int           // Draws that uploaded
}

// NewRenderer only allocates; it does no GPU work. Upload does the next slice
// of texture uploads and tetra3d model building and reports whether all is
// done; it is called from Draw (the game goroutine), at most about 4 ms a frame.
func NewRenderer(a *Assets, chars []kit.CharID, detail int) *Renderer {
	return &Renderer{assets: a, chars: chars, detail: max(1, min(detail, 2)), insts: map[uint16]*inst{}}
}

// Upload does at most about budget of the remaining GPU work: the shared
// world first (once per app run), then this renderer's camera.
func (r *Renderer) Upload(budget time.Duration) (done bool, err error) {
	if r.ready {
		return true, nil
	}
	if r.assets == nil || r.assets.World == nil {
		return false, errors.New("scene3d: no assets to upload")
	}
	if r.g == nil {
		r.g = gpuFor(r.assets)
	}
	if done, err := r.g.run(budget); !done || err != nil {
		return false, err
	}
	r.cam = tetra3d.NewCamera("cam", ViewW*r.detail, ViewH*r.detail)
	r.cam.DebugInfo.On = false
	r.cam.RenderDepth = true
	// Tetra3D maps textures affinely unless asked: across a ground quad the
	// paint then drifts off the geometry (a kerb line or a building's
	// under-paint beside it); corrected mapping costs nothing measurable.
	r.cam.PerspectiveCorrectedTextureMapping = true
	r.eye = poseCamera(r.cam, mapCentre)
	r.units = tetra3d.NewNode("units")
	r.g.scene.Root.AddChildren(r.units)
	r.shots = newShotPool(r.units)
	r.marks = newMarkBatch(r.units, r.g.marks)
	r.bodies = newBodyLayers(r.units)
	r.ready = true
	return true, nil
}

// SetDetail switches the world view to k times 768x336.
func (r *Renderer) SetDetail(k int) { r.detail = max(1, min(k, 2)) }

// SetTopDown switches to the picture test's camera: orthographic, straight
// down over map point (x, y) px, MaskTileUnits across on a MaskTilePx
// square picture (architecture 8.4). Off returns to the follow camera.
func (r *Renderer) SetTopDown(on bool, x, y float64) { r.topDown, r.topX, r.topY = on, x, y }

// Render draws the 3D pass of f, at most 60 a second: a call less than
// MinRenderGap after the last pass is skipped.
func (r *Renderer) Render(f *view.Frame, now time.Duration) {
	if !r.ready || (r.passes > 0 && now-r.last < MinRenderGap && now >= r.last) {
		return
	}
	r.last = now
	t0 := time.Now()
	r.render(f)
	r.took = time.Since(t0)
	r.passes++
}

// render is one 3D pass, unconditionally.
func (r *Renderer) render(f *view.Frame) {
	r.sizeCamera()
	if r.topDown {
		r.eye = topDownCamera(r.cam, r.topX, r.topY)
	} else if f != nil {
		r.eye = poseCamera(r.cam, f.Cam)
	}
	r.own()
	mask := r.mask == MaskIDs
	r.g.setMask(mask, r.noSolids)
	r.g.setBuildings(f, mask, r.noSolids)
	r.placeUnits(f)
	r.bodies.arrange(r.insts, r.cam, r.eye)
	r.shots.placeFrame(f, mask)
	r.cam.ClearWithColor(r.clear())
	r.cam.RenderScene(r.g.scene)
}

// clear is the picture's background: black in mask mode, so nothing reads
// as a unit or a solid.
func (r *Renderer) clear() tetra3d.Color4 {
	if r.mask == MaskIDs {
		return tetra3d.NewColor4(0, 0, 0, 1)
	}
	return colour4(ClearColour)
}

// sizeCamera resizes the camera's picture to the detail or the test tile.
func (r *Renderer) sizeCamera() {
	w, h := ViewW*r.detail, ViewH*r.detail
	if r.topDown {
		w, h = MaskTilePx, MaskTilePx
	}
	if cw, ch := r.cam.Size(); cw != w || ch != h {
		r.cam.Resize(w, h)
	}
}

// own shows this renderer's units and hides another's (one Renderer draws
// at a time; two exist only in tools and tests).
func (r *Renderer) own() {
	if r.g.owner == r {
		return
	}
	if o := r.g.owner; o != nil && o.units != nil {
		o.units.SetVisible(false, false)
	}
	r.units.SetVisible(true, false)
	r.g.owner = r
}

// placeUnits poses an instance for every unit of the frame and hides the
// rest.
func (r *Renderer) placeUnits(f *view.Frame) {
	for _, in := range r.insts {
		in.seen = false
	}
	if f != nil {
		for i := range f.Units {
			u := &f.Units[i]
			s := specOf(u)
			in := r.insts[u.ID]
			if in == nil || in.spec != s {
				if in != nil {
					r.marks.remove(in)
					r.units.RemoveChildren(in.node)
				}
				t := r.g.tmpls[s]
				if t == nil {
					continue // a model not uploaded: nothing is drawn rather than the wrong one
				}
				in = newInst(u.ID, s, t, r.g.marks, r.marks)
				r.insts[u.ID] = in
				r.units.AddChildren(in.node)
			}
			in.place(u, placeMode{mask: r.mask == MaskIDs, noSolids: r.noSolids, asUnits: r.asUnits})
			in.seen = true
		}
	}
	// A unit gone from the Frame is dropped, node tree and all: ids live
	// as long as their unit, so keeping hidden trees would pile up one
	// per dead minion over a match (deleting while ranging is allowed).
	for id, in := range r.insts {
		if !in.seen {
			r.marks.remove(in)
			r.units.RemoveChildren(in.node)
			delete(r.insts, id)
		}
	}
}

// Image is the last 3D pass, nil before the first.
func (r *Renderer) Image() *ebiten.Image {
	if r.cam == nil || r.passes == 0 {
		return nil
	}
	return r.cam.ColorTexture()
}

// Project is where map point (x, y) at hUnits above the ground is on the
// world view image, and whether it is in front of the camera and near the
// picture.
func (r *Renderer) Project(x, y, hUnits float64) (sx, sy float64, ok bool) {
	if r.cam == nil {
		return 0, 0, false
	}
	return project(r.cam, r.eye, x, y, hUnits)
}

// ModelNames lists every model in the scene, for TestSceneOnlyFromMeshes:
// the static batches and buildings (named by worldgen's chunks and
// buildings) and the unit models (named by models.Spec.Name).
func (r *Renderer) ModelNames() []string {
	if r.g == nil {
		return nil
	}
	out := slices.Clone(r.g.names)
	for _, in := range r.insts {
		out = append(out, in.tmpl.name)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Perf is the renderer's timings so far.
func (r *Renderer) Perf() Perf {
	p := Perf{Passes: r.passes, Last: r.took}
	if r.g != nil {
		p.Upload, p.UploadDraw = r.g.took, r.g.frames
	}
	return p
}

// Close takes this renderer's units out of the shared scene; the uploaded
// world stays for the next match.
func (r *Renderer) Close() {
	if r.units != nil && r.g != nil {
		r.g.scene.Root.RemoveChildren(r.units)
		if r.g.owner == r {
			r.g.owner = nil
		}
	}
	r.insts = map[uint16]*inst{}
}
