package courtgen

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"you-be-the-ball-cpn/internal/sim"
)

func set(cs ...[]color.RGBA) map[color.RGBA]bool {
	m := map[color.RGBA]bool{}
	for _, c := range cs {
		for _, v := range c {
			m[v] = true
		}
	}
	return m
}

func TestGenerateSize(t *testing.T) {
	if got := Generate(sim.Court).Bounds(); got != image.Rect(0, 0, sim.ScreenW, sim.ScreenH) {
		t.Fatalf("size %v, want %dx%d", got, sim.ScreenW, sim.ScreenH)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	a, b := Generate(sim.Court), Generate(sim.Court)
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("two runs produced different images")
	}
}

func TestPanelsUsePanelPalette(t *testing.T) {
	img := Generate(sim.Court)
	pal := set(PanelColours())
	for _, r := range []sim.Rect{sim.Court.HUD, sim.Court.Roster} {
		ir := irect(r)
		for y := ir.Min.Y; y < ir.Max.Y; y++ {
			for x := ir.Min.X; x < ir.Max.X; x++ {
				if c := img.RGBAAt(x, y); !pal[c] {
					t.Fatalf("panel pixel (%d,%d) = %v", x, y, c)
				}
			}
		}
		if c := img.RGBAAt(ir.Min.X+10, ir.Min.Y+4); c != Panel.Mid {
			t.Errorf("panel body = %v, want %v", c, Panel.Mid)
		}
	}
}

func TestDesksOnlyInsideDeskRects(t *testing.T) {
	l := sim.Court
	img := Generate(l)
	wood := set(DeskColours())
	inDesk := func(x, y int) bool {
		p := image.Pt(x, y)
		for _, o := range l.Out {
			for _, d := range o.Desks {
				if p.In(irect(d)) {
					return true
				}
			}
		}
		return false
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if wood[img.RGBAAt(x, y)] && !inDesk(x, y) && !inMargin(l, x, y) {
				t.Fatalf("desk colour %v outside the desk bands at (%d,%d)", img.RGBAAt(x, y), x, y)
			}
		}
	}
	for _, g := range l.Gaps {
		gr := irect(g)
		for y := gr.Min.Y; y < gr.Max.Y; y++ {
			for x := gr.Min.X; x < gr.Max.X; x++ {
				if wood[img.RGBAAt(x, y)] {
					t.Fatalf("desk colour in gap at (%d,%d)", x, y)
				}
			}
		}
	}
	// Every desk band is mostly wood.
	for _, o := range l.Out {
		for _, d := range o.Desks {
			dr, n := irect(d), 0
			for y := dr.Min.Y; y < dr.Max.Y; y++ {
				for x := dr.Min.X; x < dr.Max.X; x++ {
					if wood[img.RGBAAt(x, y)] {
						n++
					}
				}
			}
			if n*3 < dr.Dx()*dr.Dy() {
				t.Errorf("desk %v: only %d of %d px are wood", dr, n, dr.Dx()*dr.Dy())
			}
		}
	}
}

// inMargin is the floor strip beside the court where the bookshelf (whose
// frame is desk-face wood) stands.
func inMargin(l sim.Layout, x, y int) bool {
	return x < int(l.Out[0].Desks[1].X) || x >= int(l.Out[1].Desks[1].Right())
}

func TestInnerCourtIsCarpetWithM(t *testing.T) {
	l := sim.Court
	img := Generate(l)
	in := irect(l.Inner)
	carpet := set(CarpetA.Colours(), CarpetB.Colours(), CarpetBorder.Colours(), Tape.Colours(), MarkM.Colours())
	shadowed := 0
	mark := 0
	for y := in.Min.Y; y < in.Max.Y; y++ {
		for x := in.Min.X; x < in.Max.X; x++ {
			c := img.RGBAAt(x, y)
			switch {
			case c == MarkM.Mid || c == MarkM.Light:
				mark++
			case !carpet[c]:
				shadowed++ // desk drop shadow along the edge
			}
		}
	}
	if mark < 1000 {
		t.Errorf("only %d M pixels in the inner court", mark)
	}
	if shadowed > 2*(in.Dx()+in.Dy())*2 {
		t.Errorf("%d non-carpet pixels inside the inner court", shadowed)
	}
	ctr := image.Pt((in.Min.X+in.Max.X)/2, (in.Min.Y+in.Max.Y)/2)
	if m := markRect(in); !ctr.In(m) || !m.In(in.Inset(carpetBorder)) {
		t.Errorf("M %v not centred inside the court %v", m, in)
	}
}

func TestGapsHaveHazardTape(t *testing.T) {
	img := Generate(sim.Court)
	for _, g := range sim.Court.Gaps {
		gr, n := irect(g), 0
		for y := gr.Min.Y; y < gr.Max.Y; y++ {
			for x := gr.Min.X; x < gr.Max.X; x++ {
				if img.RGBAAt(x, y) == HazardY {
					n++
				}
			}
		}
		if n < gr.Dx() {
			t.Errorf("gap %v has only %d hazard-tape pixels", gr, n)
		}
	}
}
