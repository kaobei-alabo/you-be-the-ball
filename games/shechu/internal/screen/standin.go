package screen

import (
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// When a person drops, a computer plays their seat until they come back
// (bot's stand-ins), and the host marks that seat in every picture
// (bot.FlagStandIn). Every screen watches the mark: as it comes on it
// says 「○○ 斷線，電腦代打」, as it goes 「○○ 回來了」, and while it is on
// the seat's name carries 「（代打）」 on the pick screen's team panels,
// the line-up and the result card.

// standIns is what a View knows of the stand-ins.
type standIns struct {
	on    [6]bool
	note  string        // the newest notice, "" none
	noted time.Duration // when it came (the view's time line)
}

// How long a stand-in notice shows, and its fade.
const (
	StandInSecs = 4 * time.Second
	StandInFade = time.Second
)

// watchStandIns reads p's stand-in marks: a change makes a notice and
// renames the seats for the HUD and the model.
func (v *View) watchStandIns(p *rules.Picture) {
	s := &v.stand
	changed := false
	for i := range min(len(p.Heroes), len(s.on)) {
		on := p.Heroes[i].Flags&bot.FlagStandIn != 0
		if on == s.on[i] {
			continue
		}
		s.on[i], changed = on, true
		f := hud.StrStandInBackFmt
		if on {
			f = hud.StrStandInFmt
		}
		s.note, s.noted = fmt.Sprintf(f, nameOf(seatNames(v.m), i)), v.now()
	}
	if changed {
		names := v.seatNamesNow()
		v.hud.SetSeats(names, int(v.m.Me))
		if v.model != nil {
			v.model.SetSeats(names)
		}
	}
}

// seatNamesNow is seatNames with the stand-in mark before every seat a
// computer plays for its person now.
func (v *View) seatNamesNow() []string {
	names := seatNames(v.m)
	for i := range names {
		if i < len(v.stand.on) && v.stand.on[i] {
			names[i] = hud.StrStandInMark + names[i]
		}
	}
	return names
}

// nameOf is seat i's name, or "" past the list.
func nameOf(names []string, i int) string {
	if i < len(names) {
		return names[i]
	}
	return ""
}

// drawStandIn draws the newest stand-in notice while it lasts and reports
// whether it did.
func (v *View) drawStandIn(dst *ebiten.Image, k int) bool {
	s := &v.stand
	if s.note == "" {
		return false
	}
	age := v.now() - s.noted
	if age > StandInSecs {
		s.note = ""
		return false
	}
	v.hud.DrawNotice(dst, s.note, min(float64(StandInSecs-age)/float64(StandInFade), 1), k)
	return true
}
