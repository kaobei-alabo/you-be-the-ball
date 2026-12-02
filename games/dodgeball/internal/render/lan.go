package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// LAN list layout: room rows put the title on the left and the head count
// on the right of a centred band.
const (
	lanBandW    = 440.0
	lanRoomX    = (sim.ScreenW - lanBandW) / 2
	lanCountR   = lanRoomX + lanBandW
	ipCaretW    = 2.0 * u
	ipBoxPad    = 8.0
	ipBoxFrame  = 2.0
	pausedPadX  = 24.0
	pausedPadY  = 16.0
	lanNoteRows = 1 // the 「還沒有找到房間」 line shown when the list is empty
)

// drawLANScene paints the LAN screens [spec 19.2]; false for other scenes.
func (r *Renderer) drawLANScene(dst *ebiten.Image, v View) bool {
	switch v.Flow.Scene {
	case scene.SceneLAN:
		r.drawMenuBackdrop(dst)
		r.drawLANList(dst, v)
	case scene.SceneIPEntry:
		r.drawMenuBackdrop(dst)
		r.drawIPEntry(dst, v.Flow.Text)
	case scene.SceneConnecting:
		r.drawMenuBackdrop(dst)
		r.drawMessage(dst, ui.Connecting, "")
	case scene.SceneNotice:
		r.drawMenuBackdrop(dst)
		r.drawMessage(dst, v.Flow.Notice, ui.NoticeBack)
	case scene.SceneGuestMenu:
		v.Paused = true
		r.drawWorld(dst, v)
		overlay(dst, menuBackdrop)
		r.drawMenuPanel(dst, ui.GuestMenuHead, []string{ui.MenuResume, ui.LeaveRoom}, v.Flow.Cursor)
	default:
		return false
	}
	return true
}

func (r *Renderer) drawMenuBackdrop(dst *ebiten.Image) {
	dst.DrawImage(r.Art.Court, nil)
	overlay(dst, settingsBackdrop)
}

// lanLine is one drawn row of the LAN list.
type lanLine struct {
	item int // flow cursor of the row; -1 for the empty-list note
	room int // index into View.Rooms; -1 for a fixed entry
}

// lanLines lists the rows: 建立房間, the rooms (or a note when there are
// none), 輸入 IP, 返回.
func lanLines(rooms int) []lanLine {
	lines := []lanLine{{item: 0, room: -1}}
	for i := range rooms {
		lines = append(lines, lanLine{item: i + 1, room: i})
	}
	if rooms == 0 {
		lines = append(lines, lanLine{item: -1, room: -1})
	}
	return append(lines,
		lanLine{item: scene.LANItemIP(rooms), room: -1},
		lanLine{item: scene.LANItemBack(rooms), room: -1})
}

func (r *Renderer) drawLANList(dst *ebiten.Image, v View) {
	f := v.Flow
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, r.Art.Font, ui.LANTitle, cx, view.LANTitleY, style(colGold).scaled(textHeading))
	lines := lanLines(f.Rooms)
	sel := f.Cursor
	if f.Rooms == 0 && sel > 0 {
		sel += lanNoteRows // the note sits between 建立房間 and 輸入 IP
	}
	first, n := view.LANWindow(len(lines), sel)
	for i := range n {
		r.drawLANLine(dst, v, lines[first+i], view.LANRowY(i))
	}
	drawShadowed(dst, r.Art.Font, ui.LANHint, cx, view.LANHintY, style(colDim))
}

func (r *Renderer) drawLANLine(dst *ebiten.Image, v View, l lanLine, y float64) {
	cx := float64(sim.ScreenW) / 2
	selected := l.item == v.Flow.Cursor
	switch {
	case l.item < 0:
		drawShadowed(dst, r.Art.Font, ui.LANNoRooms, cx, y+view.FontPx/2, style(colDim))
	case l.room >= 0:
		r.drawRoomRow(dst, roomAt(v.Rooms, l.room), y, selected)
	default:
		label := fixedLANLabel(l.item, v.Flow.Rooms)
		col := colDim
		if selected {
			col, label = colGold, cursorMark+label
		}
		drawShadowed(dst, r.Art.Font, label, cx, y, style(col).scaled(menuScale))
	}
}

// fixedLANLabel names the entries around the room rows.
func fixedLANLabel(item, rooms int) string {
	switch item {
	case 0:
		return ui.LANHost
	case scene.LANItemIP(rooms):
		return ui.LANEnterIP
	}
	return ui.LANBack
}

// roomAt is row i, or an empty row when the owner sent fewer than Flow.Rooms.
func roomAt(rows []RoomRow, i int) RoomRow {
	if i < len(rows) {
		return rows[i]
	}
	return RoomRow{}
}

// drawRoomRow paints 「〈名字〉的房間 … 3/8 人」; a room that cannot be
// joined is grey, the selected one carries the gold cursor mark.
func (r *Renderer) drawRoomRow(dst *ebiten.Image, row RoomRow, y float64, selected bool) {
	face := r.Art.Font
	var col color.Color = colDim
	switch {
	case !row.Joinable:
		col = colDisabled
	case selected:
		col = colGold
	}
	mark := textWidth(face, cursorMark) * menuScale
	if selected {
		drawText(dst, face, cursorMark, lanRoomX-mark, y, style(colGold).scaled(menuScale))
	}
	drawText(dst, face, row.Title, lanRoomX, y, style(col).scaled(menuScale))
	cw := textWidth(face, row.Count) * menuScale
	drawText(dst, face, row.Count, lanCountR-cw, y, style(col).scaled(menuScale))
}

// drawIPEntry paints the address box with a caret after the typed text.
func (r *Renderer) drawIPEntry(dst *ebiten.Image, typed string) {
	face := r.Art.Font
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, face, ui.IPEntryTitle, cx, view.LANTitleY, style(colGold).scaled(textHeading))
	box := sim.Rect{X: math.Round(cx - view.IPBoxW/2), Y: view.IPBoxY, W: view.IPBoxW, H: view.IPBoxH}
	fillRect(dst, box.X, box.Y, box.W, box.H, colPanel)
	drawFrame(dst, box, colGold, ipBoxFrame)
	lineH := float64(textLineHeight(face)) * menuScale
	ty := box.Y + math.Round((box.H-lineH)/2)
	drawText(dst, face, typed, box.X+ipBoxPad, ty, style(colText).scaled(menuScale))
	caretX := box.X + ipBoxPad + textWidth(face, typed)*menuScale + u
	fillRect(dst, caretX, ty, ipCaretW, lineH, colGold)
	drawShadowed(dst, face, ui.IPEntryNote, cx, view.LANNoteY, style(colDim))
	drawShadowed(dst, face, ui.IPEntryHint, cx, view.LANHintY, style(colDim))
}

// drawMessage paints a centred 2× message and an optional 1× note below.
func (r *Renderer) drawMessage(dst *ebiten.Image, msg, note string) {
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, r.Art.Font, msg, cx, view.LANMessageY, style(colText).scaled(textHeading))
	if note != "" {
		drawShadowed(dst, r.Art.Font, note, cx, view.LANNoteY, style(colDim))
	}
}

// drawHostPaused paints 「房主暫停中」 in a small panel over the match.
func (r *Renderer) drawHostPaused(dst *ebiten.Image, v View) {
	if !v.HostPaused {
		return
	}
	label := ui.HostPaused
	face := r.Art.Font
	overlay(dst, menuBackdrop)
	w := textWidth(face, label)*textHeading + 2*pausedPadX
	h := float64(textLineHeight(face))*textHeading + 2*pausedPadY
	x, y := math.Round((sim.ScreenW-w)/2), math.Round((sim.ScreenH-h)/2)
	drawPanel(dst, x, y, w, h)
	drawShadowed(dst, face, label, sim.ScreenW/2, y+pausedPadY, style(colText).scaled(textHeading))
}
