package world

import "math/bits"

// Layer names a walk mask. Minions walk on MinionLane, which is a part of
// Walk, so the hard rule for them is the same code as for 社畜.
type Layer uint8

const (
	LayerWalk       Layer = iota // 社畜 and moving creatures
	LayerMinionLane              // Walk ∩ the lane corridors, base plazas and 宵夜圓環
)

// cellSub is one mask cell's side in 1/16 px.
const cellSub = MaskCell * Sub

// maskWords is how many 64-bit words hold one row.
const maskWords = MaskW / 64

// Mask is a 640 x 360 grid of 4 px cells, one bit each, set when the cell
// is open. A cell is open only when the whole closed 4 px square lies in the
// walkable shapes and touches no building box or obstacle, so the open area
// is always inside what is drawn walkable (architecture 3.2).
type Mask struct {
	bits [MaskH][maskWords]uint64
}

// Open is whether cell (i, j) is open: i is the column (x / 4 px), j the row
// (y / 4 px). Cells outside the map are closed.
func (m *Mask) Open(i, j int) bool {
	if i < 0 || j < 0 || i >= MaskW || j >= MaskH {
		return false
	}
	return m.bits[j][i/64]&(1<<(uint(i)%64)) != 0
}

// set opens or closes cell (i, j), which must be inside the map.
func (m *Mask) set(i, j int, open bool) {
	if open {
		m.bits[j][i/64] |= 1 << (uint(i) % 64)
	} else {
		m.bits[j][i/64] &^= 1 << (uint(i) % 64)
	}
}

// Count is how many cells are open.
func (m *Mask) Count() int {
	n := 0
	for j := range m.bits {
		for _, w := range m.bits[j] {
			n += bits.OnesCount64(w)
		}
	}
	return n
}

// CellsOf is the range of cells a box overlaps with positive area, as
// half-open column and row ranges [i0, i1) x [j0, j1), not clipped to the
// map. An empty box gives an empty range.
func CellsOf(b Box) (i0, j0, i1, j1 int) {
	if b.X1 <= b.X0 || b.Y1 <= b.Y0 {
		return 0, 0, 0, 0
	}
	return floorDiv(b.X0, cellSub), floorDiv(b.Y0, cellSub), ceilDiv(b.X1, cellSub), ceilDiv(b.Y1, cellSub)
}

// CellBox is cell (i, j) as a box.
func CellBox(i, j int) Box {
	return Box{int32(i) * cellSub, int32(j) * cellSub, int32(i+1) * cellSub, int32(j+1) * cellSub}
}

// FreeBox is whether no closed cell overlaps b. A foot at a point is free
// exactly when FreeBox of its box is true. Cells outside the map count as
// closed; an empty box is free.
func (m *Mask) FreeBox(b Box) bool {
	if b.X1 <= b.X0 || b.Y1 <= b.Y0 {
		return true
	}
	i0, j0, i1, j1 := CellsOf(b)
	if i0 < 0 || j0 < 0 || i1 > MaskW || j1 > MaskH {
		return false
	}
	for j := j0; j < j1; j++ {
		row := &m.bits[j]
		for i := i0; i < i1; {
			w := i / 64
			lo := uint(i % 64)
			hi := uint(min(i1-w*64, 64)) // exclusive bit end in this word
			want := (^uint64(0) >> (64 - (hi - lo))) << lo
			if row[w]&want != want {
				return false
			}
			i = w*64 + int(hi)
		}
	}
	return true
}

func floorDiv(a, b int32) int {
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}
	return int(q)
}

func ceilDiv(a, b int32) int {
	q := a / b
	if a%b != 0 && a > 0 {
		q++
	}
	return int(q)
}
