package render

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"you-be-the-ball-cpn/internal/art"
	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/ui"
	"you-be-the-ball-cpn/internal/view"
)

// Hit-stop impact burst and cinematic constants.
const (
	impactSpokes   = 8
	impactInner    = 6.0 // px, burst start radius
	impactGrow     = 12.0
	impactSpokeLen = 7.0
	impactWidth    = 2.0
	dimOpacity     = 0.7 // peak screen darkness during the cinematic
	captionY       = 70.0
	captionScale   = 2.0
	dogFrameTicks  = 4   // ticks per dog run frame
	hintMargin     = 6.0 // px from the screen edge to the skip hint
	hintLift       = 14.0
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
			impactWidth, colGold, false)
	}
}

// drawCinematic paints the dog run: darken, caption, dog carrying the victim
// [spec 6.2].
func (r *Renderer) drawCinematic(dst *ebiten.Image, v View) {
	s := v.State
	hit := s.LastHit
	pose := view.CinematicPose(view.CinematicProgress(s.PhaseTicks), victimPos(v))
	overlay(dst, dimOpacity*pose.Dim)
	r.drawVictim(dst, hit.Victim, pose)
	r.drawDog(dst, s, pose, hit.Dog)
	caption := fmt.Sprintf(ui.CaptionFormat, r.Chars[hit.Victim].NameZH)
	drawShadowed(dst, r.Art.Font, caption, sim.ScreenW/2, captionY, style(colText).scaled(captionScale).faded(pose.Dim))
	if v.Fx.Skippable {
		r.drawSkipHint(dst, pose.Dim)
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

func (r *Renderer) drawSkipHint(dst *ebiten.Image, a float64) {
	w := textWidth(r.Art.Font, ui.SkipHint)
	x := sim.ScreenW - w - hintMargin
	y := sim.Court.Roster.Y - hintLift
	drawText(dst, r.Art.Font, ui.SkipHint, x, y, style(colDim).faded(a))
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
