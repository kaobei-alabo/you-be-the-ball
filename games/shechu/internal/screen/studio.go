package screen

import (
	"image"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
)

// The screen's use of the studio (scene3d.Studio, architecture 6.1): its
// work goes a slice a Draw once the world's upload is done, so a Draw never
// does both; the portraits go to the HUD and the model the moment all are
// baked; and each frame the stage the HUD names gets its picture.

// prepareStudio does one slice of the studio's work, once the 3D world is
// uploaded, and hands the portraits over when they are baked.
func (v *View) prepareStudio() {
	s := scene3d.TheStudio()
	if !s.Done() {
		s.Prepare(v.pending)
	}
	if v.portraits {
		return
	}
	if p := s.Portraits(); p != nil {
		v.portraits = true
		v.hud.SetPortraits(p)
		if v.model != nil {
			v.model.SetPortraits(true)
		}
	}
}

// studioShot is the studio's picture for stage st, r in 1x px, at k:
// the turntable, the line-up or the 本月最佳員工 close-up; nil for none
// or while its model is not loaded (the HUD then draws the portrait).
func (v *View) studioShot(st hud.Stage, r image.Rectangle, f *view.Frame, k int, now time.Duration) *ebiten.Image {
	s := scene3d.TheStudio()
	w, h, t := r.Dx()*k, r.Dy()*k, now.Seconds()
	switch st {
	case hud.StagePick:
		return s.Pick(f.Pick, t, w, h)
	case hud.StageLineup:
		return s.Lineup(f.Pick, t, w, h)
	case hud.StageMVP:
		return s.MVP(f.End.Card, f.End.T-view.EndGlideSecs, w, h)
	}
	return nil
}

// watchQuality gives the run's Quality this Draw and, when it decides the
// larger picture is too much for this Mac, falls to the smaller one and
// starts the notice (architecture 6.2). A size someone chose turns it
// off: SHECHU_DETAIL, the menu item, or SetDetail (devplay -detail).
func (v *View) watchQuality(k int) { v.watchQualityAt(v.now(), k) }

// watchQualityAt is watchQuality for a Draw at now (tests feed it times).
func (v *View) watchQualityAt(now time.Duration, k int) {
	if v.forced || v.res == nil {
		return
	}
	if v.res.quality.Draw(now, k) {
		v.SetDetail(1)
		v.fellAt = now
	}
}

// drawNotice draws a stand-in's notice while one shows (standin.go), else
// the fall's notice for NoticeSecs, fading out over its last NoticeFade.
func (v *View) drawNotice(dst *ebiten.Image, k int) {
	if v.drawStandIn(dst, k) || v.fellAt < 0 { // a stand-in's notice first: it is about a player
		return
	}
	age := v.now() - v.fellAt
	if age > NoticeSecs {
		v.fellAt = -1
		return
	}
	a := min(float64(NoticeSecs-age)/float64(NoticeFade), 1)
	v.hud.DrawNotice(dst, view.StrQualityFell, a, k)
}

// How long the fall's notice shows, and its fade.
const (
	NoticeSecs = 6 * time.Second
	NoticeFade = time.Second
)
