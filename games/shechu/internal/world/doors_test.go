package world

import "testing"

// TestDoorSpots: a wave appears at its 總公司's door (map.md section 5):
// every slot of all three lanes and both teams is free minion ground, its
// foot off every building box but close to its own 總公司 (within 40 px of
// the box), red's are blue's twins, and every slot's clear spot is
// WaveShift px further along the same lane. d = 100 is not the smallest
// common door by much: at d = 90 a foot would touch the box.
func TestDoorSpots(t *testing.T) {
	w := Get()
	for team := range Team(2) {
		hq := w.Buildings[HQ(team)].Box
		for l := range int8(3) {
			for s, p := range w.WaveSlots[team][l] {
				k := KindDispatch
				if s == SlotTemp {
					k = KindTemp
				}
				fb := FootOf(k).Box(p)
				if !w.Masks[LayerMinionLane].FreeBox(fb) || w.inBuilding(fb) {
					t.Errorf("team %d lane %d slot %d: door %v px is not free ground outside every box", team, l, s, ptPx(p))
				}
				if d := DistToBoxPx(p, hq) - float64(FootOf(k).HW)/Sub; d > 40 && s == SlotTemp {
					t.Errorf("team %d lane %d: the 工讀生's door %v px is %.1f px from its 總公司, not at the door", team, l, ptPx(p), d)
				}
				ln, q, c := &w.Lanes[l], p, w.ClearSlots[team][l][s]
				if team == TeamRed {
					ln, q, c = &w.Lanes[twinLane(l)], p.Mirror(), c.Mirror()
					if p != w.WaveSlots[TeamBlue][twinLane(l)][s].Mirror() {
						t.Errorf("lane %d slot %d: red's door is not blue's twin", l, s)
					}
				}
				d0, off0 := ln.Project(q)
				d1, off1 := ln.Project(c)
				if d1-d0 < WaveShift-0.1 || d1-d0 > WaveShift+0.1 || off0-off1 > 0.1 || off1-off0 > 0.1 {
					t.Errorf("team %d lane %d slot %d: door d %.2f off %.2f, clear d %.2f off %.2f", team, l, s, d0, off0, d1, off1)
				}
				if d1 < ClearD(k)-0.1 {
					t.Errorf("team %d lane %d slot %d: clear spot at d %.2f, short of ClearD %v", team, l, s, d1, ClearD(k))
				}
			}
		}
	}
	tight := slotsAt(w, 90, 118)
	for l := range 3 {
		if fb := FootOf(KindTemp).Box(tight[TeamBlue][l][SlotTemp]); l == int(LaneMid) && !w.inBuilding(fb) {
			t.Errorf("at d = 90 the 中路 工讀生 should touch the 總公司 box")
		}
	}
}
