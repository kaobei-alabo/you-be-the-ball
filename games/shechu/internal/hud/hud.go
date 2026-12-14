package hud

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// HUD draws the 2D layers. It keeps its 768x432 layer, the minimap base
// and the closed-cell edges for the walls debug view between frames.
type HUD struct {
	portraits map[kit.CharID]*ebiten.Image
	layer     *ebiten.Image // the 768x432 screen layer, made on the first DrawScreen
	miniSrc   image.Image   // the minimap base from worldgen, until uploaded
	mini      *ebiten.Image
	walls     []edge // closed-cell edges, made on the first DrawWalls
	faces     map[int]*faceSet
}

// New is a HUD with these portraits (nil until the models are ready: name
// cards are drawn instead). It makes no image.
func New(portraits map[kit.CharID]*ebiten.Image) *HUD {
	return &HUD{portraits: portraits, faces: map[int]*faceSet{}}
}

// SetMinimap gives the HUD the minimap's static picture (worldgen's
// MinimapW x MinimapH image of the Walk mask, blocks and buildings). It is
// uploaded on the next DrawScreen.
func (h *HUD) SetMinimap(img image.Image) { h.miniSrc, h.mini = img, nil }

// Projector puts a map point at h units above the ground on the screen.
type Projector interface {
	Project(x, y, h float64) (float64, float64, bool)
}

// The colours of the HUD (architecture 6.7: blue and red always mean the
// teams; the own 社畜 is marked in gold).
var (
	colTeam  = [3]color.RGBA{{0x4a, 0x8c, 0xf0, 0xff}, {0xe8, 0x48, 0x40, 0xff}, {0xb8, 0xbc, 0xc6, 0xff}}
	colGold  = color.RGBA{0xff, 0xd2, 0x5e, 0xff}
	colBar   = color.RGBA{0x12, 0x14, 0x20, 0xe0}
	colEdge  = color.RGBA{0x6a, 0x72, 0x90, 0xff}
	colWall  = color.RGBA{0xff, 0x30, 0x30, 0xff}
	colFoot  = color.RGBA{0xff, 0xe0, 0x30, 0xff}
	colHP    = color.RGBA{0x6c, 0xd8, 0x6a, 0xff}
	colHPLow = color.RGBA{0x2a, 0x28, 0x34, 0xff}
)

// Where things are on the 1x screen (architecture 6.2, 6.7).
const (
	topBarH   = 28
	bottomY   = 364
	miniX     = 638
	miniY     = 360
	nameAbove = 0.45 // units over a model's head for its name
	heroH     = 1.75 // units, a 社畜's height
)

// DrawWorld draws, straight on dst at scale k, what belongs to a unit: each
// 社畜's name in its team colour above its head, and a gold arrow over your
// own (M2 adds bars, numbers and stamps).
func (h *HUD) DrawWorld(dst *ebiten.Image, f *view.Frame, p Projector, k int) {
	fs := h.facesAt(k)
	for i := range f.Units {
		u := &f.Units[i]
		if u.Kind != world.KindHero || u.Alpha <= 0 {
			continue
		}
		sx, sy, ok := p.Project(u.X, u.Y, heroH+nameAbove)
		if !ok {
			continue
		}
		sx, sy = math.Round(sx), math.Round(sy)
		name := charName(u.Char)
		col := colTeam[min(int(u.Team), 2)]
		ui.Text(dst, name, sx, sy-ui.LineHeight(fs.name), ui.Style{Face: fs.name, Color: col, Align: ui.AlignCenter, Shadow: true})
		if u.Mine {
			drawArrow(dst, sx, sy-ui.LineHeight(fs.name)-float64(3*k), float64(k))
		}
	}
}

// drawArrow is the own 社畜's gold arrow, pointing down, tip at (x, y).
func drawArrow(dst *ebiten.Image, x, y, k float64) {
	var p vector.Path
	p.MoveTo(float32(x), float32(y))
	p.LineTo(float32(x-5*k), float32(y-6*k))
	p.LineTo(float32(x+5*k), float32(y-6*k))
	p.Close()
	vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
	for i := range vs {
		vs[i].ColorR, vs[i].ColorG, vs[i].ColorB, vs[i].ColorA = 1, 0.82, 0.37, 1
		vs[i].SrcX, vs[i].SrcY = 1, 1
	}
	dst.DrawTriangles(vs, is, whitePixel(), &ebiten.DrawTrianglesOptions{AntiAlias: true})
}

// charName is a 社畜's job name, or 「你」 for one not picked yet.
func charName(c kit.CharID) string {
	if c < kit.NChars {
		return kit.Get(c).Name
	}
	return StrYou
}

// faceSet is the fonts at one scale.
type faceSet struct{ name text.Face }

// facesAt is the fonts at scale k, made once.
func (h *HUD) facesAt(k int) *faceSet {
	if fs := h.faces[k]; fs != nil {
		return fs
	}
	fs := &faceSet{name: ui.Scaled(ui.Font(), k)}
	h.faces[k] = fs
	return fs
}

var white *ebiten.Image

// whitePixel is a 3x3 white image (its middle pixel is sampled), made once.
func whitePixel() *ebiten.Image {
	if white == nil {
		white = ebiten.NewImage(3, 3)
		white.Fill(color.White)
	}
	return white
}
