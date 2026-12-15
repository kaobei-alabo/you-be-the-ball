package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestTeamMixScores is the pick's scoring, case by case.
func TestTeamMixScores(t *testing.T) {
	cases := []struct {
		name string
		mix  teamMix
		c    kit.CharID
		want float64
	}{
		{"alone: never one that needs teammates", teamMix{size: 1, alone: true}, kit.CharManager, -100},
		{"alone: a fighter is tough and fine", teamMix{size: 1, alone: true}, kit.CharSales, 2},
		{"a second support never", teamMix{size: 3, supports: 1}, kit.CharHR, -100},
		{"no one tough yet: a tank", teamMix{size: 3, damage: true}, kit.CharService, 2},
		{"no damage yet: a marksman", teamMix{size: 3, tough: true}, kit.CharEngineer, 2},
		{"empty team: an assassin is damage", teamMix{size: 2}, kit.CharIntern, 2},
		{"the third of a full team may support", teamMix{size: 3, tough: true, damage: true}, kit.CharSecretary, 1.5},
		{"in 2v2 a support only fills", teamMix{size: 2, tough: true}, kit.CharPM, 0},
		{"tough and damage there: a tank adds nothing", teamMix{size: 3, tough: true, damage: true}, kit.CharManager, 0},
	}
	for _, c := range cases {
		if got := c.mix.score(kit.Get(c.c)); got != c.want {
			t.Errorf("%s: %s scores %v, want %v", c.name, kit.Get(c.c).Name, got, c.want)
		}
	}
}

// TestCursorKey is the press that walks a cursor to its card.
func TestCursorKey(t *testing.T) {
	cases := []struct {
		cur, want int8
		in        rules.Input
	}{
		{-1, 5, rules.Input{Down: true}},  // no cursor yet: any press shows it
		{0, 9, rules.Input{Down: true}},   // the other row first
		{9, 9, rules.Input{Attack: true}}, // there: lock
		{0, 2, rules.Input{Right: true}},
		{0, 5, rules.Input{Left: true}}, // round the end is shorter
		{6, 0, rules.Input{Right: true}},
		{10, 7, rules.Input{Left: true}},
	}
	for _, c := range cases {
		if got := cursorKey(c.cur, c.want); got != c.in {
			t.Errorf("cursor %d to %d: %+v, want %+v", c.cur, c.want, got, c.in)
		}
	}
}

// pickRun plays the Pick phase of a match of n seats where the people's
// drivers are given and every other seat is a computer player, and
// returns the picks and when each seat locked.
func pickRun(t *testing.T, n int, seed uint64, people map[game.SeatID]devdrive.Driver) ([]rules.PickPic, [sim.MaxSeats]uint32) {
	t.Helper()
	setup := setupOf(match0{seats: n, seed: seed})
	var only []game.SeatID
	for i := range n {
		if _, ok := people[game.SeatID(i)]; !ok {
			only = append(only, game.SeatID(i))
		}
	}
	c := NewCrew(setup, StrengthOf(StrengthNormal), only...)
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(), setup)
	var locked [sim.MaxSeats]uint32
	var p *rules.Picture
	for range 60 * sim.TPS {
		in := map[game.SeatID]rules.Input{}
		for i := range n {
			id := game.SeatID(i)
			if d, ok := people[id]; ok {
				in[id] = d.Next(p, id)
			} else {
				in[id] = c.Input(p, id)
			}
		}
		r.Step(in)
		p = &r.State
		if p.Phase == rules.PhasePick || p.Phase == rules.PhaseLineup {
			for i, pp := range p.Pick {
				if pp.Locked && locked[i] == 0 {
					locked[i] = p.Tick
				}
			}
		}
		if p.Phase == rules.PhaseLineup {
			return p.Pick, locked
		}
	}
	t.Fatal("the Pick phase did not end")
	return nil, locked
}

// hover shows a person's cursor on the first free card (主管) with one
// press, and never locks: the timer gives it the hovered card.
func hover() devdrive.Driver {
	return devdrive.Script(devdrive.Step{Ticks: 30}, devdrive.Step{Ticks: 1, In: rules.Input{Down: true}})
}

// TestComputerSeatsPickAfterThePeople: in a practice 3v3 the person locks
// 工程師; its two computer teammates lock after it, the enemy's three on
// their own, every 社畜 once, and each team has someone tough, someone
// who deals damage and at most one support.
func TestComputerSeatsPickAfterThePeople(t *testing.T) {
	for seed := range uint64(6) {
		picks, at := pickRun(t, 6, seed, map[game.SeatID]devdrive.Driver{0: devdrive.Picker(kit.CharEngineer)})
		if picks[0].Char != int8(kit.CharEngineer) {
			t.Fatalf("seed %d: the person got %d, not 工程師", seed, picks[0].Char)
		}
		for _, s := range []int{2, 4} {
			if at[s] <= at[0] {
				t.Errorf("seed %d: computer seat %d locked at tick %d, not after the person (%d)", seed, s, at[s], at[0])
			}
		}
		checkMix(t, seed, picks, 6)
	}
}

// TestComputerSeatsLeaveTheHoveredCard: a person who hovers over 主管 and
// never locks keeps it (the timer gives it, but in a 1v1): no computer
// seat takes it,
// and they all lock before the timer, near its end.
func TestComputerSeatsLeaveTheHoveredCard(t *testing.T) {
	for _, n := range []int{2, 4, 6} {
		picks, at := pickRun(t, n, uint64(n), map[game.SeatID]devdrive.Driver{0: hover()})
		if n > 2 && picks[0].Char != int8(kit.CharManager) { // alone in a 1v1 the timer never gives 主管
			t.Errorf("%d seats: the person hovering 主管 got %d", n, picks[0].Char)
		}
		for i := 1; i < n; i++ {
			if picks[i].Char == int8(kit.CharManager) {
				t.Errorf("%d seats: computer seat %d took the hovered 主管", n, i)
			}
			if at[i] == 0 || at[i] >= at[0] {
				t.Errorf("%d seats: computer seat %d locked at %d, the timer at %d", n, i, at[i], at[0])
			}
		}
		checkMix(t, uint64(n), picks, n)
	}
}

// checkMix holds the team rules on a finished pick.
func checkMix(t *testing.T, seed uint64, picks []rules.PickPic, n int) {
	t.Helper()
	seen := map[int8]bool{}
	setup := setupOf(match0{seats: n, seed: seed})
	teams := rules.TeamsOf(setup)
	var tough, damage [2]bool
	var supports [2]int
	for i, p := range picks {
		if seen[p.Char] {
			t.Errorf("seed %d: 社畜 %d taken twice", seed, p.Char)
		}
		seen[p.Char] = true
		ch := kit.Get(kit.CharID(p.Char))
		tm := teams[i]
		tough[tm] = tough[tm] || ch.Role == kit.RoleTank || ch.Role == kit.RoleFighter
		damage[tm] = damage[tm] || ch.Role == kit.RoleMarksman || ch.Role == kit.RoleMage || ch.Role == kit.RoleAssassin
		if ch.Support {
			supports[tm]++
		}
		if n == 2 && ch.NeedsTeammate && i != 0 {
			t.Errorf("seed %d: computer seat %d took %s alone", seed, i, ch.Name)
		}
	}
	for tm := range world.Team(2) {
		if supports[tm] > 1 {
			t.Errorf("seed %d: team %d has %d supports", seed, tm, supports[tm])
		}
		if n >= 4 && !(tough[tm] && damage[tm]) {
			t.Errorf("seed %d: team %d has tough %v, damage %v", seed, tm, tough[tm], damage[tm])
		}
	}
}

// TestPicksFollowTheSeed: the same seed picks the same, and the seeds do
// not all pick alike.
func TestPicksFollowTheSeed(t *testing.T) {
	a, _ := pickRun(t, 6, 7, nil)
	b, _ := pickRun(t, 6, 7, nil)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("seed 7 picked %+v, then %+v", a, b)
		}
	}
	differ := false
	for seed := range uint64(5) {
		c, _ := pickRun(t, 6, seed, nil)
		for i := range c {
			differ = differ || c[i].Char != a[i].Char
		}
		checkMix(t, seed, c, 6)
	}
	if !differ {
		t.Error("five seeds picked exactly as seed 7")
	}
}
