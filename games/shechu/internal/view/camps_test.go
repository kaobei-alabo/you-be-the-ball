package view

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// creaturePic is a picture at tick of every camp's creatures at home,
// awake where awake says.
func creaturePic(tick uint32, awake map[int]bool) *rules.Picture {
	p := &rules.Picture{Tick: tick, Phase: rules.PhaseFight}
	for i := range world.Get().Camps {
		for _, u := range sampleCreatures(i, awake[i]) {
			p.Creatures = rules.AppendUnit(p.Creatures, rules.UnitRec{ID: u.ID, X: int16(u.X), Y: int16(u.Y),
				HPFrac: 200, Team: world.TeamNeutral, Kind: u.Kind, Status: uint8(u.Status)})
		}
	}
	return p
}

// TestCampsByState: every creature is put in its own camp; a camp is idle
// while its creatures stand, awake while the picture says so or for
// CampFightSecs after a creature was hit, and gone with no creature.
func TestCampsByState(t *testing.T) {
	var s fxState
	s.useWorld(world.Get())
	p := creaturePic(100, map[int]bool{0: true})
	s.push(p)
	for i := range world.Get().Camps {
		for _, u := range sampleCreatures(i, false) {
			if c := s.camps.creature(u.ID); c == nil || c.camp != int8(i) {
				t.Errorf("creature %d (kind %d) of camp %d put in %+v", u.ID, u.Kind, i, c)
			}
		}
	}
	st := s.camps.states(100)
	if st[0].State != CampAwake || st[1].State != CampIdle || st[0].Name != "通宵影印室" {
		t.Errorf("camps %+v %+v", st[0], st[1])
	}
	s.camps.hit(sampleCreatures(3, false)[0].ID, 100)
	if s.camps.states(100 + tps)[3].State != CampAwake || s.camps.states(100 + 3*tps)[3].State != CampIdle {
		t.Error("a hit camp is not awake for CampFightSecs")
	}
	p.Creatures = p.Creatures[:0]
	s.push(p)
	for i, c := range s.camps.states(400) {
		if c.State != CampGone {
			t.Errorf("camp %d with no creatures is %d", i, c.State)
		}
	}
}

// TestTheCopierShowsItsJam: a copier pictured jammed (Act rules.AnimJam)
// shows its 「卡紙」 bubble and warning from the picture it is first
// jammed in, its sheets fly as crumpled paper, and the jam ends with the
// first picture that no longer shows it.
func TestTheCopierShowsItsJam(t *testing.T) {
	f := SampleCamp(world.CampCopier, true, 0.4)
	if !hasStamp(f, "卡紙") || !hasMesh(f, MeshBall) || !hasMesh(f, MeshHazard) {
		t.Fatalf("the jammed copier shows %v and %d pieces", stamps(f), len(f.Shots))
	}
	if hasStamp(f, "待機") {
		t.Error("an awake copier shows its idle marker")
	}
	var s fxState
	s.useWorld(world.Get())
	cop := sampleCreatures(0, true)[0]
	pic := func(tick uint32, act uint8) *rules.Picture {
		p := &rules.Picture{Tick: tick}
		p.Creatures = rules.AppendUnit(nil, rules.UnitRec{ID: cop.ID, X: int16(cop.X), Y: int16(cop.Y), HPFrac: 200,
			Team: world.TeamNeutral, Kind: world.KindCopier, Status: rules.UnitAwake, Act: act})
		return p
	}
	s.push(pic(100, rules.AnimJam))
	s.push(pic(101, rules.AnimJam))
	if age := s.camps.jammed(0, 100+tps); math.Abs(age-1) > 1e-9 {
		t.Errorf("a second into the jam reads %.2f s", age)
	}
	s.push(pic(102, rules.AnimAttack))
	if s.camps.jammed(0, 102) >= 0 {
		t.Error("the jam outlives its pictures")
	}
}

// TestTheClockRingsAfterItsWarning: the clock's telegraph (an EvRing, T 0,
// N ticks to go) draws the warning growing to the ring's reach until it
// rings, then the ring and 「嗶！」; the EvRing of the ring itself (T 1)
// is not played a second time, and alone (a guest that skipped the
// telegraph) still plays the ring.
func TestTheClockRingsAfterItsWarning(t *testing.T) {
	early := SampleCamp(world.CampClock, true, 0.3)
	if !hasMesh(early, MeshHazard) || hasMesh(early, MeshBell) {
		t.Error("0.3 s into the warning: no warning, or the ring already")
	}
	for _, z := range early.Zones {
		if z.Mesh == MeshHazard && (z.Pose.SX*world.PxPerUnit > ClockRingPx+1) {
			t.Errorf("the warning is %.0f px across, past the ring", z.Pose.SX*world.PxPerUnit)
		}
	}
	rung := SampleCamp(world.CampClock, true, ClockTellSecs+0.15)
	if !hasMesh(rung, MeshBell) || !hasStamp(rung, "嗶") {
		t.Error("after the warning: no ring")
	}
	var s fxState
	s.useWorld(world.Get())
	us := sampleCreatures(6, true)
	ev := eventAt(us[0].ID, 0, us[0].X, us[0].Y)
	ev.K, ev.T, ev.N = rules.EvRing, ringTelegraph, 36
	s.event(ev, 100, us, 1, nil)
	ev.T, ev.N = 1, 0 // the ring itself
	s.event(ev, 136, us, 1, nil)
	n := 0
	for _, l := range s.live {
		if l.rec == &recClockRing && l.stage == CastGo {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d rings scheduled, want 1", n)
	}
	var g fxState
	g.useWorld(world.Get())
	g.event(ev, 136, us, 1, nil)
	if len(g.live) != 1 || g.live[0].stage != CastGo {
		t.Errorf("a ring alone plays %d stages", len(g.live))
	}
}

// TestASleepingClockNeverRings: a clock that falls asleep (or is killed)
// inside its warning sends no ring, so none is drawn: the telegraph alone
// never schedules one, and the warning goes with the sleep.
func TestASleepingClockNeverRings(t *testing.T) {
	us := sampleCreatures(6, true)
	death := eventAt(us[0].ID, 0, us[0].X, us[0].Y)
	death.K = rules.EvDeath
	for _, end := range []rules.Event{{K: rules.EvCamp, T: rules.CampSleep, N: 6}, death} {
		var s fxState
		s.useWorld(world.Get())
		ev := eventAt(us[0].ID, 0, us[0].X, us[0].Y)
		ev.K, ev.T, ev.N = rules.EvRing, ringTelegraph, 36
		s.event(ev, 100, us, 1, nil)
		s.event(end, 120, us, 1, nil)
		for _, l := range s.live {
			if l.rec == &recClockRing {
				t.Errorf("after event %d: the clock's ring look is still live (stage %d)", end.K, l.stage)
			}
		}
		var f Frame
		for r := 120.0; r < 200; r++ {
			f = Frame{R: r, Units: us}
			s.frame(&f, r)
			if hasMesh(&f, MeshBell) {
				t.Fatalf("after event %d: a ring drawn at %.0f", end.K, r)
			}
		}
	}
}

// TestCreatureLooks: each camp shows its idle marker while idle, and its
// attack when awake: the mugs' gossip, the whiteboard's slam with its
// notes linked and 「待辦未結」, a note's sticky note flying.
func TestCreatureLooks(t *testing.T) {
	for _, c := range []struct {
		k      world.CampKind
		idle   string
		fight  string
		meshes []MeshID
	}{
		{world.CampCopier, "待機中", "卡紙", []MeshID{MeshBall, MeshHazard}},
		{world.CampMugs, "欸你知道嗎", "嘰嘰喳喳", []MeshID{MeshBurst, MeshBubble}},
		{world.CampMeeting, "開會中", "待辦未結", []MeshID{MeshDash, MeshRingS, MeshNote, MeshBurst}},
		{world.CampClock, "zzz", "整點打卡", []MeshID{MeshHazard}},
	} {
		idle := SampleCamp(c.k, false, 0.2)
		if !hasStamp(idle, c.idle) {
			t.Errorf("camp kind %d idle shows %v", c.k, stamps(idle))
		}
		fight := SampleCamp(c.k, true, 0.15)
		if !hasStamp(fight, c.fight) || hasStamp(fight, c.idle) {
			t.Errorf("camp kind %d fighting shows %v", c.k, stamps(fight))
		}
		for _, m := range c.meshes {
			if !hasMesh(fight, m) {
				t.Errorf("camp kind %d fighting has no %s", c.k, meshNames[m])
			}
		}
	}
}

// TestCreatureLooksFollowTheRule: every creature look and piece is flat or
// flying at every moment and anywhere (the effect-mesh rule), and none of
// their colours reads as a team's.
func TestCreatureLooksFollowTheRule(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 9))
	ms := Meshes()
	var parts []*FxPart
	for _, r := range campRecipes {
		for st := range r.Stages {
			for i := range r.Stages[st] {
				parts = append(parts, &r.Stages[st][i])
			}
		}
	}
	for _, ps := range [][]FxPart{lookJam, lookNotes, {lookNoteLink}, lookIdle[world.KindCopier], lookIdle[world.KindMug],
		lookIdle[world.KindBoard], lookIdle[world.KindClock]} {
		for i := range ps {
			parts = append(parts, &ps[i])
		}
	}
	for _, p := range parts {
		for _, tm := range []world.Team{world.TeamBlue, world.TeamRed} {
			if p.Col.A != 0 && readsAsTeam(p.Col, tm) {
				t.Errorf("%q / %s: colour reads as team %d", p.Stamp, meshNames[p.Mesh], tm)
			}
		}
		if p.Mesh == MeshNone {
			continue
		}
		for k := range 120 {
			pc, ok := p.at(float64(k)/30, randomEnds(rng))
			if ok && !flatOrFlying(ms, pc) {
				t.Fatalf("%s at %.2f s is neither flat nor flying", meshNames[p.Mesh], float64(k)/30)
			}
		}
	}
	for k := range 200 {
		fl := campFlight{kind: world.KindCopier, x0: rng.Float64() * 2560, y0: rng.Float64() * 1440, tx: rng.Float64() * 2560,
			ty: rng.Float64() * 1440, n: 30, apex: ShotApexH + rng.Float64()*4}
		if k%2 == 1 {
			fl.kind = world.KindNote
		}
		s := flightShot(&fl, float64(k%20)/20)
		if !flatOrFlying(ms, fxPiece{mesh: s.Mesh, pose: s.Pose}) || ms[s.Mesh].Class != FxFlyer {
			t.Fatalf("a creature's %s at %.0f%% of its flight is not flying", meshNames[s.Mesh], float64(k%20)*5)
		}
	}
}

// flatOrFlying is whether a posed piece lies flat (decal) or flies, as its
// mesh's class says.
func flatOrFlying(ms *[NMeshes]FxMesh, pc fxPiece) bool {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range ms[pc.mesh].Pos {
		y := float64(pc.pose.Apply(v).Y)
		lo, hi = min(lo, y), max(hi, y)
	}
	if ms[pc.mesh].Class == FxDecal {
		return hi <= FxDecalMaxH+1e-6
	}
	return lo >= FxFlyMinH-1e-6
}

// TestRangeOutlines: near an enemy building its range shows, in its team
// colour, as its tier's mesh: the box grown by its range (the dashes lie
// on that line), fading in from range + OutlineNearPx; your own buildings
// and fallen ones show none.
func TestRangeOutlines(t *testing.T) {
	f := SampleOutline()
	w := world.Get()
	if len(f.Outlines) != 1 || w.Buildings[f.Outlines[0].Bldg].Team != world.TeamRed {
		t.Fatalf("outlines %+v", f.Outlines)
	}
	z := f.Zones[len(f.Zones)-1]
	b := &w.Buildings[f.Outlines[0].Bldg]
	if z.Mesh != RangeMesh(b.Tier) || z.Col != teamCol(world.TeamRed) {
		t.Errorf("outline zone %+v", z)
	}
	for tier := range world.Tier(3) {
		hw, hh, r := rangeShape(tier)
		for _, v := range Meshes()[RangeMesh(tier)].Pos {
			d := roundDist(math.Abs(float64(v.X)), math.Abs(float64(v.Z)), float64(hw), float64(hh))
			if d-float64(r) > OutlineWidth/world.PxPerUnit || float64(r)-d > (OutlineWidth+OutlineTickPx)/world.PxPerUnit {
				t.Fatalf("tier %d: a dash point %.2f units from the box, not its range %.2f", tier, d, r)
			}
		}
		if n := Meshes()[RangeMesh(tier)].Tris(); n != 2*(OutlineDashes+(OutlineDashes+OutlineTickEvery-1)/OutlineTickEvery) {
			t.Errorf("tier %d outline has %d triangles", tier, n)
		}
	}
	f.Bldg[f.Outlines[0].Bldg].State = BldRuin
	f.Zones, f.Outlines = f.Zones[:0], f.Outlines[:0]
	outlines(f, w)
	f.Units[0].Team = world.TeamRed
	outlines(f, w)
	if len(f.Outlines) != 0 {
		t.Errorf("a fallen or own building is outlined: %+v", f.Outlines)
	}
}

// roundDist is how far (x, z) is from a box of half size hw x hh.
func roundDist(x, z, hw, hh float64) float64 {
	return math.Hypot(max(x-hw, 0), max(z-hh, 0))
}

// TestPlates: walking into a named area shows its plate for PlateSecs;
// walking back into it within PlateAgain shows nothing, after it shows
// again; within PlateCalm of a blow nothing shows; a lane gets the road
// sign, a camp's clearing its creatures.
func TestPlates(t *testing.T) {
	w := world.Get()
	var p plateTrack
	f := &Frame{Own: 0, Units: []Unit{{Kind: world.KindHero, X: 672, Y: 400}}} // 通宵影印室
	at := func(x, y, r float64) *Plate {
		f.Units[0].X, f.Units[0].Y = x, y
		p.plateOf(f, r*tps, w)
		return f.Plate
	}
	if pl := at(672, 400, 1); pl == nil || pl.Name != "通宵影印室" || pl.Sub != "卡紙影印機" || pl.Kind != PlateAlley {
		t.Fatalf("the copier room's plate: %+v", pl)
	}
	if at(672, 400, 1+PlateSecs+0.1) != nil {
		t.Error("the plate outlasts PlateSecs")
	}
	if pl := at(176, 800, 4); pl == nil || pl.Kind != PlateLane || !pl.Up || !strings.HasPrefix(pl.Name, "責任制路") {
		t.Errorf("the west lane's plate: %+v", pl)
	}
	if at(672, 400, 8) != nil {
		t.Error("the copier room shows again 7 s after")
	}
	at(176, 800, 9)
	p.fought(9.5 * tps)
	if at(672, 400, 30) == nil {
		t.Error("the copier room does not show again after 20 s away")
	}
	at(176, 800, 60)
	p.fought(60 * tps)
	if at(672, 400, 61) != nil {
		t.Error("a plate shows in a fight")
	}
	if pl := at(1144, 584, 100); pl == nil || pl.Kind != PlateMarket {
		t.Errorf("宵夜街's plate: %+v", pl)
	}
}

// TestAlertTagsMarkTheirLines: a building's alert line carries its
// building and kind to the HUD.
func TestAlertTagsMarkTheirLines(t *testing.T) {
	var a alertTags
	a.add("下路 營業所 遭攻擊", AlertBldgHit, 4)
	a.add("升到 3 級", AlertLevel, -1)
	as := []Alert{{Text: "下路 營業所 遭攻擊"}, {Text: "升到 3 級"}, {Text: "別的"}}
	a.mark(as, world.Get())
	if as[0].Kind != AlertBldgHit || as[0].Bldg != 4 || as[0].X == 0 || as[1].Kind != AlertLevel || as[2].Kind != AlertLine {
		t.Errorf("marked %+v", as)
	}
}

func hasStamp(f *Frame, s string) bool {
	for _, st := range f.Stamps {
		if strings.Contains(st.Text, s) && st.Alpha > 0 {
			return true
		}
	}
	return false
}

func stamps(f *Frame) []string {
	var out []string
	for _, st := range f.Stamps {
		out = append(out, st.Text)
	}
	return out
}

func equalBools(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestCampSamplesStandFree: the camp samples (drawn in the PNGs and the
// scene3d tests) put every unit on ground its foot may stand on, so no
// picture shows a 社畜 or a creature inside a wall.
func TestCampSamplesStandFree(t *testing.T) {
	wl := newWalls(world.Get())
	for k := range world.CampKind(4) {
		f := SampleCamp(k, true, 0.2)
		for _, u := range f.Units {
			if !wl.Free(layerOf(u.Kind), world.FootOf(u.Kind), world.PX(u.X, u.Y)) {
				t.Errorf("camp kind %d: unit %d (kind %d) at %.0f,%.0f is not free", k, u.ID, u.Kind, u.X, u.Y)
			}
		}
	}
}

// TestCampLookBudget: what the camps and outlines can put on one screen
// at once is small beside the 社畜's effects (architecture 6.6: effects in
// view ≤ 600 alpha and ≤ 2,000 opaque triangles): a range outline,
// the clock ringing and a copier jammed beside a meeting camp in a fight
// (more than one view holds), within CampAlphaTris and CampOpaqueTris.
func TestCampLookBudget(t *testing.T) {
	ms := Meshes()
	alpha, opaque := ms[MeshRange1].Tris(), 0 // only the nearest building's outline is drawn
	for _, f := range []*Frame{SampleCamp(world.CampClock, true, 0.3), SampleCamp(world.CampClock, true, ClockTellSecs+0.1),
		SampleCamp(world.CampCopier, true, 0.2), SampleCamp(world.CampMeeting, true, 0.1), SampleCamp(world.CampMugs, true, 0.1)} {
		for _, z := range f.Zones {
			alpha += ms[z.Mesh].Tris()
		}
		for _, s := range f.Shots {
			opaque += ms[s.Mesh].Tris()
		}
	}
	t.Logf("camp looks at their heaviest: %d alpha, %d opaque triangles", alpha, opaque)
	if alpha > CampAlphaTris || opaque > CampOpaqueTris {
		t.Errorf("%d alpha (limit %d), %d opaque (limit %d)", alpha, CampAlphaTris, opaque, CampOpaqueTris)
	}
}

// The camps' share of the effect budget (triangles).
const (
	CampAlphaTris  = 500
	CampOpaqueTris = 200
)

// TestIdleMarkersOnlyNearTheCamp: an idle camp's marker shows while the
// own 社畜 is near its home, and not from a lane far away.
func TestIdleMarkersOnlyNearTheCamp(t *testing.T) {
	hx, hy := world.Get().Camps[0].Home.PxF()
	for _, c := range []struct {
		dx   float64
		want bool
	}{{40, true}, {IdleMarkPx + 60, false}} {
		var s fxState
		s.useWorld(world.Get())
		us := sampleCreatures(0, false)
		p := rules.Picture{Tick: 100, Phase: rules.PhaseFight}
		for _, u := range us {
			p.Creatures = rules.AppendUnit(p.Creatures, rules.UnitRec{ID: u.ID, X: int16(u.X), Y: int16(u.Y), HPFrac: 255, Kind: u.Kind})
		}
		s.push(&p)
		me := Unit{ID: 1, Kind: world.KindHero, Team: world.TeamBlue, X: hx + c.dx, Y: hy, Alpha: 1, Mine: true}
		f := &Frame{Phase: rules.PhaseFight, R: 100, Own: 0, Units: append([]Unit{me}, us...)}
		s.frame(f, 100)
		if got := hasStamp(f, "待機中"); got != c.want {
			t.Errorf("own 社畜 %.0f px east of the copier: marker %v, want %v", c.dx, got, c.want)
		}
	}
}

// TestMugsGossipOnce: three mugs biting in the same moment say
// 「嘰嘰喳喳」 once, not three times stacked.
func TestMugsGossipOnce(t *testing.T) {
	var s fxState
	s.useWorld(world.Get())
	us := sampleCreatures(2, true)
	for _, u := range us {
		e := eventAt(u.ID, 1, u.X, u.Y)
		e.K, e.T, e.N = rules.EvHit, rules.HitCreature, 16
		s.event(e, 100, us, 1, nil)
	}
	f := &Frame{Phase: rules.PhaseFight, R: 105, Own: -1, Units: us}
	s.frame(f, 105)
	n := 0
	for _, st := range f.Stamps {
		if strings.Contains(st.Text, "嘰嘰喳喳") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d 「嘰嘰喳喳」 stamps for three blows at once, want 1", n)
	}
}

// TestTheEffectBudgetHoldsWithCamps: the heaviest teamfight's own effects
// (576 alpha triangles, TestEffectBudget) beside a camp fight with the
// range outline: keepBudget brings the frame to FxAlphaBudget, dropping
// the outline first, then the camps' lasting looks, then their event
// looks, and never a 社畜's effect.
func TestTheEffectBudgetHoldsWithCamps(t *testing.T) {
	ms := Meshes()
	var f Frame
	var s fxState
	heroes := 0
	for heroes+ms[MeshBurst].Tris() <= 576 {
		f.Zones = append(f.Zones, Zone{Mesh: MeshBurst, Col: fxPaper})
		heroes += ms[MeshBurst].Tris()
	}
	nHero := len(f.Zones)
	for range 3 { // the clock's warning and a hit, as event looks
		s.campZ = append(s.campZ, len(f.Zones))
		f.Zones = append(f.Zones, Zone{Mesh: MeshHazard}, Zone{Mesh: MeshGlow})
		s.campZ = append(s.campZ, len(f.Zones)-1)
	}
	lasting := len(f.Zones)
	f.Zones = append(f.Zones, Zone{Mesh: MeshRingS, Col: colNotes}, Zone{Mesh: MeshHazard}, Zone{Mesh: MeshRange1})
	f.Outlines = []Outline{{Bldg: 0, Alpha: 1}}
	s.keepBudget(&f, lasting)
	total, kept := 0, 0
	for _, z := range f.Zones {
		total += ms[z.Mesh].Tris()
		if z.Mesh == MeshBurst {
			kept++
		}
	}
	if total > FxAlphaBudget {
		t.Errorf("%d alpha triangles after keepBudget, budget %d", total, FxAlphaBudget)
	}
	if kept != nHero {
		t.Errorf("%d of the 社畜's %d effects kept", kept, nHero)
	}
	if hasRange(&f) || len(f.Outlines) != 0 {
		t.Error("the outline was kept while the frame was over budget")
	}
	t.Logf("社畜 %d, kept %d zones of %d triangles", heroes, len(f.Zones), total)
}

// TestTheJamLampIsOnTheCase: the jammed copier's lamp blinks on the right
// of its front, not over its face.
func TestTheJamLampIsOnTheCase(t *testing.T) {
	for _, at := range []float64{0.1, 0.2, 0.3} {
		f := SampleCamp(world.CampCopier, true, at)
		var cop *Unit
		for i := range f.Units {
			if f.Units[i].Kind == world.KindCopier {
				cop = &f.Units[i]
			}
		}
		for _, s := range f.Stamps {
			if s.Text == "●" && (s.X-cop.X < 10 || s.Y-cop.Y < 8) {
				t.Errorf("the jam lamp at (%.0f, %.0f), the copier at (%.0f, %.0f): on its face", s.X, s.Y, cop.X, cop.Y)
			}
		}
	}
}
