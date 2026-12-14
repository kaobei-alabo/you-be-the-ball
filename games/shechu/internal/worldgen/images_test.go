package worldgen

import (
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
	if s.Minimap.NRGBAAt(1000/20, 170/20) == miniBlock || s.Minimap.NRGBAAt(1000/20, 40/20) != miniBlock {
		t.Error("the minimap does not follow the mask")
	}
}
