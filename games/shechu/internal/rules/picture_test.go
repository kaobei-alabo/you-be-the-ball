package rules

import (
	"bytes"
	"encoding/gob"
	"reflect"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestPicksOption: Picks gives each seat its 社畜 and skips the Pick
// phase; a list of the wrong length or with a 社畜 twice is refused.
func TestPicksOption(t *testing.T) {
	r := start(t, New(Picks(kit.CharHR, kit.CharAuditor)), players(2))
	toFight(t, r)
	if c := r.State.Heroes; c[0].Char != int8(kit.CharHR) || c[1].Char != int8(kit.CharAuditor) || c[0].MaxHP != 700 {
		t.Errorf("heroes %+v", c)
	}
	for _, picks := range [][]kit.CharID{{kit.CharHR}, {kit.CharHR, kit.CharHR}, {kit.CharHR, kit.NChars}} {
		if _, err := New(Picks(picks...)).NewMatch(players(2)); err == nil {
			t.Errorf("picks %v accepted", picks)
		}
	}
}

// TestPictureOfAFight: what the picture says of a fight: the building
// records (health, locks, fallen, protection, the recent-hit ring), the
// minion records, a dead 社畜 with its respawn, levels and the XP bar,
// 趕打卡, the kills.
func TestPictureOfAFight(t *testing.T) {
	r := start(t, New(Picks(kit.CharSales, kit.CharManager)), players(2))
	toFight(t, r)
	s := StateOf(r.Match)
	p := r.State
	if len(p.Bldg) != 14*bldRecBytes {
		t.Fatalf("%d bytes of buildings", len(p.Bldg))
	}
	for i, b := range world.Get().Buildings {
		got := p.Building(i)
		if want := uint16(s.Bldg[i].MaxHP); got.HP != want || got.Locked != (b.Tier != world.TierOffice) || got.Fallen || !got.Protected {
			t.Errorf("%s: %+v", b.Name, got)
		}
	}
	if h := p.Heroes[0]; h.Status&StatusRush == 0 || h.Speed != 141 || h.Lvl != 1 || h.XPPct != 0 {
		t.Errorf("at home: %+v", h)
	}
	id := s.AddMinion(world.TeamRed, world.LaneMid, world.KindTemp, world.PX(1280, 720))
	s.Heroes[0].XP = 160 // level 2 at 100, 3 at 220: halfway
	s.Heroes[0].Level = 2
	s.Heroes[1].HP = 1
	s.Hits = append(s.Hits, sim.Hit{From: sim.BldgID(world.HQ(world.TeamBlue)), Seat: -1, Team: world.TeamBlue, To: sim.HeroID(1), Dmg: 5})
	stepSolid(t, r, nil)
	p = r.State
	if n := p.NMinions(); n != 1 {
		t.Fatalf("%d minion records", n)
	}
	// It spawned at the middle of 宵夜圓環 and took its first step.
	if m := p.Minion(0); m.ID != uint16(id) || m.Team != world.TeamRed || m.Kind != world.KindTemp ||
		m.X < 1279 || m.X > 1281 || m.Y < 719 || m.Y > 721 || m.HPFrac != 255 || m.Act != AnimWalk {
		t.Errorf("minion %+v", m)
	}
	h := p.Heroes[1]
	// A building's kill that no 社畜 had a hand in is nobody's (owner question 15).
	if h.Flags&HeroDead == 0 || h.Respawn != 8 || h.HP != 0 || p.Kills != [2]uint8{0, 0} {
		t.Errorf("the dead 主管: %+v, kills %v", h, p.Kills)
	}
	if h := p.Heroes[0]; h.Lvl != 2 || h.XPPct != 50 {
		t.Errorf("level %d at %d%%", h.Lvl, h.XPPct)
	}
	office := 7 // red's first: 營業所
	s.Hits = append(s.Hits, sim.Hit{From: sim.HeroID(0), Seat: -1, Team: world.TeamBlue, To: sim.BldgID(office), Dmg: 1e6})
	stepSolid(t, r, nil)
	if b := r.State.Building(office); !b.Fallen || b.HP != 0 || !b.HitRecent {
		t.Errorf("a fallen 營業所: %+v", b)
	}
	if b := r.State.Building(office + 1); b.Locked {
		t.Errorf("its 分公司 is still locked: %+v", b)
	}
}

// TestFightFramesFit: a 6-seat fight with waves up to the cap on every
// lane (54 minions), every seat holding Attack, sent through one
// persistent encoder and decoder: every frame comes back equal and fits
// the worst-frame budget of architecture 5.5.
func TestFightFramesFit(t *testing.T) {
	r := start(t, New(), players(6))
	toFight(t, r)
	s := StateOf(r.Match)
	var buf bytes.Buffer
	enc, dec := gob.NewEncoder(&buf), gob.NewDecoder(&buf)
	maxB, most := 0, 0
	for frame := range 40 * sim.TPS {
		if frame%(10*sim.TPS) == 0 {
			for lane := range int8(3) {
				l := &world.Get().Lanes[lane]
				for k := range 9 {
					if s.MinionsOn(world.TeamBlue, lane) < sim.MinionCap {
						s.AddMinions(lane, world.BodyKind(1+k%2), l.Offset(l.Len/2-60-float64(k*8), float64(k%3-1)*20))
					}
				}
			}
		}
		in := map[game.SeatID]Input{}
		for i := range 6 {
			d := dirInput((frame/50 + 2*i) % 8)
			in[game.SeatID(i)] = Input{Attack: true, Up: d.Up, Down: d.Down, Left: d.Left, Right: d.Right}
		}
		evs := stepSolid(t, r, in)
		f := wireFrame{State: r.State, Events: evs}
		buf.Reset()
		if err := enc.Encode(f); err != nil {
			t.Fatal(err)
		}
		size := buf.Len()
		var got wireFrame
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(normal(got), normal(f)) {
			t.Fatalf("frame %d does not round-trip", frame)
		}
		if frame > 0 {
			maxB, most = max(maxB, size), max(most, r.State.NMinions())
		}
	}
	t.Logf("fight: max %d B a frame, up to %d minions", maxB, most)
	if maxB > worstFrameBytes || most < 50 {
		t.Errorf("a frame is %d B (budget %d), up to %d minions", maxB, worstFrameBytes, most)
	}
}

// TestPickPictures: the picture carries one pick record per seat exactly
// during Pick and Lineup: no cursor before a seat's first press, then the
// card it hovers, and its 社畜 once locked; the 社畜 themselves show from
// the Countdown.
func TestPickPictures(t *testing.T) {
	r := start(t, New(), players(2))
	for r.State.Phase == PhaseGather {
		stepSolid(t, r, nil)
	}
	stepSolid(t, r, nil)
	p := r.State
	if p.Phase != PhasePick || len(p.Pick) != 2 || p.Pick[0] != (PickPic{Cursor: -1, Char: -1}) || p.Heroes[0].Char != -1 {
		t.Fatalf("the Pick starts with %+v", p)
	}
	press := func(in Input) {
		stepSolid(t, r, map[game.SeatID]Input{0: in})
		stepSolid(t, r, map[game.SeatID]Input{0: {}})
	}
	press(Input{Right: true})
	press(Input{Down: true})
	if c := r.State.Pick[0]; c.Cursor != 7 || c.Locked {
		t.Errorf("after two presses: %+v", c)
	}
	press(Input{Attack: true})
	if c := r.State.Pick[0]; !c.Locked || c.Char != int8(kit.CharDesigner) {
		t.Errorf("locked: %+v", c)
	}
	for r.State.Phase == PhasePick {
		stepSolid(t, r, nil)
	}
	if p := r.State; p.Phase != PhaseLineup || len(p.Pick) != 2 || !p.Pick[1].Locked || p.Pick[1].Char < 0 {
		t.Errorf("the Lineup: %+v", p.Pick)
	}
	for r.State.Phase == PhaseLineup {
		stepSolid(t, r, nil)
	}
	if p := r.State; p.Pick != nil || p.Heroes[0].Char != int8(kit.CharDesigner) {
		t.Errorf("the Countdown: pick %+v, seat 0 plays %d", p.Pick, p.Heroes[0].Char)
	}
}

// TestScoreInTheEnding: the pictures of the Ending carry each seat's line
// of the result card, and its 本月最佳員工 is the result's; the fight's
// pictures carry none.
func TestScoreInTheEnding(t *testing.T) {
	r := start(t, New(StartAt(20*time.Minute-2*time.Second), Picks(kit.CharSales, kit.CharManager, kit.CharIntern, kit.CharService)), players(4))
	toFight(t, r)
	s := StateOf(r.Match)
	s.Heroes[2].Stats.Kills, s.Heroes[1].Stats.Deaths = 3, 300
	if r.State.Score != nil {
		t.Fatal("a fight picture with a score")
	}
	for r.State.Phase == PhaseFight {
		stepSolid(t, r, nil)
	}
	p := r.State
	if p.Phase != PhaseEnding || len(p.Score) != 4 || p.Score[2].Kills != 3 || p.Score[1].Deaths != 255 {
		t.Fatalf("the Ending: %+v", p.Score)
	}
	var out []byte
	for {
		if done, b := r.Match.Over(); done {
			out = b
			break
		}
		stepSolid(t, r, nil)
	}
	res, err := DecodeResult(out)
	if err != nil {
		t.Fatal(err)
	}
	for i, sc := range p.Score {
		if sc.MVP != (i == res.MVP) {
			t.Errorf("seat %d: MVP %v in the picture, the result's is seat %d", i, sc.MVP, res.MVP)
		}
	}
}

// TestNoMinionClashSent: a lane clash sends no minion-on-minion EvHit (no
// screen draws one; they were most of the events of a clash), while the
// minions' deaths and every blow on or by a 社畜 are still sent.
func TestNoMinionClashSent(t *testing.T) {
	r := start(t, New(), players(2))
	toFight(t, r)
	s := StateOf(r.Match)
	l := &world.Get().Lanes[world.LaneMid]
	for k := range 9 {
		s.AddMinions(world.LaneMid, world.BodyKind(1+k%2), l.Offset(l.Len/2-30-float64(k*8), float64(k%3-1)*20))
	}
	var heroHits, deaths int
	for range 20 * sim.TPS {
		for _, e := range stepSolid(t, r, map[game.SeatID]Input{0: {Attack: true}, 1: {Attack: true}}) {
			switch {
			case e.K == EvHit && e.A >= sim.IDMinion && e.B >= sim.IDMinion:
				t.Fatalf("a minion's blow on a minion was sent: %+v", e)
			case e.K == EvHit:
				heroHits++
			case e.K == EvDeath && e.A >= sim.IDMinion:
				deaths++
			}
		}
	}
	if deaths == 0 {
		t.Errorf("no minion died in the clash (%d other hits): the test proves nothing", heroHits)
	}
}
