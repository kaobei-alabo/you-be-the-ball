package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Example casts, played through the real effect player, so every effect
// can be drawn and looked at without a match (scene3d and hud tests, the
// PNGs of architecture 6.9): SampleFrame's fight with your 社畜 swapped
// for the caster, one stage of one ability t seconds in.

// The sample's actors, all on open ground of 中路 by blue's 營業所: you
// cast from sampleFrom and stand at sampleAt (a dash ends there), an enemy
// 社畜 stands in reach, an ally beside you, a second enemy behind.
var (
	sampleFrom  = [2]float64{955, 850}
	sampleAt    = [2]float64{990, 790}
	sampleFoe   = [2]float64{1060, 742}
	sampleAlly  = [2]float64{962, 704}
	sampleOther = [2]float64{1110, 700}
)

// sampleStatus is what each sample shows on the units the ability touched
// (the host's statuses, which bring the status pieces and icons): on you,
// on the target.
var sampleStatus = map[[2]int][2]uint32{
	{int(kit.CharManager), 0}: {0, StatusShield},
	{int(kit.CharManager), 1}: {StatusReflect, 0},
	{int(kit.CharManager), 2}: {0, StatusStun},
	{int(kit.CharService), 0}: {0, StatusTaunt},
	{int(kit.CharService), 1}: {0, StatusSlow},
	{int(kit.CharService), 2}: {0, StatusSlow},
	{int(kit.CharSales), 1}:   {StatusLifesteal, 0},
	{int(kit.CharSales), 2}:   {StatusCDOverride | StatusHaste, 0},
	{int(kit.CharGeneral), 1}: {0, StatusSlow},
	{int(kit.CharGeneral), 2}: {0, StatusSlow},
	{int(kit.CharIntern), 1}:  {StatusHaste, 0},
	{int(kit.CharAuditor), 0}: {0, StatusFlag},
}

// SampleCast is SampleFrame with your 社畜 as c, slot's stage of its
// recipe begun t seconds ago (the 畫大餅 shield goes to the ally; every
// other ability at the nearest enemy).
func SampleCast(c kit.CharID, slot int, stage uint8, t float64) *Frame {
	f := SampleFrame(false)
	f.Units = f.Units[:0]
	f.Units = append(f.Units,
		Unit{ID: 1, Kind: world.KindHero, Char: c, Team: world.TeamBlue, X: sampleAt[0], Y: sampleAt[1], HP: 700, MaxHP: 980, Level: 6, Alpha: 1, Mine: true, Ally: true, Clip: clipIdle},
		Unit{ID: 2, Kind: world.KindHero, Char: kit.CharEngineer, Team: world.TeamRed, X: sampleFoe[0], Y: sampleFoe[1], HP: 530, MaxHP: 1010, Level: 7, Alpha: 1, Clip: clipIdle},
		Unit{ID: 3, Kind: world.KindHero, Char: kit.CharPM, Team: world.TeamBlue, X: sampleAlly[0], Y: sampleAlly[1], HP: 900, MaxHP: 1190, Level: 5, Alpha: 1, Ally: true, Clip: clipIdle},
		Unit{ID: 4, Kind: world.KindHero, Char: kit.CharDesigner, Team: world.TeamRed, X: sampleOther[0], Y: sampleOther[1], HP: 610, MaxHP: 900, Level: 6, Alpha: 1, Clip: clipIdle},
	)
	f.Numbers, f.Shots = f.Numbers[:0], f.Shots[:0]
	target := uint16(2)
	if c == kit.CharManager && slot == 0 {
		target = 3
	}
	st := sampleStatus[[2]int{int(c), slot}]
	f.Units[0].Status |= st[0]
	f.Units[target-1].Status |= st[1]
	var s fxState
	r := f.R
	x, y := sampleFrom[0], sampleFrom[1] // where the caster pressed
	if !movesCaster(c, slot) {
		x, y = sampleAt[0], sampleAt[1]
	}
	ev := rules.Event{K: rules.EvCast, A: 1, B: 2, X: int16(sampleFoe[0]), Y: int16(sampleFoe[1]), N: int16(AbilityID(c, slot))}
	if target == 3 {
		ev.B, ev.X, ev.Y = 3, int16(sampleAlly[0]), int16(sampleAlly[1])
	}
	// The caster stood at (x, y) when it pressed: the sample starts the
	// stage there, then puts it where it ends up.
	f.Units[0].X, f.Units[0].Y = x, y
	s.start(RecipeOf(c, slot), stage, ev, r-t*tps, f.Units, nil)
	f.Units[0].X, f.Units[0].Y = sampleAt[0], sampleAt[1]
	// Play the frames between, so pinned parts begin where they would.
	for k := 0.0; k < t; k += 1.0 / 30 {
		f.Shots = f.Shots[:0]
		s.frame(f, r-(t-k)*tps)
	}
	f.Shots = f.Shots[:0]
	s.frame(f, r)
	s.hud(&f.HUD, r, rules.HeroPic{Char: int8(c), Lvl: 6, Status: f.Units[0].Status, Shield: 0}, nil, false)
	f.HUD.Char, f.HUD.Status = c, f.Units[0].Status
	if st[1]&StatusShield != 0 {
		f.HUD.Shields[target-1] = 150
	}
	return f
}

// movesCaster is whether the ability moves its caster (the sample starts
// it at sampleFrom, so a trail shows).
func movesCaster(c kit.CharID, slot int) bool {
	switch [2]int{int(c), slot} {
	case [2]int{int(kit.CharSales), 0}, [2]int{int(kit.CharGeneral), 0}, [2]int{int(kit.CharIntern), 0},
		[2]int{int(kit.CharIntern), 1}, [2]int{int(kit.CharIntern), 2}, [2]int{int(kit.CharAuditor), 1}:
		return true
	}
	return false
}

// SampleStages is every stage a recipe has, each with the moment it looks
// most like itself (seconds in), for the drawing tests and PNGs.
func SampleStages(c kit.CharID, slot int) (stages []uint8, at []float64) {
	rec := RecipeOf(c, slot)
	for st := range NCastStages {
		parts := rec.Stages[st]
		if len(parts) == 0 {
			continue
		}
		mid := 0.0
		for _, p := range parts {
			if p.Mesh != MeshNone && p.Life > 0 {
				mid = max(mid, float64(p.Start)+min(float64(p.Life)*0.45, 1.2))
			}
		}
		stages, at = append(stages, uint8(st)), append(at, min(mid, 1.2))
	}
	return stages, at
}
