package party

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Screen layout.
const (
	titleY  = 48
	menuX   = 264
	menuW   = 240
	menuY   = 176
	panelX  = 24
	panelY  = 96
	fieldW  = 480
	maxName = 12 // characters
)

func drawTitle(dst *ebiten.Image, s string) {
	ui.Text(dst, s, ui.ScreenW/2, titleY, ui.Style{Face: ui.Title(), Color: ui.ColGold, Align: ui.AlignCenter, Shadow: true})
}

// ---- home ------------------------------------------------------------------

type homeScreen struct{ list ui.List }

func newHomeScreen() *homeScreen {
	return &homeScreen{list: ui.List{Items: []ui.Item{{Label: HomeCreate}, {Label: HomeNearby}, {Label: HomeInvite}, {Label: HomeSettings}}}}
}

func (h *homeScreen) update(a *App, in ui.Input) {
	i, ok := h.list.Update(in)
	if !ok {
		return
	}
	switch h.list.Items[i].Label {
	case HomeCreate:
		a.createRoom()
	case HomeNearby:
		a.startBrowsing()
		a.screen = &nearbyScreen{back: h}
	case HomeInvite:
		a.screen = &inviteScreen{back: h}
	case HomeSettings:
		a.screen = newSettingsScreen(a, h)
	}
}

func (h *homeScreen) draw(a *App, dst *ebiten.Image) {
	drawTitle(dst, AppTitle)
	ui.Text(dst, a.settings.Name, ui.ScreenW/2, titleY+40, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	h.list.Draw(dst, menuX, menuY, menuW)
	ui.DrawHints(dst, ui.Hint{Key: ui.KeyUpDown, Does: DoChoose}, ui.Hint{Key: ui.KeyConfirm, Does: DoConfirm})
}

// ---- nickname ----------------------------------------------------------------

// nameScreen asks the player's nickname: on the first run, or from settings.
type nameScreen struct {
	field ui.Field
	first bool   // the first run: no way back without a name
	back  screen // where to go after
}

func newNameScreen(first bool) *nameScreen {
	return &nameScreen{field: ui.Field{Max: maxName}, first: first}
}

func (n *nameScreen) update(a *App, in ui.Input) {
	if in.Esc && !n.first {
		a.screen = n.back
		return
	}
	pasted := ""
	if in.Paste {
		pasted, _ = a.clip.Paste()
	}
	n.field.Update(in, pasted)
	if in.Is(ui.Confirm) && len(in.Chars) == 0 && n.field.Text != "" {
		a.settings.Name = n.field.Text
		a.save()
		if n.back != nil {
			a.screen = n.back
		} else {
			a.goHome()
		}
	}
}

func (n *nameScreen) draw(_ *App, dst *ebiten.Image) {
	drawTitle(dst, NameTitle)
	n.field.Draw(dst, (ui.ScreenW-fieldW)/2, menuY, fieldW)
	hints := []ui.Hint{{Key: "Enter", Does: DoConfirm}}
	if !n.first {
		hints = append(hints, ui.Hint{Key: ui.KeyEsc, Does: DoBack})
	}
	ui.DrawHints(dst, hints...)
}

// ---- rooms nearby ------------------------------------------------------------

type nearbyScreen struct {
	list  ui.List
	rooms []session.Listing
	back  screen
}

func (s *nearbyScreen) update(a *App, in ui.Input) {
	if in.Esc {
		a.stopBrowsing()
		a.screen = s.back
		return
	}
	if a.browse != nil {
		s.rooms = a.browse.list()
	}
	s.list.Items = s.list.Items[:0]
	for _, l := range s.rooms {
		s.list.Items = append(s.list.Items, listingItem(l, a.cfg.App))
	}
	if i, ok := s.list.Update(in); ok {
		a.joinRoom(s.rooms[i].Invite)
	}
}

func listingItem(l session.Listing, app string) ui.Item {
	it := ui.Item{Label: fmt.Sprintf(NearbyRowFmt, l.HostName), Value: fmt.Sprintf(NearbyCountFmt, l.Members, l.Cap)}
	if g, ok := findGame(l.Game); ok {
		it.Value = g.Name + "　" + it.Value
	}
	switch {
	case l.App != app:
		it.Value, it.Disabled = NearbyVersion, true
	case l.Members >= l.Cap:
		it.Value, it.Disabled = NearbyFull, true
	case l.Playing:
		it.Value = NearbyPlaying + "　" + it.Value
	}
	return it
}

func (s *nearbyScreen) draw(_ *App, dst *ebiten.Image) {
	drawTitle(dst, NearbyTitle)
	if len(s.list.Items) == 0 {
		ui.Text(dst, NearbyNone, ui.ScreenW/2, menuY, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	}
	s.list.Draw(dst, 144, panelY+16, 480)
	ui.DrawHints(dst, ui.Hint{Key: ui.KeyUpDown, Does: DoChoose}, ui.Hint{Key: ui.KeyConfirm, Does: DoConfirm}, ui.Hint{Key: ui.KeyEsc, Does: DoBack})
}

// ---- an invite -------------------------------------------------------------

type inviteScreen struct {
	field ui.Field
	back  screen
}

func (s *inviteScreen) update(a *App, in ui.Input) {
	if in.Esc {
		a.screen = s.back
		return
	}
	pasted := ""
	if in.Paste {
		pasted, _ = a.clip.Paste()
	}
	s.field.Update(in, pasted)
	if in.Is(ui.Confirm) && len(in.Chars) == 0 && s.field.Text != "" {
		inv, err := node.ParseInvite(s.field.Text)
		if err != nil {
			a.say("邀請碼不完整，請整段貼上")
			return
		}
		a.joinRoom(inv)
	}
}

func (s *inviteScreen) draw(_ *App, dst *ebiten.Image) {
	drawTitle(dst, InviteTitle)
	s.field.Draw(dst, (ui.ScreenW-fieldW)/2, menuY, fieldW)
	ui.DrawHints(dst, ui.Hint{Key: "⌘V", Does: DoPaste}, ui.Hint{Key: "Enter", Does: DoConfirm}, ui.Hint{Key: ui.KeyEsc, Does: DoBack})
}

// ---- joining -----------------------------------------------------------------

type joiningScreen struct{ back screen }

func (*joiningScreen) update(*App, ui.Input) {}

func (*joiningScreen) draw(_ *App, dst *ebiten.Image) {
	ui.Text(dst, Joining, ui.ScreenW/2, ui.ScreenH/2, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
}

// ---- settings ----------------------------------------------------------------

type settingsScreen struct {
	list ui.List
	back screen
}

func newSettingsScreen(a *App, back screen) *settingsScreen {
	s := &settingsScreen{back: back}
	s.refresh(a)
	return s
}

func (s *settingsScreen) refresh(a *App) {
	s.list.Items = []ui.Item{
		{Label: SettingsName, Value: a.settings.Name},
		{Label: SettingsMusic, Value: volume(a.settings.Music)},
		{Label: SettingsSFX, Value: volume(a.settings.SFX)},
	}
}

func volume(v int) string { return fmt.Sprintf("%d/%d", v, VolumeSteps) }

func (s *settingsScreen) update(a *App, in ui.Input) {
	if in.Esc {
		a.screen = s.back
		return
	}
	step := 0
	switch {
	case in.Is(ui.Left):
		step = -1
	case in.Is(ui.Right):
		step = 1
	}
	if i, ok := s.list.Update(in); ok && s.list.Items[i].Label == SettingsName {
		n := newNameScreen(false)
		n.field.Text, n.back = a.settings.Name, s
		a.screen = n
		return
	}
	if step != 0 {
		switch s.list.Items[s.list.Cursor].Label {
		case SettingsMusic:
			a.settings.Music = min(max(a.settings.Music+step, 0), VolumeSteps)
		case SettingsSFX:
			a.settings.SFX = min(max(a.settings.SFX+step, 0), VolumeSteps)
		}
		a.applyVolumes()
		a.save()
	}
	s.refresh(a)
}

func (s *settingsScreen) draw(_ *App, dst *ebiten.Image) {
	drawTitle(dst, SettingsTitle)
	ui.Panel(dst, image.Rect(menuX-24, menuY-16, menuX+menuW+24, menuY+len(s.list.Items)*ui.RowH+8))
	s.list.Draw(dst, menuX, menuY, menuW)
	ui.DrawHints(dst, ui.Hint{Key: ui.KeyUpDown, Does: DoChoose}, ui.Hint{Key: ui.KeyLeftRight, Does: DoAdjust}, ui.Hint{Key: ui.KeyEsc, Does: DoBack})
}
