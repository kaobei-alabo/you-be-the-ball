package party

import (
	"errors"
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Lobby layout: members on the left, the actions on the right.
const (
	membersX = 32
	membersY = 104
	membersW = 344
	actionsX = 424
	actionsW = 296
	swatch   = 12
)

// lobbyMode is what the lobby's right side is doing.
type lobbyMode int

const (
	modeActions lobbyMode = iota
	modeChar
	modeGame
	modePick
	modeKick
)

// lobbyScreen is the room's lobby [spec P6].
type lobbyScreen struct {
	mode    lobbyMode
	actions ui.List
	pick    ui.List
	picked  []string // modePick: who is ticked
	peers   []string // the peers behind pick's items (modePick, modeKick)
	games   []shell.Game
}

func newLobbyScreen() *lobbyScreen { return &lobbyScreen{} }

func (l *lobbyScreen) update(a *App, in ui.Input) {
	s := a.room.State()
	for _, r := range a.room.Results() {
		if r.Err != nil {
			a.say(refusal(r.Err))
		}
	}
	if in.Esc && l.mode != modeActions {
		l.closePicker(a, s)
		return
	}
	switch l.mode {
	case modeActions:
		l.updateActions(a, in, s)
	case modeChar:
		l.refreshChars(a, s)
		if i, ok := l.pick.Update(in); ok {
			id := a.cfg.Cast[i].ID
			a.room.Do(session.Command{Op: session.OpChar, Char: id})
			a.settings.Char = id
			a.save()
			l.mode = modeActions
		}
	case modeGame:
		if i, ok := l.pick.Update(in); ok {
			a.room.Do(session.Command{Op: session.OpGame, Game: l.games[i].Info.ID, Options: a.settings.Options[l.games[i].Info.ID]})
			l.mode = modeActions
		}
	case modePick:
		l.refreshPick(s)
		if i, ok := l.pick.Update(in); ok {
			p := l.peers[i]
			if j := slices.Index(l.picked, p); j >= 0 {
				l.picked = slices.Delete(l.picked, j, j+1)
			} else {
				l.picked = append(l.picked, p)
			}
		}
	case modeKick:
		l.refreshKick(a, s)
		if i, ok := l.pick.Update(in); ok {
			a.room.Do(session.Command{Op: session.OpKick, Peer: l.peers[i]})
			l.mode = modeActions
		}
	}
}

// closePicker goes back to the actions; leaving the participants sends them.
func (l *lobbyScreen) closePicker(a *App, s session.State) {
	if l.mode == modePick {
		picked := l.orderedPick(s)
		a.room.Do(session.Command{Op: session.OpPick, Peers: picked})
	}
	l.mode = modeActions
}

func (l *lobbyScreen) updateActions(a *App, in ui.Input, s session.State) {
	host := s.Host == a.Me()
	l.actions.Items = l.actionItems(a, s, host)
	if in.Esc {
		if a.leaveArmed {
			a.leaveRoom()
			return
		}
		a.leaveArmed = true
		a.say(LeaveConfirm)
		return
	}
	if in.Is(ui.Confirm) || in.Is(ui.Up) || in.Is(ui.Down) {
		a.leaveArmed = false
	}
	if host && l.cursorIs(LobbyBots) && (in.Is(ui.Left) || in.Is(ui.Right)) {
		n := s.Bots - 1
		if in.Is(ui.Right) {
			n = s.Bots + 1
		}
		if n >= 0 && n <= len(a.cfg.Cast) {
			a.room.Do(session.Command{Op: session.OpBots, Bots: n})
		}
	}
	i, ok := l.actions.Update(in)
	if !ok {
		return
	}
	switch l.actions.Items[i].Label {
	case LobbyChar:
		l.mode = modeChar
		l.refreshChars(a, s)
		if m, ok := s.Member(a.Me()); ok {
			l.pick.Cursor = slices.IndexFunc(a.cfg.Cast, func(c characters.Character) bool { return c.ID == m.Char })
		}
	case LobbyGame:
		l.mode = modeGame
		l.games = shell.Games()
		l.pick = ui.List{}
		for i, g := range l.games {
			l.pick.Items = append(l.pick.Items, ui.Item{Label: g.Info.Name, Value: fmt.Sprintf("%d–%d 人", g.Info.MinPlayers, g.Info.MaxPlayers)})
			if g.Info.ID == s.Game {
				l.pick.Cursor = i
			}
		}
	case LobbyPick:
		l.mode = modePick
		l.picked = players(s, a)
		l.pick = ui.List{}
		l.refreshPick(s)
	case LobbyKick:
		l.mode = modeKick
		l.pick = ui.List{}
		l.refreshKick(a, s)
	case LobbyStart:
		a.room.Do(session.Command{Op: session.OpStart})
	case LobbyEnd:
		a.room.Do(session.Command{Op: session.OpEnd})
	case LobbyInvite:
		inv, err := a.room.Invite()
		if err == nil {
			var text string
			if text, err = inv.Encode(); err == nil {
				err = a.clip.Copy(text)
			}
		}
		if err != nil {
			a.say(CopyFailed)
		} else {
			a.say(Copied)
		}
	case LobbyLeave:
		a.leaveRoom()
	}
}

func (l *lobbyScreen) cursorIs(label string) bool {
	c := l.actions.Cursor
	return c >= 0 && c < len(l.actions.Items) && l.actions.Items[c].Label == label
}

// actionItems are what this player may do: everyone picks a character,
// copies the invite and leaves; the host runs the room.
func (l *lobbyScreen) actionItems(a *App, s session.State, host bool) []ui.Item {
	playing := s.Match != nil
	items := []ui.Item{{Label: LobbyChar, Disabled: plays(s, a.Me())}} // not mid-match [spec Q15]
	if host {
		name := LobbyNoGame
		if g, ok := shell.Lookup(s.Game); ok {
			name = g.Info.Name
		}
		pick := LobbyPickAll
		if len(s.Picked) > 0 {
			pick = fmt.Sprintf("%d 人", len(s.Picked))
		}
		items = append(items,
			ui.Item{Label: LobbyGame, Value: name, Disabled: playing},
			ui.Item{Label: LobbyPick, Value: pick, Disabled: playing || s.Game == ""},
			ui.Item{Label: LobbyBots, Value: fmt.Sprintf("◀ %d ▶", s.Bots), Disabled: playing},
			ui.Item{Label: LobbyKick, Disabled: len(s.Members) < 2},
		)
		if playing {
			items = append(items, ui.Item{Label: LobbyEnd})
		} else {
			items = append(items, ui.Item{Label: LobbyStart, Disabled: s.Game == ""})
		}
	}
	return append(items, ui.Item{Label: LobbyInvite}, ui.Item{Label: LobbyLeave})
}

// plays is whether peer is still in the room's match: not once they left it.
func plays(s session.State, peer string) bool { return s.Match != nil && s.Match.Plays(peer) }

// players is who plays next as the host sees it: those picked, else the
// first to join, as many as the game takes.
func players(s session.State, a *App) []string {
	if len(s.Picked) > 0 {
		return slices.Clone(s.Picked)
	}
	max := len(s.Members)
	if g, ok := shell.Lookup(s.Game); ok {
		max = g.Info.MaxPlayers
	}
	var out []string
	for _, m := range s.Members {
		if !m.Away && len(out) < max {
			out = append(out, m.Peer)
		}
	}
	return out
}

// orderedPick is the ticked players in the order they joined.
func (l *lobbyScreen) orderedPick(s session.State) []string {
	var out []string
	for _, m := range s.Members {
		if slices.Contains(l.picked, m.Peer) {
			out = append(out, m.Peer)
		}
	}
	return out
}

func (l *lobbyScreen) refreshChars(a *App, s session.State) {
	l.pick.Items = l.pick.Items[:0]
	for _, c := range a.cfg.Cast {
		it := ui.Item{Label: c.NameZH}
		for _, m := range s.Members {
			if m.Char == c.ID {
				if m.Peer == a.Me() {
					it.Value = TagMe
				} else {
					it.Value, it.Disabled = m.Name, true
				}
			}
		}
		l.pick.Items = append(l.pick.Items, it)
	}
}

func (l *lobbyScreen) refreshPick(s session.State) {
	l.pick.Items, l.peers = l.pick.Items[:0], l.peers[:0]
	for _, m := range s.Members {
		it := ui.Item{Label: m.Name, Value: "—"}
		if slices.Contains(l.picked, m.Peer) {
			it.Value = PickPlays
		}
		l.pick.Items, l.peers = append(l.pick.Items, it), append(l.peers, m.Peer)
	}
}

func (l *lobbyScreen) refreshKick(a *App, s session.State) {
	l.pick.Items, l.peers = l.pick.Items[:0], l.peers[:0]
	for _, m := range s.Members {
		if m.Peer != a.Me() {
			l.pick.Items, l.peers = append(l.pick.Items, ui.Item{Label: m.Name}), append(l.peers, m.Peer)
		}
	}
	if len(l.peers) == 0 {
		l.mode = modeActions
	}
}

// refusal says why the room refused a command.
func refusal(err error) string {
	reason := map[error]string{
		session.ErrPlayers:   "人數不符合這款遊戲",
		session.ErrHostPlays: "房主要參加",
		session.ErrNoGame:    "還沒選遊戲",
		session.ErrInMatch:   "對局中不能改",
		session.ErrNotHost:   "只有房主能做",
	}
	for e, s := range reason {
		if errors.Is(err, e) {
			return fmt.Sprintf(ErrStartFmt, s)
		}
	}
	return err.Error()
}

func (l *lobbyScreen) draw(a *App, dst *ebiten.Image) {
	s := a.room.State()
	host, _ := s.Member(s.Host)
	drawTitle(dst, fmt.Sprintf(LobbyTitleFmt, host.Name))
	if g, ok := shell.Lookup(s.Game); ok {
		ui.Text(dst, g.Info.Name, ui.ScreenW/2, titleY+40, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	}
	ui.Panel(dst, image.Rect(membersX-12, membersY-28, membersX+membersW+12, ui.ScreenH-64))
	ui.Text(dst, fmt.Sprintf(LobbyMembersFmt, len(s.Members), len(a.cfg.Cast)), membersX, membersY-22, ui.Style{Color: ui.ColDim})
	drawMemberRows(a, dst, s, membersX, membersY, membersW)
	ui.Panel(dst, image.Rect(actionsX-12, membersY-28, actionsX+actionsW+12, ui.ScreenH-64))
	switch l.mode {
	case modeActions:
		l.actions.Draw(dst, actionsX, membersY-12, actionsW)
		if s.Host != a.Me() {
			msg := LobbyWaiting
			if g, ok := shell.Lookup(gameOf(s)); ok && s.Match != nil {
				msg = fmt.Sprintf(LobbyPlayingFmt, g.Info.Name)
			}
			ui.Text(dst, msg, actionsX, ui.ScreenH-96, ui.Style{Color: ui.ColDim})
		}
		ui.DrawHints(dst, ui.Hint{Key: ui.KeyUpDown, Does: DoChoose}, ui.Hint{Key: ui.KeyConfirm, Does: DoConfirm}, ui.Hint{Key: ui.KeyTab, Does: DoMembers}, ui.Hint{Key: ui.KeyEsc, Does: LobbyLeave})
	default:
		l.pick.Draw(dst, actionsX, membersY-12, actionsW)
		does := DoConfirm
		if l.mode == modePick {
			does = DoToggle
		}
		ui.DrawHints(dst, ui.Hint{Key: ui.KeyUpDown, Does: DoChoose}, ui.Hint{Key: ui.KeyConfirm, Does: does}, ui.Hint{Key: ui.KeyEsc, Does: DoDone})
	}
	if m, ok := s.Member(a.Me()); ok && m.Want != "" && a.noticeLeft == 0 {
		ui.Text(dst, fmt.Sprintf(SwappedFmt, charName(a, m.Want), charName(a, m.Char)), ui.ScreenW/2, ui.ScreenH-52, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	}
}

func gameOf(s session.State) string {
	if s.Match != nil {
		return s.Match.Setup.Game
	}
	return s.Game
}

func charName(a *App, id string) string {
	if c, ok := characters.Find(a.cfg.Cast, id); ok {
		return c.NameZH
	}
	return id
}

// drawMemberRows lists the room: each member's character colour, name,
// character and what they are doing.
func drawMemberRows(a *App, dst *ebiten.Image, s session.State, x, y, w int) {
	for i, m := range s.Members {
		ry := y + i*ui.RowH
		if c, ok := characters.Find(a.cfg.Cast, m.Char); ok {
			ui.Fill(dst, image.Rect(x, ry+4, x+swatch, ry+4+swatch), c.Shirt)
		}
		col := ui.ColText
		if m.Away {
			col = ui.ColDisabled
		}
		name := m.Name
		if m.Peer == a.Me() {
			name += "（" + TagMe + "）"
		}
		ui.Text(dst, name, float64(x+swatch+8), float64(ry+2), ui.Style{Color: col})
		var tags []string
		if m.Peer == s.Host {
			tags = append(tags, TagHost)
		}
		if m.Away {
			tags = append(tags, TagAway)
		} else if plays(s, m.Peer) {
			tags = append(tags, TagPlaying)
		}
		tag := charName(a, m.Char)
		for _, t := range tags {
			tag += "・" + t
		}
		ui.Text(dst, tag, float64(x+w), float64(ry+2), ui.Style{Color: ui.ColDim, Align: ui.AlignRight})
	}
}

// drawMembers is the Tab overlay: who is in the room, anywhere in the app
// [spec Q19].
func drawMembers(a *App, dst *ebiten.Image) {
	s := a.room.State()
	ui.Dim(dst)
	h := len(s.Members)*ui.RowH + 48
	top := (ui.ScreenH - h) / 2
	ui.Panel(dst, image.Rect(ui.ScreenW/2-220, top, ui.ScreenW/2+220, top+h))
	ui.Text(dst, fmt.Sprintf(LobbyMembersFmt, len(s.Members), len(a.cfg.Cast)), ui.ScreenW/2, float64(top+10), ui.Style{Color: ui.ColGold, Align: ui.AlignCenter})
	drawMemberRows(a, dst, s, ui.ScreenW/2-200, top+36, 400)
}
