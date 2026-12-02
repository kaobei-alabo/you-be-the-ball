package shell

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Keys are the presses a Scene reads for its menu and its end screen; the
// app fills them from inpututil each frame, so a Scene is testable without
// a window.
type Keys struct {
	Esc, Up, Down, Confirm bool
}

// Menu labels.
const (
	LabelContinue = "繼續"
	LabelLeave    = "離開對局"
)

// Warnings asked to confirm before the host leaves: the others are affected.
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

// DrawMenu draws the open match menu. The app sets its own, in its own
// look [spec P6]; this one is plain.
var DrawMenu = drawMenuPlain

func drawMenuPlain(dst *ebiten.Image, s MenuState) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	vector.DrawFilledRect(dst, 0, 0, float32(w), float32(h), color.RGBA{0, 0, 0, 160}, false)
	y := h/2 - 12*len(s.Items)
	for i, item := range s.Items {
		mark := "  "
		if i == s.Selected {
			mark = "> "
		}
		ebitenutil.DebugPrintAt(dst, mark+item, w/2-60, y+24*i)
	}
	if s.Confirm != "" {
		ebitenutil.DebugPrintAt(dst, s.Confirm, 16, h-32)
	}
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
}

// update handles one frame's keys. warn is asked before leaving ("" leaves
// at once). It returns true when the player chose to leave.
func (m *menu) update(k Keys, host bool, view any, warn string) (leave bool) {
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
