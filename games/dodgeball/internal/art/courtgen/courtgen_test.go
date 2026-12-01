package courtgen

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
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

// court is generated once: every test below only reads it.
var court = Generate(sim.Court)

func deskRects(l sim.Layout) []image.Rectangle {
	var out []image.Rectangle
	for _, o := range l.Out {
		for _, d := range o.Desks {
			out = append(out, irect(d))
		}
	}
	return out
}

func inAny(p image.Point, rs []image.Rectangle) bool {
	for _, r := range rs {
		if p.In(r) {
			return true
		}
	}
	return false
}

func TestGenerateSize(t *testing.T) {
	if got := court.Bounds(); got != image.Rect(0, 0, sim.ScreenW, sim.ScreenH) {
		t.Fatalf("size %v, want %dx%d", got, sim.ScreenW, sim.ScreenH)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	if !bytes.Equal(court.Pix, Generate(sim.Court).Pix) {
		t.Fatal("two runs produced different images")
	}
}

func TestPanelsUsePanelPalette(t *testing.T) {
	pal := set(PanelColours())
	for _, r := range []sim.Rect{sim.Court.HUD, sim.Court.Roster} {
		ir := irect(r)
		for y := ir.Min.Y; y < ir.Max.Y; y++ {
			for x := ir.Min.X; x < ir.Max.X; x++ {
				if c := court.RGBAAt(x, y); !pal[c] {
					t.Fatalf("panel pixel (%d,%d) = %v", x, y, c)
				}
			}
		}
		checks := []struct {
			p    image.Point
			want color.RGBA
		}{
			{ir.Min, Panel.Edge},
			{ir.Min.Add(image.Pt(5, 1)), Panel.Light},
			{ir.Max.Sub(image.Pt(5, 2)), Panel.Edge},
			{ir.Min.Add(image.Pt(10, 4)), Panel.Mid},
			{ir.Max.Sub(image.Pt(10, 5)), Panel.Dark},
		}
		for _, c := range checks {
			if got := court.RGBAAt(c.p.X, c.p.Y); got != c.want {
				t.Errorf("panel %v at %v = %v, want %v", ir, c.p, got, c.want)
			}
		}
	}
}

func TestDeskWoodOnlyInsideDeskRects(t *testing.T) {
	l := sim.Court
	wood := set(DeskColours())
	rects := deskRects(l)
	b := court.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if wood[court.RGBAAt(x, y)] && !inAny(image.Pt(x, y), rects) {
				t.Fatalf("desk colour %v outside the desk bands at (%d,%d)", court.RGBAAt(x, y), x, y)
			}
		}
	}
	for _, r := range rects {
		n := 0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if wood[court.RGBAAt(x, y)] {
					n++
				}
			}
		}
		if n*4 < r.Dx()*r.Dy() {
			t.Errorf("desk band %v: only %d of %d px are wood", r, n, r.Dx()*r.Dy())
		}
	}
}

func TestGapsHaveNoDesksButHazardTape(t *testing.T) {
	wood := set(DeskColours())
	for _, g := range sim.Court.Gaps {
		gr, hazard := irect(g), 0
		for y := gr.Min.Y; y < gr.Max.Y; y++ {
			for x := gr.Min.X; x < gr.Max.X; x++ {
				c := court.RGBAAt(x, y)
				if wood[c] || c == outlineCol {
					t.Fatalf("desk or furniture pixel %v in gap at (%d,%d)", c, x, y)
				}
				if c == HazardY {
					hazard++
				}
			}
		}
		if hazard < gr.Dx() {
			t.Errorf("gap %v has only %d hazard-tape pixels", gr, hazard)
		}
		if c := court.RGBAAt((gr.Min.X+gr.Max.X)/2, (gr.Min.Y+gr.Max.Y)/2); !set(Mat.Colours())[c] {
			t.Errorf("gap %v centre = %v, want the entrance mat", gr, c)
		}
	}
}

func TestDeskLayoutStaysInBands(t *testing.T) {
	l := sim.Court
	desks := DeskLayout(l)
	inner := irect(l.Inner)
	if len(desks) < 20 {
		t.Fatalf("only %d desks", len(desks))
	}
	area := map[image.Rectangle]int{}
	for i, d := range desks {
		if !d.Rect.In(d.Band) {
			t.Errorf("desk %v outside its band %v", d.Rect, d.Band)
		}
		if d.Index != i {
			t.Errorf("desk %d has index %d", i, d.Index)
		}
		if d.Rect.Overlaps(inner) || inAny(d.Rect.Min, gapRects(l)) {
			t.Errorf("desk %v overlaps the court or a gap", d.Rect)
		}
		area[d.Band] += d.Rect.Dx() * d.Rect.Dy()
		if d.Corner {
			continue
		}
		chair := chairSprites[d.Seat][0].Bounds()
		at := chairPos(d, chair)
		if cr := chair.Add(at); !cr.In(d.Band) {
			t.Errorf("chair %v of desk %v leaves its band %v", cr, d.Rect, d.Band)
		}
		if chairOnCourtSide(d, chair, at) {
			t.Errorf("chair of desk %v is on the court side", d.Rect)
		}
	}
	for band, a := range area {
		long := max(band.Dx(), band.Dy())
		if want := (long - deskDepth) * deskDepth; a < want {
			t.Errorf("band %v: desks cover %d px, want >= %d", band, a, want)
		}
	}
}

// chairOnCourtSide reports whether the chair at (at, b) sits on the court side of d.
func chairOnCourtSide(d Desk, b image.Rectangle, at image.Point) bool {
	c := b.Add(at)
	switch d.Seat {
	case SeatN:
		return c.Min.Y > d.Rect.Min.Y
	case SeatS:
		return c.Max.Y < d.Rect.Max.Y
	case SeatW:
		return c.Min.X > d.Rect.Min.X
	}
	return c.Max.X < d.Rect.Max.X
}

func gapRects(l sim.Layout) []image.Rectangle {
	return []image.Rectangle{irect(l.Gaps[0]), irect(l.Gaps[1])}
}

func TestDeskAutotileAroundTheU(t *testing.T) {
	desks := DeskLayout(sim.Court)
	corners := 0
	for i, d := range desks {
		n := DeskNeighbours(desks, i)
		tl := Autotile(n)
		switch {
		case d.Corner && d.Seat == SeatN:
			corners++
			// The top corner joins the sideline run and the end-line run;
			// the court corner is its concave (inner) corner.
			want := map[sim.Side]bool{sim.SideLeft: tl.InnerSE && tl.RoundNW, sim.SideRight: tl.InnerSW && tl.RoundNE}
			side := sim.SideLeft
			if d.Rect.Min.X > sim.ScreenW/2 {
				side = sim.SideRight
			}
			if !want[side] || tl.Face {
				t.Errorf("top corner desk %v: tile %+v", d.Rect, tl)
			}
		case d.Seat == SeatN || d.Seat == SeatS:
			if !tl.Face {
				t.Errorf("sideline desk %v has no front face", d.Rect)
			}
		case !d.Corner:
			if tl.EdgeN || tl.Face {
				t.Errorf("end-line desk %v should join both neighbours: %+v", d.Rect, tl)
			}
		}
	}
	if corners != 2 {
		t.Errorf("%d top corner desks, want 2", corners)
	}
	// The run tips next to the gaps are open, rounded ends.
	for i, d := range desks {
		gap := d.Rect.Add(image.Pt(1, 0)).Overlaps(irect(sim.Court.Gaps[0])) ||
			d.Rect.Add(image.Pt(-1, 0)).Overlaps(irect(sim.Court.Gaps[0]))
		if gap {
			tl := Autotile(DeskNeighbours(desks, i))
			if !(tl.EdgeE && tl.RoundNE) && !(tl.EdgeW && tl.RoundNW) {
				t.Errorf("desk %v at the gap has no open end: %+v", d.Rect, tl)
			}
		}
	}
}

func TestInnerCourtIsCarpetWithCentredM(t *testing.T) {
	l := sim.Court
	in := irect(l.Inner)
	carpet := set(Carpet.Colours(), CarpetBorder.Colours(), Trim.Colours(), MarkM.Colours(), []color.RGBA{MarkStripe})
	other, mark, sx, sy := 0, 0, 0, 0
	for y := in.Min.Y; y < in.Max.Y; y++ {
		for x := in.Min.X; x < in.Max.X; x++ {
			c := court.RGBAAt(x, y)
			switch {
			case c == MarkM.Mid || c == MarkM.Light || c == MarkM.Dark || c == MarkStripe:
				mark++
				sx += x
				sy += y
			case !carpet[c]:
				other++ // desk and M drop shadows
			}
		}
	}
	if mark < 5000 {
		t.Fatalf("only %d M pixels in the inner court", mark)
	}
	cx, cy := float64(in.Min.X+in.Max.X)/2, float64(in.Min.Y+in.Max.Y)/2
	if mx := float64(sx) / float64(mark); mx < cx-2 || mx > cx+2 {
		t.Errorf("M centroid x = %.1f, want %.1f ± 2", mx, cx)
	}
	if my := float64(sy) / float64(mark); my < float64(in.Min.Y)+float64(in.Dy())/4 || my > cy+8 {
		t.Errorf("M centroid y = %.1f, court centre %.1f", my, cy)
	}
	if m := markRect(in); !m.In(in.Inset(fieldGap)) {
		t.Errorf("M %v not inside the carpet field of %v", m, in)
	}
	if limit := 6*(in.Dx()+in.Dy()) + 3*(markW+markH)*2; other > limit {
		t.Errorf("%d non-carpet pixels in the inner court, want <= %d", other, limit)
	}
}

// TestMarkDiagonalsAreSmooth checks every edge of the M moves at most one
// pixel from one row to the next: 45° steps, no staircase blocks.
func TestMarkDiagonalsAreSmooth(t *testing.T) {
	m := markMask()
	edges := func(row []bool) []int {
		var out []int
		for x := 1; x < len(row); x++ {
			if row[x] != row[x-1] {
				out = append(out, x)
			}
		}
		return out
	}
	prev := edges(m[0])
	for y := 1; y < markH; y++ {
		cur := edges(m[y])
		if len(cur) == len(prev) {
			for i := range cur {
				if d := abs(cur[i] - prev[i]); d > 1 {
					t.Fatalf("row %d: edge %d jumps %d px", y, i, d)
				}
			}
		}
		prev = cur
	}
	// Symmetric about the vertical axis.
	for y := 0; y < markH; y++ {
		for x := 0; x < markW/2; x++ {
			if m[y][x] != m[y][markW-1-x] {
				t.Fatalf("M not symmetric at (%d,%d)", x, y)
			}
		}
	}
}

func TestOutsideHasFloorWallAndProps(t *testing.T) {
	l := sim.Court
	wallY := int(l.HUD.Bottom()) + 1
	if c := court.RGBAAt(sim.ScreenW/2, wallY); !set(Wall.Colours())[c] {
		t.Errorf("back wall pixel = %v", c)
	}
	strip := image.Rect(0, int(l.Out[0].Desks[0].Y), int(l.Out[0].Desks[1].X), int(l.Out[0].Desks[2].Bottom()))
	props := 0
	for y := strip.Min.Y; y < strip.Max.Y; y++ {
		for x := strip.Min.X; x < strip.Max.X; x++ {
			if court.RGBAAt(x, y) == outlineCol {
				props++
			}
		}
	}
	if props < 200 {
		t.Errorf("left margin has only %d prop outline pixels", props)
	}
}
