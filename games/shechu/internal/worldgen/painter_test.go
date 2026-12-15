package worldgen

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
)

// TestPainterMatchesDepth: Tetra3D draws a batch's triangles without
// testing them against each other (the last one at a pixel wins) and
// depth-tests only between draws (piece.go). This renders the static world
// from game cameras all over the map both ways, as Tetra3D does (batch by
// batch, painter's order inside) and with a true depth buffer, and counts
// the pixels whose colour differs. Coplanar details (windows, signs) count
// as in front of their wall in both.
func TestPainterMatchesDepth(t *testing.T) {
	_, s := testScene(t)
	batches := sceneBatches(s)
	cams := camSweep()
	step := 3
	if testing.Short() {
		step = 23
	}
	const w, h = 384, 168
	total, bad, worst, worstAt := 0, 0, 0, 0
	var worstImg *image.NRGBA
	for k := 0; k < len(cams); k += step {
		c := gameCam(cams[k][0], cams[k][1])
		ref := newSoftRender(c, w, h)
		ref.depthAll(batches)
		got := newSoftRender(c, w, h)
		got.painter(batches)
		n := 0
		for p := range ref.col {
			if ref.col[p] != got.col[p] {
				n++
			}
		}
		total += w * h
		bad += n
		if n > worst {
			worst, worstAt = n, k
			worstImg = diffImage(ref, got)
		}
	}
	share := float64(bad) / float64(total)
	t.Logf("painter vs depth: %.3f%% of pixels differ; worst camera (%.0f, %.0f) %d pixels",
		100*share, cams[worstAt][0], cams[worstAt][1], worst)
	if worstImg != nil {
		writePNG(t, "worldgen-painter-diff.png", worstImg)
	}
	if share > MaxPainterShare {
		t.Errorf("%.3f%% of pixels drawn wrong by the painter's order, more than %.2f%%", 100*share, 100*MaxPainterShare)
	}
	if float64(worst)/(w*h) > MaxPainterWorst {
		t.Errorf("the worst camera has %.2f%% of its pixels wrong, more than %.2f%%", 100*float64(worst)/(w*h), 100*MaxPainterWorst)
	}
}

// The painter test's limits: overall, and at the worst camera.
const (
	MaxPainterShare = 0.002
	MaxPainterWorst = 0.01
)

// sceneBatches is the scene as scene3d draws it: one batch per (chunk,
// layer) of Scene.Meshes in order, one per ground tile, one per building.
func sceneBatches(s *Scene) [][]*Mesh {
	type key struct{ chunk, layer, tex int }
	idx := map[key]int{}
	var out [][]*Mesh
	for i := range s.Meshes {
		m := &s.Meshes[i]
		k := key{m.Chunk, int(m.Class), -1}
		if m.Class == ClassSkirt {
			k.layer = int(ClassSolid)
		}
		if m.Class == ClassGround {
			k = key{-1, 0, int(m.Src.Index)}
		}
		j, ok := idx[k]
		if !ok {
			j = len(out)
			idx[k] = j
			out = append(out, nil)
		}
		out[j] = append(out[j], m)
	}
	for i := range s.Buildings {
		var b []*Mesh
		for k := range s.Buildings[i].Intact {
			b = append(b, &s.Buildings[i].Intact[k])
		}
		out = append(out, b)
	}
	return out
}

// softRender is a small software rasteriser of the game camera: a colour
// and a depth (1/distance, larger is nearer) per pixel.
type softRender struct {
	w, h int
	col  []color.NRGBA
	inv  []float64
	cam  CamSpot
	ex   [3]float64
	p    float64
	tv   float64
}

func newSoftRender(c CamSpot, w, h int) *softRender {
	p := c.Pitch * math.Pi / 180
	r := &softRender{w: w, h: h, col: make([]color.NRGBA, w*h), inv: make([]float64, w*h), cam: c, p: p,
		tv: math.Tan(c.FovY * math.Pi / 360)}
	r.ex = [3]float64{float64(unitX(c.FX)), c.Dist * math.Sin(p), float64(unitZ(c.FY)) + c.Dist*math.Cos(p)}
	return r
}

// proj is vertex v on the picture: x, y px and the distance along the view.
func (r *softRender) proj(v V3) (sx, sy, d float64) {
	dx, dy, dz := float64(v.X)-r.ex[0], float64(v.Y)-r.ex[1], float64(v.Z)-r.ex[2]
	d = -math.Sin(r.p)*dy - math.Cos(r.p)*dz
	u := math.Cos(r.p)*dy - math.Sin(r.p)*dz
	sx = (dx/(d*r.tv*r.cam.Aspect) + 1) / 2 * float64(r.w)
	sy = (1 - u/(d*r.tv)) / 2 * float64(r.h)
	return
}

// tri rasterises one triangle of m: with test, only where nearer than
// test's depth (ties to the later triangle); it writes into col and inv.
func (r *softRender) tri(m *Mesh, q int, test []float64, depthTest bool) {
	var p [3][3]float64
	for k := range 3 {
		x, y, d := r.proj(m.Pos[m.Idx[q+k]])
		if d < viewNear {
			return
		}
		p[k] = [3]float64{x, y, 1 / d}
	}
	area := (p[1][0]-p[0][0])*(p[2][1]-p[0][1]) - (p[2][0]-p[0][0])*(p[1][1]-p[0][1])
	if area >= 0 { // back face (screen y down: a front face is counter-clockwise on the picture)
		return
	}
	x0 := max(0, int(math.Floor(min(p[0][0], p[1][0], p[2][0]))))
	x1 := min(r.w-1, int(math.Ceil(max(p[0][0], p[1][0], p[2][0]))))
	y0 := max(0, int(math.Floor(min(p[0][1], p[1][1], p[2][1]))))
	y1 := min(r.h-1, int(math.Ceil(max(p[0][1], p[1][1], p[2][1]))))
	c := m.Col[m.Idx[q]]
	if m.Class == ClassGround {
		c = color.NRGBA{1, 2, 3, 255}
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			b0 := ((p[1][0]-px)*(p[2][1]-py) - (p[2][0]-px)*(p[1][1]-py)) / area
			b1 := ((p[2][0]-px)*(p[0][1]-py) - (p[0][0]-px)*(p[2][1]-py)) / area
			b2 := 1 - b0 - b1
			if b0 < 0 || b1 < 0 || b2 < 0 {
				continue
			}
			inv := b0*p[0][2] + b1*p[1][2] + b2*p[2][2]
			i := y*r.w + x
			if depthTest && inv < test[i]*(1-1e-5) {
				continue
			}
			r.col[i], r.inv[i] = c, inv
		}
	}
}

// depthAll draws every batch with a true depth buffer.
func (r *softRender) depthAll(bs [][]*Mesh) {
	for _, b := range bs {
		for _, m := range b {
			for q := 0; q < len(m.Idx); q += 3 {
				r.tri(m, q, r.inv, true)
			}
		}
	}
}

// painter draws as Tetra3D does: each batch tested against what earlier
// batches left, its own triangles in order, the last one winning.
func (r *softRender) painter(bs [][]*Mesh) {
	for _, b := range bs {
		prev := append([]float64(nil), r.inv...)
		for _, m := range b {
			for q := 0; q < len(m.Idx); q += 3 {
				r.tri(m, q, prev, true)
			}
		}
	}
}

// diffImage is the depth picture with the painter's wrong pixels in red.
func diffImage(ref, got *softRender) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, ref.w, ref.h))
	for i := range ref.col {
		c := ref.col[i]
		if c != got.col[i] {
			c = color.NRGBA{255, 0, 0, 255}
		}
		img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2], img.Pix[4*i+3] = c.R, c.G, c.B, 255
	}
	return img
}

var _ = fmt.Sprintf
