package view

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// allFx is the 42 abilities (design.md) and the look each must have: the
// meshes that make it readable at the game camera.
var allFx = []struct {
	c      kit.CharID
	slot   int
	name   string
	meshes []MeshID // every one must appear in the recipe or its status look
}{
	{kit.CharManager, 0, "畫大餅", []MeshID{MeshPie}},
	{kit.CharManager, 1, "甩鍋", []MeshID{MeshPan}},
	{kit.CharManager, 2, "臨時開會", []MeshID{MeshPull}},
	{kit.CharService, 0, "很高興為您服務", []MeshID{MeshTaunt}},
	{kit.CharService, 1, "幫您轉接", []MeshID{MeshDash}},
	{kit.CharService, 2, "本通電話將會錄音", []MeshID{MeshDashRing, MeshDot}},
	{kit.CharSales, 0, "陌生開發", []MeshID{MeshStreak}},
	{kit.CharSales, 1, "應酬", []MeshID{MeshMug}},
	{kit.CharSales, 2, "年底衝業績", []MeshID{MeshChart}},
	{kit.CharGeneral, 0, "送水來了", []MeshID{MeshStreak, MeshDrop}},
	{kit.CharGeneral, 1, "小心地滑", []MeshID{MeshPuddle}},
	{kit.CharGeneral, 2, "全棟停電", []MeshID{MeshHazard, MeshShade, MeshBolt}},
	{kit.CharIntern, 0, "跑腿", []MeshID{MeshStreak}},
	{kit.CharIntern, 1, "準時下班", []MeshID{MeshStreak, MeshClock}},
	{kit.CharIntern, 2, "轉正機會", []MeshID{MeshBadge}},
	{kit.CharEngineer, 0, "緊急上線", []MeshID{MeshCode}},
	{kit.CharEngineer, 1, "已讀不回", []MeshID{MeshBubble}},
	{kit.CharEngineer, 2, "通宵加班", []MeshID{MeshGlow, MeshMonitor, MeshCloud}},
	{kit.CharAccount, 0, "退件", []MeshID{MeshSeal, MeshStreak}},
	{kit.CharAccount, 1, "對帳中勿擾", []MeshID{MeshLedger}},
	{kit.CharAccount, 2, "查帳", []MeshID{MeshReticle}},
	{kit.CharDesigner, 0, "可以再跳一點嗎", []MeshID{MeshSplat, MeshDabs}},
	{kit.CharDesigner, 1, "改稿第 27 版", []MeshID{MeshZone, MeshCrop}},
	{kit.CharDesigner, 2, "Logo 再大一點", []MeshID{MeshLogo, MeshSplat}},
	{kit.CharHR, 0, "員工關懷", []MeshID{MeshPlus}},
	{kit.CharHR, 1, "來我辦公室一下", []MeshID{MeshStrap, MeshDoor}},
	{kit.CharHR, 2, "尾牙紅包", []MeshID{MeshEnvelope}},
	{kit.CharPM, 0, "改需求", []MeshID{MeshNote}},
	{kit.CharPM, 1, "站立會議", []MeshID{MeshBoard}},
	{kit.CharPM, 2, "死線提前", []MeshID{MeshBanner}},
	{kit.CharLegal, 0, "法院傳票", []MeshID{MeshSummons, MeshGavel}},
	{kit.CharLegal, 1, "假扣押", []MeshID{MeshTape}},
	{kit.CharLegal, 2, "競業禁止", []MeshID{MeshContract, MeshNoCast}},
	{kit.CharMarketing, 0, "觸及率", []MeshID{MeshHeart}}, // the post flies as the sim's shot (ShotMesh)
	{kit.CharMarketing, 1, "限時動態", []MeshID{MeshStory, MeshPin, MeshStreak}},
	{kit.CharMarketing, 2, "爆紅", []MeshID{MeshShare}},
	{kit.CharSecretary, 0, "老闆的咖啡", []MeshID{MeshCup}},
	{kit.CharSecretary, 1, "幫您排開行程", []MeshID{MeshCalendar}},
	{kit.CharSecretary, 2, "董事長立牌", []MeshID{MeshCarpet, MeshCardboard}},
	{kit.CharAuditor, 0, "列管", []MeshID{MeshFlag, MeshBurst}}, // the seal flies as the sim's shot (ShotMesh)
	{kit.CharAuditor, 1, "突擊檢查", []MeshID{MeshGlass}},
	{kit.CharAuditor, 2, "帳目不符", []MeshID{MeshCross, MeshPaper}},
}

// TestEveryAbilityHasAnFx: each of the 42 abilities has its own recipe,
// named as the kit names it, going off with at least one 3D piece, its
// look's meshes present (in a stage, its lasting look or the look of a
// status only it gives); no stage has more parts than the player keeps
// pins for.
func TestEveryAbilityHasAnFx(t *testing.T) {
	if len(allFx) != 3*kit.NChars {
		t.Fatalf("the table has %d abilities", len(allFx))
	}
	for _, c := range allFx {
		t.Run(c.name, func(t *testing.T) {
			r := RecipeOf(c.c, c.slot)
			if r == nil || !r.Made {
				t.Fatal("no recipe of its own")
			}
			if got := kit.Get(c.c).Ab[c.slot].Name; got != c.name {
				t.Errorf("the kit names it %q", got)
			}
			has := map[MeshID]bool{}
			for _, st := range r.Stages {
				for _, p := range st {
					has[p.Mesh] = true
				}
			}
			for _, p := range r.Lasting {
				has[p.Mesh] = true
			}
			for _, sf := range statusList {
				if sf.Bit&lookOf(c.c, c.slot) != 0 {
					for _, p := range sf.Parts {
						has[p.Mesh] = true
					}
				}
			}
			for _, m := range c.meshes {
				if !has[m] {
					t.Errorf("its look has no %s", meshNames[m])
				}
			}
			threeD := false
			for _, p := range r.Stages[CastGo] {
				threeD = threeD || p.Mesh != MeshNone
			}
			if !threeD {
				t.Error("nothing in 3D when it goes off")
			}
		})
	}
	made := 0
	for c := range kit.CharID(kit.NChars) {
		for s := range 3 {
			r := RecipeOf(c, s)
			if r == nil || len(r.Stages[CastGo]) == 0 {
				t.Errorf("%s: nothing to play", kit.Get(c).Ab[s].Name)
				continue
			}
			for st, parts := range r.Stages {
				if len(parts) > maxParts {
					t.Errorf("%s stage %d: %d parts, over %d", kit.Get(c).Ab[s].Name, st, len(parts), maxParts)
				}
			}
			if r.Made {
				made++
			}
		}
	}
	if made != len(allFx) {
		t.Errorf("%d recipes made, want all %d", made, len(allFx))
	}
	if RecipeOf(kit.NChars, 0) != nil || RecipeOf(0, 3) != nil {
		t.Error("a recipe for an ability that does not exist")
	}
}

// lookOf is the status bits whose look belongs to an ability.
func lookOf(c kit.CharID, slot int) uint32 {
	switch [2]int{int(c), slot} {
	case [2]int{int(kit.CharManager), 0}:
		return StatusShield
	case [2]int{int(kit.CharManager), 1}:
		return StatusReflect
	case [2]int{int(kit.CharSales), 1}:
		return StatusLifesteal
	case [2]int{int(kit.CharSales), 2}:
		return StatusCDOverride
	case [2]int{int(kit.CharAuditor), 0}:
		return StatusFlag
	case [2]int{int(kit.CharEngineer), 1}:
		return StatusSilence
	case [2]int{int(kit.CharEngineer), 2}:
		return StatusReach | StatusBurnout
	case [2]int{int(kit.CharAccount), 2}:
		return StatusMark
	case [2]int{int(kit.CharLegal), 1}:
		return StatusSeize
	case [2]int{int(kit.CharSecretary), 0}:
		return StatusImmune
	case [2]int{int(kit.CharSecretary), 1}:
		return StatusFreeCast
	}
	return 0
}

// TestEveryStatusLookHasItsAbility: each status look belongs to the one
// ability that gives it (lookOf), so the budget below counts it with its
// 社畜.
func TestEveryStatusLookHasItsAbility(t *testing.T) {
	var all uint32
	for c := range kit.CharID(kit.NChars) {
		for s := range 3 {
			all |= lookOf(c, s)
		}
	}
	for _, sf := range statusList {
		if sf.Bit&all == 0 {
			t.Errorf("the look of status %b is no ability's", sf.Bit)
		}
	}
}

// TestEffectMeshesFollowTheRule (architecture 3.5, 3.7 layer 4): every
// part of every recipe and status look, sampled at 30 a second over its
// life (6 s for a look that lasts as long as its status) and for anchors
// and strip ends all over the map, is either flat (every vertex at most
// FxDecalMaxH) or flying (every vertex at least FxFlyMinH): no effect can
// look like a solid standing on walkable ground.
func TestEffectMeshesFollowTheRule(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 7))
	ms := Meshes()
	check := func(name string, p *FxPart) {
		if p.Mesh == MeshNone {
			return
		}
		life := float64(p.Life)
		if life <= 0 {
			life = 6
		}
		for k := 0; float64(k)/30 < life; k++ {
			e := randomEnds(rng)
			pc, ok := p.at(float64(k)/30, e)
			if !ok {
				continue
			}
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, v := range ms[p.Mesh].Pos {
				y := float64(pc.pose.Apply(v).Y)
				lo, hi = min(lo, y), max(hi, y)
			}
			flat, flying := hi <= FxDecalMaxH+1e-6, lo >= FxFlyMinH-1e-6
			if !flat && !flying {
				t.Fatalf("%s: %s at %.2f s spans %.3f..%.3f units: neither flat nor flying", name, meshNames[p.Mesh], float64(k)/30, lo, hi)
			}
			if flat != (ms[p.Mesh].Class == FxDecal) {
				t.Fatalf("%s: %s is drawn as a %v but posed the other way", name, meshNames[p.Mesh], ms[p.Mesh].Class)
			}
		}
	}
	for c := range kit.CharID(kit.NChars) {
		for s := range 3 {
			for _, parts := range RecipeOf(c, s).Stages {
				for i := range parts {
					check(kit.Get(c).Ab[s].Name, &parts[i])
				}
			}
		}
	}
	for _, sf := range statusList {
		for i := range sf.Parts {
			check("status", &sf.Parts[i])
		}
	}
	for c := range kit.CharID(kit.NChars) {
		for s := range 3 {
			r := RecipeOf(c, s)
			for i := range r.Lasting {
				check(kit.Get(c).Ab[s].Name+" lasting", &r.Lasting[i])
			}
		}
	}
}

// randomEnds is anchors and strip ends somewhere on the map.
func randomEnds(rng *rand.Rand) fxEnds {
	pt := func() [2]float64 { return [2]float64{200 + rng.Float64()*2160, 200 + rng.Float64()*1040} }
	a, f, to := pt(), pt(), pt()
	return fxEnds{ax: a[0], ay: a[1], from: f, to: to, yaw: rng.Float32() * 7, far: rng.Float32()}
}

// TestMeshesAreWellMade: every mesh exists with colours for its vertices
// and indices in range; a decal is flat at FxDecalMaxH or under as built,
// a flying piece is no taller than FxFlyMinH round its middle (so a
// height of 0.8 keeps it up), and its solids face outward (a positive
// signed volume: plates seen from both sides add nothing).
func TestMeshesAreWellMade(t *testing.T) {
	for id := MeshID(1); id < NMeshes; id++ {
		m := &Meshes()[id]
		if m.Tris() == 0 || len(m.Col) != len(m.Pos) || m.Name == "" {
			t.Errorf("mesh %d %q: %d triangles, %d colours for %d points", id, m.Name, m.Tris(), len(m.Col), len(m.Pos))
			continue
		}
		vol := 0.0
		for i := 0; i < len(m.Idx); i += 3 {
			for _, k := range m.Idx[i : i+3] {
				if int(k) >= len(m.Pos) {
					t.Fatalf("%s: index %d out of range", m.Name, k)
				}
			}
			a, b, c := m.Pos[m.Idx[i]], m.Pos[m.Idx[i+1]], m.Pos[m.Idx[i+2]]
			vol += float64(dot(a, cross(b, c))) / 6
		}
		for _, p := range m.Pos {
			if m.Class == FxDecal && (p.Y > FxDecalMaxH || p.Y < 0) {
				t.Errorf("%s: a decal point at %.3f units", m.Name, p.Y)
			}
			if m.Class == FxFlyer && math.Abs(float64(p.Y)) > 0.45 {
				t.Errorf("%s: a point %.2f units from its middle", m.Name, p.Y)
			}
		}
		if m.Class == FxFlyer && vol < -1e-6 {
			t.Errorf("%s: signed volume %.5f: its faces point inward", m.Name, vol)
		}
	}
}

// TestEffectBudget (architecture 6.6: effects in view ≤ 2,000 opaque and
// ≤ 600 alpha triangles): the worst teamfight is the six 社畜 whose
// effects weigh most, each with its heaviest cast at its heaviest moment
// (its stage on three allies, 爆紅's five jumps together), its lasting
// looks and every status look only it gives, all at once. A 社畜 is in a
// match once, so each look shows on one unit at a time.
func TestEffectBudget(t *testing.T) {
	var as, os []int
	for c := range kit.CharID(kit.NChars) {
		a, o := charLoad(c)
		as, os = append(as, a), append(os, o)
	}
	top6 := func(v []int) (n int) {
		v = append([]int(nil), v...)
		for range 6 {
			best := 0
			for i := range v {
				if v[i] > v[best] {
					best = i
				}
			}
			n += v[best]
			v[best] = 0
		}
		return n
	}
	alpha, opaque := top6(as), top6(os)
	t.Logf("the worst teamfight of effects: %d alpha, %d opaque triangles (by 社畜: alpha %v, opaque %v)", alpha, opaque, as, os)
	if alpha > 600 || opaque > 2000 {
		t.Errorf("effects take %d alpha and %d opaque triangles, over 600 and 2,000", alpha, opaque)
	}
}

// charLoad is the most triangles 社畜 c's effects show at once.
func charLoad(c kit.CharID) (alpha, opaque int) {
	ms := Meshes()
	add := func(parts []FxPart, copies int, gap float64, t float64, a, o *int) {
		for k := range copies {
			for _, p := range parts {
				pt := t - float64(p.Start) - float64(k)*gap
				if p.Mesh == MeshNone || pt < 0 || (p.Life > 0 && pt >= float64(p.Life)) {
					continue
				}
				if ms[p.Mesh].Class == FxDecal {
					*a += ms[p.Mesh].Tris()
				} else {
					*o += ms[p.Mesh].Tris()
				}
			}
		}
	}
	var look uint32
	for s := range 3 {
		r := RecipeOf(c, s)
		look |= lookOf(c, s)
		peak := func(f func(t float64, a, o *int)) {
			for t := 0.0; t < 6; t += 1.0 / 30 {
				a, o := 0, 0
				f(t, &a, &o)
				alpha, opaque = max(alpha, a), max(opaque, o)
			}
		}
		peak(func(t float64, a, o *int) { add(r.Stages[CastWind], 1, 0, t, a, o) })
		peak(func(t float64, a, o *int) {
			add(r.Stages[CastGo], 1, 0, t, a, o)
			add(r.Stages[CastEach], 3, 0, t, a, o)
		})
		peak(func(t float64, a, o *int) { add(r.Stages[CastExtra], 5, ChainGapSecs, t, a, o) })
		peak(func(t float64, a, o *int) { add(r.Stages[CastLand], 1, 0, t, a, o) })
		peak(func(t float64, a, o *int) { add(r.Stages[CastBack], 1, 0, t, a, o) })
	}
	for s := range 3 {
		add(RecipeOf(c, s).Lasting, 1, 0, 0, &alpha, &opaque)
	}
	for _, sf := range statusList {
		if sf.Bit&look != 0 {
			add(sf.Parts, 1, 0, 0, &alpha, &opaque)
		}
	}
	return alpha, opaque
}

// TestStatusBitsAreTheRules: the status bits the view reads are the ones
// rules sends (the two it exports pin sim's SK order).
func TestStatusBitsAreTheRules(t *testing.T) {
	if StatusSlow != rules.StatusSlow || StatusDoT != rules.StatusDoT || StatusRush != rules.StatusRush ||
		StatusAtkInterval != rules.StatusAtkInterval || StatusDmgTaken != rules.StatusDmgTaken ||
		StatusDmgDealt != rules.StatusDmgDealt || StatusNextAttack != rules.StatusNextAttack ||
		StatusImmune != rules.StatusImmune || StatusCDOverride != rules.StatusCDOverride ||
		StatusSeize != rules.StatusSeize || StatusSilence != rules.StatusSilence ||
		StatusBurnout != rules.StatusBurnout {
		t.Fatalf("view's status bits are not rules': slow %b/%b, DoT %b/%b", StatusSlow, rules.StatusSlow, StatusDoT, rules.StatusDoT)
	}
}

// TestApplyTurnsTheWay: a pose's yaw points +X the way YawOf says, a lean
// tips the top toward the camera (south), and Apply scales before it turns.
func TestApplyTurnsTheWay(t *testing.T) {
	near := func(a, b FxV) bool {
		return math.Abs(float64(a.X-b.X)) < 1e-4 && math.Abs(float64(a.Y-b.Y)) < 1e-4 && math.Abs(float64(a.Z-b.Z)) < 1e-4
	}
	north := FxPose{X: 1280, Y: 720, Yaw: YawOf(0, 100, 0, 0), SX: 2, SY: 1, SZ: 1}
	if got := north.Apply(FxV{1, 0, 0}); !near(got, FxV{0, 0, -2}) {
		t.Errorf("yaw toward the north takes +X to %v", got)
	}
	lean := FxPose{X: 1280, Y: 720, Tilt: math.Pi / 2, SX: 1, SY: 1, SZ: 1}
	if got := lean.Apply(FxV{0, 1, 0}); !near(got, FxV{0, 0, 1}) {
		t.Errorf("a quarter lean takes the top to %v, not south", got)
	}
}
