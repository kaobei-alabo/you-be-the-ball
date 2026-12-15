package worldgen

import (
	"math"
	"slices"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Mesh.Chunk is the batch a mesh is drawn in: scene3d merges the meshes of
// one chunk and one draw layer into one Tetra3D model, culled as a whole,
// each one draw (three render passes) whatever its size. Two kinds:
//   - region chunks, lotCols x lotRows over the map and its skirt (lots,
//     kerbs, the skirt): 10.7 x 10.2 units, so a view touches a
//     dozen at most and the triangles counted in view stay in budget;
//   - prop chunks, propCols x propRows over the map only: props are small,
//     so a few large batches cost little in triangles and save draws, and
//     being separate draws from the blocks they stand by, they are
//     depth-tested against them instead of relying on the painter's order.
const (
	chunkX0  = -world.WorldW/2/world.PxPerUnit - SkirtWidth
	chunkZ0  = -float64(world.WorldH)/2/world.PxPerUnit - SkirtWidth
	lotCols  = 9
	lotRows  = 6
	lotW     = (world.WorldW/world.PxPerUnit + 2*SkirtWidth) / lotCols
	lotD     = (float64(world.WorldH)/world.PxPerUnit + 2*SkirtWidth) / lotRows
	propCols = 4
	propRows = 3
	// NChunks bounds Mesh.Chunk: [0, NChunks).
	NChunks = 70
)

// The camera's near and far planes (view.CamNear, view.CamFar, which
// worldgen cannot import).
const (
	viewNear = 1.0
	viewFar  = 60.0
)

// chunkOf is the region chunk holding 3D point (x, z).
func chunkOf(x, z float32) int {
	c := int(math.Floor((float64(x) - chunkX0) / lotW))
	r := int(math.Floor((float64(z) - chunkZ0) / lotD))
	return min(max(r, 0), lotRows-1)*lotCols + min(max(c, 0), lotCols-1)
}

// propChunkOf is the prop chunk holding map point (x, y) px.
func propChunkOf(x, y float64) int {
	c := int(math.Floor(x / (world.WorldW / propCols)))
	r := int(math.Floor(y / (float64(world.WorldH) / propRows)))
	return lotCols*lotRows + min(max(r, 0), propRows-1)*propCols + min(max(c, 0), propCols-1)
}

// setChunk puts m in the region chunk of the middle of its bounds.
func setChunk(m *Mesh) {
	lo, hi := meshBounds(m)
	m.Chunk = chunkOf((lo.X+hi.X)/2, (lo.Z+hi.Z)/2)
}

// meshBounds is the box around m's vertices.
func meshBounds(m *Mesh) (lo, hi V3) {
	if len(m.Pos) == 0 {
		return
	}
	lo, hi = m.Pos[0], m.Pos[0]
	for _, p := range m.Pos {
		lo = V3{min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z)}
		hi = V3{max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z)}
	}
	return
}

func sortedInts(s []int) []int {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}

// CamSpot is a camera for the in-view triangle budget: the focus on the
// ground in map pixels and the view's shape. It mirrors view.CameraPose,
// which worldgen cannot import.
type CamSpot struct {
	FX, FY, Pitch, Dist, FovY float64
	Aspect                    float64 // width / height of the world view
}

// chunkBox is what one chunk holds, for culling: its bounds and its
// triangles, opaque and alpha.
type chunkBox struct {
	lo, hi        V3
	static, alpha int
	used          bool
}

// chunkBoxes sums the scene's meshes by chunk: Scene.Meshes and the intact
// buildings, which are what is drawn in play.
func chunkBoxes(s *Scene) []chunkBox {
	cs := make([]chunkBox, NChunks)
	add := func(m *Mesh) {
		if len(m.Pos) == 0 {
			return
		}
		lo, hi := meshBounds(m)
		c := &cs[m.Chunk]
		if !c.used {
			c.lo, c.hi, c.used = lo, hi, true
		}
		c.lo = V3{min(c.lo.X, lo.X), min(c.lo.Y, lo.Y), min(c.lo.Z, lo.Z)}
		c.hi = V3{max(c.hi.X, hi.X), max(c.hi.Y, hi.Y), max(c.hi.Z, hi.Z)}
		if m.Class == ClassDecal {
			c.alpha += m.tris()
		} else {
			c.static += m.tris()
		}
	}
	for i := range s.Meshes {
		add(&s.Meshes[i])
	}
	for i := range s.Buildings {
		for j := range s.Buildings[i].Intact {
			add(&s.Buildings[i].Intact[j])
		}
	}
	return cs
}

// TrianglesInView counts the static triangles the chunks in cam's frustum
// hold, opaque and alpha (the budget of architecture 6.6). A chunk counts
// whole as soon as its bounds touch the frustum, as Tetra3D draws it.
func TrianglesInView(s *Scene, cam CamSpot) (static, alpha int) {
	if s.chunks == nil {
		s.chunks = chunkBoxes(s)
	}
	f := newFrustum(cam)
	for _, c := range s.chunks {
		if c.used && f.touches(c.lo, c.hi) {
			static += c.static
			alpha += c.alpha
		}
	}
	return static, alpha
}

// frustum is the camera's view volume as six inward planes n·p ≥ d.
type frustum struct {
	eye    [3]float64
	planes [6][4]float64
}

// newFrustum places the camera as view.Camera does: Dist units back from
// the focus, south of it, pitched down by Pitch, no yaw.
func newFrustum(c CamSpot) frustum {
	p := c.Pitch * math.Pi / 180
	fx, fz := float64(unitX(c.FX)), float64(unitZ(c.FY))
	eye := [3]float64{fx, c.Dist * math.Sin(p), fz + c.Dist*math.Cos(p)}
	fw := [3]float64{0, -math.Sin(p), -math.Cos(p)}
	up := [3]float64{0, math.Cos(p), -math.Sin(p)}
	rt := [3]float64{1, 0, 0}
	tv := math.Tan(c.FovY * math.Pi / 360)
	th := tv * c.Aspect
	comb := func(a float64, u [3]float64, b float64, v [3]float64) [3]float64 {
		return [3]float64{a*u[0] + b*v[0], a*u[1] + b*v[1], a*u[2] + b*v[2]}
	}
	ns := [6][3]float64{fw, comb(-1, fw, 0, fw), comb(th, fw, -1, rt), comb(th, fw, 1, rt), comb(tv, fw, -1, up), comb(tv, fw, 1, up)}
	f := frustum{eye: eye}
	for k, n := range ns {
		d := dot3(n, eye)
		switch k {
		case 0:
			d += viewNear
		case 1:
			d -= viewFar
		}
		f.planes[k] = [4]float64{n[0], n[1], n[2], d}
	}
	return f
}

// touches is whether the box [lo, hi] is not wholly outside one plane.
func (f frustum) touches(lo, hi V3) bool {
	for _, p := range f.planes {
		x, y, z := float64(lo.X), float64(lo.Y), float64(lo.Z)
		if p[0] > 0 {
			x = float64(hi.X)
		}
		if p[1] > 0 {
			y = float64(hi.Y)
		}
		if p[2] > 0 {
			z = float64(hi.Z)
		}
		if p[0]*x+p[1]*y+p[2]*z < p[3] {
			return false
		}
	}
	return true
}

// groundCorners is where the frustum's four corner rays meet the ground,
// in map px (far left, far right, near right, near left).
func groundCorners(c CamSpot) [4][2]float64 {
	p := c.Pitch * math.Pi / 180
	tv := math.Tan(c.FovY * math.Pi / 360)
	th := tv * c.Aspect
	h, back := c.Dist*math.Sin(p), c.Dist*math.Cos(p)
	var out [4][2]float64
	for k, s := range [4][2]float64{{-1, 1}, {1, 1}, {1, -1}, {-1, -1}} {
		// Ray: fw + s0·th·rt + s1·tv·up.
		dx := s[0] * th
		dy := -math.Sin(p) + s[1]*tv*math.Cos(p)
		dz := -math.Cos(p) - s[1]*tv*math.Sin(p)
		t := h / -dy
		out[k] = [2]float64{c.FX + dx*t*world.PxPerUnit, c.FY + (back+dz*t)*world.PxPerUnit}
	}
	return out
}

// staticDraws is how many Tetra3D draws the static world takes from cam,
// as scene3d batches it: one for each (chunk, layer) batch, ground tile
// and building whose bounds touch the frustum. Every draw is three render
// passes whatever its size (architecture 6.6), so this is a budget of its
// own (TestStaticDrawsInView).
func staticDraws(s *Scene, cam CamSpot) int {
	type key struct{ chunk, layer, tex int }
	type box struct{ lo, hi V3 }
	bs := map[key]box{}
	grow := func(k key, m *Mesh) {
		if len(m.Pos) == 0 {
			return
		}
		lo, hi := meshBounds(m)
		if b, ok := bs[k]; ok {
			lo = V3{min(lo.X, b.lo.X), min(lo.Y, b.lo.Y), min(lo.Z, b.lo.Z)}
			hi = V3{max(hi.X, b.hi.X), max(hi.Y, b.hi.Y), max(hi.Z, b.hi.Z)}
		}
		bs[k] = box{lo, hi}
	}
	for i := range s.Meshes {
		m := &s.Meshes[i]
		k := key{m.Chunk, int(layerOf(m.Class)), -1}
		if m.Class == ClassGround {
			k = key{-1, -1, int(m.Src.Index)}
		} else if m.Class == ClassDecal {
			k.layer = -2
		}
		grow(k, m)
	}
	for i := range s.Buildings {
		for k := range s.Buildings[i].Intact {
			grow(key{-2 - i, 0, 0}, &s.Buildings[i].Intact[k])
		}
	}
	f := newFrustum(cam)
	n := 0
	for _, b := range bs {
		if f.touches(b.lo, b.hi) {
			n++
		}
	}
	return n
}
