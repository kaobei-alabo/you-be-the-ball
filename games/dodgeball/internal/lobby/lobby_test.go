package lobby

import (
	"errors"
	"reflect"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestNewErrors(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		head int
	}{
		{"no chars", Config{Boss: "boss"}, 2},
		{"duplicate", Config{Boss: "boss", Chars: []string{"a", "b", "a"}}, 2},
		{"boss among chars", Config{Boss: "a", Chars: []string{"a", "b", "c"}}, 2},
		{"empty char id", Config{Boss: "boss", Chars: []string{"a", ""}}, 2},
		{"empty boss", Config{Chars: []string{"a", "b"}}, 2},
		{"head too small", testCfg(5), MinPlayers - 1},
		{"head too big", testCfg(5), 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.cfg, tt.head, 1); err == nil {
				t.Fatal("want error")
			}
		})
	}
	if _, err := New(testCfg(5), 6, 1); !errors.Is(err, ErrHeadCount) {
		t.Errorf("head too big: got %v, want ErrHeadCount", err)
	}
}

func TestNew(t *testing.T) {
	for _, head := range []int{2, 5, 13} {
		s := mustNew(t, 13, head, uint64(head))
		if s.HeadCount() != head {
			t.Errorf("head %d: got %d seats", head, s.HeadCount())
		}
		checkInvariants(t, s)
		for i, sl := range s.Slots[1:] {
			if sl.Human() || sl.Ready {
				t.Errorf("seat %d: want idle NPC, got %+v", i+1, sl)
			}
		}
		if s.Rules != Preset(DiffNormal) || s.Next != 2 {
			t.Errorf("rules %+v next %d", s.Rules, s.Next)
		}
	}
}

func TestNewIsRandom(t *testing.T) {
	first := mustNew(t, 13, 13, 1).Slots
	for seed := uint64(2); seed < 10; seed++ {
		if !reflect.DeepEqual(first, mustNew(t, 13, 13, seed).Slots) {
			return
		}
	}
	t.Error("every seed dealt the same characters")
}

func TestJoinLeave(t *testing.T) {
	s := mustNew(t, 13, 4, 7)
	before := cloneSlots(s.Slots)
	s2, p, err := Join(s)
	if err != nil || p != 2 {
		t.Fatalf("Join: p=%d err=%v", p, err)
	}
	if s2.Slots[1].Player != 2 || s2.Slots[1].Char != before[1].Char {
		t.Errorf("seat 1 after join: %+v (was %+v)", s2.Slots[1], before[1])
	}
	s3, p3, _ := Join(s2)
	if p3 != 3 || s3.Slots[2].Player != 3 {
		t.Errorf("second guest: p=%d seat2=%+v", p3, s3.Slots[2])
	}
	s4, err := SetReady(s3, 2, true)
	if err != nil {
		t.Fatal(err)
	}
	s5, err := Leave(s4, 2)
	if err != nil {
		t.Fatal(err)
	}
	if s5.Slots[1] != (Slot{Char: before[1].Char}) {
		t.Errorf("seat 1 after leave: %+v", s5.Slots[1])
	}
	// The freed seat is the lowest NPC seat; the next guest gets number 4.
	s6, p6, _ := Join(s5)
	if p6 != 4 || s6.Slots[1].Player != 4 {
		t.Errorf("rejoin: p=%d seat1=%+v", p6, s6.Slots[1])
	}
	checkInvariants(t, s6)
}

func TestJoinFull(t *testing.T) {
	s := mustJoin(t, mustNew(t, 5, 3, 1), 2)
	got, _, err := Join(s)
	if !errors.Is(err, ErrFull) || !reflect.DeepEqual(got, s) {
		t.Errorf("got err %v", err)
	}
}

func TestLeaveErrors(t *testing.T) {
	s := mustJoin(t, mustNew(t, 5, 3, 1), 1)
	tests := []struct {
		p    PlayerNo
		want error
	}{
		{Host, ErrHostLeave},
		{3, ErrUnknownPlayer},
		{0, ErrUnknownPlayer},
	}
	for _, tt := range tests {
		if _, err := Leave(s, tt.p); !errors.Is(err, tt.want) {
			t.Errorf("Leave(%d): got %v, want %v", tt.p, err, tt.want)
		}
	}
}

func TestPick(t *testing.T) {
	s := mustJoin(t, mustNew(t, 6, 4, 3), 1) // P1 seat 0, P2 seat 1, NPCs 2, 3
	p2 := s.Slots[1].Char
	npc := s.Slots[2].Char
	host := s.Slots[0].Char

	if _, err := Pick(s, Host, p2); !errors.Is(err, ErrTaken) {
		t.Errorf("pick guest's char: %v", err)
	}
	if _, err := Pick(s, Host, "nope"); !errors.Is(err, ErrUnknownChar) {
		t.Errorf("pick unknown: %v", err)
	}
	if _, err := Pick(s, Host, s.Cfg.Boss); !errors.Is(err, ErrUnknownChar) {
		t.Errorf("pick boss: %v", err)
	}
	if _, err := Pick(s, 9, npc); !errors.Is(err, ErrUnknownPlayer) {
		t.Errorf("pick by stranger: %v", err)
	}
	if got, err := Pick(s, Host, host); err != nil || !reflect.DeepEqual(got, s) {
		t.Errorf("re-pick own char changed state (err %v)", err)
	}

	got, err := Pick(s, Host, npc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Slots[0].Char != npc {
		t.Errorf("host has %q, want %q", got.Slots[0].Char, npc)
	}
	if got.Slots[2].Char == npc || got.Slots[2].Human() {
		t.Errorf("NPC kept the char: %+v", got.Slots[2])
	}
	checkInvariants(t, got)
}

// When every other char is held, the displaced NPC must take the picker's old one.
func TestPickFullRoster(t *testing.T) {
	s := mustNew(t, 3, 3, 5)
	old, npc := s.Slots[0].Char, s.Slots[1].Char
	got, err := Pick(s, Host, npc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Slots[1].Char != old {
		t.Errorf("NPC got %q, want the freed %q", got.Slots[1].Char, old)
	}
	checkInvariants(t, got)
}

func TestCycle(t *testing.T) {
	// Fix the deal so the expectations are readable: host c0, P2 c1, NPC c2.
	s := mustJoin(t, mustNew(t, 5, 3, 1), 1)
	s.Slots = []Slot{{Player: Host, Char: "c0"}, {Player: 2, Char: "c1"}, {Char: "c2"}}
	tests := []struct {
		name string
		p    PlayerNo
		dir  int
		want string
	}{
		{"next skips the guest", Host, 1, "c2"},
		{"prev wraps", Host, -1, "c4"},
		{"guest next takes the NPC's", 2, 1, "c2"},
		{"guest prev skips the host", 2, -1, "c4"},
		{"big dir is one step", Host, 5, "c2"},
		{"zero is a no-op", Host, 0, "c0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Cycle(s, tt.p, tt.dir)
			if err != nil {
				t.Fatal(err)
			}
			if c := seatOf(t, got, tt.p).Char; c != tt.want {
				t.Errorf("got %q, want %q", c, tt.want)
			}
			checkInvariants(t, got)
		})
	}
	if _, err := Cycle(s, 7, 1); !errors.Is(err, ErrUnknownPlayer) {
		t.Errorf("stranger: %v", err)
	}
}

// With every other char held by humans, Cycle stays put.
func TestCycleBlocked(t *testing.T) {
	s := mustJoin(t, mustNew(t, 2, 2, 1), 1)
	got, err := Cycle(s, Host, 1)
	if err != nil || !reflect.DeepEqual(got, s) {
		t.Errorf("err %v, changed %v", err, !reflect.DeepEqual(got, s))
	}
}

func TestSetReadyAndStart(t *testing.T) {
	s := mustNew(t, 13, 4, 2)
	if !CanStart(s) {
		t.Error("single player cannot start")
	}
	m, err := Start(s, Host)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Chars) != 5 || m.Chars[0] != "boss" || m.Players[0] != 0 || m.Players[1] != Host {
		t.Errorf("match %+v", m)
	}
	for i, sl := range s.Slots {
		if m.Chars[i+1] != sl.Char || m.Players[i+1] != sl.Player {
			t.Errorf("actor %d: %q/%d vs seat %+v", i+1, m.Chars[i+1], m.Players[i+1], sl)
		}
	}
	if a, ok := m.ActorOf(Host); !ok || a != 1 {
		t.Errorf("ActorOf(host) = %d %v", a, ok)
	}

	s = mustJoin(t, s, 2)
	if CanStart(s) {
		t.Error("can start with unready guests")
	}
	if _, err := Start(s, Host); !errors.Is(err, ErrNotReady) {
		t.Errorf("start unready: %v", err)
	}
	if _, err := Start(s, 2); !errors.Is(err, ErrNotHost) {
		t.Errorf("start by guest: %v", err)
	}
	s, _ = SetReady(s, 2, true)
	if CanStart(s) {
		t.Error("can start with P3 unready")
	}
	s, _ = SetReady(s, 3, true)
	if !CanStart(s) {
		t.Error("cannot start with all ready")
	}
	if !seatOf(t, s, 2).Ready {
		t.Error("P2 not ready")
	}
	if got, err := SetReady(s, Host, true); err != nil || seatOf(t, got, Host).Ready {
		t.Errorf("host ready: err %v ready %v", err, seatOf(t, got, Host).Ready)
	}
	if _, err := SetReady(s, 9, true); !errors.Is(err, ErrUnknownPlayer) {
		t.Errorf("stranger ready: %v", err)
	}
	m, err = Start(s, Host)
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := m.ActorOf(3); !ok || a != 3 {
		t.Errorf("ActorOf(3) = %d %v", a, ok)
	}
	m.Chars[1] = "x" // the Match must not alias the State
	if s.Slots[0].Char == "x" {
		t.Error("Match aliases State")
	}
}

func TestSetHeadCount(t *testing.T) {
	base := mustNew(t, 13, 5, 4)
	base = mustJoin(t, base, 1)
	base, _ = Leave(base, 2)
	base = mustJoin(t, base, 2) // P3 seat 1, P4 seat 2; NPCs 3, 4
	base.Slots[4], base.Slots[2] = base.Slots[2], base.Slots[4]
	// now: H, P3, NPC, NPC, P4

	tests := []struct {
		name    string
		by      PlayerNo
		n       int
		wantErr error
		players []PlayerNo
	}{
		{"guest", 3, 6, ErrNotHost, nil},
		{"below humans", Host, 2, ErrHeadCount, nil},
		{"above roster", Host, 14, ErrHeadCount, nil},
		{"same", Host, 5, nil, []PlayerNo{1, 3, 0, 0, 4}},
		{"shrink one drops last NPC", Host, 4, nil, []PlayerNo{1, 3, 0, 4}},
		{"shrink to humans", Host, 3, nil, []PlayerNo{1, 3, 4}},
		{"grow", Host, 8, nil, []PlayerNo{1, 3, 0, 0, 4, 0, 0, 0}},
		{"grow to max", Host, 13, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SetHeadCount(base, tt.by, tt.n)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				if !reflect.DeepEqual(got, base) {
					t.Error("error changed the state")
				}
				return
			}
			if got.HeadCount() != tt.n {
				t.Errorf("head %d", got.HeadCount())
			}
			if tt.players != nil {
				var ps []PlayerNo
				for _, sl := range got.Slots {
					ps = append(ps, sl.Player)
				}
				if !reflect.DeepEqual(ps, tt.players) {
					t.Errorf("players %v, want %v", ps, tt.players)
				}
			}
			checkInvariants(t, got)
		})
	}
}

func TestHeadCountMinimum(t *testing.T) {
	s := mustNew(t, 13, 3, 1)
	if _, err := SetHeadCount(s, Host, 1); !errors.Is(err, ErrHeadCount) {
		t.Errorf("1 seat: %v", err)
	}
	if got, err := SetHeadCount(s, Host, MinPlayers); err != nil || got.HeadCount() != MinPlayers {
		t.Errorf("min: %v", err)
	}
}

func TestSetRules(t *testing.T) {
	s := mustNew(t, 13, 3, 1)
	hard := Preset(DiffHard)
	got, err := SetRules(s, Host, hard)
	if err != nil || got.Rules != hard {
		t.Errorf("host set: %v %+v", err, got.Rules)
	}
	if _, err := SetRules(s, 2, hard); !errors.Is(err, ErrNotHost) {
		t.Errorf("guest set: %v", err)
	}
	bad := sim.Rules{BallSpeed: sim.MaxBallSpeed + 1, BallSlowdown: 1}
	got, err = SetRules(s, Host, bad)
	if err == nil || got.Rules != s.Rules {
		t.Errorf("bad rules: %v %+v", err, got.Rules)
	}
}

func TestPresets(t *testing.T) {
	if Preset(DiffNormal) != sim.DefaultRules() || Preset(DiffCustom) != sim.DefaultRules() {
		t.Error("normal/custom must be the defaults")
	}
	e, n, h := Preset(DiffEasy), Preset(DiffNormal), Preset(DiffHard)
	if e == n || h == n || e == h {
		t.Errorf("presets not distinct: %+v %+v %+v", e, n, h)
	}
	for _, d := range []Difficulty{DiffEasy, DiffNormal, DiffHard} {
		r := Preset(d)
		if err := r.Validate(); err != nil {
			t.Errorf("preset %d: %v", d, err)
		}
		if !onGrid(r.BallSpeed, 0.5) || !onGrid(r.BallSlowdown, 0.25) {
			t.Errorf("preset %d off the UI grid: %+v", d, r)
		}
		if DifficultyOf(r) != d {
			t.Errorf("DifficultyOf(Preset(%d)) = %d", d, DifficultyOf(r))
		}
	}
	if e.BallSpeed > n.BallSpeed || h.BallSpeed < n.BallSpeed {
		t.Errorf("speeds not ordered: easy %v normal %v hard %v", e.BallSpeed, n.BallSpeed, h.BallSpeed)
	}
	if DifficultyOf(sim.Rules{BallSpeed: 6.5, BallSlowdown: 1}) != DiffCustom {
		t.Error("tweaked rules should be custom")
	}
}

func onGrid(v, step float64) bool {
	q := v / step
	return q == float64(int(q))
}
