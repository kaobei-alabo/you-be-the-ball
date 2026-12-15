package view

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// meleeFx is the 18 abilities of the six melee 社畜 (design.md) and the
// look each must have: the stage it goes off at and the meshes that make
// it readable at the game camera.
var meleeFx = []struct {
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
	{kit.CharAuditor, 0, "列管", []MeshID{MeshFlag, MeshBurst}}, // the seal flies as the sim's shot (ShotMesh)
	{kit.CharAuditor, 1, "突擊檢查", []MeshID{MeshGlass}},
	{kit.CharAuditor, 2, "帳目不符", []MeshID{MeshCross, MeshPaper}},
}

// TestEveryAbilityHasAnFx: each of the 18 melee abilities has its own
// recipe (not the stand-in), named as the kit names it, going off with at
// least one 3D piece, its look's meshes present; every one of the 42 has
// a recipe to play; no stage has more parts than the player keeps pins for.
func TestEveryAbilityHasAnFx(t *testing.T) {
	for _, c := range meleeFx {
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
	if made != len(meleeFx) {
		t.Errorf("%d recipes made, want the %d melee ones", made, len(meleeFx))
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
	}
	return 0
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
}

// randomEnds is anchors and strip ends somewhere on the map.
func randomEnds(rng *rand.Rand) fxEnds {
	pt := func() [2]float64 { return [2]float64{200 + rng.Float64()*2160, 200 + rng.Float64()*1040} }
	a, f, to := pt(), pt(), pt()
	return fxEnds{ax: a[0], ay: a[1], from: f, to: to}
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
// ≤ 600 alpha triangles): a teamfight of the six 社畜 with the heaviest
// stages, each in its heaviest, with every status look showing too, stays
// inside. Each look comes from one ability of one 社畜, and a 社畜 is in a
// match once, so each shows on one unit at a time.
func TestEffectBudget(t *testing.T) {
	ms := Meshes()
	heaviest := func(c kit.CharID) (alpha, opaque int) {
		for s := range 3 {
			for _, parts := range RecipeOf(c, s).Stages {
				a, o := 0, 0
				for _, p := range parts {
					if p.Mesh == MeshNone {
						continue
					}
					if ms[p.Mesh].Class == FxDecal {
						a += ms[p.Mesh].Tris()
					} else {
						o += ms[p.Mesh].Tris()
					}
				}
				alpha, opaque = max(alpha, a), max(opaque, o)
			}
		}
		return alpha, opaque
	}
	var as, os []int
	for c := range kit.CharID(kit.NChars) {
		a, o := heaviest(c)
		as, os = append(as, a), append(os, o)
	}
	top6 := func(v []int) (n int) {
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
	for _, sf := range statusList {
		for _, p := range sf.Parts {
			if ms[p.Mesh].Class == FxDecal {
				alpha += ms[p.Mesh].Tris()
			} else {
				opaque += ms[p.Mesh].Tris()
			}
		}
	}
	t.Logf("the worst teamfight of effects: %d alpha, %d opaque triangles", alpha, opaque)
	if alpha > 600 || opaque > 2000 {
		t.Errorf("effects take %d alpha and %d opaque triangles, over 600 and 2,000", alpha, opaque)
	}
}

// TestStatusBitsAreTheRules: the status bits the view reads are the ones
// rules sends (the two it exports pin sim's SK order).
func TestStatusBitsAreTheRules(t *testing.T) {
	if StatusSlow != rules.StatusSlow || StatusDoT != rules.StatusDoT || StatusRush != rules.StatusRush {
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
