package rules

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// The kinds of ZonePic that are no ability's zone (sim's numbers).
const (
	ZoneKindDecoy  = sim.KindDecoy  // 董事長立牌 (M4)
	ZoneKindMarker = sim.KindMarker // a 限時動態 marker (M4)
	ZoneKindFlag   = sim.KindFlag   // 稽核's 列管 flag: X/Y the flagged 社畜, HP its id
)

// zonePics is everything the picture shows on the ground in the fight, in
// a fixed order: every lasting zone (a following one drawn where its owner
// is now), every circle area winding up (全棟停電's 0.5 s, so it can be
// seen coming and dodged, placed where it was cast), and every 列管 flag.
// nil when there is none.
func zonePics(s *sim.State) []ZonePic {
	var out []ZonePic
	for i := range s.Zones {
		z := &s.Zones[i]
		zr := kit.Get(z.Char).Ab[z.Slot].Zone
		at := z.At
		if h := &s.Heroes[z.Seat]; zr.Follow && h.Body.Live() {
			at = h.Body.Pos()
		}
		x, y := pixel(at)
		out = append(out, ZonePic{Kind: uint8(int(z.Char)*3 + int(z.Slot)), Owner: uint8(z.Seat), X: x, Y: y,
			R: uint8(min(zr.R, 255)), Left: tenths(z.Left)})
	}
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if a := &kit.Get(h.Char).Ab[max(h.Cast.Slot, 0)]; h.Cast.On && a.Area.R > 0 &&
			(a.Area.Kind == kit.AreaCircleAtSelf || a.Area.Kind == kit.AreaCircleAtTarget) {
			at := h.Cast.From
			if a.Area.Kind == kit.AreaCircleAtTarget {
				at = h.Cast.At
			}
			x, y := pixel(at)
			out = append(out, ZonePic{Kind: uint8(int(h.Char)*3 + int(h.Cast.Slot)), Owner: uint8(i), X: x, Y: y,
				R: uint8(min(a.Area.R, 255)), Left: tenths(h.Cast.Left)})
		}
	}
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if h.Flag.On == 0 {
			continue
		}
		v := &s.Heroes[h.Flag.On-sim.IDHero]
		x, y := pixel(v.Body.Pos())
		out = append(out, ZonePic{Kind: ZoneKindFlag, Owner: uint8(i), X: x, Y: y, Left: tenths(h.Flag.Left), HP: int16(h.Flag.On)})
	}
	return out
}

// tenths is n ticks in 0.1 s, rounded up and capped at a byte.
func tenths(n int32) uint8 {
	return uint8(min(math.Ceil(float64(n)*10/sim.TPS), 255))
}
