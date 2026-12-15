package hud

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The big map, shown while X is held beside the kit card (map.md section
// 10): the minimap three times over, 384 x 216, with the lanes' names,
// every building by state, every camp by state (up, fought, cleared:
// map.md gives no time until a camp comes back, since its wait stretches
// while a 社畜 stands in its area, so none is shown), the minions, every
// 社畜 (allies square, enemies diamonds, as on the head bars), you with
// 「你在這裡」, your view, and a legend of the 社畜 marks and the camp
// states. (The lanes are named on the map itself: the map draws every
// street in one grey, so a legend of lamp colours named nothing on it.)

// The big map's place (1x px): beside the kit card, inside the world view.
var (
	bigPanelR  = image.Rect(378, 40, 766, 304)
	bigMapR    = image.Rect(380, 62, 764, 278) // 384 x 216
	kitSideR   = image.Rect(4, 40, 374, 312)   // the kit card beside it
	bigLegendY = 282
)

// bigScale is map px to big-map px.
const bigScale = 384.0 / world.WorldW

// bigLabel is a name on the big map at a map point.
type bigLabel struct {
	s    string
	x, y float64 // map px, the label's centre
}

// bigLabels name the lanes and 宵夜街 where each runs clear of the others.
var bigLabels = []bigLabel{
	{StrLaneTop, 1500, 176}, {StrLaneMid, 1456, 720}, {StrLaneBot, 1060, 1264}, {StrMarket, 770, 330},
}

// bigPt is map point (x, y) on the big map.
func bigPt(x, y float64) (float64, float64) {
	return float64(bigMapR.Min.X) + x*bigScale, float64(bigMapR.Min.Y) + y*bigScale
}

// bigMap draws the big map.
func (h *HUD) bigMap(l *ebiten.Image, f *view.Frame) {
	ui.Panel(l, bigPanelR)
	h.text(l, StrMapTitle, float64(bigPanelR.Min.X+8), float64(bigPanelR.Min.Y+3), 120, ui.Style{Color: colGold})
	ui.Fill(l, bigMapR.Inset(-1), colEdge)
	if h.mini == nil && h.miniSrc != nil {
		h.mini = ebiten.NewImageFromImage(h.miniSrc)
	}
	if h.mini != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
		b := h.mini.Bounds()
		op.GeoM.Scale(float64(bigMapR.Dx())/float64(b.Dx()), float64(bigMapR.Dy())/float64(b.Dy()))
		op.GeoM.Translate(float64(bigMapR.Min.X), float64(bigMapR.Min.Y))
		l.DrawImage(h.mini, op)
	} else {
		ui.Fill(l, bigMapR, ui.ColPanel)
	}
	sub := l.SubImage(bigMapR).(*ebiten.Image)
	blink := math.Mod(f.R/tps*blinkHz, 1) < 0.5
	h.bigBuildings(sub, f, blink)
	bigCamps(sub, f, blink)
	bigView(sub, f.Mini.Frust)
	you := bigUnits(sub, f, blink)
	h.bigNames(l, f, you)
	h.bigLegend(l, f.HUD.Team)
}

// bigBuildings draws each building as on the minimap, twice the size.
func (h *HUD) bigBuildings(sub *ebiten.Image, f *view.Frame, blink bool) {
	w := h.theWorld()
	for i := range f.Bldg {
		b, wb := f.Bldg[i], &w.Buildings[i]
		cx, cy := boxMid(wb.Box)
		px, py := bigPt(cx, cy)
		n := 6.0
		if wb.Tier == world.TierHQ {
			n = 10
		}
		r := image.Rect(int(px-n/2), int(py-n/2), int(px-n/2+n), int(py-n/2+n))
		c := colTeam[teamOf(wb.Team)]
		ui.Fill(sub, r.Inset(-1), colFrame)
		switch {
		case b.Fallen():
			ui.Fill(sub, r, colFallen)
			crossOut(sub, r, colFrame)
		case b.Locked:
			ui.Fill(sub, r, c)
			ui.Fill(sub, r.Inset(2), colFrame)
		default:
			ui.Fill(sub, r, c)
		}
		if b.Hit && wb.Team == f.HUD.Team && !b.Fallen() {
			rr := float32(n/2 + 3)
			if blink {
				rr += 2
			}
			vector.StrokeCircle(sub, float32(px), float32(py), rr, 1, colNeutral, true)
		}
	}
}

// boxMid is a box's middle in map px.
func boxMid(b world.Box) (float64, float64) {
	return float64(b.X0+b.X1) / 2 / world.Sub, float64(b.Y0+b.Y1) / 2 / world.Sub
}

// bigCamps draws each camp: a green dot while up, a pulsing ring while it
// is fought, a grey hollow ring once cleared.
func bigCamps(sub *ebiten.Image, f *view.Frame, blink bool) {
	for _, c := range f.Mini.Camps {
		x, y := bigPt(c.X, c.Y)
		switch c.State {
		case view.CampGone:
			vector.StrokeCircle(sub, float32(x), float32(y), 3, 1, colFallenLight, true)
		case view.CampIdle:
			campDot(sub, x, y)
		case view.CampAwake:
			campDot(sub, x, y)
			r := float32(6)
			if blink {
				r = 7.5
			}
			vector.StrokeCircle(sub, float32(x), float32(y), r, 1.5, colCamp, true)
		}
	}
}

// colFallenLight is a cleared camp's ring: grey, so it reads as empty.
var colFallenLight = color.RGBA{0x9a, 0xa0, 0xaa, 0xff}

// campDot is an up camp's green dot, outlined.
func campDot(dst *ebiten.Image, x, y float64) {
	vector.FillCircle(dst, float32(x), float32(y), 3.5, colFrame, true)
	vector.FillCircle(dst, float32(x), float32(y), 2.5, colCamp, true)
}

// bigView is your view's ground trapezoid.
func bigView(sub *ebiten.Image, q [4][2]float64) {
	for i := range q {
		ax, ay := bigPt(q[i][0], q[i][1])
		bx, by := bigPt(q[(i+1)%4][0], q[(i+1)%4][1])
		vector.StrokeLine(sub, float32(ax), float32(ay), float32(bx), float32(by), 1, color.RGBA{0xff, 0xff, 0xff, 0xc0}, false)
	}
}

// bigUnits draws the minions and every 社畜, you last, and returns where
// you are on the screen (NaN when you are not on the map).
func bigUnits(sub *ebiten.Image, f *view.Frame, blink bool) [2]float64 {
	you := [2]float64{math.NaN(), math.NaN()}
	for _, d := range f.Mini.Dots {
		x, y := bigPt(d.X, d.Y)
		x, y = math.Floor(x), math.Floor(y)
		c := colTeam[min(int(d.Team), 2)]
		switch k := world.BodyKind(d.Kind); {
		case d.Mine:
			you = [2]float64{x, y}
		case k == world.KindDispatch || k == world.KindTemp:
			rect(sub, x, y, 2, 2, c)
		case k == world.KindHero || k == world.KindDecoy:
			if d.Team == uint8(f.HUD.Team) {
				rect(sub, x-3, y-3, 7, 7, colFrame)
				rect(sub, x-2, y-2, 5, 5, c)
			} else {
				diamond(sub, x+0.5, y+0.5, 4.5, colFrame)
				diamond(sub, x+0.5, y+0.5, 3.2, c)
			}
		}
	}
	if !math.IsNaN(you[0]) {
		edge := color.Color(ui.ColText)
		if blink {
			edge = colFrame
		}
		rect(sub, you[0]-4, you[1]-4, 9, 9, edge)
		rect(sub, you[0]-3, you[1]-3, 7, 7, colGold)
	}
	return you
}

// bigNames writes the lanes' names and 「你在這裡」 by your dot, where it
// does not cover a lane's name (above, else below, right or left).
func (h *HUD) bigNames(l *ebiten.Image, f *view.Frame, you [2]float64) {
	face := ui.Font()
	lh := ui.LineHeight(face)
	boxes := h.bigBoxes[:0]
	for _, b := range bigLabels {
		x, y := bigPt(b.x, b.y)
		boxes = append(boxes, h.bigTag(l, b.s, x, y, ui.ColText))
	}
	for _, c := range f.Mini.Camps { // each camp's short name beside its dot, where it is clear
		if int(c.Kind) >= len(StrCampShort) {
			continue
		}
		s := StrCampShort[c.Kind]
		w := ui.Width(face, s)
		x, y := bigPt(c.X, c.Y)
		for _, off := range [][2]float64{{w/2 + 7, 0}, {-w/2 - 7, 0}, {0, -lh/2 - 5}, {0, lh/2 + 5}} {
			r := tagRect(x+off[0], y+off[1], w, lh)
			if r.In(bigMapR) && !overlapsAny(r, boxes) {
				boxes = append(boxes, h.bigTag(l, s, x+off[0], y+off[1], ui.ColDim))
				break
			}
		}
	}
	h.bigBoxes = boxes
	if math.IsNaN(you[0]) {
		return
	}
	w := ui.Width(face, StrYouHere)
	for _, off := range [][2]float64{{0, -8 - lh/2}, {0, 8 + lh/2}, {w/2 + 9, 0}, {-w/2 - 9, 0}} {
		x, y := you[0]+off[0], you[1]+off[1]
		if r := tagRect(x, y, w, lh); !r.In(bigMapR) || overlapsAny(r, boxes) {
			continue
		}
		h.bigTag(l, StrYouHere, x, y, colYouHere)
		return
	}
}

// bigTag writes s centred on (x, y) in c on a dark tab, so a label reads
// over lanes, plazas and minion dots alike, and returns its box.
func (h *HUD) bigTag(l *ebiten.Image, s string, x, y float64, c color.Color) image.Rectangle {
	face := ui.Font()
	w, lh := ui.Width(face, s), ui.LineHeight(face)
	r := tagRect(x, y, w, lh)
	ui.Fill(l, r, colTag)
	h.text(l, s, x, y-lh/2, w, ui.Style{Color: c, Align: ui.AlignCenter})
	return r
}

// tagRect is the tab of a w by lh label centred on (x, y).
func tagRect(x, y, w, lh float64) image.Rectangle {
	return image.Rect(int(x-w/2)-2, int(y-lh/2), int(x+w/2)+2, int(y+lh/2))
}

// The tabs' colours: a see-through dark, and 「你在這裡」 in white.
var (
	colTag     = color.RGBA{0x10, 0x12, 0x18, 0xc8}
	colYouHere = color.RGBA{0xff, 0xff, 0xff, 0xff}
)

func overlapsAny(r image.Rectangle, boxes []image.Rectangle) bool {
	for _, b := range boxes {
		if r.Overlaps(b) {
			return true
		}
	}
	return false
}

// bigLegend is the row under the map: an ally's square and an enemy's
// diamond in their team colours, then the camp states.
func (h *HUD) bigLegend(l *ebiten.Image, team world.Team) {
	face := ui.Font()
	y := float64(bigLegendY)
	x := float64(bigMapR.Min.X + 2)
	put := func(s string, c color.Color) {
		w := ui.Width(face, s)
		h.text(l, s, x, y, w, ui.Style{Color: c})
		x += w + 6
	}
	rect(l, x, y+4, 7, 7, colFrame)
	rect(l, x+1, y+5, 5, 5, colTeam[teamOf(team)])
	x += 10
	put(StrLegendAlly, ui.ColText)
	diamond(l, x+4.5, y+8, 4.5, colFrame)
	diamond(l, x+4.5, y+8, 3.2, colTeam[teamOf(enemyOf(team))])
	x += 11
	put(StrLegendEnemy, ui.ColText)
	x += 8
	campDot(l, x+3, y+8)
	x += 9
	put(StrCampUp, ui.ColText)
	campDot(l, x+5, y+8)
	vector.StrokeCircle(l, float32(x+5), float32(y+8), 6, 1.5, colCamp, true)
	x += 14
	put(StrCampFight, ui.ColText)
	vector.StrokeCircle(l, float32(x+3), float32(y+8), 3, 1, colFallenLight, true)
	x += 9
	put(StrCampGone, ui.ColText)
}

// enemyOf is the other team (blue before the teams are known).
func enemyOf(t world.Team) world.Team {
	if t == world.TeamBlue {
		return world.TeamRed
	}
	return world.TeamBlue
}
