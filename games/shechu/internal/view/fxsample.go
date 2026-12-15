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
	// M4
	{int(kit.CharEngineer), 1}:  {0, StatusSilence},
	{int(kit.CharEngineer), 2}:  {StatusReach | StatusAtkInterval, 0},
	{int(kit.CharAccount), 1}:   {StatusExtraTarget, 0},
	{int(kit.CharAccount), 2}:   {0, StatusMark | StatusDoT},
	{int(kit.CharHR), 1}:        {0, StatusRoot},
	{int(kit.CharHR), 2}:        {StatusHaste, 0},
	{int(kit.CharPM), 1}:        {0, StatusHaste | StatusAtkInterval},
	{int(kit.CharPM), 2}:        {StatusHaste, 0},
	{int(kit.CharLegal), 0}:     {0, StatusRoot},
	{int(kit.CharLegal), 1}:     {0, StatusSeize},
	{int(kit.CharMarketing), 1}: {StatusHaste, 0},
	{int(kit.CharSecretary), 0}: {0, StatusImmune},
	{int(kit.CharSecretary), 1}: {0, StatusFreeCast},
}

// allyAimed is whether the ability goes to an ally (the sample's at the
// ally beside you), not at the nearest enemy.
func allyAimed(c kit.CharID, slot int) bool {
	switch [2]int{int(c), slot} {
	case [2]int{int(kit.CharManager), 0}, [2]int{int(kit.CharHR), 0}, [2]int{int(kit.CharPM), 1},
		[2]int{int(kit.CharSecretary), 0}, [2]int{int(kit.CharSecretary), 1}:
		return true
	}
	return false
}

// sampleDecoy is where the sample's 董事長立牌 stands: 60 px from the
// caster toward the enemy.
var sampleDecoy = [2]float64{1036, 758}

// SampleCast is SampleFrame with your 社畜 as c, slot's stage of its
// recipe begun t seconds ago (an ally-aimed ability goes to the ally;
// every other ability at the nearest enemy). A CastEach stage plays on you
// and the ally, a CastExtra of 爆紅 jumps from the enemy to the one behind
// it, and the 限時動態 marker and the 董事長立牌 are pictured as zones.
func SampleCast(c kit.CharID, slot int, stage uint8, t float64) *Frame {
	f := SampleFrame(false)
	f.Units = f.Units[:0]
	f.Units = append(f.Units,
		Unit{ID: 1, Kind: world.KindHero, Char: c, Team: world.TeamBlue, X: sampleAt[0], Y: sampleAt[1], HP: 700, MaxHP: 980, Level: 6, Alpha: 1, Mine: true, Ally: true, Clip: clipIdle},
		Unit{ID: 2, Kind: world.KindHero, Char: kit.CharEngineer, Team: world.TeamRed, X: sampleFoe[0], Y: sampleFoe[1], HP: 530, MaxHP: 1010, Level: 7, Alpha: 1, Clip: clipIdle},
		Unit{ID: 3, Kind: world.KindHero, Char: kit.CharPM, Team: world.TeamBlue, X: sampleAlly[0], Y: sampleAlly[1], HP: 900, MaxHP: 1190, Level: 5, Alpha: 1, Ally: true, Clip: clipIdle},
		Unit{ID: 4, Kind: world.KindHero, Char: kit.CharDesigner, Team: world.TeamRed, X: sampleOther[0], Y: sampleOther[1], HP: 610, MaxHP: 900, Level: 6, Alpha: 1, Clip: clipIdle},
	)
	if c == kit.CharPM || c == kit.CharDesigner || c == kit.CharEngineer { // a 社畜 is in a match once
		f.Units[1].Char, f.Units[2].Char, f.Units[3].Char = kit.CharSales, kit.CharHR, kit.CharLegal
	}
	f.Units[0].Yaw = YawOf(sampleFrom[0], sampleFrom[1], sampleAt[0], sampleAt[1])
	f.Numbers, f.Shots = f.Numbers[:0], f.Shots[:0]
	target := uint16(2)
	if allyAimed(c, slot) {
		target = 3
	}
	st := sampleStatus[[2]int{int(c), slot}]
	f.Units[0].Status |= st[0]
	f.Units[target-1].Status |= st[1]
	var s fxState
	r := f.R
	rec := RecipeOf(c, slot)
	s.sampleZones(f, rec, stage, r-t*tps)
	x, y := sampleFrom[0], sampleFrom[1] // where the caster pressed
	if !movesCaster(c, slot) {
		x, y = sampleAt[0], sampleAt[1]
	}
	ev := rules.Event{K: rules.EvCast, A: 1, B: 2, X: int16(x), Y: int16(y), N: int16(AbilityID(c, slot))}
	if target == 3 {
		ev.B = 3
	}
	// The caster stood at (x, y) when it pressed: the sample starts the
	// stage there, then puts it where it ends up.
	f.Units[0].X, f.Units[0].Y = x, y
	sampleStart(&s, rec, stage, ev, r-t*tps, f.Units)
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

// sampleStart begins stage st of rec as the game would: CastEach on every
// ally, 爆紅's jump from the enemy to the one behind, a landing from where
// the shot left.
func sampleStart(s *fxState, rec *FxRecipe, st uint8, ev rules.Event, t0 float64, us []Unit) {
	switch {
	case st == CastEach:
		s.each(rec, ev, t0, us)
	case st == CastExtra && rec.Char == kit.CharMarketing:
		ev.K, ev.A, ev.B, ev.N = rules.EvChain, 2, 4, 1
		s.chainAt = sampleFoe
		s.start(rec, st, ev, t0, us, nil)
	case st == CastBack && rec.LastKind == rules.ZoneKindMarker:
		ev.K, ev.X, ev.Y = rules.EvRecast, int16(sampleAt[0]), int16(sampleAt[1])
		s.prevAt[0] = [2]float64{sampleFoe[0] + 40, sampleFoe[1] + 60} // where she was
		s.recast(ev, t0, us)
	case st == CastBack || (st == CastLand && rec.LastKind == rules.ZoneKindDecoy):
		for i := range s.live {
			if s.live[i].stage == st {
				s.live[i].t0 = t0 // begun by the sample's zones: from t0
			}
		}
	default:
		s.start(rec, st, ev, t0, us, nil)
	}
}

// sampleZones pictures rec's lasting zone (限時動態's marker where you
// pressed, the 董事長立牌 by you), gone again for its CastBack, through
// push as a picture would.
func (s *fxState) sampleZones(f *Frame, rec *FxRecipe, st uint8, t0 float64) {
	if len(rec.Lasting) == 0 {
		return
	}
	at := sampleFrom
	if st == CastBack {
		at = sampleAt // she is back at it
	}
	if rec.LastKind == rules.ZoneKindDecoy {
		at = sampleDecoy
		f.Units = append(f.Units, Unit{ID: 48, Kind: world.KindDecoy, Team: world.TeamBlue, X: at[0], Y: at[1],
			HP: 300, MaxHP: 590, Alpha: 1, Ally: true, Clip: clipIdle})
	}
	z := rules.ZonePic{Kind: rec.LastKind, Owner: 0, X: int16(at[0]), Y: int16(at[1]), R: 24, Left: 40}
	p := rules.Picture{Tick: uint32(t0), Zones: []rules.ZonePic{z},
		Heroes: []rules.HeroPic{{X: int16(sampleAt[0]), Y: int16(sampleAt[1])}}}
	if st == CastBack {
		p.Tick = uint32(t0) - 60 // a second before, then gone
		s.push(&p)
		if rec.LastKind == rules.ZoneKindDecoy {
			f.Units = f.Units[:len(f.Units)-1] // knocked down: no longer a unit
		}
		p.Tick, p.Zones = uint32(t0), nil
	}
	s.push(&p)
}

// movesCaster is whether the ability moves its caster (the sample starts
// it at sampleFrom, so a trail shows).
func movesCaster(c kit.CharID, slot int) bool {
	switch [2]int{int(c), slot} {
	case [2]int{int(kit.CharSales), 0}, [2]int{int(kit.CharGeneral), 0}, [2]int{int(kit.CharIntern), 0},
		[2]int{int(kit.CharIntern), 1}, [2]int{int(kit.CharIntern), 2}, [2]int{int(kit.CharAuditor), 1},
		[2]int{int(kit.CharMarketing), 1}:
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

// SampleStatus is SampleFrame's fight with you and the enemy in front of
// you under status bits for a second: their status looks and icons, and
// your status row.
func SampleStatus(bits uint32) *Frame {
	f := SampleCast(kit.CharSecretary, 0, CastGo, 3) // nothing of the cast is left at 3 s
	f.Units[0].Status |= bits
	f.Units[1].Status |= bits
	var s fxState
	for k := 0.0; k < 1; k += 1.0 / 30 {
		f.Shots = f.Shots[:0]
		s.frame(f, f.R-(1-k)*tps)
	}
	f.Shots = f.Shots[:0]
	s.frame(f, f.R)
	f.HUD.Status |= bits
	return f
}
