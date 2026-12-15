package view

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Alert is one line of the alert strip (M2). Since M5 it carries what it
// is about, for the small marker the HUD draws before it: a building's
// (Kind AlertBldgHit, AlertBldgDown or AlertUnlock, Bldg its index in
// world.Buildings), the train's or the clock's. The HUD shows one line at
// a time, the newest. (The edge arrows are Arrow, orient.go.)
type Alert struct {
	Kind  uint8
	Text  string
	X, Y  float64 // the building's centre, map px (building kinds)
	Bldg  int     // the building (building kinds)
	Alpha float32
}

// The kinds of Alert.
const (
	AlertLine     uint8 = iota // words only
	AlertBldgHit               // one of your buildings under attack
	AlertBldgDown              // a building fell
	AlertUnlock                // a building can be damaged now
	AlertTrain                 // 末班捷運 (14:00, 15:00)
	AlertLights                // 熄燈倒數 (19:00)
	AlertLevel                 // you levelled up
)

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
	StrAlertMeetFmt    = "%s 斷線，去開會了"
	StrAlertBackFmt    = "%s 開完會回來了"
	StrAlertShortOn    = "隊友缺席：你的血量與傷害提高了"
	StrAlertShortOff   = "隊友回來了：血量與傷害回到平常"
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
			m.sayAs(StrAlertTrainSoon, AlertTrain, -1, t)
		case alertLastTrain:
			m.sayAs(StrAlertLastTrain, AlertTrain, -1, t)
			m.trainT = t
		case alertLightsSoon:
			m.sayAs(StrAlertLightsSoon, AlertLights, -1, t)
		}
	case rules.EvBldgDown:
		if i := bldgOf(uint16(e.A)); i >= 0 {
			m.sayAs(fmt.Sprintf(StrAlertDownFmt, m.w.Buildings[i].Name), AlertBldgDown, i, t)
		}
	case rules.EvUnlock:
		if i := bldgOf(uint16(e.A)); i >= 0 {
			m.sayAs(fmt.Sprintf(StrAlertUnlockFmt, m.w.Buildings[i].Name), AlertUnlock, i, t)
		}
	case rules.EvLevel:
		if uint16(e.A) == heroID(int(m.me)) {
			m.sayAs(fmt.Sprintf(StrAlertLevelFmt, e.N), AlertLevel, -1, t)
		}
	case rules.EvMeeting, rules.EvBack:
		m.awayAlert(e, t)
	}
}

// awayAlert says that another player dropped (their 社畜 is hidden in its
// meeting, so without the line nobody would know why it vanished) or came
// back; your own drop is not said, as you are not watching then.
func (m *Model) awayAlert(e rules.Event, t float64) {
	seat := int(e.A) - int(heroID(0))
	if seat < 0 || seat == int(m.me) || seat >= len(m.names) || m.names[seat] == "" {
		return
	}
	f := StrAlertMeetFmt
	if e.K == rules.EvBack {
		f = StrAlertBackFmt
	}
	m.sayAs(fmt.Sprintf(f, m.names[seat]), AlertLine, -1, t)
}

// shortAlert says when your 社畜 gets the short-handed bonus (a teammate
// away over 10 s: more health and damage) and when it ends; without the
// line a player sees the health bar jump and takes it for a bug. The
// picture has no bonus field: the most health above the level's own
// (ShortSeen over it) is the bonus.
func (m *Model) shortAlert(p *rules.Picture, t float64) {
	me := int(m.me)
	if me < 0 || me >= len(p.Heroes) || p.Phase != rules.PhaseFight {
		return
	}
	h := p.Heroes[me]
	if h.Char < 0 || int(h.Char) >= kit.NChars {
		return
	}
	short := float64(h.MaxHP) > kit.Get(kit.CharID(h.Char)).HPAt(int(h.Lvl))*ShortSeen
	if short == m.short {
		return
	}
	m.short = short
	s := StrAlertShortOff
	if short {
		s = StrAlertShortOn
	}
	m.sayAs(s, AlertLine, -1, t)
}

// sayAs adds an alert line at render clock t and remembers what it is
// about, so the HUD can mark it (alertTags).
func (m *Model) sayAs(text string, kind uint8, bldg int, t float64) {
	m.say(text, t)
	m.fx.tags.add(text, kind, bldg)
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
	m.sayAs(hitAlertText(b), AlertBldgHit, i, t)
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

// alertTags remembers what the latest alert lines are about, by their
// words: the lines themselves are kept by the Model's notices, which hold
// words only.
type alertTags struct {
	tag [MaxAlerts * 2]alertTag
	n   int
}

type alertTag struct {
	text string
	kind uint8
	bldg int
}

// add remembers line text, overwriting the oldest.
func (a *alertTags) add(text string, kind uint8, bldg int) {
	a.tag[a.n%len(a.tag)] = alertTag{text: text, kind: kind, bldg: bldg}
	a.n++
}

// mark sets each alert's Kind, Bldg and building centre from the newest
// tag with its words.
func (a *alertTags) mark(as []Alert, w *world.World) {
	for i := range as {
		for k := 1; k <= min(a.n, len(a.tag)); k++ {
			t := &a.tag[(a.n-k)%len(a.tag)]
			if t.text != as[i].Text {
				continue
			}
			as[i].Kind, as[i].Bldg = t.kind, t.bldg
			if t.bldg >= 0 && w != nil && t.bldg < len(w.Buildings) {
				as[i].X, as[i].Y = boxCentre(w.Buildings[t.bldg].Box)
			}
			break
		}
	}
}
