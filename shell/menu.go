package shell

import (
	"image/color"

	"github.com/hajimehoshi/bitmapfont/v3"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// keys are the presses the match menu and the end screen read.
type keys struct {
	Esc, Up, Down, Confirm bool
}

func keysOf(in ui.Input) keys {
	return keys{Esc: in.Esc, Up: in.Is(ui.Up), Down: in.Is(ui.Down), Confirm: in.Is(ui.Confirm)}
}

// Menu labels.
const (
	LabelContinue  = "繼續"
	LabelPauseAll  = "暫停全場" // a real-time host's, when others play too
	LabelResumeAll = "取消暫停"
	LabelLeave     = "離開對局"
)

// What a stopped real-time match shows (see HoldState).
const (
	HoldByHost = "房主暫停中"
	HoldMine   = "暫停中"
)

// Warnings asked to confirm before the host leaves, when other players are
// affected; a host playing alone leaves at once.
const (
	WarnHostEndsMatch = "你是房主：離開的話這局會結束。再按一次確認，ESC 取消。"
	WarnHostHandsOver = "你是房主：離開後由下一位玩家接手。再按一次確認，ESC 取消。"
)

// MenuState is what a menu renderer shows.
type MenuState struct {
	Items    []string
	Selected int
	Confirm  string // non-empty: asking to confirm leaving
}

// HoldState is what a stopped real-time match shows over the game.
type HoldState struct {
	Paused    bool
	Countdown int  // seconds left before play goes on; 0 while paused
	Mine      bool // this player paused it (the host)
}

// DrawMenu draws the open match menu, and DrawHold a stopped match. The
// app sets its own, in its own look [spec P6]; these are plain.
var (
	DrawMenu = drawMenuPlain
	DrawHold = drawHoldPlain
)

// menuGlyphs is the plain menus' font: a bitmap font with Chinese glyphs
// (Ebitengine's debug font has ASCII only).
var (
	menuGlyphs = bitmapfont.Face
	menuFace   = text.NewGoXFace(menuGlyphs)
)

const menuScale = 2

func drawMenuPlain(dst *ebiten.Image, s MenuState) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	dim(dst)
	line := lineHeight() * 3 / 2
	y := float64(h)/2 - line*float64(len(s.Items))/2
	for i, item := range s.Items {
		c := color.RGBA{0xb0, 0xb0, 0xb0, 0xff}
		if i == s.Selected {
			item, c = "> "+item+" <", color.RGBA{0xff, 0xff, 0xff, 0xff}
		}
		drawCentred(dst, item, float64(w)/2, y+line*float64(i), menuScale, c)
	}
	if s.Confirm != "" {
		drawCentred(dst, s.Confirm, float64(w)/2, float64(h)-lineHeight()*2, 1, color.RGBA{0xff, 0xd0, 0x60, 0xff})
	}
}

func drawHoldPlain(dst *ebiten.Image, s HoldState) {
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	dim(dst)
	label := HoldByHost
	switch {
	case s.Countdown > 0:
		drawCentred(dst, string(rune('0'+min(s.Countdown, 9))), w/2, h/2-lineHeight()*2, menuScale*2, color.White)
		return
	case s.Mine:
		label = HoldMine
	}
	drawCentred(dst, label, w/2, h/2-lineHeight(), menuScale, color.White)
}

func dim(dst *ebiten.Image) {
	b := dst.Bounds()
	vector.DrawFilledRect(dst, 0, 0, float32(b.Dx()), float32(b.Dy()), color.RGBA{0, 0, 0, 160}, false)
}

func lineHeight() float64 { return menuFace.Metrics().HAscent + menuFace.Metrics().HDescent }

// drawCentred draws s centred on x, its top at y, scale times the font size.
func drawCentred(dst *ebiten.Image, s string, x, y, scale float64, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x-text.Advance(s, menuFace)*scale/2, y)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, menuFace, op)
}

type menuEntry struct {
	label string
	do    func() // nil: Continue or Leave
	leave bool
}

// menu is the match menu: closed, open, or asking to confirm leaving.
type menu struct {
	open       bool
	entries    []menuEntry
	sel        int
	confirming bool
	// extra are the framework's own items, after the game's (see Scene).
	extra []menuEntry
}

// update handles one frame's keys. warn is asked before leaving ("" leaves
// at once). It returns true when the player chose to leave.
func (m *menu) update(in ui.Input, host bool, view any, warn string) (leave bool) {
	k := keysOf(in)
	if !m.open {
		if k.Esc {
			m.openWith(host, view)
		}
		return false
	}
	switch {
	case k.Esc && m.confirming:
		m.confirming = false
	case k.Esc:
		m.open = false
	case m.confirming:
		if k.Confirm {
			m.open, m.confirming = false, false
			return true
		}
	case k.Up:
		m.sel = (m.sel + len(m.entries) - 1) % len(m.entries)
	case k.Down:
		m.sel = (m.sel + 1) % len(m.entries)
	case k.Confirm:
		e := m.entries[m.sel]
		switch {
		case e.leave && warn != "":
			m.confirming = true
		case e.leave:
			m.open = false
			return true
		default:
			m.open = false
			if e.do != nil {
				e.do()
			}
		}
	}
	return false
}

func (m *menu) openWith(host bool, view any) {
	m.entries = []menuEntry{{label: LabelContinue}}
	if v, ok := view.(Menu); ok {
		for _, it := range v.MenuItems() {
			if it.HostOnly && !host {
				continue
			}
			m.entries = append(m.entries, menuEntry{label: it.Label, do: it.Do})
		}
	}
	m.entries = append(m.entries, m.extra...)
	m.entries = append(m.entries, menuEntry{label: LabelLeave, leave: true})
	m.open, m.sel, m.confirming = true, 0, false
}

func (m *menu) state(warn string) MenuState {
	s := MenuState{Selected: m.sel}
	for _, e := range m.entries {
		s.Items = append(s.Items, e.label)
	}
	if m.confirming {
		s.Confirm = warn
	}
	return s
}
