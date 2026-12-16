package hud

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// HUD draws the 2D layers. It keeps its 768x432 layer, the minimap base,
// the fonts at each scale and a few scratch slices between frames, so a
// frame allocates nothing once warm.
type HUD struct {
	portraits map[kit.CharID]*ebiten.Image
	layer     *ebiten.Image // the 768x432 screen layer, made on the first scaled draw
	miniSrc   image.Image   // the minimap base from worldgen, until uploaded
	mini      *ebiten.Image
	walls     []edge // closed-cell edges, made on the first DrawWalls
	faces     map[int]*faceSet
	bigFace   text.Face         // the 3-2-1's digits, made on first use
	order     []drawn           // DrawWorld's scratch: units far to near
	nameBoxes []nameBox         // … and the 社畜's name boxes drawn this frame
	campBars  []nameBox         // … and the creatures' bars, which keep off the names and each other
	bigBoxes  []image.Rectangle // the big map's labels this frame, which keep off each other
	icons     []view.Icon
	studio    *ebiten.Image // the studio picture for this frame's stage (SetStudio)
	world     *world.World

	names    []string // players by seat, for the result card (SetSeats)
	me       int
	practice string // how hard the computer seats play (SetPractice), "" none

	log *[]textRec // tests: every piece of text drawn, and where it had to fit
}

// New is a HUD with these portraits (nil until the models are ready: name
// cards are drawn instead). It makes no image.
func New(portraits map[kit.CharID]*ebiten.Image) *HUD {
	return &HUD{portraits: portraits, faces: map[int]*faceSet{}, me: -1}
}

// SetPortraits gives the HUD the baked portraits once the models are
// ready; until then every face is a name card.
func (h *HUD) SetPortraits(p map[kit.CharID]*ebiten.Image) { h.portraits = p }

// SetSeats gives the HUD the players' names by seat and your seat, for the
// result card that DrawResult draws from a bare rules.Result.
func (h *HUD) SetSeats(names []string, me int) { h.names, h.me = names, me }

// SetPractice gives the HUD the line that says how hard the room's
// computer players play (「對手電腦：簡單　隊友電腦：普通」), shown on the
// line-up and the result card so a practice match's screenshot says what
// was beaten; "" (no computer seats) shows nothing.
func (h *HUD) SetPractice(line string) { h.practice = line }

// SetMinimap gives the HUD the minimap's static picture (worldgen's
// MinimapW x MinimapH image of the Walk mask, blocks and buildings). It is
// uploaded on the next DrawScreen.
func (h *HUD) SetMinimap(img image.Image) { h.miniSrc, h.mini = img, nil }

// Projector puts a map point at h units above the ground on the screen.
type Projector interface {
	Project(x, y, h float64) (float64, float64, bool)
}

// faceSet is the fonts at one scale.
type faceSet struct {
	name, small, title text.Face
}

// facesAt is the fonts at scale k, made once: the pixel fonts stay crisp
// only at whole multiples of their size.
func (h *HUD) facesAt(k int) *faceSet {
	if fs := h.faces[k]; fs != nil {
		return fs
	}
	fs := &faceSet{name: ui.Scaled(ui.Font(), k), small: ui.Scaled(ui.FontSmall(), k), title: ui.Scaled(ui.Font(), 2*k)}
	h.faces[k] = fs
	return fs
}

// theWorld is the one world definition, for the buildings' places.
func (h *HUD) theWorld() *world.World {
	if h.world == nil {
		h.world = world.Get()
	}
	return h.world
}

// charName is a 社畜's job name, or 「你」 for one not picked yet.
func charName(c kit.CharID) string {
	if c < kit.NChars {
		return kit.Get(c).Name
	}
	return StrYou
}

// begin is the 1x layer to draw on: dst itself at k = 1.
func (h *HUD) begin(dst *ebiten.Image, k int) *ebiten.Image {
	if k <= 1 {
		return dst
	}
	if h.layer == nil {
		h.layer = ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	}
	h.layer.Clear()
	return h.layer
}

// end puts the layer on dst k x k per pixel, so the 1x HUD stays as crisp
// as the app's own screens at 2x.
func (h *HUD) end(dst, l *ebiten.Image, k int) {
	if l == dst {
		return
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(float64(k), float64(k))
	dst.DrawImage(l, op)
}
