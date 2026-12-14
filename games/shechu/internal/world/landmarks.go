package world

import "math"

// A landmark is a name and an anchor for its label and area plate. It has no
// geometry of its own: everything it looks like is in Props (its prop IDs),
// so it obeys the prop class rules like any lamp or stall (section 3.5).
type Landmark struct {
	Name  string
	At    Pt // label anchor only
	Half  Team
	Props []uint16
	Lot   uint16 // the lot its front faces
}

// lmPart is one prop of a landmark, in blue-side map pixels: its centre,
// size and the way its front faces. A red twin's parts are written at the
// blue positions and mirrored when placed. posts are indexes of earlier
// parts, for an overhead.
type lmPart struct {
	kind       PropKind
	class      PropClass
	x, y, w, h float64
	fx, fy     float64
	variant    uint8
	posts      []int
}

// lmPair is a landmark and its red twin (map.md section 2). map.md puts the
// anchors on street ground, so the mass stands on the nearest block lot
// facing the point and only flat paint and light lie on the street
// (architecture 3.5, owner question 7).
type lmPair struct {
	blue, red string
	x, y      int32
	bluePart  []lmPart
	redPart   []lmPart
}

func scooterRow(kind PropKind, x0, x1, y float64) []lmPart {
	var out []lmPart
	for x := x0; x <= x1; x += 16 {
		out = append(out, lmPart{kind: kind, class: PropOnSolid, x: x, y: y, w: scooterFoot, h: scooterFoot, fx: 0, fy: -1, variant: uint8(len(out) % 4)})
	}
	return out
}

var lmPairs = []lmPair{
	{"全年無休便利商店", "準時下班紀念館（已閉館）", 176, 176,
		[]lmPart{
			{kind: PropKindShopFront, class: PropOnSolid, x: 176, y: 84, w: 96, h: 16, fy: 1, variant: 0},
			{kind: PropKindLightPool, class: PropFlat, x: 176, y: 128, w: 96, h: 48, fy: 1},
		},
		[]lmPart{
			{kind: PropKindShopFront, class: PropOnSolid, x: 176, y: 84, w: 96, h: 16, fy: 1, variant: 1},
			{kind: PropKindLightPool, class: PropFlat, x: 176, y: 112, w: 32, h: 16, fy: 1},
		}},
	{"機車海", "手搖飲排隊人龍", 1008, 976,
		append(scooterRow(PropKindScooter, 904, 1080, 1064),
			lmPart{kind: PropKindBays, class: PropFlat, x: 992, y: 1040, w: 176, h: 16, fy: -1}),
		append(scooterRow(PropKindQueuer, 904, 1080, 1064),
			lmPart{kind: PropKindBays, class: PropFlat, x: 992, y: 1040, w: 176, h: 16, fy: -1, variant: 1})},
	{"捷運加班站 2號出口", "攝影棚後門 錄影中", 1008, 720,
		[]lmPart{
			{kind: PropKindStairs, class: PropOnSolid, x: 900, y: 620, w: 40, h: 32, fx: 1, variant: 0},
			{kind: PropKindCanopyPost, class: PropOnSolid, x: 924, y: 600, w: postFoot, h: postFoot},
			{kind: PropKindCanopyPost, class: PropOnSolid, x: 900, y: 598, w: postFoot, h: postFoot},
			{kind: PropKindCanopy, class: PropOverhead, x: 932, y: 626, w: 72, h: 60, fy: 1, posts: []int{1, 2}},
		},
		[]lmPart{
			{kind: PropKindStairs, class: PropOnSolid, x: 900, y: 620, w: 40, h: 32, fx: 1, variant: 1},
			{kind: PropKindCanopyPost, class: PropOnSolid, x: 924, y: 600, w: postFoot, h: postFoot},
			{kind: PropKindCanopyPost, class: PropOnSolid, x: 900, y: 598, w: postFoot, h: postFoot},
			{kind: PropKindCanopy, class: PropOverhead, x: 932, y: 626, w: 72, h: 60, fy: 1, posts: []int{1, 2}, variant: 1},
		}},
	{"早餐店（鐵門：明早6點）", "巨型LED看板", 1176, 1264,
		[]lmPart{
			{kind: PropKindShopFront, class: PropOnSolid, x: 1116, y: 1174, w: 40, h: 16, fy: 1, variant: 2},
			{kind: PropKindLightPool, class: PropFlat, x: 1116, y: 1204, w: 48, h: 32, fy: 1},
		},
		[]lmPart{
			{kind: PropKindBillboardPost, class: PropOnSolid, x: 1104, y: 1172, w: postFoot, h: postFoot},
			{kind: PropKindBillboardPost, class: PropOnSolid, x: 1128, y: 1172, w: postFoot, h: postFoot},
			{kind: PropKindBillboard, class: PropOverhead, x: 1116, y: 1180, w: 48, h: 40, fy: 1, posts: []int{0, 1}},
		}},
}

// landmarks places every landmark's props and makes the records, blue then
// red twin.
func (pl *placer) landmarks() []Landmark {
	var out []Landmark
	for _, lp := range lmPairs {
		for side, parts := range [2][]lmPart{lp.bluePart, lp.redPart} {
			name, at := lp.blue, pxPt(lp.x, lp.y)
			if side == 1 {
				name, at = lp.red, at.Mirror()
			}
			lm := Landmark{Name: name, At: at, Half: pl.w.HalfOf(at)}
			lm.Props = pl.landmarkParts(parts, side == 1, name)
			lm.Lot = pl.frontLot(lm)
			out = append(out, lm)
		}
	}
	return out
}

// landmarkParts places one landmark's parts and returns their prop IDs. A
// solid part that does not fit is left out (Check then reports the
// landmark if nothing solid is left).
func (pl *placer) landmarkParts(parts []lmPart, mirror bool, name string) []uint16 {
	ids := make([]int, len(parts))
	var out []uint16
	for k, pt := range parts {
		ids[k] = -1
		x, y, fx, fy := pt.x, pt.y, pt.fx, pt.fy
		if mirror {
			x, y, fx, fy = WorldW-x, WorldH-y, -fx, -fy
		}
		p := Prop{Kind: pt.kind, Variant: pt.variant, At: PX(x, y), Yaw: yawOf(fx, fy), Text: name, Lane: -1}
		switch pt.class {
		case PropOnSolid:
			if id, ok := pl.solid(p, pt.w/2, pt.h/2, 0, 0); ok {
				ids[k] = int(id)
			}
		case PropFlat:
			ids[k] = int(pl.flat(p, pt.w/2, pt.h/2))
		case PropOverhead:
			var posts []uint16
			for _, q := range pt.posts {
				if ids[q] >= 0 {
					posts = append(posts, uint16(ids[q]))
				}
			}
			if len(posts) == len(pt.posts) {
				pl.overhead(p, posts, Box{PX(x-pt.w/2, 0).X, PX(0, y-pt.h/2).Y, PX(x+pt.w/2, 0).X, PX(0, y+pt.h/2).Y})
				ids[k] = len(pl.props) - 1
			}
		}
		if ids[k] >= 0 {
			out = append(out, uint16(ids[k]))
		}
	}
	return out
}

// frontLot is, of the lots a solid prop of the landmark stands on or
// beside (within lmTouchPx), the one nearest the anchor: the lot whose
// front faces it.
func (pl *placer) frontLot(lm Landmark) uint16 {
	ax, ay := lm.At.PxF()
	best, bi := math.Inf(1), 0
	for _, id := range lm.Props {
		p := &pl.props[id]
		if p.Class != PropOnSolid {
			continue
		}
		foot := boxPoly(p.Foot)
		for i := range pl.w.Lots {
			lp := polyOf(pl.w.Lots[i].Poly)
			if overlapArea(lp, foot) == 0 && !polysNear(lp, foot, lmTouchPx) {
				continue
			}
			if d := lp.minDist(fvec{ax, ay}); d < best {
				best, bi = d, i
			}
		}
	}
	return uint16(bi)
}

// lmTouchPx is how close a lot must be to a landmark prop to be its lot.
const lmTouchPx = 8

// polysNear is whether some corner of one polygon is within r of the other.
func polysNear(a, b fpoly, r float64) bool {
	for _, v := range a.v {
		if b.minDist(v) <= r {
			return true
		}
	}
	for _, v := range b.v {
		if a.minDist(v) <= r {
			return true
		}
	}
	return false
}
