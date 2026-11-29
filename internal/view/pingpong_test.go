package view

import (
	"slices"
	"testing"
)

func TestPingPong(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{0, []int{0, 0, 0}},
		{1, []int{0, 0, 0}},
		{2, []int{0, 1, 0, 1}},
		{3, []int{0, 1, 2, 1, 0, 1, 2, 1}},
	}
	for _, tt := range tests {
		got := make([]int, len(tt.want))
		for k := range got {
			got[k] = PingPong(k, tt.n)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("n=%d: got %v, want %v", tt.n, got, tt.want)
		}
	}
}
