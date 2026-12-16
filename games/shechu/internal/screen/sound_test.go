package screen

import (
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/audio"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
)

// recorder is a cue player that remembers.
type recorder struct {
	played []view.Cue
	gains  []float64
	stops  int
}

func (r *recorder) Play(c view.Cue, g float64) {
	r.played = append(r.played, c)
	r.gains = append(r.gains, g)
}
func (r *recorder) Stop() { r.stops++ }

func (r *recorder) names() []string {
	out := make([]string, len(r.played))
	for i, c := range r.played {
		out[i] = c.Name
	}
	return out
}

// seat 0 is in play (id 1); id 2 is another 社畜.
func soundsFor(r *recorder) *soundState {
	own := make([]bool, len(scene3d.World().Buildings))
	for i := range own {
		own[i] = i < len(own)/2
	}
	return newSoundState(r, 0, own)
}

// TestEveryEventKindSounds is the table of architecture 8.1: each kind of
// event either names a known cue or is silent on purpose, and every kind
// has a row.
func TestEveryEventKindSounds(t *testing.T) {
	hq := -1
	for i, b := range scene3d.World().Buildings {
		if b.Lane < 0 {
			hq = i
			break
		}
	}
	hqDown := rules.Event{K: rules.EvBldgDown}
	setUnit(&hqDown.A, idBldg+hq)
	rows := []struct {
		why  string
		e    rules.Event
		want string // "" silent on purpose
	}{
		{"a normal shot leaving", rules.Event{K: rules.EvShot, A: 1, B: 2}, ""},
		{"甩鍋's pan", rules.Event{K: rules.EvShot, A: 1, T: shotPan}, audio.Pan},
		{"melee on a minion", rules.Event{K: rules.EvHit, A: 1, B: 64, N: 40, T: hitMelee}, audio.HitMelee},
		{"shot on a creature", rules.Event{K: rules.EvHit, A: 1, B: 33, N: 40, T: hitShot}, audio.HitRanged},
		{"ability on a minion", rules.Event{K: rules.EvHit, A: 1, B: 64, N: 40, T: 5}, ""},
		{"building hit", rules.Event{K: rules.EvHit, A: 1, B: idBldg, N: 40}, audio.BldgHit},
		{"padlocked building", rules.Event{K: rules.EvHit, A: 1, B: idBldg, N: 0}, audio.BldgLocked},
		{"a heal (the cast sounded)", rules.Event{K: rules.EvHeal, A: 1, B: 2}, ""},
		{"a dash cast", rules.Event{K: rules.EvCast, A: 1, N: 6}, audio.CastDash},
		{"the decoy summoned", rules.Event{K: rules.EvCast, A: 2, N: 38}, audio.CastSummon},
		{"your press refused", rules.Event{K: rules.EvNoTarget, A: 1}, audio.NoTarget},
		{"another's press refused", rules.Event{K: rules.EvNoTarget, A: 2}, ""},
		{"爆紅 jumping", rules.Event{K: rules.EvChain, A: 2, B: 64}, audio.Chain},
		{"clock telegraph", rules.Event{K: rules.EvRing, A: 40}, audio.ClockTick},
		{"clock ring", rules.Event{K: rules.EvRing, A: 40, T: ringNow}, audio.ClockRing},
		{"you down", rules.Event{K: rules.EvDeath, A: 1}, audio.DeathMe},
		{"another 社畜 down", rules.Event{K: rules.EvDeath, A: 2}, audio.Down},
		{"a minion down", rules.Event{K: rules.EvDeath, A: 70}, ""},
		{"a creature down", rules.Event{K: rules.EvDeath, A: 33}, audio.CreatureDie},
		{"a building falls", rules.Event{K: rules.EvBldgDown, A: idBldg}, audio.BldgFall},
		{"a 總公司 falls", hqDown, audio.HQFall},
		{"a building opens", rules.Event{K: rules.EvUnlock, A: idBldg}, audio.Unlock},
		{"you level up", rules.Event{K: rules.EvLevel, A: 1, N: 2}, audio.LevelUp},
		{"another levels up", rules.Event{K: rules.EvLevel, A: 2, N: 2}, ""},
		{"you respawn", rules.Event{K: rules.EvRespawn, A: 1}, audio.Respawn},
		{"another respawns", rules.Event{K: rules.EvRespawn, A: 2}, ""},
		{"去開會", rules.Event{K: rules.EvMeeting, A: 2}, audio.Meeting},
		{"back from 去開會", rules.Event{K: rules.EvBack, A: 2}, audio.Back},
		{"a wave", rules.Event{K: rules.EvWave, N: 1}, audio.Wave},
		{"14:00", rules.Event{K: rules.EvAlert, N: alertTrainSoon}, audio.TrainSoon},
		{"15:00 train", rules.Event{K: rules.EvAlert, N: alertLastTrain}, audio.Train},
		{"19:00", rules.Event{K: rules.EvAlert, N: alertLightsSoon}, audio.LightsSoon},
		{"3-2-1", rules.Event{K: rules.EvCountdown, N: 3}, audio.Count},
		{"go", rules.Event{K: rules.EvGo}, audio.Go},
		{"your cursor", rules.Event{K: rules.EvPickMove, A: 1}, audio.PickMove},
		{"another's cursor", rules.Event{K: rules.EvPickMove, A: 2}, ""},
		{"a lock", rules.Event{K: rules.EvPickLock, A: 2}, audio.PickLock},
		{"20:00 lights out", rules.Event{K: rules.EvEnd, N: int16(rules.EndLights)}, audio.LightsOut},
		{"the end by a 總公司: only your sting (its fall sounded)", rules.Event{K: rules.EvEnd, N: int16(rules.EndHQ)}, audio.Lose},
		{"forfeit", rules.Event{K: rules.EvEnd, N: int16(rules.EndForfeit)}, audio.End},
		{"a cancel", rules.Event{K: rules.EvCancel, A: 1}, audio.Cancel},
		{"限時動態 return", rules.Event{K: rules.EvRecast, A: 1}, audio.Recast},
		{"法院傳票 lands", rules.Event{K: rules.EvLand, A: 1}, audio.Land},
		{"camp wakes", rules.Event{K: rules.EvCamp, A: 1, T: rules.CampWake}, audio.CampWake},
		{"camp cleared", rules.Event{K: rules.EvCamp, A: 1, T: rules.CampCleared}, audio.CampCleared},
		{"camp appears", rules.Event{K: rules.EvCamp, T: rules.CampUp}, ""},
	}
	seen := map[rules.EvKind]bool{}
	for _, row := range rows {
		seen[row.e.K] = true
		s := soundsFor(&recorder{})
		got := s.eventCues(row.e, nil)
		name := ""
		if len(got) > 0 {
			name = got[0].Name
		}
		if name != row.want {
			t.Errorf("%s: cue %q, want %q", row.why, name, row.want)
		}
		for _, c := range got {
			if !audio.Known(c.Name) {
				t.Errorf("%s: unknown cue %q", row.why, c.Name)
			}
		}
	}
	for k := rules.EvShot; k <= rules.EvCamp; k++ {
		if !seen[k] {
			t.Errorf("event kind %d has no row", k)
		}
	}
	if hq < 0 {
		t.Error("no 總公司 in the world")
	}
}

// setUnit sets an event's unit id (rules does not name sim's UnitID).
func setUnit[T ~uint16](dst *T, id int) { *dst = T(id) }

// TestEveryAbilityHasAFamily: all 42 abilities sound.
func TestEveryAbilityHasAFamily(t *testing.T) {
	for n := range int16(len(families)) {
		if !audio.Known(familyOf(n)) {
			t.Errorf("ability %d: no sound", n)
		}
	}
	if familyOf(-1) != "" || familyOf(42) != "" {
		t.Error("an ability out of range sounds")
	}
}

// TestSimValues pins the sim values sound.go repeats, through the ones
// rules does export: if sim's kinds move, these move too.
func TestSimValues(t *testing.T) {
	if rules.HitCreature != 7 || rules.ShotCreature != 5 {
		t.Fatal("sim's HitKind or ShotKind order changed: update the constants in sound.go")
	}
}

// TestHurtIsYoursAtFull: a hit on your 社畜 is heard at full level, one
// on another 社畜 by distance.
func TestHurtIsYoursAtFull(t *testing.T) {
	s := soundsFor(&recorder{})
	mine := s.eventCues(rules.Event{K: rules.EvHit, A: 2, B: 1, N: 30, T: hitMelee}, nil)
	theirs := s.eventCues(rules.Event{K: rules.EvHit, A: 1, B: 2, N: 30, T: hitMelee}, nil)
	if len(mine) != 2 || mine[1].Name != audio.Hurt || !mine[1].Global {
		t.Errorf("your hurt: %+v", mine)
	}
	if len(theirs) != 2 || theirs[1].Global {
		t.Errorf("their hurt: %+v", theirs)
	}
}

// fightPic is a fight picture with you at (x, y).
func fightPic(tick uint32, ph rules.Phase, x, y int16) rules.Picture {
	return rules.Picture{Tick: tick, Phase: ph, Heroes: []rules.HeroPic{{X: x, Y: y}, {X: 0, Y: 0}}}
}

func TestPictureCues(t *testing.T) {
	r := &recorder{}
	s := soundsFor(r)
	p := fightPic(1, rules.PhaseFight, 100, 100)
	var bl []byte
	for i := range s.ownBldg {
		bl = rules.AppendBldg(bl, rules.BldRec{HP: 100, HitRecent: i == 0 || i == len(s.ownBldg)-1})
	}
	p.Bldg = bl
	cr := rules.UnitRec{ID: idCreature + 1, X: 120, Y: 100, Act: rules.AnimJam, Kind: scene3d.World().Camps[0].Members[0]}
	p.Creatures = rules.AppendUnit(nil, cr)
	s.update(&p, nil)
	if got := r.names(); len(got) != 2 || got[0] != audio.BldgAlert || got[1] != audio.CopierJam {
		t.Fatalf("cues %v, want your building's alert and the jam", got)
	}
	p.Tick = 2 // the flags stay up: nothing again
	s.update(&p, nil)
	if len(r.played) != 2 {
		t.Errorf("a flag still up sounded again: %v", r.names())
	}
}

func TestFarCuesFadeAndEndingCutsTheFight(t *testing.T) {
	r := &recorder{}
	s := soundsFor(r)
	p := fightPic(1, rules.PhaseFight, 0, 0)
	far := rules.Event{K: rules.EvHit, A: 2, B: 64, N: 10, T: hitMelee, X: 2000}
	near := rules.Event{K: rules.EvHit, A: 2, B: 65, N: 10, T: hitMelee, X: 10}
	s.update(&p, []rules.Event{far, near})
	if len(r.gains) != 2 || r.gains[0] != 0 || r.gains[1] != 1 {
		t.Fatalf("gains %v, want far 0 and near 1", r.gains)
	}
	e := fightPic(2, rules.PhaseEnding, 0, 0)
	s.update(&e, []rules.Event{near, {K: rules.EvEnd, N: int16(rules.EndLights)}})
	if r.stops != 1 {
		t.Errorf("entering the Ending stopped %d times, want 1", r.stops)
	}
	if got := r.names()[2:]; len(got) != 2 || got[0] != audio.LightsOut || got[1] != audio.Lose {
		t.Errorf("in the Ending played %v, want only the lights going out and your loss", got)
	}
	if songOf(rules.PhaseFight) == "" || songOf(rules.PhasePick) != "" || songOf(rules.PhaseEnding) != "" {
		t.Error("music: the fight's song in the fight, silence otherwise")
	}
}

// TestTheEndAndYourKillsSoundYours: the end adds your own sting after its
// sound (a win, a loss; nothing on a draw), and a 社畜 you fell adds the
// kill cue after its Down.
func TestTheEndAndYourKillsSoundYours(t *testing.T) {
	rows := []struct {
		why  string
		e    rules.Event
		want []string
	}{
		{"red's 總公司 fell: you won", rules.Event{K: rules.EvEnd, N: int16(rules.EndHQ), T: teamRed}, []string{audio.Win}},
		{"yours fell", rules.Event{K: rules.EvEnd, N: int16(rules.EndHQ), T: teamBlue}, []string{audio.Lose}},
		{"red forfeited", rules.Event{K: rules.EvEnd, N: int16(rules.EndForfeit), T: teamRed}, []string{audio.End, audio.Win}},
		{"a draw", rules.Event{K: rules.EvEnd, N: int16(rules.EndDraw), T: teamNone}, []string{audio.End}},
		{"you felled seat 2", rules.Event{K: rules.EvDeath, A: 2, B: 1}, []string{audio.Down, audio.Kill}},
		{"a minion felled seat 2", rules.Event{K: rules.EvDeath, A: 2, B: 70}, []string{audio.Down}},
	}
	if s := soundsFor(&recorder{}); s.team != teamBlue || uint8(scene3d.World().Buildings[len(scene3d.World().Buildings)-1].Team) != teamRed {
		t.Fatalf("seat 0's team %d; the teams' values are not world's", s.team)
	}
	for _, row := range rows {
		s := soundsFor(&recorder{})
		var got []string
		for _, c := range s.eventCues(row.e, nil) {
			got = append(got, c.Name)
			if !audio.Known(c.Name) {
				t.Errorf("%s: unknown cue %q", row.why, c.Name)
			}
		}
		if !slices.Equal(got, row.want) {
			t.Errorf("%s: cues %v, want %v", row.why, got, row.want)
		}
	}
}

func TestStopSoundsStopsEverything(t *testing.T) {
	r := &recorder{}
	v := &View{}
	soundsMu.Lock()
	soundsOf[v] = soundsFor(r)
	soundsMu.Unlock()
	v.stopSounds()
	if r.stops != 1 {
		t.Errorf("Stop called %d times", r.stops)
	}
	soundsMu.Lock()
	_, kept := soundsOf[v]
	soundsMu.Unlock()
	if kept {
		t.Error("the closed view's sound state is kept")
	}
}
