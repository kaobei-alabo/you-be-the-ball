package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Example values for every HUD model, so the HUD can be drawn and tested
// (and looked at in PNGs) without a match: a 3v3 fight at 中路 near blue's
// 爆肝大道營業所, a pick in progress and a finished match. long swaps every
// player name for the longest one a room allows, to test that nothing
// overflows its panel.

// SampleNames are six ordinary player names; LongName is the widest name
// a room allows (12 full-width characters, shell/party's maxName).
var (
	SampleNames = []string{"小明", "mia", "阿凱", "ziv", "佩佩", "Ken"}
	LongName    = "廳廳廳廳廳廳廳廳廳廳廳廳"
)

// sampleNames is the six names, or the longest name six times.
func sampleNames(long bool) []string {
	if !long {
		return SampleNames
	}
	return []string{LongName, LongName, LongName, LongName, LongName, LongName}
}

// SampleFocus is where the sample camera looks (map px).
const SampleFocusX, SampleFocusY = 960, 760

// SampleFrame is a Frame in the fight at 14:32 (so the clock is orange
// with the 末班捷運 countdown): you (業務, seat 0, blue) hurt and shooting
// at a red 工程師 near your 營業所, an ally, two minions a side, numbers
// in the air (one a grey 0 on a locked building), buildings in every
// state. With long, every name is the longest allowed.
func SampleFrame(long bool) *Frame {
	names := sampleNames(long)
	f := &Frame{Phase: rules.PhaseFight, R: 3600, Own: 0}
	f.Cam = CameraPose{FX: SampleFocusX, FY: SampleFocusY, Pitch: CamPitchDeg, Dist: CamDist, FovY: CamFovYDeg}
	f.Units = []Unit{
		{ID: 1, Kind: world.KindHero, Char: kit.CharSales, Team: world.TeamBlue, X: 950, Y: 780, HP: 412, MaxHP: 960, Level: 6, Alpha: 1, Mine: true, Ally: true},
		{ID: 2, Kind: world.KindHero, Char: kit.CharEngineer, Team: world.TeamRed, X: 1040, Y: 700, HP: 530, MaxHP: 1010, Level: 7, Alpha: 1, Status: StatusStun | StatusSlow},
		{ID: 3, Kind: world.KindHero, Char: kit.CharPM, Team: world.TeamBlue, X: 880, Y: 720, HP: 1000, MaxHP: 1190, Level: 5, Alpha: 1, Ally: true, Status: StatusShield},
		{ID: 4, Kind: world.KindHero, Char: kit.CharAuditor, Team: world.TeamRed, X: 1110, Y: 790, HP: 140, MaxHP: 980, Level: 8, Alpha: 1, Status: StatusFlag | StatusSilence | StatusTaunt | StatusImmune},
		{ID: 20, Kind: world.KindDispatch, Team: world.TeamBlue, X: 1000, Y: 740, HP: 120, MaxHP: 255, Alpha: 1, Ally: true, Status: uint32(rules.UnitRooted)},
		{ID: 21, Kind: world.KindTemp, Team: world.TeamBlue, X: 930, Y: 700, HP: 255, MaxHP: 255, Alpha: 1, Ally: true},
		{ID: 22, Kind: world.KindDispatch, Team: world.TeamRed, X: 1060, Y: 760, HP: 60, MaxHP: 255, Alpha: 1},
		{ID: 23, Kind: world.KindTemp, Team: world.TeamRed, X: 1090, Y: 720, HP: 200, MaxHP: 255, Alpha: 1},
	}
	f.Numbers = []Number{
		{N: 63, X: 1060, Y: 700, H: 3.5, Alpha: 1},
		{N: 128, X: 1130, Y: 790, H: 3.8, Alpha: 0.7},
		{N: 0, X: 708, Y: 840, H: 5.4, Alpha: 1},
		{N: 45, X: 900, Y: 720, H: 3.5, Heal: true, Alpha: 1},
	}
	f.Bldg = sampleBuildings()
	f.HUD = HUDModel{Clock: 14*600 + 32*10 + 4, Kills: [2]uint8{7, 12}, HP: 412, MaxHP: 960, XPPct: 64, Level: 6,
		Char: kit.CharSales, Name: names[0], Team: world.TeamBlue, Picked: true, AtkWait: 0.35, AtkHeld: true,
		Shield: 90, Status: StatusSlow | StatusLifesteal | StatusMark}
	f.HUD.Shields[2] = 150
	f.HUD.Slots = sampleSlots(kit.CharSales, [3]float32{0, 6.3, 0}, false)
	f.HUD.Slots[0].Fresh = 0.6
	f.Mini.Frust = f.Cam.Ground(CamAspect)
	for _, u := range f.Units {
		f.Mini.Dots = append(f.Mini.Dots, MiniDot{X: u.X, Y: u.Y, Team: uint8(u.Team), Kind: uint8(u.Kind), Mine: u.Mine})
	}
	f.Mini.Dots = append(f.Mini.Dots,
		MiniDot{X: 400, Y: 300, Team: uint8(world.TeamBlue), Kind: uint8(world.KindHero)},
		MiniDot{X: 2200, Y: 900, Team: uint8(world.TeamRed), Kind: uint8(world.KindHero)},
		MiniDot{X: 1500, Y: 300, Team: uint8(world.TeamRed), Kind: uint8(world.KindDispatch)},
		MiniDot{X: 1180, Y: 1150, Team: uint8(world.TeamBlue), Kind: uint8(world.KindDispatch)})
	f.Alerts = []Alert{{Kind: AlertBldgHit, Bldg: 2, Text: "中路 營業所 遭攻擊", Alpha: 1}}
	return f
}

// sampleSlots is 社畜 c's three slots with these seconds of cooldown
// left; early is level 2, with ability 3 locked and a refused press on
// ability 1.
func sampleSlots(c kit.CharID, cd [3]float32, early bool) [3]SlotModel {
	var s [3]SlotModel
	for k := range s {
		ab := &kit.Get(c).Ab[k]
		s[k] = SlotModel{Name: ab.Name, CD: cd[k], Full: float32(ab.CD)}
	}
	if early {
		s[2].Locked, s[0].NoTarget = true, 0.8
	}
	return s
}

// SampleEarly is SampleFrame at level 2 as 社畜 c: ability 3 still
// locked, ability 1 just refused for want of a target, ability 2 cooling
// down under a second; card shows the kit card (X held).
func SampleEarly(long bool, c kit.CharID, card bool) *Frame {
	f := SampleFrame(long)
	f.Units[0].Char, f.HUD.Char, f.HUD.Level, f.Units[0].Level = c, c, 2, 2
	f.HUD.Slots = sampleSlots(c, [3]float32{0, 0.4, 0}, true)
	f.HUD.Card = card
	return f
}

// sampleBuildings is every building state: blue's 上路 營業所 hurt, its
// 分公司 locked; 中路 營業所 low and under attack; 下路 營業所 fallen, so
// its 分公司 stands open; both 總公司 locked.
func sampleBuildings() [14]BldShow {
	var b [14]BldShow
	set := func(i int, st uint8, hp float32, locked, hit bool) {
		b[i] = BldShow{State: st, HP: hp, Locked: locked, Hit: hit}
	}
	set(0, BldHurt, 0.62, false, false)
	set(1, BldIntact, 1, true, false)
	set(2, BldLow, 0.24, false, true)
	set(3, BldIntact, 1, true, false)
	set(4, BldRuin, 0, false, false)
	set(5, BldHurt, 0.81, false, false)
	set(6, BldIntact, 1, true, false)
	set(7, BldRuin, 0, false, false)
	set(8, BldHurt, 0.5, false, false)
	set(9, BldIntact, 1, false, false)
	set(10, BldIntact, 1, true, false)
	set(11, BldIntact, 1, false, false)
	set(12, BldIntact, 1, true, false)
	set(13, BldIntact, 1, true, false)
	return b
}

// SampleLate is SampleFrame at 15:01, the 末班捷運 train half across, every
// 總公司 open; dead says you are waiting to respawn.
func SampleLate(long, dead bool) *Frame {
	f := SampleFrame(long)
	f.HUD.Clock = 15*600 + 10
	f.HUD.Train = 0.5
	f.Alerts = []Alert{{Kind: AlertTrain, Text: "末班捷運！兩邊總公司都能打了", Alpha: 1}}
	f.Bldg[6].Locked, f.Bldg[13].Locked = false, false
	if dead {
		f.HUD.Dead, f.HUD.Respawn, f.HUD.HP = true, 27, 0
		f.Units[0].Alpha = 0
		f.Own = -1
	}
	return f
}

// SampleLights is the Ending after 大樓熄燈 at t seconds in: before
// EndGlideSecs the notice, after it the result card.
func SampleLights(long bool, t float64) *Frame {
	f := SampleFrame(long)
	f.Phase = rules.PhaseEnding
	f.HUD.Clock = ClockLights
	f.HUD.LightOff = float32(min(t, NoticeSecs))
	card := SampleCard(long)
	card.Reason, card.Winner, card.Seconds = rules.EndLights, world.TeamRed, ClockLights/10
	f.End = &EndModel{T: t, Reason: rules.EndLights, Loser: uint8(world.TeamBlue), Card: &card}
	return f
}

// SamplePick is the pick screen of a 3v3 with 21 s left: three seats
// locked, the others hovering; you (seat 0) on 主管.
func SamplePick(long bool) *PickModel {
	names := sampleNames(long)
	p := &PickModel{Me: 0, Left: 21.4, Portrait: false}
	cur := []int8{0, 5, 9, 10, 2, 13}
	locked := []int8{-1, 5, -1, 10, 2, -1}
	for i := range 6 {
		s := PickSeat{Name: names[i], Team: world.Team(i % 2), Cursor: cur[i], Char: locked[i]}
		s.Locked = locked[i] >= 0
		p.Seats = append(p.Seats, s)
	}
	return p
}

// SampleCard is a finished 3v3: blue won by taking red's 總公司 at 17:42,
// your 業務 is 本月最佳員工.
func SampleCard(long bool) ResultCard {
	names := sampleNames(long)
	chars := []kit.CharID{kit.CharSales, kit.CharEngineer, kit.CharPM, kit.CharAuditor, kit.CharManager, kit.CharDesigner}
	c := ResultCard{Winner: world.TeamBlue, Reason: rules.EndHQ, Seconds: 17*60 + 42, MVP: 0, Me: 0}
	stats := [][3]int{{11, 2, 8}, {6, 5, 7}, {2, 4, 6}, {9, 7, 8}, {3, 6, 6}, {4, 9, 6}}
	for i := range 6 {
		c.Rows = append(c.Rows, ResultRow{Seat: i, Name: names[i], Char: chars[i], Team: world.Team(i % 2),
			Kills: stats[i][0], Deaths: stats[i][1], Level: stats[i][2]})
	}
	return c
}
