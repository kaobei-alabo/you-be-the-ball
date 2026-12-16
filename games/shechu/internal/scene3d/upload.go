package scene3d

import (
	"fmt"
	"image"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// gpuWorld is everything uploaded once per app run: the Tetra3D scene with
// the static world, the textures and the loaded unit models. It lives in
// the package (game goroutine only), so a rematch uploads nothing; each
// Renderer adds only its own camera and units.
type gpuWorld struct {
	assets    *Assets
	scene     *tetra3d.Scene
	mats      *materials
	marks     *markers
	byGroup   [nGroups][]*tetra3d.Model
	bldg      [14][4]*tetra3d.Model // every building in each damage state; one shows at a time (buildings.go)
	fallState                       // the 總公司 collapse of an Ending (buildings.go)
	tmpls     map[models.Spec]*template
	names     []string // every static model's name

	jobs    []job // the upload, a slice at a time
	next    int
	done    bool
	err     error
	took    time.Duration // upload time so far
	slowest time.Duration // the longest single job
	slowJob string        // its name, for the test's log
	most    int           // the most work one run did
	frames  int           // Upload calls that did work
	owner   *Renderer     // whose units are shown
}

// job is one piece of the upload. work is what it hands the GPU, in bytes
// (estimated for meshes): run caps a Draw's slice by it as well as by time,
// because a texture's real upload happens when Ebitengine flushes, after
// run's timer has stopped, so the time alone does not see it.
type job struct {
	name string
	work int
	do   func() error
}

// gpu is the run's upload, nil until the first Renderer uploads.
var gpu *gpuWorld

// gpuFor is the upload of a, started over if the assets changed.
func gpuFor(a *Assets) *gpuWorld {
	if gpu != nil && gpu.assets == a {
		return gpu
	}
	g := &gpuWorld{assets: a, tmpls: map[models.Spec]*template{}}
	g.add("setup", 0, g.setup)
	for i, img := range a.World.Ground {
		g.add(fmt.Sprintf("ground%d", i), imageWork(img), func() error { return g.groundTile(i) })
	}
	g.add("atlas", imageWork(a.World.Atlas), g.atlas)
	for _, b := range batchesOf(a.World) {
		g.add(b.name, batchWork(b), func() error { return g.addBatch(b) })
	}
	for i := range a.World.Buildings {
		w := 0
		for st := range g.bldg[i] {
			w += batchWork(buildingBatch(a.World, i, st))
		}
		if i == world.HQ(world.TeamBlue) || i == world.HQ(world.TeamRed) {
			w += batchWork(buildingBatch(a.World, i, 0)) // the collapsing copy
		}
		g.add(fmt.Sprintf("building%02d", i), w, func() error { return g.addBuilding(i) })
	}
	for _, s := range a.Specs {
		g.add(s.Name(), len(a.Models[s].GLB), func() error { return g.addTemplate(s) })
	}
	g.add("dropCPU", 0, g.dropCPU)
	gpu = g
	return g
}

// add queues a job; the queue runs in the order given, every run the same.
func (g *gpuWorld) add(name string, work int, do func() error) {
	g.jobs = append(g.jobs, job{name: name, work: work, do: do})
}

// imageWork is the bytes an image's upload hands the GPU.
func imageWork(img *image.NRGBA) int {
	if img == nil {
		return 0
	}
	return len(img.Pix)
}

// batchWork estimates the bytes a batch's model hands the GPU.
func batchWork(b batch) int {
	n := 0
	for _, m := range b.meshes {
		n += len(m.Pos)*uploadVertexBytes + 2*len(m.Idx)
	}
	return n
}

// run does jobs until budget is spent, the next job would take the slice
// over UploadWork, or all are done. It always does at least one job, so
// the upload ends even on a machine slower than the budget (a job is never
// over UploadWork: TestUploadIsSliced).
func (g *gpuWorld) run(budget time.Duration) (bool, error) {
	if g.done || g.err != nil {
		return g.done, g.err
	}
	t0 := time.Now()
	work := 0
	for g.next < len(g.jobs) {
		j := g.jobs[g.next]
		if work > 0 && (time.Since(t0) >= budget || work+j.work > UploadWork) {
			break
		}
		tj := time.Now()
		if err := j.do(); err != nil {
			g.err = err
			return false, err
		}
		if d := time.Since(tj); d > g.slowest {
			g.slowest, g.slowJob = d, j.name
		}
		work += max(j.work, 1)
		g.next++
	}
	g.took += time.Since(t0)
	g.most = max(g.most, work)
	g.frames++
	g.done = g.next == len(g.jobs)
	return g.done, nil
}

// setup makes the scene, its lights and the materials.
func (g *gpuWorld) setup() error {
	g.scene = tetra3d.NewScene("shechu")
	w := g.scene.World
	w.FogOn = false
	w.LightingOn = true
	w.ClearColor = colour4(ClearColour)
	w.AmbientLight.SetColor(tetra3d.NewColor4(AmbientCol[0], AmbientCol[1], AmbientCol[2], 1))
	w.AmbientLight.SetEnergy(AmbientEnergy)
	sun := tetra3d.NewDirectionalLight("sun", SunCol[0], SunCol[1], SunCol[2], SunEnergy)
	sun.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, SunYaw).Rotated(1, 0, 0, SunPitch))
	g.scene.Root.AddChildren(sun)
	g.mats = newMaterials()
	g.marks = newMarkers()
	return nil
}

// groundTile uploads ground texture i (about 3.7 MB at 1280x720).
func (g *gpuWorld) groundTile(i int) error {
	img := g.assets.World.Ground[i]
	if img == nil {
		return fmt.Errorf("scene3d: ground tile %d missing", i)
	}
	g.mats.ground[i].Texture = ebiten.NewImageFromImage(img)
	return nil
}

func (g *gpuWorld) addBatch(b batch) error {
	m := buildModel(b, g.mats.of(b.key))
	g.scene.Root.AddChildren(m)
	g.byGroup[b.key.g] = append(g.byGroup[b.key.g], m)
	g.names = append(g.names, b.name)
	return nil
}

// addBuilding uploads building i in its four damage states; only the
// intact one shows until a Frame says otherwise.
func (g *gpuWorld) addBuilding(i int) error {
	for st := range g.bldg[i] {
		m := buildModel(buildingBatch(g.assets.World, i, st), g.mats.solid)
		m.SetVisible(st == 0, false)
		g.scene.Root.AddChildren(m)
		g.bldg[i][st] = m
		g.names = append(g.names, m.Name())
	}
	for t := range g.fall {
		if world.HQ(world.Team(t)) == i {
			g.addFall(t, i)
		}
	}
	return nil
}

func (g *gpuWorld) addTemplate(s models.Spec) error {
	t, err := loadTemplate(s, g.assets.Models[s])
	if err != nil {
		return err
	}
	if f, ok := g.assets.Fits[s]; ok {
		t.fit = f
	}
	g.tmpls[s] = t
	return nil
}

// atlas uploads worldgen's atlas, the texture every static mesh but the
// ground shows: white where a mesh is plain (its vertex colours are its
// look), sign text elsewhere.
func (g *gpuWorld) atlas() error {
	img := g.assets.World.Atlas
	if img == nil {
		return nil
	}
	tex := ebiten.NewImageFromImage(img)
	for _, m := range []*tetra3d.Material{g.mats.solid, g.mats.top, g.mats.decal} {
		m.Texture, m.UseTexture = tex, true
		m.TextureFilterMode = tetra3d.TextureFilterNearest
	}
	return nil
}

// dropCPU frees the CPU-side copies the GPU now holds (the meshes and the
// ground images); the height grid, the minimap and the masks stay
// (architecture 6.1).
func (g *gpuWorld) dropCPU() error {
	s := g.assets.World
	s.Meshes = nil
	s.Ground = [4]*image.NRGBA{}
	s.Atlas = nil
	return nil
}

// setMask shows or hides what mask mode hides and switches the solids to
// their ID colours; noSolids also hides the solids (the picture test's
// units-alone pass).
func (g *gpuWorld) setMask(on, noSolids bool) {
	for _, gr := range []group{groupGround, groupDecal, groupOverhead} {
		for _, m := range g.byGroup[gr] {
			m.SetVisible(!on, false)
		}
	}
	ch := 0
	if on {
		ch = 1
	}
	for _, m := range g.byGroup[groupSolid] {
		m.Mesh().VertexActiveColorChannel = ch
		m.SetVisible(!noSolids, false)
	}
	for i := range g.bldg {
		for _, m := range g.bldg[i] {
			m.Mesh().VertexActiveColorChannel = ch
		}
	}
	for _, m := range g.fall {
		if m != nil {
			m.Mesh().VertexActiveColorChannel = ch
		}
	}
	g.scene.World.LightingOn = !on
	// The ID colours of mask mode are vertex colours alone.
	for _, m := range []*tetra3d.Material{g.mats.solid, g.mats.top, g.mats.decal} {
		m.UseTexture = !on && m.Texture != nil
	}
}

// UploadMostWork is the most bytes one Upload call handed the GPU so far
// (never over UploadWork), for the screen's test.
func (r *Renderer) UploadMostWork() int {
	if r.g == nil {
		return 0
	}
	return r.g.most
}
