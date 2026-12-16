package world

import "math"

// stallNames are the 宵夜街 stalls (map.md section 2), in order along it.
var stallNames = []string{"鹽酥雞", "滷味", "蚵仔煎", "珍奶", "臭豆腐", "大腸包小腸", "雞蛋糕", "甜不辣", "烤玉米", "豆花", "胡椒餅", "地瓜球"}

// market lines 宵夜街: lantern strings across it on posts behind both
// edges, then food stalls set into the block edge on both sides.
func (pl *placer) market() {
	i := shapeIndex(pl.w.Shapes, "宵夜街")
	if i < 0 {
		return
	}
	s := &pl.w.Shapes[i]
	ax, ay := s.A.PxF()
	bx, by := s.B.PxF()
	l := math.Hypot(bx-ax, by-ay)
	ux, uy := (bx-ax)/l, (by-ay)/l
	nx, ny := -uy, ux
	h := float64(s.HalfW) / Sub
	at := func(t, off float64) Pt { return PX(ax+ux*t+nx*off, ay+uy*t+ny*off) }
	for t := lanternGap / 2.0; t < l; t += lanternGap {
		var posts []uint16
		for _, side := range []float64{-1, 1} {
			id, ok := pl.solid(Prop{Kind: PropKindLanternPost, At: at(t, side*(h+postSet)), Lane: -1, Yaw: yawOf(-nx*side, -ny*side)},
				postFoot/2, postFoot/2, ux, uy)
			if ok {
				posts = append(posts, id)
			}
		}
		if len(posts) == 2 {
			pl.overhead(Prop{Kind: PropKindLanterns, Lane: -1, Yaw: yawOf(nx, ny)}, posts, Box{})
		}
	}
	n := 0
	for t := stallEvery / 2.0; t < l; t += stallEvery {
		for _, side := range []float64{-1, 1} {
			p := Prop{Kind: PropKindStall, At: at(t, side*(h+stallSet)), Lane: -1,
				Yaw: yawOf(-nx*side, -ny*side), Text: stallNames[n%len(stallNames)], Variant: uint8(n % 4)}
			if _, ok := pl.solid(p, stallFoot/2, stallFoot/2, ux, uy); ok {
				n++
			}
		}
	}
}

// arches puts 「宵夜街 北口」 over 上路 at (736,176) and 「宵夜街 南口」 over
// 下路 at its twin, on posts behind both curbs, and hangs the 「巨無霸雞排」
// sign over 宵夜圓環 on a gantry whose posts stand in block ground north-east
// and south-west of it (architecture 3.5; owner question 2).
func (pl *placer) arches() {
	twoPosts := func(kind PropKind, a, b Pt, nx, ny float64) []uint16 {
		var ids []uint16
		for _, p := range []Pt{a, b} {
			if id, ok := pl.solid(Prop{Kind: kind, At: p, Lane: -1}, postFoot/2, postFoot/2, nx, ny); ok {
				ids = append(ids, id)
			}
		}
		if len(ids) < 2 {
			return nil
		}
		return ids
	}
	north := [2]Pt{pxPt(736, 90), pxPt(736, 262)}
	for k, text := range []string{"宵夜街 北口", "宵夜街 南口"} {
		a, b := north[0], north[1]
		if k == 1 {
			a, b = a.Mirror(), b.Mirror()
		}
		if ids := twoPosts(PropKindArchPost, a, b, 1, 0); ids != nil {
			pl.overhead(Prop{Kind: PropKindArch, Lane: [2]int8{LaneTop, LaneBot}[k], Text: text, Variant: uint8(k),
				Yaw: yawOf(1, 0)}, ids, Box{})
		}
	}
	if ids := twoPosts(PropKindGantryPost, pxPt(1380, 580), pxPt(1180, 860), 1, -1); ids != nil {
		pl.overhead(Prop{Kind: PropKindNeonSign, Lane: LaneMid, Text: "巨無霸雞排", At: pxPt(1280, 720),
			Yaw: yawOf(0, 1)}, ids, pxBox(1216, 656, 1344, 784))
	}
}

// laneProps puts lamps on both curbs of every lane every lampEvery px, a
// light pool under each, and a green road sign every signEvery px on the
// curb signSides picks (the other one if that is taken).
func (pl *placer) laneProps() {
	for li := range pl.w.Lanes {
		ln := &pl.w.Lanes[li]
		for d := lampEvery / 2.0; d < ln.Len; d += lampEvery {
			_, t := ln.At(d)
			for _, side := range []float64{-1, 1} {
				p := Prop{Kind: PropKindLamp, At: ln.Offset(d, side*(LaneHalfW+lampSet)), Lane: int8(li),
					Yaw: yawOf(t[1]*side, -t[0]*side)}
				if _, ok := pl.solid(p, lampFoot/2, lampFoot/2, t[0], t[1]); ok {
					pl.flat(Prop{Kind: PropKindLightPool, At: ln.Offset(d, side*(LaneHalfW-poolInset)), Lane: int8(li)},
						poolSize/2, poolSize/2)
				}
			}
		}
		for d := signEvery / 2.0; d < ln.Len; d += signEvery {
			_, t := ln.At(d)
			for _, side := range signSides(t) {
				p := Prop{Kind: PropKindSign, At: ln.Offset(d, side*(LaneHalfW+signSet)), Lane: int8(li),
					Yaw: yawOf(t[1]*side, -t[0]*side), Text: signText(ln, d, t)}
				if _, ok := pl.solid(p, signFootW/2, signFootH/2, t[0], t[1]); ok {
					break
				}
			}
		}
	}
}

// signSides is the order in which a sign tries the curbs: the one where
// its front (facing the street) faces south first, toward the game camera,
// which always looks north and would see only the blank back of a sign on
// a street's south curb (and draw its board over the street); on a street
// running north-south, the right curb of blue's way first.
func signSides(t [2]float64) []float64 {
	switch {
	case t[0] > 0.3:
		return []float64{-1, 1}
	case t[0] < -0.3:
		return []float64{1, -1}
	}
	return []float64{1, -1}
}

// signText is a road sign's two lines: both directions with arrows as they
// point on screen, then the street and 段 as flavour (map.md section 2).
func signText(ln *Lane, d float64, t [2]float64) string {
	return arrow(-t[0], -t[1]) + " 慣老闆科技總部｜大餅文化傳媒總部 " + arrow(t[0], t[1]) +
		"\n" + ln.Street + " " + Duan(ln.ID, d)
}

// arrow is the arrow pointing along (dx, dy) on screen (y down).
func arrow(dx, dy float64) string {
	k := int(math.Round(math.Atan2(dy, dx)/(math.Pi/4))+8) % 8
	return []string{"→", "↘", "↓", "↙", "←", "↖", "↑", "↗"}[k]
}

// plazaTrees plants a row of trees in the block ground along the inner
// sides of both base plazas (red's are blue's twins).
func (pl *placer) plazaTrees() {
	var spots []Pt
	for y := int32(1072); y < 1184; y += treeEvery {
		spots = append(spots, pxPt(396, y))
	}
	for x := int32(272); x < 384; x += treeEvery {
		spots = append(spots, pxPt(x, 1044))
	}
	for _, mirror := range []bool{false, true} {
		for k, p := range spots {
			if mirror {
				p = p.Mirror()
			}
			pl.solid(Prop{Kind: PropKindTree, At: p, Lane: -1, Variant: uint8(k % 3)}, treeFoot/2, treeFoot/2, 0, 0)
		}
	}
}

// alleyBins sets a bin on the closed pavement beside each end of every
// alley, never in its mouth.
func (pl *placer) alleyBins() {
	for i := range pl.w.Shapes {
		s := &pl.w.Shapes[i]
		if s.Kind != ShapeAlley {
			continue
		}
		x0, y0 := Pt{s.Rect.X0, s.Rect.Y0}.PxF()
		x1, y1 := Pt{s.Rect.X1, s.Rect.Y1}.PxF()
		o := binFoot/2 + 2.0
		var spots [2]Pt
		if x1-x0 > y1-y0 { // runs east-west: bins above and below its ends
			spots = [2]Pt{PX(x0+o, y0-o), PX(x1-o, y1+o)}
		} else {
			spots = [2]Pt{PX(x0-o, y0+o), PX(x1+o, y1-o)}
		}
		for _, p := range spots {
			pl.solid(Prop{Kind: PropKindBin, At: p, Lane: -1}, binFoot/2, binFoot/2, 0, 0)
		}
	}
}

// streetSpots are bus shelters and rows of parked scooters on the
// pavement behind a north curb (so they face south, toward the camera), in
// blue's half: x, y of the middle and how many scooters (0: a shelter).
// Red's are their twins. Each is placed like any solid prop, nudged along
// the curb off lamps and signs, or left out.
var streetSpots = [][3]int32{
	{620, 884, 0}, {560, 1172, 0}, {420, 86, 0}, // 中路 H1, 下路, 上路
	{428, 884, 5}, {980, 1172, 5}, {260, 86, 4}, {1290, 1172, 3},
}

// streetLife places the bus shelters and scooter rows of streetSpots and
// their twins.
func (pl *placer) streetLife() {
	for _, mirror := range []bool{false, true} {
		for k, sp := range streetSpots {
			at := pxPt(sp[0], sp[1])
			yaw := yawOf(0, 1)
			if mirror {
				at, yaw = at.Mirror(), yawOf(0, -1)
			}
			if sp[2] == 0 {
				pl.solid(Prop{Kind: PropKindBusStop, At: at, Yaw: yaw, Lane: -1, Variant: uint8(k)}, busStopW/2, busStopD/2, 1, 0)
				continue
			}
			x, y := at.PxF()
			for i := range int(sp[2]) {
				dx := (float64(i) - float64(sp[2]-1)/2) * scooterGap
				pl.solid(Prop{Kind: PropKindScooter, At: PX(x+dx, y), Yaw: yaw, Lane: -1, Variant: uint8(i + k)},
					scooterFoot/2, scooterFoot/2, 0, 0)
			}
		}
	}
}
