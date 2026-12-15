package worldgen

import (
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Overheads hang over walkable ground, every vertex at OverheadY0 or
// higher: lantern strings across 宵夜街, the two 宵夜街 arches, the 巨無霸雞排
// sign, the 捷運 canopy and the LED billboard. None is a dark beam: what
// crosses a street is lit (lanterns, neon) and thin; a board that would be
// drawn over a street is hung over the closed ground beside it instead.

// overhead draws an Overhead prop into m.
func overhead(w *world.World, m *Mesh, p *world.Prop, atl *atlas) {
	posts := make([]fv, 0, len(p.Posts))
	for _, id := range p.Posts {
		posts = append(posts, fvOf(w.Props[id].At))
	}
	switch p.Kind {
	case world.PropKindLanterns:
		if len(posts) == 2 {
			lanternString(m, posts[0], posts[1], OverheadY1)
		}
	case world.PropKindArch:
		arch(m, p, posts, atl)
	case world.PropKindNeonSign:
		neonSign(w, m, p, atl)
	case world.PropKindCanopy:
		canopy(m, p)
	case world.PropKindBillboard:
		billboard(w, m, p, atl)
	default:
		for k := 0; k+1 < len(posts); k++ {
			beam(m, posts[k], posts[k+1], OverheadY0, OverheadY1, neonCol)
		}
	}
}

// lanternString is a thin pale wire from a to b at z with red lanterns
// hanging from it, sagging in the middle, none below OverheadY0.
func lanternString(m *Mesh, a, b fv, z float64) {
	l := math.Hypot(b.x-a.x, b.y-a.y)
	n := max(2, int(l/LanternGapPx))
	prev := a
	for k := 1; k <= n; k++ {
		f := float64(k) / float64(n)
		p := fv{a.x + (b.x-a.x)*f, a.y + (b.y-a.y)*f}
		thinBar(m, prev, p, z-0.03, z, wireCol)
		prev = p
	}
	for k := 1; k < n; k++ {
		f := float64(k) / float64(n)
		x, y := a.x+(b.x-a.x)*f, a.y+(b.y-a.y)*f
		sag := LanternSag * 4 * f * (1 - f)
		z1 := z - 0.04 - sag
		c := lanternCols[k%len(lanternCols)]
		m.box(x-2, y-2, x+2, y+2, z1-0.22, z1, shadeCol(c, 1.15), c)
	}
}

// thinBar is a bar about a px wide from a to b, from z0 to z1 units.
func thinBar(m *Mesh, a, b fv, z0, z1 float64, c color.NRGBA) {
	dx, dy := b.x-a.x, b.y-a.y
	l := max(1e-9, math.Hypot(dx, dy))
	nx, ny := -dy/l*0.6, dx/l*0.6
	m.prism([]fv{{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}, {b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}}, z0, z1, c, c, nil)
}

// arch is a 宵夜街 gate: its name on a red board in a gold frame, hung on
// the northern post and facing the camera. No bar or lantern string spans
// the street to the southern post: from the game camera it would be drawn
// as a pole across the middle of 上路 (or 下路).
func arch(m *Mesh, p *world.Prop, posts []fv, atl *atlas) {
	if len(posts) != 2 {
		return
	}
	a := posts[0]
	if posts[1].y < a.y {
		a = posts[1]
	}
	r, col := atl.sign(p.Text, archInk, archBoard, 4)
	wpx := float64(r.w) / ArchTexelsPerUnit * world.PxPerUnit
	h := float64(r.h) / ArchTexelsPerUnit
	m.board(a.x, a.y+3, 0, 1, wpx+6, ArchBarZ0-0.08, h+0.16, whiteRect, archNeon, archNeon)
	m.board(a.x, a.y+2, 0, 1, wpx, ArchBarZ0, h, r.uv, col, color.NRGBA{})
	lanternString(m, fv{a.x - wpx/2, a.y + 3}, fv{a.x + wpx/2, a.y + 3}, ArchBarZ0-0.02)
}

// beam2 is a bar half px wide from a to b.
func beam2(m *Mesh, a, b fv, h0, h1 float64, c color.NRGBA, half float64) {
	dx, dy := b.x-a.x, b.y-a.y
	l := max(1e-9, math.Hypot(dx, dy))
	nx, ny := -dy/l*half, dx/l*half
	m.prism([]fv{{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}, {b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}}, h0, h1, shadeCol(c, 1.1), c, nil)
}

// neonSign is 「巨無霸雞排」: a big neon board high on the northern gantry
// post, north-east of 宵夜圓環, facing the roundabout from the south, red
// letters on a glowing yellow board in an orange frame. It hangs over block
// ground, so it never hides the roundabout.
func neonSign(w *world.World, m *Mesh, p *world.Prop, atl *atlas) {
	var pc fv
	for _, id := range p.Posts {
		if q := &w.Props[id]; northernPost(w, q) {
			pc = fvOf(q.At)
		}
	}
	r, col := atl.sign(p.Text, neonInk, neonBoard, 3)
	wpx := float64(r.w) / NeonTexelsPerUnit * world.PxPerUnit
	h := float64(r.h) / NeonTexelsPerUnit
	m.board(pc.x, pc.y+1, 0, 1, wpx+8, NeonZ0-0.08, h+0.16, whiteRect, neonFrame, neonFrame)
	m.board(pc.x, pc.y, 0, 1, wpx, NeonZ0, h, r.uv, col, color.NRGBA{})
}

// billboard is the giant LED billboard: a screen with a slogan on both
// sides (an LED board shows both ways, each reading from its own front),
// hung so that it is drawn over its posts' kerb, not over the street.
func billboard(w *world.World, m *Mesh, p *world.Prop, atl *atlas) {
	if len(p.Posts) < 2 {
		return
	}
	a, b := fvOf(w.Props[p.Posts[0]].At), fvOf(w.Props[p.Posts[1]].At)
	cx, cy := (a.x+b.x)/2, (a.y+b.y)/2
	r, col := atl.sign(billboardText[int(p.Variant)%len(billboardText)], ledInk, ledBoard, 4)
	wpx := float64(r.w) / ArchTexelsPerUnit * world.PxPerUnit
	h := float64(r.h) / ArchTexelsPerUnit
	// Drawn h·0.7 units north of where it hangs: hang it that far south if
	// the street lies north of the posts.
	shift := 0.0
	if !overClosed(w, rectPoly(cx-wpx/2, cy-BillboardZ0*0.7*world.PxPerUnit-4, cx+wpx/2, cy-4)) {
		shift = (BillboardZ0 + h/2) * 0.7 * world.PxPerUnit
	}
	m.board(cx, cy+shift, 0, 1, wpx, BillboardZ0, h, r.uv, col, color.NRGBA{})
	m.board(cx, cy+shift-1, 0, -1, wpx, BillboardZ0, h, r.uv, col, color.NRGBA{})
	m.box(cx-wpx/2-2, cy+shift-2, cx+wpx/2+2, cy+shift+2, BillboardZ0-0.1, BillboardZ0, poleLight, poleLight)
}

// canopy is the glass roof over the 捷運 exit's pavement: a pale frame
// with ribs, the glass between them dark blue, lit at its edge.
func canopy(m *Mesh, p *world.Prop) {
	x0, y0, x1, y1 := footPx(p.Foot)
	z := OverheadY0
	m.box(x0, y0, x1, y1, z, z+0.05, canopyGlass, canopyFrame)
	for x := x0 + 12; x < x1-4; x += 12 {
		m.box(x-0.8, y0, x+0.8, y1, z+0.05, z+0.09, canopyFrame, canopyFrame)
	}
}
