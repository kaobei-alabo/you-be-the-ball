package worldgen

import (
	"fmt"
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// skirtMeshes is the ring of dark blocks outside the map, SkirtWidth units
// deep, so the camera's frustum never shows the void past the map's edge
// (TestFrustumNeverShowsVoid). The south side stays low: anything tall
// there would hide the bottom street from a camera that looks north.
// They are the city going on past the district: their roofs and walls
// show the far-city textures of the atlas (lit windows, skylights), so the
// map's edge is not a flat dark slab, at no extra triangle or draw.
func skirtPieces(atl *atlas) []*piece {
	roof, wall := atl.farCity()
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
	var out []*piece
	for k, b := range sides {
		// Cut each side into pieces no longer than a chunk, so each lies
		// in one chunk and culls with it.
		nx := int((b.x1-b.x0)/(lotW*world.PxPerUnit)) + 1
		ny := int((b.y1-b.y0)/(lotD*world.PxPerUnit)) + 1
		for q := range ny {
			for p := range nx {
				x0 := b.x0 + (b.x1-b.x0)*float64(p)/float64(nx)
				x1 := b.x0 + (b.x1-b.x0)*float64(p+1)/float64(nx)
				y0 := b.y0 + (b.y1-b.y0)*float64(q)/float64(ny)
				y1 := b.y0 + (b.y1-b.y0)*float64(q+1)/float64(ny)
				m := newMesh(fmt.Sprintf("skirt%d_%02d", k, q*nx+p), ClassSkirt, Source{SrcSkirt, uint16(k)})
				skirtBox(m, x0, y0, x1, y1, b.h, roof, wall)
				out = append(out, newPiece(m, rectPoly(x0, y0, x1, y1), 0, b.h, nil))
			}
		}
	}
	return out
}

// skirtBox is a skirt block: its top showing the far-city roofs, its
// walls (but the north one, never seen) the far-city windows, each whole
// texture once over the face.
func skirtBox(m *Mesh, x0, y0, x1, y1, h float64, roof, wall uvRect) {
	white := color.NRGBA{255, 255, 255, 255}
	p := [4]V3{at(x0, y0, h), at(x1, y0, h), at(x1, y1, h), at(x0, y1, h)}
	uv := [4][2]float32{{roof.u0, roof.v0}, {roof.u1, roof.v0}, {roof.u1, roof.v1}, {roof.u0, roof.v1}}
	m.quadUV(p, uv, [4]color.NRGBA{white, white, white, white}, [3]float64{0, 1, 0})
	sides := [3]struct {
		a, b   fv
		nx, ny float64
	}{{fv{x0, y1}, fv{x1, y1}, 0, 1}, {fv{x1, y1}, fv{x1, y0}, 1, 0}, {fv{x0, y0}, fv{x0, y1}, -1, 0}}
	for _, sd := range sides {
		s := faceShade(sd.nx, sd.ny)
		m.face(sd.a, sd.b, 0, h, sd.nx, sd.ny, shadeCol(white, s*wallFoot), shadeCol(white, s), wall)
	}
}
