package sim

import (
	"reflect"
	"testing"
)

// roles returns a boss followed by n employees.
func roles(n int) []Role {
	r := []Role{RoleBoss}
	for i := 0; i < n; i++ {
		r = append(r, RoleEmployee)
	}
	return r
}

func TestNewValidates(t *testing.T) {
	tests := []struct {
		name  string
		roles []Role
	}{
		{"no boss", []Role{RoleEmployee, RoleEmployee}},
		{"two bosses", []Role{RoleBoss, RoleBoss, RoleEmployee}},
		{"no employees", []Role{RoleBoss}},
		{"too many", roles(MaxActors)},
		{"unknown role", []Role{RoleBoss, Role(9)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(Setup{Seed: 1, Roles: tt.roles, P1: 1}); err == nil {
				t.Error("want error, got nil")
			}
		})
	}
}

func TestNewOpeningState(t *testing.T) {
	s, err := New(Setup{Seed: 42, Roles: roles(13), P1: 1})
	if err != nil {
		t.Fatal(err)
	}
	if s.Phase != PhaseCountdown || s.PhaseTicks != CountdownTicks {
		t.Errorf("phase = %v/%d, want countdown/%d", s.Phase, s.PhaseTicks, CountdownTicks)
	}
	if s.Actors[s.P1].Role != RoleEmployee {
		t.Errorf("P1 = %d is not an employee", s.P1)
	}
	if s.DaysLeft() != TotalDays {
		t.Errorf("DaysLeft = %d, want %d", s.DaysLeft(), TotalDays)
	}
	for i, a := range s.Actors {
		switch a.Role {
		case RoleBoss:
			if a.Zone != ZoneOuter {
				t.Errorf("boss %d not in outfield", i)
			}
		case RoleEmployee:
			if a.Zone != ZoneInner || !Court.Inner.Contains(a.Pos) {
				t.Errorf("employee %d at %v not inside inner court", i, a.Pos)
			}
			for j := i + 1; j < len(s.Actors); j++ {
				if b := s.Actors[j]; b.Zone == ZoneInner && a.Pos.Dist(b.Pos) < SpawnMinGap {
					t.Errorf("employees %d and %d spawn %.1f apart", i, j, a.Pos.Dist(b.Pos))
				}
			}
		}
	}
	if s.InnerCount() != 13 {
		t.Errorf("InnerCount = %d, want 13", s.InnerCount())
	}
}

func TestNewIsDeterministic(t *testing.T) {
	a, _ := New(Setup{Seed: 7, Roles: roles(13), P1: 1})
	b, _ := New(Setup{Seed: 7, Roles: roles(13), P1: 1})
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed produced different opening states")
	}
}

func TestStepDoesNotMutateInput(t *testing.T) {
	s, _ := New(Setup{Seed: 3, Roles: roles(4), P1: 1})
	before := s.Clone()
	_, _ = Step(s, Frame{})
	if !reflect.DeepEqual(s, before) {
		t.Error("Step modified its input state")
	}
}

func TestDaysLeft(t *testing.T) {
	tests := []struct{ play, want int }{
		{0, 45},
		{1, 45},
		{TicksPerDay, 44},
		{GameTicks - 1, 1},
		{GameTicks, 0},
		{GameTicks + 10, 0},
	}
	for _, tt := range tests {
		if got := (State{PlayTicks: tt.play}).DaysLeft(); got != tt.want {
			t.Errorf("DaysLeft(play=%d) = %d, want %d", tt.play, got, tt.want)
		}
	}
}
