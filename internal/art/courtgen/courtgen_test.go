package courtgen

import (
	"image"
	"testing"

	"you-be-the-ball-cpn/internal/sim"
)

func TestGenerateMatchesGeometry(t *testing.T) {
	l := sim.Court
	img := Generate(l)
	if got := img.Bounds(); got != image.Rect(0, 0, sim.ScreenW, sim.ScreenH) {
		t.Fatalf("size %v", got)
	}
	// HUD and roster strips are plain panels (interior, away from edges).
	for _, r := range []sim.Rect{l.HUD, l.Roster} {
		for y := int(r.Y) + 2; y < int(r.Bottom())-2; y++ {
			for x := 0; x < sim.ScreenW; x++ {
				if img.RGBAAt(x, y) != PanelCol {
					t.Fatalf("panel pixel (%d,%d) = %v", x, y, img.RGBAAt(x, y))
				}
			}
		}
	}
	// Gaps carry no desk wood.
	wood := map[[4]uint8]bool{}
	for _, c := range [][4]uint8{
		{WoodTop.R, WoodTop.G, WoodTop.B, 255}, {WoodGrain.R, WoodGrain.G, WoodGrain.B, 255},
		{WoodLip.R, WoodLip.G, WoodLip.B, 255}, {WoodEdge.R, WoodEdge.G, WoodEdge.B, 255},
	} {
		wood[c] = true
	}
	for _, g := range l.Gaps {
		for y := int(g.Y); y < int(g.Bottom()); y++ {
			for x := int(g.X) + 1; x < int(g.Right())-1; x++ {
				c := img.RGBAAt(x, y)
				if wood[[4]uint8{c.R, c.G, c.B, c.A}] {
					t.Fatalf("desk colour in gap at (%d,%d)", x, y)
				}
			}
		}
	}
	// Every desk strip is wood at its centre; inner court is carpet.
	for _, o := range l.Out {
		for _, d := range o.Desks {
			c := img.RGBAAt(int(d.X+2), int(d.Y+2))
			if !wood[[4]uint8{c.R, c.G, c.B, c.A}] {
				t.Errorf("desk %v corner is %v, not wood", d, c)
			}
		}
	}
	in := l.Inner
	if c := img.RGBAAt(int(in.X)+8, int(in.Y)+8); c != CarpetA && c != CarpetB {
		t.Errorf("inner corner = %v, not carpet", c)
	}
}

func TestMarkMPresentAtCentre(t *testing.T) {
	img := Generate(sim.Court)
	c := sim.Court.Inner.Center()
	found := false
	for dy := -50; dy < 50 && !found; dy++ {
		for dx := -80; dx < 80; dx++ {
			if img.RGBAAt(int(c.X)+dx, int(c.Y)+dy) == MarkM {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no M pixels in the inner court")
	}
}
