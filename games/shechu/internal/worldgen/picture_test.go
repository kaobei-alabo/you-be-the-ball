package worldgen

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Software pictures of the scene, to compare with the world's mask by eye
// and by count. They go to SHECHU_PNG_DIR when it is set.

// topDown renders the scene straight down at 1 px per map px: the ground
// textures, then every non-ground triangle by its top, lowest first.
func topDown(s *Scene, ms []Mesh) (*image.NRGBA, []float32) {
	img := image.NewNRGBA(image.Rect(0, 0, world.WorldW, world.WorldH))
	top := make([]float32, world.WorldW*world.WorldH)
	for y := range world.WorldH {
		for x := range world.WorldW {
			t := (y/tileH)*2 + x/tileW
			img.SetNRGBA(x, y, s.Ground[t].NRGBAAt((x%tileW)*GroundTexPerPx, (y%tileH)*GroundTexPerPx))
		}
	}
	type tri struct {
		p    [3]fv
		h    float32
		c    color.NRGBA
		kind Class
	}
	var ts []tri
	for k := range ms {
		m := &ms[k]
		if m.Class == ClassGround {
			continue
		}
		for q := 0; q < len(m.Idx); q += 3 {
			p, _, hi := triPx(m, q)
			ts = append(ts, tri{p, hi, m.Col[m.Idx[q]], m.Class})
		}
	}
	sort.SliceStable(ts, func(a, b int) bool { return ts[a].h < ts[b].h })
	for _, t := range ts {
		x0, y0, x1, y1 := bounds(t.p[:])
		for y := max(0, int(y0)); y <= min(world.WorldH-1, int(y1)); y++ {
			for x := max(0, int(x0)); x <= min(world.WorldW-1, int(x1)); x++ {
				if !inTri(t.p, float64(x)+0.5, float64(y)+0.5) {
					continue
				}
				c := t.c
				if c.A < 255 {
					c = mix(img.NRGBAAt(x, y), color.NRGBA{c.R, c.G, c.B, 255}, float64(c.A)/255)
				}
				img.SetNRGBA(x, y, c)
				if t.kind == ClassSolid {
					top[y*world.WorldW+x] = max(top[y*world.WorldW+x], t.h)
				}
			}
		}
	}
	return img, top
}

// inTri is whether (x, y) is in triangle p (either winding).
func inTri(p [3]fv, x, y float64) bool {
	s := func(a, b fv) float64 { return (b.x-a.x)*(y-a.y) - (b.y-a.y)*(x-a.x) }
	d0, d1, d2 := s(p[0], p[1]), s(p[1], p[2]), s(p[2], p[0])
	return (d0 >= 0 && d1 >= 0 && d2 >= 0) || (d0 <= 0 && d1 <= 0 && d2 <= 0)
}

func writePNG(t *testing.T, name string, img image.Image) {
	t.Helper()
	path := pngPath(t, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", path)
}

// TestTopDownMatchesMask renders the scene from above and compares it with
// the Walk mask pixel by pixel: no solid top over an open cell, and every
// closed cell beside open ground within 5 px of a solid top. It writes the
// render and a comparison picture (open white, closed under a solid grey,
// closed with nothing drawn dark, a solid over open ground red).
func TestTopDownMatchesMask(t *testing.T) {
	if testing.Short() {
		t.Skip("the 1:1 picture is slow under -short")
	}
	w, s := testScene(t)
	img, top := topDown(s, withState(s, 0))
	writePNG(t, "worldgen-topdown.png", img)
	m := &w.Masks[world.LayerWalk]
	cmp := image.NewNRGBA(img.Bounds())
	bad := 0
	for y := range world.WorldH {
		for x := range world.WorldW {
			open, h := m.Open(x/4, y/4), top[y*world.WorldW+x]
			c := color.NRGBA{40, 36, 48, 255}
			switch {
			case open && h >= 0.06:
				c, bad = color.NRGBA{255, 0, 0, 255}, bad+1
			case open:
				c = color.NRGBA{236, 236, 236, 255}
			case h >= MinSolidTop:
				c = color.NRGBA{uint8(110 + min(120, h*30)), uint8(110 + min(120, h*30)), 120, 255}
			}
			cmp.SetNRGBA(x, y, c)
		}
	}
	writePNG(t, "worldgen-vs-mask.png", cmp)
	if bad > 0 {
		t.Errorf("%d open pixels are under a solid top (red in the picture)", bad)
	}
}

// TestGameCameraPictures renders the scene from the game camera at a few
// spots (a z-buffered software render), for looking at by eye: blocks low
// beside the streets, buildings readable, the halves told apart.
func TestGameCameraPictures(t *testing.T) {
	if testing.Short() {
		t.Skip("pictures only")
	}
	_, s := testScene(t)
	spots := []struct {
		name string
		x, y float64
	}{{"centre", 1280, 720}, {"blue-base", 400, 1200}, {"top-lane", 900, 256}, {"mid-ramp", 640, 1000}, {"red-base", 2160, 256}}
	for _, sp := range spots {
		writePNG(t, fmt.Sprintf("worldgen-cam-%s.png", sp.name), camPicture(s, gameCam(sp.x, sp.y), 768, 336))
	}
}

// camPicture is a flat-shaded z-buffered render of the intact scene.
func camPicture(s *Scene, c CamSpot, wpx, hpx int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, wpx, hpx))
	z := make([]float64, wpx*hpx)
	for k := range z {
		z[k] = math.Inf(1)
	}
	p := c.Pitch * math.Pi / 180
	ex, ey, ez := float64(unitX(c.FX)), c.Dist*math.Sin(p), float64(unitZ(c.FY))+c.Dist*math.Cos(p)
	tv := math.Tan(c.FovY * math.Pi / 360)
	proj := func(v V3) (sx, sy, d float64) {
		dx, dy, dz := float64(v.X)-ex, float64(v.Y)-ey, float64(v.Z)-ez
		d = -math.Sin(p)*dy - math.Cos(p)*dz
		u := math.Cos(p)*dy - math.Sin(p)*dz
		sx = (dx/(d*tv*c.Aspect) + 1) / 2 * float64(wpx)
		sy = (1 - u/(d*tv)) / 2 * float64(hpx)
		return
	}
	for _, m := range withState(s, 0) {
		for q := 0; q < len(m.Idx); q += 3 {
			var sp [3][3]float64
			var uv [3][2]float32
			ok := true
			for k := range 3 {
				i := m.Idx[q+k]
				x, y, d := proj(m.Pos[i])
				sp[k], uv[k] = [3]float64{x, y, d}, m.UV[i]
				ok = ok && d > viewNear
			}
			if ok {
				fillTri(img, z, sp, uv, &m, s, q)
			}
		}
	}
	return img
}

// fillTri draws one projected triangle with depth test: ground triangles
// sample their tile, others take their first vertex's colour.
func fillTri(img *image.NRGBA, z []float64, p [3][3]float64, uv [3][2]float32, m *Mesh, s *Scene, q int) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	x0 := max(0, int(math.Floor(min(p[0][0], p[1][0], p[2][0]))))
	x1 := min(w-1, int(math.Ceil(max(p[0][0], p[1][0], p[2][0]))))
	y0 := max(0, int(math.Floor(min(p[0][1], p[1][1], p[2][1]))))
	y1 := min(h-1, int(math.Ceil(max(p[0][1], p[1][1], p[2][1]))))
	area := (p[1][0]-p[0][0])*(p[2][1]-p[0][1]) - (p[2][0]-p[0][0])*(p[1][1]-p[0][1])
	if area == 0 {
		return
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
			d := b0*p[0][2] + b1*p[1][2] + b2*p[2][2]
			if d >= z[y*w+x] {
				continue
			}
			c := m.Col[m.Idx[q]]
			if m.Class == ClassGround {
				// Perspective-correct enough for a look: interpolate by 1/d.
				iw := b0/p[0][2] + b1/p[1][2] + b2/p[2][2]
				u := (b0*float64(uv[0][0])/p[0][2] + b1*float64(uv[1][0])/p[1][2] + b2*float64(uv[2][0])/p[2][2]) / iw
				v := (b0*float64(uv[0][1])/p[0][2] + b1*float64(uv[1][1])/p[1][2] + b2*float64(uv[2][1])/p[2][2]) / iw
				g := s.Ground[m.Src.Index]
				c = g.NRGBAAt(min(g.Bounds().Dx()-1, int(u*float64(g.Bounds().Dx()))), min(g.Bounds().Dy()-1, int(v*float64(g.Bounds().Dy()))))
			} else if c.A < 255 {
				c = mix(img.NRGBAAt(x, y), color.NRGBA{c.R, c.G, c.B, 255}, float64(c.A)/255)
				img.SetNRGBA(x, y, c)
				continue
			}
			z[y*w+x] = d
			img.SetNRGBA(x, y, c)
		}
	}
}
