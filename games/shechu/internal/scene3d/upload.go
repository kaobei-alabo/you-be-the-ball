package scene3d

import (
	"fmt"
	"image"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
)

// gpuWorld is everything uploaded once per app run: the Tetra3D scene with
// the static world, the textures and the loaded unit models. It lives in
// the package (game goroutine only), so a rematch uploads nothing; each
// Renderer adds only its own camera and units.
type gpuWorld struct {
	assets  *Assets
	scene   *tetra3d.Scene
	mats    *materials
	marks   *markers
	byGroup [nGroups][]*tetra3d.Model
	bldg    [14][4]*tetra3d.Model // every building in each damage state; one shows at a time (buildings.go)
	tmpls   map[models.Spec]*template
	names   []string // every static model's name

	jobs    []func() error // the upload, a slice at a time
	next    int
	done    bool
	err     error
	took    time.Duration // upload time so far
	slowest time.Duration // the longest single job
	frames  int           // Upload calls that did work
	owner   *Renderer     // whose units are shown
}

// gpu is the run's upload, nil until the first Renderer uploads.
var gpu *gpuWorld

// gpuFor is the upload of a, started over if the assets changed.
func gpuFor(a *Assets) *gpuWorld {
	if gpu != nil && gpu.assets == a {
		return gpu
	}
	g := &gpuWorld{assets: a, tmpls: map[models.Spec]*template{}}
	g.jobs = append(g.jobs, g.setup)
	for i := range a.World.Ground {
		g.jobs = append(g.jobs, func() error { return g.groundTile(i) })
	}
	for _, b := range batchesOf(a.World) {
		g.jobs = append(g.jobs, func() error { return g.addBatch(b) })
	}
	for i := range a.World.Buildings {
		g.jobs = append(g.jobs, func() error { return g.addBuilding(i) })
	}
	for _, s := range a.Specs {
		g.jobs = append(g.jobs, func() error { return g.addTemplate(s) })
	}
	g.jobs = append(g.jobs, g.dropCPU)
	gpu = g
	return g
}

// run does jobs until budget is spent or all are done.
func (g *gpuWorld) run(budget time.Duration) (bool, error) {
	if g.done || g.err != nil {
		return g.done, g.err
	}
	t0 := time.Now()
	for g.next < len(g.jobs) && time.Since(t0) < budget {
		tj := time.Now()
		if err := g.jobs[g.next](); err != nil {
			g.err = err
			return false, err
		}
		g.slowest = max(g.slowest, time.Since(tj))
		g.next++
	}
	g.took += time.Since(t0)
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
	return nil
}

func (g *gpuWorld) addTemplate(s models.Spec) error {
	t, err := loadTemplate(s, g.assets.Models[s])
	if err != nil {
		return err
	}
	g.tmpls[s] = t
	return nil
}

// dropCPU frees the CPU-side copies the GPU now holds (the meshes and the
// ground images); the height grid, the minimap and the masks stay
// (architecture 6.1).
func (g *gpuWorld) dropCPU() error {
	s := g.assets.World
	s.Meshes = nil
	s.Ground = [4]*image.NRGBA{}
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
	g.scene.World.LightingOn = !on
}
