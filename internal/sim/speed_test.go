package sim

import (
	"math"
	"testing"
)

// field builds a state with outers outfielders (the first is the boss) and
// inners employees.
func field(outers, inners int) State {
	var as []Actor
	for i := 0; i < outers; i++ {
		role := RoleEmployee
		if i == 0 {
			role = RoleBoss
		}
		as = append(as, outerAt(role, SideLeft, float64(10*i)))
	}
	for i := 0; i < inners; i++ {
		as = append(as, emp(100+float64(20*i), 150))
	}
	return playing(as...)
}

func TestLaunchSpeed(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	crowd := func(n int) float64 { return 1 + CrowdSpeedUp*float64(max(0, n-CrowdBase)) }
	b14 := DefaultRules().BallSpeed * crowd(14) // 13 employees + boss
	tests := []struct {
		name string
		s    State
		want float64
	}{
		{"opening: the boss alone outside is not slowed", field(1, 13), b14},
		{"slows with the outfield's share of players", field(7, 7),
			b14 / (1 + DefaultRules().BallSlowdown*6.0/13)},
		{"last employee standing: slowest", field(13, 1), b14 / (1 + DefaultRules().BallSlowdown*12.0/13)},
		{"lone actor: no slowdown, no division by zero", field(1, 0), DefaultRules().BallSpeed},
		{"small office: no crowd boost", field(1, 4), DefaultRules().BallSpeed},
		{"big office: crowd boost per player beyond CrowdBase", field(1, 19),
			DefaultRules().BallSpeed * crowd(20)},
	}
	for _, tt := range tests {
		if got := LaunchSpeed(tt.s); !near(got, tt.want) {
			t.Errorf("%s: LaunchSpeed = %.4f, want %.4f", tt.name, got, tt.want)
		}
	}
}

func TestLaunchUsesLaunchSpeed(t *testing.T) {
	s := field(7, 7)
	s.Actors[0].Act, s.Actors[0].ActTicks = ActWindUp, 1
	want := LaunchSpeed(s)
	s, _ = Step(s, Frame{})
	if got := s.Actors[0].Vel.Len(); math.Abs(got-want) > 1e-9 {
		t.Errorf("launched at %.4f px/tick, want %.4f", got, want)
	}
}
