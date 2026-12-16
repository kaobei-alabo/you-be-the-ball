package worldgen

import (
	"image/color"
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestImages: the ground tiles, the minimap and the atlas have their sizes,
// and the paint follows the mask: open street, kerb stone and the halves
// are told apart.
func TestImages(t *testing.T) {
	w, s := testScene(t)
	for k, g := range s.Ground {
		if g == nil || g.Bounds().Dx() != tileW*GroundTexPerPx || g.Bounds().Dy() != tileH*GroundTexPerPx {
			t.Fatalf("ground tile %d has the wrong size", k)
		}
	}
	if s.Minimap.Bounds().Dx() != MinimapW || s.Minimap.Bounds().Dy() != MinimapH || s.Atlas.Bounds().Dx() != AtlasSize {
		t.Fatal("minimap or atlas has the wrong size")
	}
	ground := func(x, y int) [3]uint8 {
		c := s.Ground[(y/tileH)*2+x/tileW].NRGBAAt((x%tileW)*GroundTexPerPx, (y%tileH)*GroundTexPerPx)
		return [3]uint8{c.R, c.G, c.B}
	}
	m := &w.Masks[world.LayerWalk]
	if !m.Open(1000/4, 170/4) || m.Open(1000/4, 60/4) {
		t.Fatal("test points moved: (1000,170) should be the top lane, (1000,60) the border")
	}
	street, border := ground(1001, 171), ground(1001, 61)
	if street == border {
		t.Error("street and closed ground are painted alike")
	}
	// The same plaza kind on both halves: 員工廣場 and its red twin.
	if ground(300, 1100) == ground(2560-300, 1440-1100) {
		t.Error("the two halves' plazas are painted alike")
	}
	for k := range w.Buildings {
		b := &w.Buildings[k]
		x0, y0, x1, y1 := footPx(b.Box)
		c := s.Minimap.NRGBAAt(int((x0+x1)/2/20), int((y0+y1)/2/20))
		if c != teamCol[b.Team] {
			t.Errorf("building %d is %v on the minimap, want its team colour", k, c)
		}
	}
	if s.Minimap.NRGBAAt(1000/20, 170/20) == miniHalf[1] || s.Minimap.NRGBAAt(1000/20, 40/20) != miniHalf[1] {
		t.Error("the minimap does not follow the mask")
	}
}

// TestSignsCarryText: with the font, the atlas holds sign text and the
// signs show it (a road sign's board, a building's name, a stall's name);
// without it, the same signs are plain boards on the white texel.
func TestSignsCarryText(t *testing.T) {
	w, s := testScene(t)
	textured := func(s *Scene, src Source) bool {
		for _, m := range everyMesh(s) {
			if m.Src != src {
				continue
			}
			for _, uv := range m.UV {
				if uv != whiteUV {
					return true
				}
			}
		}
		return false
	}
	var sign, stall uint16
	for _, p := range w.Props {
		switch {
		case p.Kind == world.PropKindSign && sign == 0 && textured(s, Source{SrcProp, p.ID}):
			sign = p.ID
		case p.Kind == world.PropKindStall && stall == 0 && textured(s, Source{SrcProp, p.ID}):
			stall = p.ID
		}
	}
	srcs := []Source{{SrcProp, sign}, {SrcProp, stall}, {SrcBuilding, uint16(world.HQ(world.TeamBlue))}}
	for _, src := range srcs {
		if !textured(s, src) {
			t.Errorf("%v shows no text", src)
		}
	}
	plain, err := Build(w, Options{Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range srcs {
		if textured(plain, src) {
			t.Errorf("without a font %v still samples text", src)
		}
	}
	if c := s.Atlas.NRGBAAt(1, 1); c != (color.NRGBA{255, 255, 255, 255}) {
		t.Errorf("the atlas's white corner is %v", c)
	}
}

// TestTextFacesTheCamera: every triangle that samples text (not the white
// corner) faces the camera from the south, or lies flat (a name on a
// roof): letters on a board turned away break up into scattered texels
// under nearest filtering (the look review of M3), so such boards and
// shop bands are plain.
func TestTextFacesTheCamera(t *testing.T) {
	_, s := testScene(t)
	bad := map[Source]int{}
	for _, m := range everyMesh(s) {
		if m.Src.Kind == SrcSkirt {
			continue // the far city's windows, a few screen px a texel: no letters to break up
		}
		for k := 0; k+2 < len(m.Idx); k += 3 {
			a, b, c := m.Idx[k], m.Idx[k+1], m.Idx[k+2]
			if int(c) >= len(m.UV) || m.UV[a] == whiteUV && m.UV[b] == whiteUV && m.UV[c] == whiteUV {
				continue
			}
			n := cross3(sub3(m.Pos[b], m.Pos[a]), sub3(m.Pos[c], m.Pos[a]))
			l := math.Sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])
			hz := math.Hypot(n[0], n[2])
			if l == 0 || hz < 0.3*l {
				continue // flat enough: seen from above
			}
			if math.Abs(n[2])/hz < FasciaFaceCam-0.02 {
				bad[m.Src]++
			}
		}
	}
	for src, n := range bad {
		t.Errorf("%v: %d text triangles turned away from the camera", src, n)
	}
}
