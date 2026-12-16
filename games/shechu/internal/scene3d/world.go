package scene3d

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// World is the map the 3D world is built from, the same one the rules
// collide with (world.Get). The screen hands it to the view model; it may
// not import world itself (architecture section 1).
func World() *world.World { return world.Get() }

// Heights is the generated height grid of p's world, or an empty grid until
// it is ready (the view uses it only for shot arcs, from M2).
func Heights(p *Pending) worldgen.HeightGrid {
	if p == nil || !p.Ready() {
		return worldgen.HeightGrid{}
	}
	a, err := p.Get()
	if err != nil || a == nil || a.World == nil {
		return worldgen.HeightGrid{}
	}
	return a.World.Heights
}

// Progress is how much of the upload is done, 0 to 1.
func (r *Renderer) Progress() float64 {
	switch {
	case r.ready:
		return 1
	case r.g == nil || len(r.g.jobs) == 0:
		return 0
	}
	return float64(r.g.next) / float64(len(r.g.jobs))
}
