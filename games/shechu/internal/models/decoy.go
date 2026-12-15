package models

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The 董事長立牌, 秘書's decoy: a life-size cardboard standee of the
// chairman, grinning and waving, printed on a board of corrugated card a
// few centimetres thick and held up by a strut behind. It is built from
// flat cards so it reads as cardboard from every side: the printed front,
// plain brown card edges and back, and the strut. It stands in the same
// 24 px foot as a 社畜, which is why its hand is raised beside the head
// rather than held out to the side.
//
// The print is a mosaic: each card has no front face of its own, and its
// front is tiled with flat quads side by side, one per colour, so no
// printed detail ever lies over another surface. (Details standing 2 cm
// off a big flat card showed through it at the game's distance: Tetra3D
// sorts one mesh's triangles only roughly and its depth is coarse.)

// The decoy's two joints: the base on the ground and the board above it,
// so the whole standee can wobble on its foot.
const (
	dBase = iota
	dBoard
	decoyJoints
)

// The standee's measures, in units: the board's front and back faces (it
// faces +Z), and the strut's foot behind it.
const (
	decoyFront = 0.055
	decoyBack  = 0.020
	decoyStrut = -0.27
	// decoyRim is the bare card border printed along every cut edge of the
	// front: about a pixel at 1x from the game camera.
	decoyRim = 0.03
)

// buildDecoy is the standee, with idle (a slight wobble in the air) and
// walk (it is set down and rocks; a decoy never walks, but every unit has
// a walk the renderer can ask for).
func buildDecoy() *rigged {
	p := newPalette()
	m := &mesh{}
	d := decoyPainter{m: m, p: p,
		suit: p.h(0x283048), shirt: p.c(colWhite), skin: p.h(0xf0c8a0), hair: p.h(0xc8c8cc),
		edge: p.h(0x9a7446), back: p.h(0xc49c66), gold: p.c(colGold)}
	d.body()
	d.head()
	d.wave()
	d.strut()
	sk := skeleton{
		dBase:  {"base", -1, v3{}},
		dBoard: {"board", dBase, v3{0, 0.01, 0}},
	}
	idle := func(t float64) []v3 {
		r := make([]v3, decoyJoints)
		r[dBoard] = v3{0.01 * math.Sin(4*math.Pi*t/idleLength), 0, 0.012 * math.Sin(2*math.Pi*t/idleLength)}
		return r
	}
	walk := func(t float64) []v3 {
		r := make([]v3, decoyJoints)
		s := math.Sin(2 * math.Pi * t / walkLength)
		r[dBoard] = v3{0.03 * math.Abs(s), 0, 0.014 * s}
		return r
	}
	return &rigged{sk: sk, m: m, pal: p, height: heights[world.KindDecoy], clips: []clip{
		{name: ClipIdle, length: idleLength, loop: true, at: idle},
		{name: ClipWalk, length: walkLength, loop: true, at: walk},
	}}
}

// decoyPainter builds the standee's pieces in its colours.
type decoyPainter struct {
	m                                         *mesh
	p                                         *palette
	suit, shirt, skin, hair, edge, back, gold slot
}

// tile is one colour of a printed row: it reaches from where the last
// one ended to x.
type tile struct {
	x float64
	s slot
}

// card is one flat piece of the board from (x0, y0) to (x1, y1): its
// back and edges plain card, its front left open for the print.
func (d decoyPainter) card(x0, y0, x1, y1 float64) {
	d.m.box(v3{x0, y0, decoyBack}, v3{x1, y1, decoyFront}, nil, one(dBoard), without(facePZ), func(f face) slot {
		if f == faceNZ {
			return d.back
		}
		return d.edge
	})
}

// row prints the front from x0 to the tiles' ends, between y0 and y1,
// with a strip of bare brown card at each end: every cut edge of the
// standee shows a brown border from the front, so it reads as a cardboard
// cut-out and not as a second short man in a navy suit (the look review
// of M4 took it for 主管 at play size).
func (d decoyPainter) row(x0, y0, y1 float64, ts ...tile) {
	end := ts[len(ts)-1].x
	rim := end-x0 > 3*decoyRim
	if rim {
		d.tile(x0, y0, x0+decoyRim, y1, d.edge)
		x0 += decoyRim
	}
	for i, t := range ts {
		x1 := t.x
		if rim && i == len(ts)-1 {
			x1 -= decoyRim
		}
		if x1 > x0 {
			d.tile(x0, y0, x1, y1, t.s)
		}
		x0 = max(x0, x1)
	}
	if rim {
		d.tile(end-decoyRim, y0, end, y1, d.edge)
	}
}

// tile is one printed quad of the front from (x0, y0) to (x1, y1).
func (d decoyPainter) tile(x0, y0, x1, y1 float64, s slot) {
	d.m.box(v3{x0, y0, decoyBack}, v3{x1, y1, decoyFront}, nil, one(dBoard), without(faceNZ, facePX, faceNX, facePY, faceNY), allFaces(s))
}

// piece is a card printed in one colour.
func (d decoyPainter) piece(x0, y0, x1, y1 float64, s slot) {
	d.card(x0, y0, x1, y1)
	d.row(x0, y0, y1, tile{x1, s})
}

// body is the printed suit: shoes, trousers with the name plate across
// the knees in the team's colour (the standee's one team mark), the
// jacket with his hands at its hem, the white shirt and a gold tie.
func (d decoyPainter) body() {
	d.piece(-0.20, 0.0, 0.20, 0.08, d.p.h(0x3a2420)) // shoes
	trousers := d.p.h(0x30364c)
	d.card(-0.17, 0.08, 0.17, 0.72)
	d.row(-0.17, 0.08, 0.26, tile{0.17, trousers})
	d.row(-0.17, 0.26, 0.28, tile{0.17, slotTeamDark})
	d.row(-0.17, 0.28, 0.38, tile{0.17, slotTeam})
	d.row(-0.17, 0.38, 0.40, tile{0.17, slotTeamDark})
	d.row(-0.17, 0.40, 0.72, tile{0.17, trousers})
	s, sh, g, k := d.suit, d.shirt, d.gold, d.skin
	d.card(-0.27, 0.72, 0.27, 1.26)
	d.row(-0.27, 0.72, 0.79, tile{-0.20, k}, tile{0.20, s}, tile{0.27, k})
	d.row(-0.27, 0.79, 0.96, tile{0.27, s})
	d.row(-0.27, 0.96, 1.04, tile{-0.024, s}, tile{0.024, g}, tile{0.27, s})
	d.row(-0.27, 1.04, 1.22, tile{-0.068, s}, tile{-0.024, sh}, tile{0.024, g}, tile{0.068, sh}, tile{0.27, s})
	d.row(-0.27, 1.22, 1.26, tile{-0.068, s}, tile{0.068, sh}, tile{0.27, s})
	d.piece(-0.20, 1.26, 0.20, 1.33, s) // the shoulders' top
	d.piece(-0.055, 1.33, 0.055, 1.37, k)
}

// head is cut in steps like an octagon, grey slicked hair on top, grey
// brows, dark eyes and a broad grin of white teeth. The steps are cards
// and the face is printed across them in rows.
func (d decoyPainter) head() {
	for _, c := range [][3]float64{{1.37, 1.40, 0.10}, {1.40, 1.42, 0.14}, {1.42, 1.45, 0.155}, {1.45, 1.575, 0.17},
		{1.575, 1.62, 0.155}, {1.62, 1.66, 0.13}, {1.66, 1.69, 0.085}} {
		d.card(-c[2], c[0], c[2], c[1])
	}
	k, ink, brow, lip := d.skin, d.p.c(colInk), d.p.h(0x6a6a70), d.p.h(0x8a2a30)
	d.row(-0.10, 1.37, 1.40, tile{0.10, k})
	d.row(-0.14, 1.40, 1.42, tile{-0.06, k}, tile{0.06, lip}, tile{0.14, k})
	d.row(-0.155, 1.42, 1.45, tile{-0.075, k}, tile{0.075, d.shirt}, tile{0.155, k})
	d.row(-0.17, 1.45, 1.50, tile{0.17, k})
	d.row(-0.17, 1.50, 1.55, tile{-0.088, k}, tile{-0.044, ink}, tile{0.044, k}, tile{0.088, ink}, tile{0.17, k})
	d.row(-0.17, 1.55, 1.555, tile{0.17, k})
	d.row(-0.17, 1.555, 1.575, tile{-0.11, k}, tile{-0.025, brow}, tile{0.025, k}, tile{0.11, brow}, tile{0.17, k})
	d.row(-0.155, 1.575, 1.62, tile{0.155, k})
	d.row(-0.13, 1.62, 1.66, tile{0.13, d.hair})
	d.row(-0.085, 1.66, 1.69, tile{0.085, d.hair})
}

// wave is his right arm cut out of the board beside his head, its open
// hand raised in a greeting: the standee's one pose, and its silhouette.
func (d decoyPainter) wave() {
	k := d.skin
	d.piece(-0.31, 1.06, -0.27, 1.30, d.suit)
	d.card(-0.315, 1.30, -0.22, 1.43) // the palm and fingers, the gaps between them printed
	d.row(-0.315, 1.30, 1.385, tile{-0.22, k})
	d.row(-0.315, 1.385, 1.43, tile{-0.293, k}, tile{-0.287, d.edge}, tile{-0.270, k}, tile{-0.264, d.edge},
		tile{-0.247, k}, tile{-0.241, d.edge}, tile{-0.22, k})
	d.piece(-0.22, 1.335, -0.19, 1.38, k) // the thumb, out towards his head
}

// strut is the card leg behind the board that holds it up.
func (d decoyPainter) strut() {
	top := 1.0
	ang := math.Atan2(decoyBack-0.01-decoyStrut, top)
	l := math.Hypot(top, decoyBack-0.01-decoyStrut)
	d.m.box(v3{-0.05, 0, -0.01}, v3{0.05, l, 0.01}, xform(ang, 0, 0, v3{0, 0, decoyStrut}), one(dBoard), without(), allFaces(d.back))
}
