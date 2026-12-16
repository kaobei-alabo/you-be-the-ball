package view

import (
	"math"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// testModel is seat 0's model over the fake field, with a world whose
// buildings have names and boxes.
func testModel() *Model {
	w := &world.World{Respawn: [2]world.Pt{world.PX(100, 900), world.PX(900, 100)}}
	for i := range w.Buildings {
		x := int32(40 + 60*(i%7))
		w.Buildings[i] = world.Building{ID: uint8(i), Team: world.Team(i / 7), Lane: int8(i % 3), Tier: world.Tier(i % 3),
			Name: "大樓", Box: pxBox(x, 700, x+40, 740), Range: 200}
	}
	w.Buildings[6].Lane, w.Buildings[13].Lane = -1, -1
	m := newModel(0, teams2(), w, worldgen.HeightGrid{}, Config{}, func() walls { return fakeField() })
	m.SetSeats([]string{"mia", "ziv"})
	return m
}

// step pushes one picture with its events and draws a frame at the
// picture's arrival time (one picture and one frame a tick, as on a 60 Hz
// screen; the render clock runs RenderDelay behind).
func step(m *Model, p *rules.Picture, evs ...rules.Event) *Frame {
	m.Push(*p, evs, tickAt(p.Tick))
	return m.Frame(tickAt(p.Tick))
}

// playOn steps pictures like p from tick from up to (not including) to,
// until the render clock has played what came before, and returns the
// last frame.
func playOn(m *Model, p rules.Picture, from, to uint32) *Frame {
	var f *Frame
	for tk := from; tk < to; tk++ {
		p.Tick = tk
		f = step(m, &p)
	}
	return f
}

// TestShotsFlyAndLand: a shot leaves from the drawn shooter, follows its
// target, arcs above the ground and is gone once its flight time is up;
// a death removes the shots at the dead.
func TestShotsFlyAndLand(t *testing.T) {
	m := testModel()
	shooter, target := hp(200, 300, 0), hp(400, 300, 0)
	var f *Frame
	for tk := uint32(1); tk <= 5; tk++ {
		f = step(m, picOf(tk, shooter, target))
	}
	f = step(m, picOf(6, shooter, target), rules.Event{K: rules.EvShot, A: 1, B: 2, X: 200, Y: 300, N: 30, T: ShotFromHero})
	seen, maxH := 0, 0.0
	for tk := uint32(7); tk < 60; tk++ {
		f = step(m, picOf(tk, shooter, target))
		if len(f.Shots) == 1 {
			s := f.Shots[0]
			seen++
			maxH = max(maxH, s.H)
			if s.X < 200-1 || s.X > 400+1 || s.TX != f.Units[1].X || s.Team != world.TeamBlue || s.Char != 0 {
				t.Fatalf("tick %d: shot %+v", tk, s)
			}
		}
	}
	if seen < 20 || seen > 32 || len(f.Shots) != 0 {
		t.Errorf("the shot flew %d frames (want about its 30 ticks) and %d are left", seen, len(f.Shots))
	}
	if maxH < ShotApexH-0.01 {
		t.Errorf("the arc's top is %.2f units, want at least %.2f", maxH, ShotApexH)
	}
	step(m, picOf(60, shooter, target), rules.Event{K: rules.EvShot, A: 1, B: 2, X: 200, Y: 300, N: 30})
	step(m, picOf(61, shooter, target))
	f = step(m, picOf(62, shooter, target), rules.Event{K: rules.EvDeath, A: 2})
	for tk := uint32(63); tk < 75; tk++ { // the flight would last until tick 90
		f = step(m, picOf(tk, shooter, target))
	}
	if len(f.Shots) != 0 {
		t.Errorf("a shot at a dead unit is still drawn")
	}
}

// TestNumbers: a hit on a 社畜 or a building rises as a number, a 0 on a
// locked building too, two together add up into one, a later one steps
// apart and aside; minion-on-minion hits
// make none; numbers fade and go.
func TestNumbers(t *testing.T) {
	m := testModel()
	for _, c := range []struct {
		name string
		ev   rules.Event
		want int
		heal bool
	}{
		{"a hit on a 社畜", rules.Event{K: rules.EvHit, A: 64, B: 2, X: 400, Y: 300, N: 52}, 1, false},
		{"a hit on a building", rules.Event{K: rules.EvHit, A: 1, B: 20, N: 26}, 1, false},
		{"the 0 on a locked building", rules.Event{K: rules.EvHit, A: 64, B: 21, N: 0}, 1, false},
		{"minion on minion", rules.Event{K: rules.EvHit, A: 64, B: 65, X: 500, Y: 300, N: 18}, 0, false},
		{"a heal", rules.Event{K: rules.EvHeal, A: 1, B: 1, N: 12}, 1, true},
	} {
		m = testModel()
		playOn(m, *picOf(1, hp(200, 300, 0), hp(400, 300, 0)), 1, 10)
		step(m, picOf(10, hp(200, 300, 0), hp(400, 300, 0)), c.ev)
		f := playOn(m, *picOf(1, hp(200, 300, 0), hp(400, 300, 0)), 11, 16)
		if len(f.Numbers) != c.want {
			t.Errorf("%s: %d numbers, want %d", c.name, len(f.Numbers), c.want)
			continue
		}
		if c.want == 1 && (f.Numbers[0].N != int32(c.ev.N) || f.Numbers[0].Heal != c.heal || f.Numbers[0].Alpha <= 0) {
			t.Errorf("%s: %+v", c.name, f.Numbers[0])
		}
	}
	m = testModel()
	two := *picOf(1, hp(200, 300, 0), hp(400, 300, 0))
	playOn(m, two, 1, 10)
	hit := rules.Event{K: rules.EvHit, A: 1, B: 2, N: 40}
	step(m, picOf(10, hp(200, 300, 0), hp(400, 300, 0)), hit, hit)
	f := playOn(m, two, 11, 16)
	if len(f.Numbers) != 1 || f.Numbers[0].N != 80 {
		t.Errorf("two hits together: %+v, want one number of 80", f.Numbers)
	}
	later := 11 + uint32(NumberMergeSecs*tps) // after the merge window, inside the stack's
	step(m, picOf(later, hp(200, 300, 0), hp(400, 300, 0)), hit)
	f = playOn(m, two, later+1, later+2)
	if len(f.Numbers) != 2 || f.Numbers[0].H == f.Numbers[1].H || f.Numbers[0].X == f.Numbers[1].X {
		t.Errorf("a hit after the merge window: %+v, want two numbers apart, side by side", f.Numbers)
	}
	f = playOn(m, two, later+2, later+uint32(NumberSecs*tps)+2)
	if len(f.Numbers) != 0 {
		t.Errorf("%d numbers left after %.1f s", len(f.Numbers), NumberSecs)
	}
}

// TestBuildingsShowTheirState: damage states by HP share, fallen as a
// ruin, locked and hit flags passed on; every building goes dark when the
// lights go out; your own building hit raises one alert line.
func TestBuildingsShowTheirState(t *testing.T) {
	m := testModel()
	rec := func(hp uint16, locked, fallen, hit bool) rules.BldRec {
		return rules.BldRec{HP: hp, Locked: locked, Fallen: fallen, HitRecent: hit}
	}
	full := picOf(1, hp(200, 300, 0))
	for range 14 {
		full.Bldg = rules.AppendBldg(full.Bldg, rec(1000, false, false, false))
	}
	step(m, full)
	p := picOf(2, hp(200, 300, 0))
	for i, r := range []rules.BldRec{rec(1000, true, false, false), rec(690, false, false, false), rec(340, false, false, true),
		rec(0, false, true, false)} {
		_ = i
		p.Bldg = rules.AppendBldg(p.Bldg, r)
	}
	for range 10 {
		p.Bldg = rules.AppendBldg(p.Bldg, rec(1000, false, false, false))
	}
	step(m, p)
	f := playOn(m, *p, 3, 10)
	want := []BldShow{{State: BldIntact, HP: 1, Locked: true}, {State: BldHurt, HP: 0.69}, {State: BldLow, HP: 0.34, Hit: true}, {State: BldRuin, HP: 0}}
	for i, w := range want {
		if g := f.Bldg[i]; g.State != w.State || math.Abs(float64(g.HP-w.HP)) > 1e-4 || g.Locked != w.Locked || g.Hit != w.Hit {
			t.Errorf("building %d: %+v, want %+v", i, g, w)
		}
	}
	if len(f.Alerts) != 1 || !strings.Contains(f.Alerts[0].Text, "遭攻擊") {
		t.Errorf("alerts %+v, want one 「遭攻擊」 for your building", f.Alerts)
	}
	end := picOf(10, hp(200, 300, 0))
	end.Phase, end.End, end.Bldg = rules.PhaseEnding, rules.EndLights<<2|uint8(world.TeamNeutral), p.Bldg
	if f = step(m, end); !f.Bldg[5].Dark || !f.Bldg[13].Dark {
		t.Errorf("大樓熄燈 leaves buildings lit: %+v", f.Bldg[5])
	}
}

// TestPickAndEnding: the pick screen shows every seat's cursor and lock
// with names and teams; the Ending's card has the score, levels and MVP,
// and the result card waits for the end glide.
func TestPickAndEnding(t *testing.T) {
	m := testModel()
	p := picOf(1, rules.HeroPic{Char: -1}, rules.HeroPic{Char: -1})
	p.Phase, p.PhaseLeft = rules.PhasePick, uint16(12*tps)
	p.Pick = []rules.PickPic{{Cursor: 2, Locked: true, Char: 2}, {Cursor: -1, Char: -1}}
	f := step(m, p)
	if f.Pick == nil || len(f.Pick.Seats) != 2 || !f.Pick.Solo || f.Pick.Me != 0 || math.Abs(f.Pick.Left-12) > 1e-9 {
		t.Fatalf("pick %+v", f.Pick)
	}
	if s := f.Pick.Seats[0]; s.Name != "mia" || !s.Locked || s.Char != 2 || s.Team != world.TeamBlue {
		t.Errorf("seat 0 %+v", s)
	}
	if s := f.Pick.Seats[1]; s.Name != "ziv" || s.Cursor != -1 || s.Team != world.TeamRed {
		t.Errorf("seat 1 %+v", s)
	}
	e := picOf(2, hp(200, 300, 0), hp(400, 300, 0))
	e.Heroes[0].Char, e.Heroes[0].Lvl, e.Heroes[1].Char, e.Heroes[1].Lvl = int8(kit.CharSales), 6, int8(kit.CharEngineer), 5
	e.Phase, e.End, e.Clock = rules.PhaseEnding, rules.EndHQ<<2|uint8(world.TeamRed), 1000*10
	e.Score = []rules.ScorePic{{Kills: 3, Deaths: 1, MVP: true}, {Kills: 1, Deaths: 3, Assists: 2}}
	f = step(m, e)
	if f.Pick != nil || f.End == nil || f.End.Card == nil {
		t.Fatalf("ending: pick %v, end %+v", f.Pick, f.End)
	}
	c := f.End.Card
	if c.Winner != world.TeamBlue || c.Reason != rules.EndHQ || c.MVP != 0 || c.Seconds != 1000 || len(c.Rows) != 2 {
		t.Errorf("card %+v", c)
	}
	if r := c.Rows[1]; r.Name != "ziv" || r.Char != kit.CharEngineer || r.Level != 5 || r.Deaths != 3 || r.Assist != 2 || r.Team != world.TeamRed {
		t.Errorf("row 1 %+v", r)
	}
	for tk := uint32(3); tk < 3+uint32(EndGlideSecs*tps); tk++ {
		e.Tick = tk
		f = step(m, e)
	}
	if f.End.T < EndGlideSecs-0.1 || f.HUD.LightOff != 0 {
		t.Errorf("after the glide: T %.2f, LightOff %v", f.End.T, f.HUD.LightOff)
	}
}

// TestCountdownAndTrain: the 3-2-1 is counted from the phase's ticks left;
// the 15:00 train crosses on the render clock after its alert.
func TestCountdownAndTrain(t *testing.T) {
	m := testModel()
	p := picOf(1, hp(200, 300, 0))
	p.Phase, p.PhaseLeft = rules.PhaseCountdown, uint16(2.5*tps)
	if f := step(m, p); f.HUD.Count != 3 {
		t.Errorf("2.5 s left: count %d, want 3", f.HUD.Count)
	}
	p.Tick, p.PhaseLeft = 2, uint16(0.4*tps)
	if f := step(m, p); f.HUD.Count != 1 {
		t.Errorf("0.4 s left: count %d, want 1", f.HUD.Count)
	}
	q := picOf(3, hp(200, 300, 0))
	step(m, q, rules.Event{K: rules.EvAlert, N: alertLastTrain}, rules.Event{K: rules.EvGo})
	f := playOn(m, *q, 4, 10)
	if !f.HUD.Go || len(f.Alerts) != 1 || f.Alerts[0].Text != StrAlertLastTrain {
		t.Errorf("go %v, alerts %+v", f.HUD.Go, f.Alerts)
	}
	if f = playOn(m, *q, 10, 3+uint32(TrainSecs*tps/2)+3); f.HUD.Train < 0.4 || f.HUD.Train > 0.6 {
		t.Errorf("half way: train %.2f", f.HUD.Train)
	}
	if f = playOn(m, *q, 3+uint32(TrainSecs*tps/2)+3, 3+uint32(TrainSecs*tps)+6); f.HUD.Train != 0 {
		t.Errorf("after it: train %.2f", f.HUD.Train)
	}
}

// TestHitAlertNamesTheBuilding: the 「…遭攻擊」 line names each building by
// lane and tier, and the 總公司 by its tier alone.
func TestHitAlertNamesTheBuilding(t *testing.T) {
	w := world.Get()
	for i := range w.Buildings {
		b := &w.Buildings[i]
		want := "總公司 遭攻擊"
		if b.Tier != world.TierHQ {
			want = laneNames[b.Lane] + " " + tierNames[b.Tier] + " 遭攻擊"
		}
		if got := hitAlertText(b); got != want {
			t.Errorf("%s: %q, want %q", b.Name, got, want)
		}
	}
}

// TestAWaveHitShowsOneNumber: an area of one 社畜 landing on a 社畜 and a
// whole wave in one tick raises the 社畜's number and one for the
// minions between them, not one a minion (the look review of M4: twenty
// equal numbers merged into one unreadable string); the next tick's blow
// on the wave raises its own.
func TestAWaveHitShowsOneNumber(t *testing.T) {
	m := testModel()
	two := *picOf(1, hp(200, 300, 0), hp(400, 300, 0))
	playOn(m, two, 1, 10)
	evs := []rules.Event{{K: rules.EvHit, A: 1, B: 2, X: 400, Y: 300, N: 465}}
	e := rules.Event{K: rules.EvHit, A: 1, B: 64, Y: 320, N: 465}
	for i := range 12 {
		e.X = int16(420 + 6*i)
		evs = append(evs, e)
		e.B++
	}
	step(m, picOf(10, hp(200, 300, 0), hp(400, 300, 0)), evs...)
	f := playOn(m, two, 11, 14)
	if len(f.Numbers) != 2 {
		t.Fatalf("%d numbers for one blow on a 社畜 and a wave, want 2", len(f.Numbers))
	}
	step(m, picOf(14, hp(200, 300, 0), hp(400, 300, 0)), rules.Event{K: rules.EvHit, A: 1, B: 70, X: 440, Y: 320, N: 50})
	if f := playOn(m, two, 15, 21); len(f.Numbers) != 3 {
		t.Fatalf("%d numbers after a later blow on a minion, want 3", len(f.Numbers))
	}
}

// TestTheChairmanShoutsOnce: setting 董事長立牌 says so once, at the
// standee (its fall has a shout of its own).
func TestTheChairmanShoutsOnce(t *testing.T) {
	rec := RecipeOf(kit.CharSecretary, 2)
	n := 0
	for _, st := range []uint8{CastWind, CastGo, CastLand} {
		for _, p := range rec.Stages[st] {
			if p.Stamp != "" {
				n++
				if p.Stamp != "董事長駕到" {
					t.Errorf("a second shout %q", p.Stamp)
				}
			}
		}
	}
	if n != 1 {
		t.Fatalf("%d shouts, want 1", n)
	}
}

// TestADropIsSaid: another player's 社畜 going 去開會 (hidden, so it would
// just vanish) and coming back each say a line with the player's name;
// your own does not.
func TestADropIsSaid(t *testing.T) {
	cases := []struct {
		name string
		e    rules.Event
		want string
	}{
		{"a teammate drops", rules.Event{K: rules.EvMeeting, A: 2}, "小美 斷線，去開會了"},
		{"it comes back", rules.Event{K: rules.EvBack, A: 2}, "小美 開完會回來了"},
		{"you drop", rules.Event{K: rules.EvMeeting, A: 1}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := testModel()
			m.SetSeats([]string{"我", "小美"})
			m.announce(c.e, 10)
			got := ""
			if len(m.notices) > 0 {
				got = m.notices[len(m.notices)-1].text
			}
			if got != c.want {
				t.Errorf("line %q, want %q", got, c.want)
			}
		})
	}
}

// TestTheBonusIsSaid: when your 社畜's most health rises over its level's
// own (a teammate away: the short-handed bonus), one line says why, and
// one more when it goes; a level-up's growth says nothing.
func TestTheBonusIsSaid(t *testing.T) {
	m := testModel()
	base := kit.Get(kit.CharSales).HPAt(1)
	pics := []struct {
		maxHP float64
		lvl   uint8
		want  string
	}{
		{base, 1, ""},
		{base * 1.15, 1, StrAlertShortOn},
		{base * 1.15, 1, ""},
		{kit.Get(kit.CharSales).HPAt(2) * 1.15, 2, ""},
		{kit.Get(kit.CharSales).HPAt(2), 2, StrAlertShortOff},
		{kit.Get(kit.CharSales).HPAt(3), 3, ""},
	}
	for i, c := range pics {
		n := len(m.notices)
		p := rules.Picture{Tick: uint32(i + 1), Phase: rules.PhaseFight, Heroes: []rules.HeroPic{
			{Char: int8(kit.CharSales), HP: int16(c.maxHP), MaxHP: int16(c.maxHP), Lvl: c.lvl}, {Char: int8(kit.CharService)}}}
		m.pushMatch(&p)
		got := ""
		if len(m.notices) > n {
			got = m.notices[len(m.notices)-1].text
		}
		if got != c.want {
			t.Errorf("picture %d: line %q, want %q", i, got, c.want)
		}
	}
}
