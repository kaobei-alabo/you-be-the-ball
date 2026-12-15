package bot

import (
	"os"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"strconv"
	"testing"
	"time"
)

// TestExplore prints a whole bots-only match (development aid, SHECHU_EXPLORE=seats).
func TestExplore(t *testing.T) {
	v := os.Getenv("SHECHU_EXPLORE")
	if v == "" {
		t.Skip("SHECHU_EXPLORE not set")
	}
	n, _ := strconv.Atoi(v)
	seed, _ := strconv.Atoi(os.Getenv("SHECHU_SEED"))
	str, _ := strconv.Atoi(os.Getenv("SHECHU_STR"))
	t0 := time.Now()
	every, _ := strconv.Atoi(os.Getenv("SHECHU_TRACE"))
	traceHook = func(c *Crew) { trace(t, c, every) }
	defer func() { traceHook = nil }()
	m := match0{seats: n, seed: uint64(seed), strength: str}
	if os.Getenv("SHECHU_STAND") != "" {
		m.people = map[game.SeatID]devdrive.Driver{0: devdrive.Stand()}
	}
	rep, c, w := play(t, m)
	t.Logf("took %v, %d frames, work %d", time.Since(t0), len(rep.Hashes), c.Work)
	if rep.Result != nil {
		r := result(t, rep)
		t.Logf("winner %q reason %s at %d s", r.Winner, r.Reason, r.Seconds)
		for _, s := range r.Seats {
			t.Logf("seat %d char %d team %s K%d D%d A%d dmg %.0f bld %.0f lvl %d", s.Seat, s.Char, s.Team, s.Kills, s.Deaths, s.Assists, s.Damage, s.BuildingDamage, s.Level)
		}
	}
	t.Logf("levels %v fallen %v longest idle (s) %v", w.topLvl, w.fallen, w.longest)
	t.Logf("uses %v kinds %d casts %d", w.uses, len(w.casts), rep.Casts)
	t.Logf("picks %+v", w.picks)
	t.Logf("minHP %v fellAt %v", w.minHP, w.fellAt)
}

// trace logs every computer seat now and then (SHECHU_TRACE=seconds).
func trace(t testing.TB, c *Crew, every int) {
	s := &c.sight
	if s.phase != 4 || every <= 0 || s.clock%(every*10) != 0 || c.tick%6 != 0 {
		return
	}
	only, _ := strconv.Atoi(os.Getenv("SHECHU_ONLY"))
	for _, b := range c.seats {
		if os.Getenv("SHECHU_ONLY") != "" && int(b.id) != only {
			continue
		}
		me := &s.heroes[b.id]
		if !me.in || b.lane < 0 {
			t.Logf("%4ds seat %d out", s.clock/10, b.id)
			continue
		}
		sit := b.see(s, me)
		f, fok := s.front(b.team, b.lane)
		ef, eok := s.foeFront(b.team, b.lane)
		t.Logf("%4ds seat %d at %v lane %d prog %4.0f anchor %4.0f hp %.2f lvl %d home %v front %4.0f/%v foe %4.0f/%v fight %v chase %v danger %v exposed %d foeD %.0f in %+v fl %b st %b stuck %+v",
			s.clock/10, b.id, me.at, b.lane, b.progress(me), sit.anchor, me.share, me.lvl, b.home, f, fok, ef, eok, sit.fight, sit.chase, sit.danger, sit.exposed, sit.foeD, b.prev, me.flags, me.status, b.stuck)
	}
}
