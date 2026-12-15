package phys

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestPlaceLandsFree: Place itself, the one call every blink, warp, swap
// and meeting goes through, on bodies of every foot and both layers, at
// blocked targets (on a wall, in a building, off the map, in a dynamic
// box) and from points that are not free: the body always ends where
// PlaceNear says, Check passes, and the warp is counted (so a guest snaps
// instead of drawing it across the wall).
func TestPlaceLandsFree(t *testing.T) {
	cases := []struct {
		name       string
		want, from world.Pt
		dynamic    bool
	}{
		{"free", px(300, 450), px(200, 450), false},
		{"on the wall", px(502, 450), px(300, 450), false},
		{"in the building", px(1100, 700), px(900, 700), false},
		{"deep in the block", px(1800, 350), px(1800, 500), false},
		{"off the map", px(-500, -500), px(300, 450), false},
		{"from blocked too", px(1100, 700), px(1100, 690), false},
		{"in a dynamic box", px(700, 450), px(600, 450), true},
	}
	for _, c := range cases {
		for _, l := range []world.Layer{walk, lane} {
			for _, k := range []world.BodyKind{world.KindHero, world.KindDispatch, world.KindMug, world.KindBoard, world.KindNote} {
				placeCase(t, c.name, c.want, c.from, c.dynamic, l, k)
			}
		}
	}
}

// placeCase is one Place of TestPlaceLandsFree.
func placeCase(t *testing.T, name string, want, from world.Pt, dynamic bool, l world.Layer, k world.BodyKind) {
	t.Helper()
	s := space()
	if dynamic {
		s.SetDynamic(0, world.Box{X0: 680 * sub, Y0: 430 * sub, X1: 720 * sub, Y1: 470 * sub}, true)
	}
	var b Body
	s.Spawn(&b, k, l, px(300, 450), 0)
	warp := b.WarpN()
	got := s.Place(&b, want, from, 1)
	if near := s.PlaceNear(l, b.Foot(), want, from); got != near || b.Pos() != near {
		t.Errorf("%s (layer %d, kind %d): Place = %v, body at %v, PlaceNear says %v", name, l, k, got, b.Pos(), near)
	}
	if err := s.Check(&b); err != nil {
		t.Errorf("%s (layer %d, kind %d): %v", name, l, k, err)
	}
	if b.WarpN() != warp+1 {
		t.Errorf("%s (layer %d, kind %d): warp %d after Place, want %d", name, l, k, b.WarpN(), warp+1)
	}
}
