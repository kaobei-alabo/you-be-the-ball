package worldgen

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// skirtMeshes is the ring of dark blocks outside the map, SkirtWidth units
// deep, so the camera's frustum never shows the void past the map's edge
// (TestFrustumNeverShowsVoid). The south side stays low: anything tall
// there would hide the bottom street from a camera that looks north.
func skirtMeshes() []Mesh {
	s := SkirtWidth * world.PxPerUnit
	w, h := float64(world.WorldW), float64(world.WorldH)
	sides := [4]struct {
		x0, y0, x1, y1, h float64
	}{
		{-s, -s, w + s, 0, SkirtNorthH},
		{-s, 0, 0, h, SkirtSideH},
		{w, 0, w + s, h, SkirtSideH},
		{-s, h, w + s, h + s, SkirtSouthH},
	}
	out := make([]Mesh, 0, 8)
	for k, b := range sides {
		// Cut each side into pieces no longer than a chunk, so each lies
		// in one chunk and culls with it.
		nx := int((b.x1-b.x0)/(ChunkW*world.PxPerUnit)) + 1
		ny := int((b.y1-b.y0)/(ChunkD*world.PxPerUnit)) + 1
		for q := range ny {
			for p := range nx {
				x0 := b.x0 + (b.x1-b.x0)*float64(p)/float64(nx)
				x1 := b.x0 + (b.x1-b.x0)*float64(p+1)/float64(nx)
				y0 := b.y0 + (b.y1-b.y0)*float64(q)/float64(ny)
				y1 := b.y0 + (b.y1-b.y0)*float64(q+1)/float64(ny)
				m := newMesh(fmt.Sprintf("skirt%d_%02d", k, q*nx+p), ClassSkirt, Source{SrcSkirt, uint16(k)})
				m.box(x0, y0, x1, y1, 0, b.h, shadeCol(skirtCol, 1.2), skirtCol)
				out = append(out, *m)
			}
		}
	}
	return out
}
