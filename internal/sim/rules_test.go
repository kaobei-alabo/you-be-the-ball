package sim

import (
	"math"
	"testing"
)

func TestSetupP1AndRules(t *testing.T) {
	custom := Rules{BallSpeed: 4.5, BallSlowdown: 0.5}
	s, err := New(Setup{Seed: 1, Roles: roles(4), P1: 3, Rules: custom})
	if err != nil {
		t.Fatal(err)
	}
	if s.P1 != 3 || s.Rules != custom {
		t.Errorf("P1 = %d rules = %+v, want 3 and %+v", s.P1, s.Rules, custom)
	}
	d, err := New(Setup{Seed: 1, Roles: roles(4), P1: 1})
	if err != nil {
		t.Fatal(err)
	}
	if d.Rules != DefaultRules() {
		t.Errorf("zero Rules = %+v, want the defaults %+v", d.Rules, DefaultRules())
	}
}

func TestSetupRejectsBadP1AndRules(t *testing.T) {
	tests := []struct {
		name  string
		setup Setup
	}{
		{"P1 is the boss", Setup{Roles: roles(3), P1: 0}},
		{"P1 out of range", Setup{Roles: roles(3), P1: 9}},
		{"negative P1", Setup{Roles: roles(3), P1: -1}},
		{"ball speed too low", Setup{Roles: roles(3), P1: 1, Rules: Rules{BallSpeed: 0.5, BallSlowdown: 1}}},
		{"negative slowdown", Setup{Roles: roles(3), P1: 1, Rules: Rules{BallSpeed: 6, BallSlowdown: -1}}},
		{"NaN speed", Setup{Roles: roles(3), P1: 1, Rules: Rules{BallSpeed: math.NaN(), BallSlowdown: 1}}},
	}
	for _, tt := range tests {
		if _, err := New(tt.setup); err == nil {
			t.Errorf("%s: want error", tt.name)
		}
	}
}

func TestLaunchSpeedFollowsRules(t *testing.T) {
	s := field(7, 7)
	s.Rules = Rules{BallSpeed: 4, BallSlowdown: 0}
	if got := LaunchSpeed(s); math.Abs(got-4*(1+CrowdSpeedUp*float64(max(0, 14-CrowdBase)))) > 1e-9 {
		t.Errorf("LaunchSpeed = %.4f with slowdown 0 and speed 4", got)
	}
}
