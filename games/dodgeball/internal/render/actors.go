package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// Animation and effect constants.
const (
	walkFrameTicks   = 8    // ticks per walk frame
	recoverFlashTick = 4    // ticks per flash phase while stunned
	recoverAlpha     = 0.45 // opacity on the "off" flash phase
	aimLineWidth     = 2.0 * u
	aimDashLen       = 6.0 * u
	aimGapLen        = 4.0 * u
	labelRaise       = 3.0 * u // px between the sprite top and the P1 label
)

// feetY is the screen Y of an actor's feet: sprites are bottom-anchored.
func feetY(a sim.Actor) float64 { return a.Pos.Y + sim.BodyRadius }

// drawActors paints telegraphs, then every actor back to front with the
// humans' head labels (me in gold, others white). skip is an actor drawn
// elsewhere (the cinematic victim); pass -1 for none.
func (r *Renderer) drawActors(dst *ebiten.Image, s sim.State, skip sim.ActorID, tags []Tag, me sim.ActorID) {
	for _, a := range s.Actors {
		if a.Act == sim.ActWindUp {
			drawAimLine(dst, a)
		}
	}
	for _, id := range view.DrawOrder(s.Actors) {
		if id == skip {
			continue
		}
		curled := r.drawActor(dst, s, id)
		if label, ok := tagFor(tags, id); ok {
			col := colText
			if id == me {
				col = colGold
			}
			r.drawHeadLabel(dst, id, s.Actors[id], curled, label, col)
		}
	}
}

// drawActor paints one actor and reports whether it was drawn curled up.
func (r *Renderer) drawActor(dst *ebiten.Image, s sim.State, id sim.ActorID) bool {
	a := s.Actors[id]
	sprites := r.Art.Characters[id]
	sx, sy, curled := 1.0, 1.0, a.Act == sim.ActFlying
	if a.Act == sim.ActWindUp {
		sx, sy, curled = view.Tuck(a.ActTicks)
	}
	if curled {
		drawBall(dst, sprites.Ball, a, s.Tick)
	} else {
		img := pickFrame(sprites, a, s)
		op := &ebiten.DrawImageOptions{}
		b := img.Bounds()
		// Bottom-centre anchor, so a wind-up squash crouches onto the feet.
		op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy()))
		op.GeoM.Scale(sx, sy)
		op.GeoM.Translate(a.Pos.X, feetY(a))
		if a.Act == sim.ActRecover && (a.ActTicks/recoverFlashTick)%2 == 1 {
			op.ColorScale.ScaleAlpha(recoverAlpha)
		}
		dst.DrawImage(img, op)
	}
	return curled
}

// pickFrame chooses idle or a walk frame. Walking only animates while the
// clock runs (countdown and play), so hit-stop freezes everyone.
func pickFrame(c art.Character, a sim.Actor, s sim.State) *ebiten.Image {
	face := view.Facing4For(a.Facing)
	clockRuns := s.Phase == sim.PhaseCountdown || s.Phase == sim.PhasePlaying
	if frames := c.Walk[face]; a.Moving && clockRuns && len(frames) > 0 {
		return frames[view.PingPong(s.Tick/walkFrameTicks, len(frames))]
	}
	return c.Idle[face]
}

// drawBall paints the curled-up body centred on Pos [spec 17.1]. In flight
// it rolls; while curled at the end of the wind-up it holds still.
func drawBall(dst *ebiten.Image, img *ebiten.Image, a sim.Actor, tick int) {
	angle := 0.0
	if a.Act == sim.ActFlying {
		angle = view.BallSpin(tick, a.Vel)
	}
	b := img.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(a.Pos.X, a.Pos.Y)
	dst.DrawImage(img, op)
}

// drawAimLine paints the wind-up telegraph across the inner court [spec 5.2].
func drawAimLine(dst *ebiten.Image, a sim.Actor) {
	dir := a.Facing.Vec()
	end := view.RayExit(sim.Court.Inner, a.Pos, dir)
	total := end.Sub(a.Pos).Len()
	alpha := 0.5 + 0.5*float64((a.ActTicks/recoverFlashTick+1)%2)
	col := colAimLine
	col.A = uint8(alpha * 0xff)
	for d := 0.0; d < total; d += aimDashLen + aimGapLen {
		p0 := a.Pos.Add(dir.Scale(d))
		p1 := a.Pos.Add(dir.Scale(math.Min(d+aimDashLen, total)))
		vector.StrokeLine(dst, float32(p0.X), float32(p0.Y), float32(p1.X), float32(p1.Y), float32(aimLineWidth), col, false)
	}
}

// drawHeadLabel paints a player's label (「P1」…) above its head.
func (r *Renderer) drawHeadLabel(dst *ebiten.Image, id sim.ActorID, a sim.Actor, curled bool, label string, col color.Color) {
	sprites := r.Art.Characters[id]
	h := float64(sprites.Idle[art.FaceDown].Bounds().Dy())
	x, base := a.Pos.X, feetY(a)
	if curled {
		// The ball is drawn centred on Pos and spins; keep the label above it.
		b := sprites.Ball.Bounds()
		h = float64(max(b.Dx(), b.Dy())) / 2
		base = a.Pos.Y
	}
	y := base - h - float64(textLineHeight(r.Art.Font)) - labelRaise
	drawShadowed(dst, r.Art.Font, label, x, y, style(col))
}

func textLineHeight(face text.Face) int {
	m := face.Metrics()
	return int(math.Ceil(m.HAscent + m.HDescent))
}
