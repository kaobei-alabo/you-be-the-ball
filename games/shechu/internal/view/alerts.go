package view

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Alert is one line of the alert strip or an edge arrow (M2, M5).
type Alert struct {
	Kind  uint8
	Text  string
	X, Y  float64 // the thing the arrow points at, map px
	Alpha float32
}

// The alert lines the view composes (zh-Hant, as said in Taiwan). They sit
// here rather than in hud/strings.go because they are built from the
// world's building and lane names.
const (
	StrAlertTrainSoon  = "末班捷運 一分鐘後進站"
	StrAlertLastTrain  = "末班捷運！兩邊總公司都能打了"
	StrAlertLightsSoon = "熄燈倒數一分鐘"
	StrAlertDownFmt    = "%s 倒了"
	StrAlertUnlockFmt  = "%s 開放攻擊"
	StrAlertHitFmt     = "%s %s 遭攻擊"
	StrAlertHQHitFmt   = "%s 遭攻擊"
	StrAlertLevelFmt   = "升到 %d 級"
)

// laneNames and tierNames name a building for its alert (map.md section 3).
var (
	laneNames = [...]string{"上路", "中路", "下路"}
	tierNames = [...]string{"營業所", "分公司", "總公司"}
)

// The sim's Alert values (Event.N of an EvAlert).
const (
	alertTrainSoon  = 1
	alertLastTrain  = 2
	alertLightsSoon = 3
)

// announce turns the events that are only words into alert lines, and
// starts the 末班捷運 strip.
func (m *Model) announce(e rules.Event, t float64) {
	switch e.K {
	case rules.EvAlert:
		switch e.N {
		case alertTrainSoon:
			m.say(StrAlertTrainSoon, t)
		case alertLastTrain:
			m.say(StrAlertLastTrain, t)
			m.trainT = t
		case alertLightsSoon:
			m.say(StrAlertLightsSoon, t)
		}
	case rules.EvBldgDown:
		if i := bldgOf(uint16(e.A)); i >= 0 {
			m.say(fmt.Sprintf(StrAlertDownFmt, m.w.Buildings[i].Name), t)
		}
	case rules.EvUnlock:
		if i := bldgOf(uint16(e.A)); i >= 0 {
			m.say(fmt.Sprintf(StrAlertUnlockFmt, m.w.Buildings[i].Name), t)
		}
	case rules.EvLevel:
		if uint16(e.A) == heroID(int(m.me)) {
			m.say(fmt.Sprintf(StrAlertLevelFmt, e.N), t)
		}
	}
}

// hitAlert says that one of your buildings is under attack, when its hit
// flag rises, at most every HitAlertGap seconds per building.
func (m *Model) hitAlert(i int, rec rules.BldRec, t float64) {
	b := &m.w.Buildings[i]
	was := m.bldHit[i]
	m.bldHit[i] = rec.HitRecent
	if !rec.HitRecent || was || b.Team != m.myTeam() || rec.Fallen {
		return
	}
	if last := m.bldSaid[i]; last > 0 && t-last < HitAlertGap*tps {
		return
	}
	m.bldSaid[i] = t
	m.say(hitAlertText(b), t)
}

// hitAlertText is the alert line for building b under attack: its lane and
// tier (「中路 營業所 遭攻擊」), or for the 總公司, which has no lane,
// 「總公司 遭攻擊」 (it once read 「總部 總公司 遭攻擊」).
func hitAlertText(b *world.Building) string {
	if b.Lane < 0 || int(b.Lane) >= len(laneNames) {
		return fmt.Sprintf(StrAlertHQHitFmt, tierNames[world.TierHQ])
	}
	return fmt.Sprintf(StrAlertHitFmt, laneNames[b.Lane], tierNames[min(int(b.Tier), 2)])
}
