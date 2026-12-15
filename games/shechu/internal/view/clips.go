package view

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"

// The cast clip (M4): a 社畜 that presses an ability raises its free hand
// by its head for CastClipSecs, from the moment its EvCast plays on the
// render clock. The press comes with the picture it happened in, so a
// guest that skipped pictures plays it with the newest one, a few ticks
// late at worst, like every effect. A swing that starts after the press,
// a fall, or a 社畜 lying down keeps its own clip.

// noteCast remembers when the render clock reached a 社畜's press.
func (m *Model) noteCast(e rules.Event, t float64) {
	if e.K != rules.EvCast || !isHero(uint16(e.A)) {
		return
	}
	m.castAt[int(e.A)-1] = t
}

// castClips plays the cast clip on every 社畜 within CastClipSecs of its
// latest press at render clock r.
func (m *Model) castClips(us []Unit, r float64) {
	for i := range us {
		u := &us[i]
		if !isHero(u.ID) || u.Down {
			continue
		}
		t0 := m.castAt[int(u.ID)-1]
		age := (r - t0) / tps
		if t0 < 0 || age < 0 || age >= CastClipSecs {
			continue
		}
		if u.Clip == clipAttack && float64(u.ClipT) < age {
			continue // a swing begun after the press
		}
		u.Clip, u.ClipT, u.ClipSpeed = clipCast, float32(age), 1
	}
}
