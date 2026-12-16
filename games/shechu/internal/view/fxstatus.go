package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The statuses a unit shows: icons over its head bar and pieces it carries
// (StatusFx). A 社畜's Unit.Status is its HeroPic.Status, where bit k is
// sim's status kind k (rules.StatusOf); a minion's or creature's is its
// record's five bits (rules.UnitStunned …). The view may not import sim,
// so the 社畜 bits are written here in sim's SK order, and
// TestStatusBitsAreTheRules' pins them to the two rules exports.
const (
	StatusStun        uint32 = 1 << 0
	StatusRoot        uint32 = 1 << 1
	StatusSilence     uint32 = 1 << 2
	StatusTaunt       uint32 = 1 << 3
	StatusSeize       uint32 = 1 << 4
	StatusSlow        uint32 = 1 << 5 // rules.StatusSlow
	StatusHaste       uint32 = 1 << 6
	StatusAtkInterval uint32 = 1 << 7  // 通宵加班, 應酬, 站立會議
	StatusReach       uint32 = 1 << 8  // 通宵加班's reach: only it gives one
	StatusDmgTaken    uint32 = 1 << 9  // 甩鍋, 臨時開會, 很高興為您服務 (less), 查帳 (more)
	StatusDmgDealt    uint32 = 1 << 10 // 本通電話將會錄音
	StatusShield      uint32 = 1 << 11
	StatusLifesteal   uint32 = 1 << 12
	StatusReflect     uint32 = 1 << 13
	StatusMark        uint32 = 1 << 14 // 查帳's mark
	StatusFlag        uint32 = 1 << 15 // 列管's flag
	StatusFreeCast    uint32 = 1 << 16
	StatusImmune      uint32 = 1 << 17 // 老闆的咖啡's immunity
	StatusChainImmune uint32 = 1 << 18 // the 3 s in 6 s immunity: the same coffee cup
	StatusDoT         uint32 = 1 << 19 // rules.StatusDoT
	StatusNextAttack  uint32 = 1 << 20
	StatusExtraTarget uint32 = 1 << 21 // 對帳中勿擾: on the mat, each attack hits a second enemy
	StatusCDOverride  uint32 = 1 << 22 // 年底衝業績
	StatusBurnout     uint32 = 1 << 23 // 爆肝
	StatusRush        uint32 = rules.StatusRush
)

// Icon is a status icon over a head bar.
type Icon uint8

// The status icons, in the order they are drawn left to right: control
// first, since it is what a player must see at once.
const (
	IconStun     Icon = iota // 暈: spinning stars
	IconRoot                 // 定身: a strap round the feet
	IconSilence              // 沉默: a crossed-out speech bubble
	IconTaunt                // 嘲諷: an angry mark
	IconSeize                // 假扣押: yellow and black tape
	IconSlow                 // 緩速: a snail
	IconBurnout              // 爆肝: an empty battery
	IconShield               // 護盾: the pie
	IconMark                 // 查帳: a red target
	IconFlag                 // 列管: 「查」
	IconImmune               // 免控: the coffee cup
	IconFreeCast             // 免冷卻: a cleared calendar page
	NIcons
)

// heroIcons is which 社畜 status shows which icon.
var heroIcons = [NIcons]uint32{
	IconStun: StatusStun, IconRoot: StatusRoot, IconSilence: StatusSilence, IconTaunt: StatusTaunt,
	IconSeize: StatusSeize, IconSlow: StatusSlow, IconShield: StatusShield, IconMark: StatusMark,
	IconFlag: StatusFlag, IconImmune: StatusImmune | StatusChainImmune,
	IconBurnout: StatusBurnout, IconFreeCast: StatusFreeCast,
}

// unitIcons is the same for a minion's or creature's record bits.
var unitIcons = [NIcons]uint32{
	IconStun: uint32(rules.UnitStunned), IconRoot: uint32(rules.UnitRooted), IconSlow: uint32(rules.UnitSlowed),
	IconTaunt: uint32(rules.UnitTaunted),
}

// MaxIcons is the most icons drawn over one head bar.
const MaxIcons = 4

// Icons appends the status icons unit u shows, most urgent first, at most
// MaxIcons. A downed or faded unit shows none.
func (u *Unit) Icons(dst []Icon) []Icon {
	if u.Down || u.Alpha <= 0 || u.Status == 0 {
		return dst
	}
	table := &unitIcons
	if u.Kind == world.KindHero {
		table = &heroIcons
	}
	n := 0
	for ic := Icon(0); ic < NIcons && n < MaxIcons; ic++ {
		if table[ic] != 0 && u.Status&table[ic] != 0 {
			dst = append(dst, ic)
			n++
		}
	}
	return dst
}

// statuses adds the pieces every drawn 社畜 carries for its statuses (a
// flag from the zones counts as its status, so its icon shows too).
func (s *fxState) statuses(f *Frame, r float64) {
	for i := range f.Units {
		u := &f.Units[i]
		if u.Kind != world.KindHero || u.ID < 1 || int(u.ID) > maxHeroID {
			continue
		}
		if s.flagged&(1<<u.ID) != 0 {
			u.Status |= StatusFlag
		}
		s.prevAt[u.ID-1] = [2]float64{u.X, u.Y}
		since := s.since[u.ID-1]
		for j := range statusList {
			sf := &statusList[j]
			if u.Down || u.Alpha <= 0 || u.Status&sf.Bit == 0 {
				since[j] = -1
				continue
			}
			if since[j] < 0 {
				since[j] = r
			}
			t := (r - since[j]) / tps
			for k := range sf.Parts {
				p := &sf.Parts[k]
				ax, ay := s.clearOf(p, u.X, u.Y)
				e := fxEnds{ax: ax, ay: ay}
				if pc, ok := p.at(t, e); ok {
					emit(f, p, pc, u.Team)
				}
			}
		}
	}
}
