package scene3d

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
)

// TestNoRingWithoutABody: a unit's ring shows only while its body does:
// not down, not mostly faded (the look review of M7 saw rings standing on
// the road with nobody in them), and never in mask mode.
func TestNoRingWithoutABody(t *testing.T) {
	cases := []struct {
		u    view.Unit
		mask bool
		want bool
	}{
		{view.Unit{Alpha: 1}, false, true},
		{view.Unit{Alpha: 1}, true, false},
		{view.Unit{Alpha: 1, Down: true}, false, false},
		{view.Unit{Alpha: 0.2}, false, false},
		{view.Unit{Alpha: RingMinAlpha}, false, true},
	}
	for _, c := range cases {
		if got := ringShown(&c.u, c.mask); got != c.want {
			t.Errorf("%+v mask %v: ring %v, want %v", c.u, c.mask, got, c.want)
		}
	}
}
