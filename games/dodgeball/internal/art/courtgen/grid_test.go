package courtgen

import (
	"image"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// gridFrom builds a grid of 1×1 cells from a picture: '#' is desk, '.' floor.
func gridFrom(rows ...string) Grid {
	g := Grid{Cols: len(rows[0]), Rows: len(rows)}
	for r, line := range rows {
		for c, ch := range line {
			k := KindFloor
			if ch == '#' {
				k = KindDesk
			}
			g.cells = append(g.cells, Cell{Rect: image.Rect(c, r, c+1, r+1), Kind: k, Desk: -1})
		}
	}
	return g
}

func TestNeighbours(t *testing.T) {
	g := gridFrom(
		"##.",
		"###",
		".#.",
	)
	tests := []struct {
		c, r int
		want Nb
	}{
		{1, 1, NbN | NbS | NbW | NbE | NbNW},
		{0, 0, NbE | NbS | NbSE},
		{2, 1, NbW | NbNW | NbSW},
		{1, 2, NbN | NbNW | NbNE},
	}
	for _, tt := range tests {
		if got := g.Neighbours(tt.c, tt.r, KindDesk); got != tt.want {
			t.Errorf("Neighbours(%d,%d) = %08b, want %08b", tt.c, tt.r, got, tt.want)
		}
	}
}

func TestAutotile(t *testing.T) {
	tests := []struct {
		name string
		n    Nb
		want Tile
	}{
		{"isolated", 0, Tile{EdgeN: true, EdgeS: true, EdgeW: true, EdgeE: true, Face: true,
			RoundNW: true, RoundNE: true, RoundSW: true, RoundSE: true}},
		{"middle of a horizontal row", NbW | NbE, Tile{EdgeN: true, EdgeS: true, Face: true}},
		{"left end of a row", NbE, Tile{EdgeN: true, EdgeS: true, EdgeW: true, Face: true, RoundNW: true, RoundSW: true}},
		{"top of a column", NbS, Tile{EdgeN: true, EdgeW: true, EdgeE: true, RoundNW: true, RoundNE: true}},
		{"solid interior", NbN | NbS | NbW | NbE | NbNW | NbNE | NbSW | NbSE, Tile{}},
		{"inner corner (ㄇ elbow)", NbN | NbW | NbS | NbE | NbNE | NbSW | NbSE, Tile{InnerNW: true}},
		{"outer corner of a ㄇ", NbE | NbS | NbSE, Tile{EdgeN: true, EdgeW: true, RoundNW: true}},
	}
	for _, tt := range tests {
		if got := Autotile(tt.n); got != tt.want {
			t.Errorf("%s: Autotile(%08b) = %+v, want %+v", tt.name, tt.n, got, tt.want)
		}
	}
}

func TestBuildGridFollowsLayout(t *testing.T) {
	l := sim.Court
	g := BuildGrid(l)
	area := 0
	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			cell, _ := g.At(c, r)
			area += cell.Rect.Dx() * cell.Rect.Dy()
			if cell.Rect.Dx() > tile || cell.Rect.Dy() > tile {
				t.Errorf("cell %v larger than a tile", cell.Rect)
			}
			ctr := sim.Vec{X: float64(cell.Rect.Min.X+cell.Rect.Max.X) / 2, Y: float64(cell.Rect.Min.Y+cell.Rect.Max.Y) / 2}
			inDesk := false
			for _, o := range l.Out {
				for _, d := range o.Desks {
					inDesk = inDesk || d.Contains(ctr)
				}
			}
			if inDesk != (cell.Kind == KindDesk) {
				t.Errorf("cell %v kind %v, in desk rect = %v", cell.Rect, cell.Kind, inDesk)
			}
			for _, gap := range l.Gaps {
				if gap.Contains(ctr) && cell.Kind != KindGap {
					t.Errorf("gap cell %v has kind %v", cell.Rect, cell.Kind)
				}
			}
		}
	}
	if area != sim.ScreenW*sim.ScreenH {
		t.Errorf("cells cover %d px, want %d", area, sim.ScreenW*sim.ScreenH)
	}
}
