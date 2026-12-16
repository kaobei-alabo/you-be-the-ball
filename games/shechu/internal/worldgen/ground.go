package worldgen

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The ground is four textures, 2x2 tiles over the map, painted texel by
// texel from the Walk mask (architecture 3.5: pavement and kerb lines come
// from the mask, not from the shape outlines), so the line where a unit
// stops is exactly where the paint changes. Each walkable kind has its own
// paving: asphalt lanes with white lines, yellow 宵夜街 bricks, worn alley
// concrete, stone plazas, courtyard tiles in the camps, rings round the
// roundabout; the halves are told apart by a cool or warm cast. Then the
// night is painted on (light.go): lamp pools, shop light, lanterns, the
// neon of 巨無霸雞排, darker alleys. One texel a map px: the game camera
// shows about one to two screen pixels a texel, and without mipmaps a
// finer ground only shimmers.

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

// mixed is whether open cell (i, j) has an open neighbour of another
// kind (8-way): the cells whose paving is chosen pixel by pixel.
func (c *cellLooks) mixed(i, j int) bool {
	lk := c.at(i, j)
	for dj := -1; dj <= 1; dj++ {
		for di := -1; di <= 1; di++ {
			if o := c.at(i+di, j+dj); o >= lookOpen && o != lk {
				return true
			}
		}
	}
	return false
}

// open is whether cell (i, j) is walkable.
func (c *cellLooks) open(i, j int) bool { return c.at(i, j) >= lookOpen }

// groundBase is the paint of each open shape kind, before patterns and
// light (dark: the night lights it).
var groundBase = map[world.ShapeKind]color.NRGBA{
	world.ShapePlaza:       rgb(0x6a6c78),
	world.ShapeStreet:      rgb(0x34363e),
	world.ShapeRamp:        rgb(0x34363e),
	world.ShapeClearing:    rgb(0x4a5652),
	world.ShapeAlley:       rgb(0x4a4850),
	world.ShapeMarket:      rgb(0x8a7244),
	world.ShapeMarketPlaza: rgb(0x8a7046),
	world.ShapeRoundabout:  rgb(0x5e5a6e),
}

var (
	gutterCol = rgb(0x22222a)
	edgeLine  = rgb(0xc8c8c0)
	stoneCol  = rgb(0x8a8890)
	underBld  = rgb(0x2a2832)
	laneLine  = rgb(0xd8d8d0)
	zebraCol  = rgb(0xd0d0cc)
	bayLine   = rgb(0xd8d8d8)
	halfTint  = [3][3]float64{{0.9, 0.97, 1.12}, {1.12, 0.96, 0.86}, {1, 1, 1}}
)

// ground is what the painter needs: the looks and the light.
type ground struct {
	w     *world.World
	c     *cellLooks
	light *lightMap
	marks []mark
	mixed []bool // per cell: open, beside an open cell of another kind (cellLooks.mixed)
}

// paintGround paints the four ground tiles.
func paintGround(w *world.World, c *cellLooks) [4]*image.NRGBA {
	g := &ground{w: w, c: c, light: newLightMap(w, c), marks: roadMarks(w, c), mixed: make([]bool, world.MaskW*world.MaskH)}
	for j := range world.MaskH {
		for i := range world.MaskW {
			g.mixed[j*world.MaskW+i] = c.open(i, j) && c.mixed(i, j)
		}
	}
	var out [4]*image.NRGBA
	for t := range 4 {
		out[t] = g.tile(t)
	}
	return out
}

// tile paints tile t (0 north-west, 1 north-east, 2 south-west, 3
// south-east).
func (g *ground) tile(t int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, tileW, tileH))
	ox, oy := (t%2)*tileW, (t/2)*tileH
	for ty := range tileH {
		row := img.Pix[ty*img.Stride:]
		for tx := range tileW {
			c := g.texel(ox+tx, oy+ty)
			row[4*tx], row[4*tx+1], row[4*tx+2], row[4*tx+3] = c.R, c.G, c.B, 255
		}
	}
	return img
}

// texel is the ground's colour at map pixel (x, y), lit.
func (g *ground) texel(x, y int) color.NRGBA {
	i, j := x/world.MaskCell, y/world.MaskCell
	lk := g.c.at(i, j)
	n := noise(x>>1, y>>1)
	switch {
	case lk == lookBuilding:
		return underBld
	case lk < lookOpen:
		return shadeCol(stoneCol, 0.6+0.08*n)
	}
	fx, fy := x-i*world.MaskCell, y-j*world.MaskCell
	if g.gutter(i, j, fx, fy) {
		return g.lit(gutterCol, x, y)
	}
	k := world.ShapeKind(lk - lookOpen)
	if g.mixed[j*world.MaskW+i] {
		// Where open kinds meet (the roundabout's rim, a plaza's edge) the
		// paving follows the shapes pixel by pixel, not the 4 px cells: the
		// cells' steps showed as a staircase round 宵夜圓環. Where open
		// meets closed, the cells stay the truth.
		if s := g.w.ShapeAt(world.PX(float64(x)+0.5, float64(y)+0.5)); s >= 0 {
			k = g.w.Shapes[s].Kind
		}
	}
	col := paving(k, x, y, n)
	if mc, ok := g.markAt(k, x, y); ok {
		col = mc
	}
	tn := halfTint[min(int(g.c.half[j*world.MaskW+i]), 2)]
	if k == world.ShapeStreet || k == world.ShapeRamp {
		tn = [3]float64{1 + (tn[0]-1)*0.3, 1 + (tn[1]-1)*0.3, 1 + (tn[2]-1)*0.3}
	}
	col = color.NRGBA{tintCh(col.R, tn[0]), tintCh(col.G, tn[1]), tintCh(col.B, tn[2]), 255}
	return g.lit(col, x, y)
}

// gutter is whether a texel is the dark gutter line along a kerb: the
// outer px of an open cell beside a closed one.
func (g *ground) gutter(i, j, fx, fy int) bool {
	return (fx == 0 && !g.c.open(i-1, j)) || (fx == world.MaskCell-1 && !g.c.open(i+1, j)) ||
		(fy == 0 && !g.c.open(i, j-1)) || (fy == world.MaskCell-1 && !g.c.open(i, j+1))
}

// lit is col under the night light at (x, y).
func (g *ground) lit(col color.NRGBA, x, y int) color.NRGBA {
	l := g.light.at(float64(x)+0.5, float64(y)+0.5)
	f := func(v uint8, k float64) uint8 { return uint8(math.Min(255, float64(v)*k+0.5)) }
	return color.NRGBA{f(col.R, l[0]), f(col.G, l[1]), f(col.B, l[2]), 255}
}

// paving is the pattern of each walkable kind.
func paving(k world.ShapeKind, x, y int, n float64) color.NRGBA {
	base := groundBase[k]
	col := shadeCol(base, 0.94+0.1*n)
	switch k {
	case world.ShapeStreet, world.ShapeRamp:
		if p := noise(x>>4, y>>4); p > 0.9 { // patched asphalt
			col = shadeCol(col, 0.9)
		}
	case world.ShapePlaza:
		col = tiles(col, x, y, 32, 1, 0.82, 1.05)
	case world.ShapeClearing:
		col = tiles(col, x, y, 16, 1, 0.8, 1.06)
	case world.ShapeAlley:
		if noise(x>>3, y>>3) > 0.86 {
			col = shadeCol(col, 0.82)
		}
	case world.ShapeMarket, world.ShapeMarketPlaza:
		bx := (x + (y/8)*6) % 16
		if y%8 == 0 || bx == 0 {
			col = shadeCol(col, 0.72)
		} else if noise(x>>2, y>>2) > 0.93 {
			col = shadeCol(col, 0.78) // grease
		}
	case world.ShapeRoundabout:
		r := math.Hypot(float64(x)-1280, float64(y)-720)
		a := math.Atan2(float64(y)-720, float64(x)-1280)
		if int(r)%16 == 0 || math.Mod(a*r/10+100, 2.2) < 0.18 {
			col = shadeCol(col, 0.8)
		}
		if r < 40 {
			col = mix(col, rgb(0xb89060), 0.5)
		}
	}
	return col
}

// tiles is a grid of size px slabs with dark joints w px wide, every
// other slab a little lighter.
func tiles(col color.NRGBA, x, y, size, w int, joint, alt float64) color.NRGBA {
	if x%size < w || y%size < w {
		return shadeCol(col, joint)
	}
	if (x/size+y/size)%2 == 0 {
		return shadeCol(col, alt)
	}
	return col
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

// groundMeshes is the flat ground: per region chunk and tile a grid of
// GroundSplit x GroundSplit quads at Y = 0, mapped onto its tile. Tetra3D
// maps textures without perspective correction unless its camera is told
// to, and across a quad ten units deep the paint then drifts by about
// half a unit from the geometry (a kerb line 20 px off its kerb); quads
// under three units deep keep it to a few px either way. Its Source is
// SrcGround with the tile's index, which is how scene3d knows which of
// Scene.Ground it shows.
func groundMeshes() []Mesh {
	var out []Mesh
	cw, cd := lotW*world.PxPerUnit, lotD*world.PxPerUnit
	ox, oz := (chunkX0+world.WorldW/2/world.PxPerUnit)*world.PxPerUnit, (chunkZ0+float64(world.WorldH)/2/world.PxPerUnit)*world.PxPerUnit
	white := color.NRGBA{255, 255, 255, 255}
	for t := range 4 {
		tx0, ty0 := float64((t%2)*tileW), float64((t/2)*tileH)
		uv := func(x, y float64) [2]float32 {
			return [2]float32{float32((x - tx0) / tileW), float32((y - ty0) / tileH)}
		}
		for r := range lotRows {
			for q := range lotCols {
				x0, x1 := math.Max(tx0, ox+float64(q)*cw), math.Min(tx0+tileW, ox+float64(q+1)*cw)
				y0, y1 := math.Max(ty0, oz+float64(r)*cd), math.Min(ty0+tileH, oz+float64(r+1)*cd)
				if x1 <= x0 || y1 <= y0 {
					continue
				}
				m := newMesh(fmt.Sprintf("ground_t%d_c%02d", t, r*lotCols+q), ClassGround, Source{SrcGround, uint16(t)})
				for b := range GroundSplit {
					for a := range GroundSplit {
						qx0, qx1 := x0+(x1-x0)*float64(a)/GroundSplit, x0+(x1-x0)*float64(a+1)/GroundSplit
						qy0, qy1 := y0+(y1-y0)*float64(b)/GroundSplit, y0+(y1-y0)*float64(b+1)/GroundSplit
						i := m.vert(at(qx0, qy0, 0), uv(qx0, qy0), white)
						m.vert(at(qx1, qy0, 0), uv(qx1, qy0), white)
						m.vert(at(qx1, qy1, 0), uv(qx1, qy1), white)
						m.vert(at(qx0, qy1, 0), uv(qx0, qy1), white)
						// Counter-clockwise from above (Y up, Z south).
						m.Idx = append(m.Idx, i+3, i+2, i+1, i+3, i+1, i)
					}
				}
				out = append(out, *m)
			}
		}
	}
	return out
}
