package hud

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// minimap is map.md's minimap at 1:20: the static picture (lanes, blocks,
// alleys from worldgen), the buildings by state, the camps, minions and
// 社畜 as dots, your view as the camera's ground trapezoid, and a pulsing
// yellow ring on each of your buildings hit in the last 2 s.
func (h *HUD) minimap(l *ebiten.Image, f *view.Frame) {
	r := image.Rect(miniX, miniY, miniX+miniW, miniY+miniH)
	ui.Fill(l, r.Inset(-1), colEdge)
	if h.mini == nil && h.miniSrc != nil {
		h.mini = ebiten.NewImageFromImage(h.miniSrc)
	}
	if h.mini != nil {
		op := &ebiten.DrawImageOptions{}
		b := h.mini.Bounds()
		op.GeoM.Scale(float64(miniW)/float64(b.Dx()), float64(miniH)/float64(b.Dy()))
		op.GeoM.Translate(miniX, miniY)
		l.DrawImage(h.mini, op)
	} else {
		ui.Fill(l, r, ui.ColPanel)
	}
	sub := l.SubImage(r).(*ebiten.Image)
	blink := math.Mod(f.R/tps*blinkHz, 1) < 0.5
	h.miniBuildings(sub, f, blink)
	q := f.Mini.Frust
	for i := range q {
		a, b := miniPt(q[i]), miniPt(q[(i+1)%4])
		vector.StrokeLine(sub, a[0], a[1], b[0], b[1], 1, color.RGBA{0xff, 0xff, 0xff, 0xc0}, false)
	}
	h.miniCamps(sub, f, blink)
	for _, d := range f.Mini.Dots {
		if !d.Mine && world.BodyKind(d.Kind) < world.KindCopier { // a camp's dot stands for its creatures
			miniDot(sub, d)
		}
	}
	for _, d := range f.Mini.Dots { // yours on top of everything
		if d.Mine {
			p := miniPt([2]float64{d.X, d.Y})
			x, y := math.Floor(float64(p[0]))-2, math.Floor(float64(p[1]))-2
			edge := color.Color(ui.ColText)
			if blink {
				edge = colFrame
			}
			rect(sub, x-1, y-1, 6, 6, edge)
			rect(sub, x, y, 4, 4, colGold)
		}
	}
}

// tps is the host's tick rate, for the render clock's blink.
var tps = float64(rules.Game{}.TPS())

// miniDot is one unit: a 社畜 3x3 outlined in black, a minion a single
// pixel, a creature a green 2x2.
func miniDot(sub *ebiten.Image, d view.MiniDot) {
	p := miniPt([2]float64{d.X, d.Y})
	x, y := math.Floor(float64(p[0])), math.Floor(float64(p[1]))
	c := colTeam[min(int(d.Team), 2)]
	switch world.BodyKind(d.Kind) {
	case world.KindHero:
		rect(sub, x-2, y-2, 5, 5, colFrame)
		rect(sub, x-1, y-1, 3, 3, c)
	case world.KindDispatch, world.KindTemp:
		rect(sub, x, y, 1, 1, c)
	case world.KindDecoy:
		rect(sub, x-1, y-1, 3, 3, c) // a decoy looks like a 社畜 on purpose
	default:
		rect(sub, x, y, 2, 2, colCamp)
	}
}

// miniCamps draws each camp that is up as a green 2x2 dot (map.md), with a
// green ring pulsing round it while it is fought; a camp waiting to come
// back is not drawn.
func (h *HUD) miniCamps(sub *ebiten.Image, f *view.Frame, blink bool) {
	for _, c := range f.Mini.Camps {
		if c.State == view.CampGone {
			continue
		}
		p := miniPt([2]float64{c.X, c.Y})
		x, y := math.Floor(float64(p[0])), math.Floor(float64(p[1]))
		rect(sub, x-1, y-1, 2, 2, colCamp)
		if c.State == view.CampAwake {
			r := float32(3)
			if blink {
				r = 4
			}
			vector.StrokeCircle(sub, float32(x), float32(y), r, 1, colCamp, true)
		}
	}
}

// miniBuildings draws each building as a team-colour square (總公司 5x5)
// outlined in black: filled while it can be damaged, hollow while locked,
// a grey X once fallen; and the ring on your own that were hit.
func (h *HUD) miniBuildings(sub *ebiten.Image, f *view.Frame, blink bool) {
	w := h.theWorld()
	for i := range f.Bldg {
		b, wb := f.Bldg[i], &w.Buildings[i]
		cx, cy := float64(wb.Box.X0+wb.Box.X1)/2/world.Sub, float64(wb.Box.Y0+wb.Box.Y1)/2/world.Sub
		p := miniPt([2]float64{cx, cy})
		n := 3.0
		if wb.Tier == world.TierHQ {
			n = 5
		}
		x, y := math.Floor(float64(p[0])-n/2), math.Floor(float64(p[1])-n/2)
		c := colTeam[teamOf(wb.Team)]
		switch {
		case b.Fallen():
			rect(sub, x-1, y-1, n+2, n+2, colFrame)
			for j := 0.0; j < n; j++ {
				rect(sub, x+j, y+j, 1, 1, colFallen)
				rect(sub, x+n-1-j, y+j, 1, 1, colFallen)
			}
		case b.Locked:
			rect(sub, x-1, y-1, n+2, n+2, colFrame)
			rect(sub, x, y, n, n, c)
			rect(sub, x+1, y+1, n-2, n-2, colFrame)
		default:
			rect(sub, x-1, y-1, n+2, n+2, colFrame)
			rect(sub, x, y, n, n, c)
		}
		if b.Hit && wb.Team == f.HUD.Team && !b.Fallen() {
			rr := float32(n/2 + 2)
			if blink {
				rr += 1.5
			}
			vector.StrokeCircle(sub, p[0], p[1], rr, 1, colNeutral, true)
		}
	}
}

// miniPt is map point p on the 1x screen inside the minimap.
func miniPt(p [2]float64) [2]float32 {
	return [2]float32{float32(miniX + p[0]*miniW/world.WorldW), float32(miniY + p[1]*miniH/world.WorldH)}
}
