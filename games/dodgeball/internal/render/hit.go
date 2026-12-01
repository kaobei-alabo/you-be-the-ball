package render

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// Hit-stop impact burst and cinematic constants.
const (
	impactSpokes   = 8
	impactInner    = 6.0 * u // px, burst start radius
	impactGrow     = 12.0 * u
	impactSpokeLen = 7.0 * u
	impactWidth    = 2.0 * u
	dogFrameTicks  = 4       // ticks per dog run frame
	hintMargin     = 6.0 * u // px from the screen edge to the skip hint
	hintLift       = 14.0 * u
)

// victimPos is where the hit employee stood, from Fx when known.
func victimPos(v View) sim.Vec {
	if v.Fx.HasHitPos {
		return v.Fx.HitPos
	}
	return v.State.Actors[v.State.LastHit.Victim].Pos
}

// drawImpact paints the starburst on the victim during hit-stop. The screen
// freezes without a white flash [spec 6.1].
func (r *Renderer) drawImpact(dst *ebiten.Image, v View) {
	s := v.State
	p := 1 - float64(s.PhaseTicks)/float64(sim.HitStopTicks)
	p = math.Max(0, math.Min(1, p))
	c := victimPos(v)
	inner := impactInner + impactGrow*p
	for i := 0; i < impactSpokes; i++ {
		ang := 2 * math.Pi * float64(i) / impactSpokes
		dx, dy := math.Cos(ang), math.Sin(ang)
		vector.StrokeLine(dst,
			float32(c.X+dx*inner), float32(c.Y+dy*inner),
			float32(c.X+dx*(inner+impactSpokeLen)), float32(c.Y+dy*(inner+impactSpokeLen)),
			float32(impactWidth), colGold, false)
	}
}

// drawCinematic paints the dog sequence [spec 6.2, 15.5]: first the
// full-screen reveal, then the court with the dog dragging the victim out.
func (r *Renderer) drawCinematic(dst *ebiten.Image, v View) {
	s := v.State
	p := view.CinematicProgress(s.PhaseTicks)
	f := view.CineFrameAt(p)
	overlayColor(dst, colCineDark, f.Dark)
	if f.Full {
		r.drawCineFull(dst, f, s.LastHit, v.Paused)
	} else {
		r.drawCarry(dst, v, p)
	}
	if v.Fx.Skippable && !v.Paused {
		r.drawSkipHint(dst, f.Full)
	}
}

func (r *Renderer) drawVictim(dst *ebiten.Image, id sim.ActorID, pose view.Pose) {
	sprites := r.Art.Characters[id]
	img := sprites.Idle[art.FaceDown]
	if pose.Carrying {
		img = sprites.Carried
	}
	drawAnchored(dst, img, pose.Victim, false)
}

func (r *Renderer) drawDog(dst *ebiten.Image, s sim.State, pose view.Pose, dog int) {
	if dog < 0 || dog >= len(r.Art.Dogs) {
		return
	}
	frames := r.Art.Dogs[dog].Run
	if pose.Carrying {
		frames = r.Art.Dogs[dog].Carry
	}
	if len(frames) == 0 {
		return
	}
	drawAnchored(dst, frames[(s.Tick/dogFrameTicks)%len(frames)], pose.Dog, pose.DogFacesLeft)
}

// drawSkipHint shows 「空白鍵跳過」 bottom-right; during the court part it
// sits above the roster.
func (r *Renderer) drawSkipHint(dst *ebiten.Image, full bool) {
	w := textWidth(r.Art.Font, ui.SkipHint)
	x := sim.ScreenW - w - hintMargin
	y := sim.Court.Roster.Y - hintLift
	if full {
		y = sim.ScreenH - hintLift - hintMargin
	}
	drawShadowed(dst, r.Art.Font, ui.SkipHint, x+w/2, y, style(colCream))
}

// drawAnchored paints img with its bottom-centre at body position pos (feet
// are BodyRadius below the body centre). Dog art faces right; flip mirrors.
func drawAnchored(dst *ebiten.Image, img *ebiten.Image, pos sim.Vec, flip bool) {
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(w, 0)
	}
	op.GeoM.Translate(pos.X-w/2, pos.Y+sim.BodyRadius-h)
	dst.DrawImage(img, op)
}
