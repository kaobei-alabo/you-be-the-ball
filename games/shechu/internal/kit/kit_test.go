package kit

import "testing"

func TestValidate(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLevelOf(t *testing.T) {
	for _, tc := range []struct{ xp, want int }{
		{0, 1}, {99, 1}, {100, 2}, {219, 2}, {220, 3}, {1119, 7}, {1120, 8}, {5000, 8},
	} {
		if got := LevelOf(tc.xp); got != tc.want {
			t.Errorf("LevelOf(%d) = %d, want %d", tc.xp, got, tc.want)
		}
	}
}
