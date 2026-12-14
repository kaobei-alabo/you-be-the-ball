package worldgen

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The ground is four textures, 2x2 tiles over the map, painted cell by cell
// from the Walk mask (architecture 3.5: pavement and kerb lines come from the
// mask, not from the shape outlines), and flat Ground meshes that show them.
// So the line where a unit stops is exactly where the paint changes.

// Tile size in map px.
const (
	tileW = world.WorldW / 2
	tileH = world.WorldH / 2
)

// Cell looks: what one mask cell is painted as.
const (
	lookClosed   = 0 // closed ground no building covers: kerb stone
	lookBuilding = 1 // under a game building
	lookOpen     = 8 // + the ShapeKind of the shape the cell is in
)

// cellLooks is the look of every mask cell, row-major, and the half each
// cell's middle is in.
type cellLooks struct {
	look, half []uint8
}

// newCellLooks classifies every cell once; the ground, the minimap and the
// tests share it.
func newCellLooks(w *world.World) *cellLooks {
	n := world.MaskW * world.MaskH
	c := &cellLooks{look: make([]uint8, n), half: make([]uint8, n)}
	m := &w.Masks[world.LayerWalk]
	for j := range world.MaskH {
		for i := range world.MaskW {
			b := world.CellBox(i, j)
			mid := world.Pt{X: (b.X0 + b.X1) / 2, Y: (b.Y0 + b.Y1) / 2}
			c.half[j*world.MaskW+i] = uint8(w.HalfOf(mid))
			if !m.Open(i, j) {
				continue
			}
			k := world.ShapeStreet
			if s := w.ShapeAt(mid); s >= 0 {
				k = w.Shapes[s].Kind
			}
			c.look[j*world.MaskW+i] = lookOpen + uint8(k)
		}
	}
	for k := range w.Buildings {
		i0, j0, i1, j1 := world.CellsOf(w.Buildings[k].Box)
		for j := max(j0, 0); j < min(j1, world.MaskH); j++ {
			for i := max(i0, 0); i < min(i1, world.MaskW); i++ {
				c.look[j*world.MaskW+i] = lookBuilding
			}
		}
	}
	return c
}

// at is the look of cell (i, j); outside the map it is closed.
func (c *cellLooks) at(i, j int) uint8 {
	if i < 0 || j < 0 || i >= world.MaskW || j >= world.MaskH {
		return lookClosed
	}
	return c.look[j*world.MaskW+i]
}

// groundBase is the paint of each open shape kind, before patterns.
var groundBase = map[world.ShapeKind]color.NRGBA{
	world.ShapePlaza:       rgb(0x74768a),
	world.ShapeStreet:      rgb(0x44444e),
	world.ShapeRamp:        rgb(0x44444e),
	world.ShapeClearing:    rgb(0x5e6a5a),
	world.ShapeAlley:       rgb(0x58545e),
	world.ShapeMarket:      rgb(0x7a5e52),
	world.ShapeMarketPlaza: rgb(0x80667a),
	world.ShapeRoundabout:  rgb(0x7c7890),
}

var (
	kerbLine  = rgb(0xc8c8c0)
	stoneCol  = rgb(0xa8a4ac)
	underBld  = rgb(0x2a2832)
	laneLine  = [3]color.NRGBA{rgb(0xe8e8f0), rgb(0xb088e0), rgb(0xe8a050)}
	halfTint  = [3][3]float64{{0.94, 0.98, 1.08}, {1.08, 0.97, 0.92}, {1, 1, 1}}
	kerbLineW = 1.5 // px
)

// paintGround paints the four ground tiles.
func paintGround(w *world.World, c *cellLooks) [4]*image.NRGBA {
	var out [4]*image.NRGBA
	for t := range 4 {
		out[t] = paintTile(c, t)
	}
	for l := range w.Lanes {
		paintLaneLine(out, c, &w.Lanes[l], laneLine[l])
	}
	return out
}

// paintTile paints tile t (0 north-west, 1 north-east, 2 south-west, 3
// south-east).
func paintTile(c *cellLooks, t int) *image.NRGBA {
	s := GroundTexPerPx
	img := image.NewNRGBA(image.Rect(0, 0, tileW*s, tileH*s))
	ox, oy := (t%2)*tileW, (t/2)*tileH
	for ty := range tileH * s {
		for tx := range tileW * s {
			x := float64(ox) + (float64(tx)+0.5)/float64(s)
			y := float64(oy) + (float64(ty)+0.5)/float64(s)
			img.SetNRGBA(tx, ty, texel(c, x, y))
		}
	}
	return img
}

// texel is the ground's colour at map point (x, y).
func texel(c *cellLooks, x, y float64) color.NRGBA {
	i, j := int(x)/world.MaskCell, int(y)/world.MaskCell
	lk := c.at(i, j)
	n := noise(int(x)>>1, int(y)>>1)
	switch {
	case lk == lookBuilding:
		return underBld
	case lk < lookOpen:
		return shadeCol(stoneCol, 0.94+0.08*n)
	}
	fx, fy := x-float64(i*world.MaskCell), y-float64(j*world.MaskCell)
	if (fx < kerbLineW && c.at(i-1, j) < lookOpen) || (fx > world.MaskCell-kerbLineW && c.at(i+1, j) < lookOpen) ||
		(fy < kerbLineW && c.at(i, j-1) < lookOpen) || (fy > world.MaskCell-kerbLineW && c.at(i, j+1) < lookOpen) {
		return kerbLine
	}
	k := world.ShapeKind(lk - lookOpen)
	col := shadeCol(groundBase[k], 0.92+0.1*n)
	switch k {
	case world.ShapePlaza, world.ShapeClearing:
		if int(x)%32 == 0 || int(y)%32 == 0 {
			col = shadeCol(col, 0.85)
		} else if (int(x)/32+int(y)/32)%2 == 0 {
			col = shadeCol(col, 1.04)
		}
	case world.ShapeMarket, world.ShapeMarketPlaza:
		if int(y)%12 == 0 || (int(x)+(int(y)/12)*8)%24 == 0 {
			col = shadeCol(col, 0.82)
		}
	}
	tn := halfTint[min(int(c.half[j*world.MaskW+i]), 2)]
	return color.NRGBA{tintCh(col.R, tn[0]), tintCh(col.G, tn[1]), tintCh(col.B, tn[2]), 255}
}

func tintCh(v uint8, f float64) uint8 { return uint8(math.Min(255, float64(v)*f+0.5)) }

// noise is a fixed hash of a grid point in [0, 1), the grain of the paint.
func noise(x, y int) float64 {
	h := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	h ^= h >> 15
	h *= 0x2c1b3c6d
	h ^= h >> 12
	return float64(h&0xffff) / 65536
}

// paintLaneLine paints the dashed centre line of a lane, only on open cells.
func paintLaneLine(tiles [4]*image.NRGBA, c *cellLooks, l *world.Lane, col color.NRGBA) {
	s := GroundTexPerPx
	for d := 0.0; d <= l.Len; d += 0.5 {
		if math.Mod(d, 48) >= 28 {
			continue
		}
		p, _ := l.At(d)
		px, py := p.PxF()
		for ty := int((py - 1.5) * float64(s)); ty < int((py+1.5)*float64(s)); ty++ {
			for tx := int((px - 1.5) * float64(s)); tx < int((px+1.5)*float64(s)); tx++ {
				x, y := tx/s, ty/s
				if c.at(x/world.MaskCell, y/world.MaskCell) < lookOpen {
					continue
				}
				t := (y/tileH)*2 + x/tileW
				tiles[t].SetNRGBA(tx-(t%2)*tileW*s, ty-(t/2)*tileH*s, col)
			}
		}
	}
}

// groundMeshes is the flat ground: one quad per chunk and tile, at Y = 0,
// mapped onto its tile. Its Source is SrcGround with the tile's index, which
// is how scene3d knows which of Scene.Ground it shows.
func groundMeshes() []Mesh {
	var out []Mesh
	cw, cd := ChunkW*world.PxPerUnit, ChunkD*world.PxPerUnit
	ox, oz := (chunkX0+world.WorldW/2/world.PxPerUnit)*world.PxPerUnit, (chunkZ0+float64(world.WorldH)/2/world.PxPerUnit)*world.PxPerUnit
	for t := range 4 {
		tx0, ty0 := float64((t%2)*tileW), float64((t/2)*tileH)
		for r := range chunkRows {
			for q := range chunkCols {
				x0, x1 := math.Max(tx0, ox+float64(q)*cw), math.Min(tx0+tileW, ox+float64(q+1)*cw)
				y0, y1 := math.Max(ty0, oz+float64(r)*cd), math.Min(ty0+tileH, oz+float64(r+1)*cd)
				if x1 <= x0 || y1 <= y0 {
					continue
				}
				m := newMesh(fmt.Sprintf("ground_t%d_c%02d", t, r*chunkCols+q), ClassGround, Source{SrcGround, uint16(t)})
				uv := func(x, y float64) [2]float32 {
					return [2]float32{float32((x - tx0) / tileW), float32((y - ty0) / tileH)}
				}
				white := color.NRGBA{255, 255, 255, 255}
				i := m.vert(at(x0, y0, 0), uv(x0, y0), white)
				m.vert(at(x1, y0, 0), uv(x1, y0), white)
				m.vert(at(x1, y1, 0), uv(x1, y1), white)
				m.vert(at(x0, y1, 0), uv(x0, y1), white)
				// Counter-clockwise from above (Y up, Z south): (x0,y1),(x1,y1),(x1,y0).
				m.Idx = append(m.Idx, i+3, i+2, i+1, i+3, i+1, i)
				out = append(out, *m)
			}
		}
	}
	return out
}
