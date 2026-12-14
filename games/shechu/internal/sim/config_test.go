package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

func TestTicksRoundToTheNearest(t *testing.T) {
	for _, tc := range []struct {
		s    kit.Sec
		want int32
	}{
		{0.15, 9}, {0.25, 15}, {0.75, 45}, {1, TPS}, {1.0 / 60, 1},
	} {
		if got := Ticks(tc.s); got != tc.want {
			t.Errorf("Ticks(%v) = %d, want %d", tc.s, got, tc.want)
		}
	}
}
