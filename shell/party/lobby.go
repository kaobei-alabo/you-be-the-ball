package party

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/framework/turn"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The lobby [spec P6, lobby mock plan A]: the room's members stand on a
// stage across the top; below, 這局 on the left (the game, its options,
// who plays, the computer) and 房間 on the right (start, character, kick,
// invite, leave). One cursor runs down 這局 and on into 房間.
const (
	headerY   = 12
	colsTop   = 212
	colsBot   = 388
	colLeftX  = 16
	colRightX = 392
	colW      = 360
	colPad    = 12
)

// lobbyMode is what the lobby is doing.
type lobbyMode int

const (
	modeRows lobbyMode = iota // the cursor is in the columns
	modePick                  // the host picks who plays, on the stage
	modeKick                  // the host picks who to send away, on the stage
	modeChar                  // this player picks a character
)

// rowKind is what a row in the columns does.
type rowKind int

const (
	rowGame rowKind = iota
	rowOption
	rowPick
	rowBots
	rowStart
	rowEnd
	rowChar
	rowKick
	rowInvite
	rowLeave
)

// row is one line of a column.
type row struct {
	kind   rowKind
	key    string // rowOption: the option's key
	item   ui.Item
	right  bool // in 房間; else in 這局
	adjust bool // ←→ change it
}

func (r row) id() string { return strconv.Itoa(int(r.kind)) + "/" + r.key }

// lobbyScreen is the room's lobby.
type lobbyScreen struct {
	mode   lobbyMode
	rows   []row
	list   ui.List // the rows, for the cursor
	at     string  // the row the cursor is on, kept while rows come and go
	stage  int     // modePick, modeKick: the member the cursor is on
	picked []string
	char   int // modeChar: the character the cursor is on
	// Values as last sent, until the room has them: steps in quick
	// succession go on from these, not from the room's older state.
	opts pending[game.Options]
	game pending[string]
	bots pending[int]
}

// pending is a value this player sent the room, until the room answers.
type pending[T any] struct {
	v   T
	id  turn.PlayID
	set bool
}

func (p *pending[T]) send(v T, id turn.PlayID) { p.v, p.id, p.set = v, id, true }

// or is the value sent, else the room's.
func (p *pending[T]) or(room T) T {
	if p.set {
		return p.v
	}
	return room
}

// answered forgets the value once the room has answered the last send.
func (p *pending[T]) answered(id turn.PlayID) {
	if p.set && id == p.id {
		*p = pending[T]{}
	}
}

func newLobbyScreen() *lobbyScreen { return &lobbyScreen{} }

func (l *lobbyScreen) update(a *App, in ui.Input) {
	s := a.room.State()
	for _, r := range a.room.Results() {
		l.opts.answered(r.ID)
		l.game.answered(r.ID)
		l.bots.answered(r.ID)
		if r.Err != nil {
			a.say(refusal(r.Err))
		}
	}
	switch l.mode {
	case modePick:
		l.updatePick(a, in, s)
	case modeKick:
		l.updateKick(a, in, s)
	case modeChar:
		l.updateChar(a, in, s)
	default:
		l.updateRows(a, in, s)
	}
}

// options are the chosen game's options as this player last set or saw
// them: for a game on its way to the room, the ones sent with it.
func (l *lobbyScreen) options(a *App, s session.State) game.Options {
	if l.game.set {
		return a.settings.Options[l.game.v]
	}
	return l.opts.or(s.Options)
}

func (l *lobbyScreen) updateRows(a *App, in ui.Input, s session.State) {
	l.build(a, s)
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
	if c := l.list.Cursor; c < len(l.rows) && l.rows[c].adjust && !l.rows[c].item.Disabled {
		switch {
		case in.Is(ui.Left):
			l.adjust(a, s, l.rows[c], -1)
		case in.Is(ui.Right):
			l.adjust(a, s, l.rows[c], 1)
		}
	}
	i, ok := l.list.Update(in)
	if len(l.rows) > 0 {
		l.at = l.rows[l.list.Cursor].id()
	}
	if !ok {
		return
	}
	switch l.rows[i].kind {
	case rowPick:
		l.mode, l.picked, l.stage = modePick, players(s, a), 0
	case rowKick:
		l.mode, l.stage = modeKick, 0
		l.stage = l.nextOther(a, s, 0, 1)
	case rowChar:
		l.mode, l.char = modeChar, 0
		if m, ok := s.Member(a.Me()); ok {
			l.char = max(0, slices.IndexFunc(a.cfg.Cast, func(c characters.Character) bool { return c.ID == m.Char }))
		}
	case rowStart:
		a.room.Do(session.Command{Op: session.OpStart})
	case rowEnd:
		a.room.Do(session.Command{Op: session.OpEnd})
	case rowInvite:
		l.copyInvite(a)
	case rowLeave:
		a.leaveRoom()
	}
}

// adjust moves the value of r one step in dir.
func (l *lobbyScreen) adjust(a *App, s session.State, r row, dir int) {
	switch r.kind {
	case rowGame:
		games := shell.Games()
		if len(games) == 0 {
			return
		}
		cur := l.game.or(s.Game)
		i := slices.IndexFunc(games, func(g shell.Game) bool { return g.Info.ID == cur })
		if i < 0 && dir < 0 {
			i = 0 // from none, ← lands on the last game as → lands on the first
		}
		g := games[((i+dir)%len(games)+len(games))%len(games)]
		l.opts = pending[game.Options]{}
		l.game.send(g.Info.ID, a.room.Do(session.Command{Op: session.OpGame, Game: g.Info.ID, Options: a.settings.Options[g.Info.ID]}))
	case rowOption:
		g, ok := shell.Lookup(s.Game)
		if !ok || l.game.set {
			return // a game on its way: wait for it
		}
		cur := g.Info.Resolve(l.options(a, s))
		o, err := g.SetOption(cur, r.key, cur[r.key]+dir)
		if err != nil {
			return // at either end: the value stays
		}
		l.opts.send(o, a.room.Do(session.Command{Op: session.OpOptions, Options: o}))
		if a.settings.Options == nil {
			a.settings.Options = map[string]game.Options{}
		}
		a.settings.Options[g.Info.ID] = o
		a.save()
	case rowBots:
		if n := l.bots.or(s.Bots) + dir; n >= 0 && n <= len(a.cfg.Cast) {
			l.bots.send(n, a.room.Do(session.Command{Op: session.OpBots, Bots: n}))
		}
	}
}

func (l *lobbyScreen) copyInvite(a *App) {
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
}

// build makes the rows for s, keeping the cursor on the row it was on.
func (l *lobbyScreen) build(a *App, s session.State) {
	host := s.Host == a.Me()
	playing := s.Match != nil
	info, chosen := gameInfo(l.game.or(s.Game))
	// adjustable is a row ←→ change, its value between arrows while it can.
	adjustable := func(kind rowKind, key, label, v string, off bool) row {
		off = off || !host || playing
		if !off {
			v = "◀ " + v + " ▶"
		}
		return row{kind: kind, key: key, adjust: true, item: ui.Item{Label: label, Value: v, Disabled: off}}
	}
	gameName := LobbyNoGame
	if chosen {
		gameName = info.Name
	}
	rows := []row{adjustable(rowGame, "", LobbyGame, gameName, false)}
	if chosen {
		o := l.options(a, s)
		for _, opt := range info.Options {
			rows = append(rows, adjustable(rowOption, opt.Key, opt.Label, info.Choice(o, opt.Key), false))
		}
	}
	rows = append(rows,
		row{kind: rowPick, item: ui.Item{Label: LobbyPick, Value: pickSummary(s, a), Disabled: !host || playing || !chosen}},
		adjustable(rowBots, "", LobbyBots, strconv.Itoa(l.bots.or(s.Bots)), chosen && !info.Bots),
	)
	if host {
		if playing {
			rows = append(rows, row{kind: rowEnd, right: true, item: ui.Item{Label: LobbyEnd}})
		} else {
			rows = append(rows, row{kind: rowStart, right: true, item: ui.Item{Label: LobbyStart, Value: startSummary(s, a), Disabled: !chosen}})
		}
	}
	rows = append(rows, row{kind: rowChar, right: true, item: ui.Item{Label: LobbyChar, Value: charName(a, mine(s, a).Char), Disabled: plays(s, a.Me())}}) // not mid-match [spec Q15]
	if host {
		rows = append(rows, row{kind: rowKick, right: true, item: ui.Item{Label: LobbyKick, Disabled: len(s.Members) < 2}})
	}
	rows = append(rows, row{kind: rowInvite, right: true, item: ui.Item{Label: LobbyInvite}}, row{kind: rowLeave, right: true, item: ui.Item{Label: LobbyLeave}})

	l.rows = rows
	l.list.Items = l.list.Items[:0]
	for _, r := range rows {
		l.list.Items = append(l.list.Items, r.item)
	}
	if l.at == "" { // first time: on 開始 for the host, 選角色 for a guest
		l.at = row{kind: rowChar}.id()
		if host {
			l.at = row{kind: rowStart}.id()
		}
	}
	if i := slices.IndexFunc(rows, func(r row) bool { return r.id() == l.at }); i >= 0 {
		l.list.Cursor = i
	}
	l.list.Cursor = min(l.list.Cursor, len(rows)-1)
}

func gameInfo(id string) (game.Info, bool) {
	g, ok := shell.Lookup(id)
	return g.Info, ok
}

func mine(s session.State, a *App) session.Member {
	m, _ := s.Member(a.Me())
	return m
}

// pickSummary says who plays next.
func pickSummary(s session.State, a *App) string {
	if len(s.Picked) > 0 {
		return fmt.Sprintf(LobbyPickFmt, len(s.Picked))
	}
	if info, ok := gameInfo(s.Game); ok && len(s.Members) > info.MaxPlayers {
		return LobbyPickFirst
	}
	return LobbyPickAll
}

// bots is how many computer seats the next match asks for.
func bots(s session.State) int {
	if info, ok := gameInfo(s.Game); ok && !info.Bots {
		return 0
	}
	return s.Bots
}

// startSummary says how many play next, and that the count must be even
// when the game splits it in two and it is not, before the host tries.
func startSummary(s session.State, a *App) string {
	n := len(players(s, a))
	text := fmt.Sprintf(LobbyStartFmt, n)
	if b := bots(s); b > 0 {
		text = fmt.Sprintf(LobbyStartBots, n, b)
	}
	if uneven(s, a) {
		text += LobbyStartUneven
	}
	return text
}

// uneven is whether the next match's seats cannot be split as the game
// needs: counted as the room will count them (session's matchSetup), the
// players plus the computer seats, those filling in for too few included.
func uneven(s session.State, a *App) bool {
	info, ok := gameInfo(s.Game)
	if !ok || info.PlayerStep <= 1 {
		return false
	}
	n := len(players(s, a)) + bots(s)
	if info.Bots && n < info.MinPlayers {
		n = info.MinPlayers
	}
	return n%info.PlayerStep != 0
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
	if info, ok := gameInfo(s.Game); ok {
		max = info.MaxPlayers
	}
	var out []string
	for _, m := range s.Members {
		if !m.Away && len(out) < max {
			out = append(out, m.Peer)
		}
	}
	return out
}

// ---- picking on the stage ---------------------------------------------------

func (l *lobbyScreen) updatePick(a *App, in ui.Input, s session.State) {
	n := len(s.Members)
	if in.Esc || s.Match != nil || s.Host != a.Me() || n == 0 {
		if in.Esc && s.Host == a.Me() {
			a.room.Do(session.Command{Op: session.OpPick, Peers: l.orderedPick(s)})
		}
		l.mode = modeRows
		return
	}
	l.stage = min(l.stage, n-1)
	switch {
	case in.Is(ui.Left):
		l.stage = (l.stage - 1 + n) % n
	case in.Is(ui.Right):
		l.stage = (l.stage + 1) % n
	case in.Is(ui.Confirm):
		p := s.Members[l.stage].Peer
		if j := slices.Index(l.picked, p); j >= 0 {
			l.picked = slices.Delete(l.picked, j, j+1)
		} else {
			l.picked = append(l.picked, p)
		}
	}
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

func (l *lobbyScreen) updateKick(a *App, in ui.Input, s session.State) {
	if in.Esc || s.Host != a.Me() || len(s.Members) < 2 {
		l.mode = modeRows
		return
	}
	switch {
	case in.Is(ui.Left):
		l.stage = l.nextOther(a, s, l.stage-1, -1)
	case in.Is(ui.Right):
		l.stage = l.nextOther(a, s, l.stage+1, 1)
	case in.Is(ui.Confirm):
		l.stage = l.nextOther(a, s, l.stage, 1)
		a.room.Do(session.Command{Op: session.OpKick, Peer: s.Members[l.stage].Peer})
		l.mode = modeRows
	}
}

// nextOther is the first member from i on, stepping by step, who is not
// this player.
func (l *lobbyScreen) nextOther(a *App, s session.State, i, step int) int {
	n := len(s.Members)
	for range n {
		i = (i%n + n) % n
		if s.Members[i].Peer != a.Me() {
			return i
		}
		i += step
	}
	return 0
}

// refusal says why the room refused a command.
func refusal(err error) string {
	reason := map[error]string{
		session.ErrPlayers:    "人數不符合這款遊戲",
		session.ErrPlayerStep: "人數要能平分（雙數）",
		session.ErrHostPlays:  "房主要參加",
		session.ErrNoGame:     "還沒選遊戲",
		session.ErrInMatch:    "對局中不能改",
		session.ErrNotHost:    "只有房主能做",
	}
	for e, s := range reason {
		if errors.Is(err, e) {
			return fmt.Sprintf(ErrStartFmt, s)
		}
	}
	return err.Error()
}

// ---- drawing ------------------------------------------------------------------

// playerCounts is how many may play, for the header: each count a game of
// even teams takes, as 「2、4、6」, else the range as before, 「2–4」.
func playerCounts(info game.Info) string {
	if info.PlayerStep <= 1 {
		return fmt.Sprintf(LobbyCountRangeFmt, info.MinPlayers, info.MaxPlayers)
	}
	var counts []string
	for n := info.MinPlayers; n <= info.MaxPlayers; n += info.PlayerStep {
		counts = append(counts, strconv.Itoa(n))
	}
	return strings.Join(counts, LobbyCountSep)
}

func (l *lobbyScreen) draw(a *App, dst *ebiten.Image) {
	s := a.room.State()
	l.build(a, s) // the room may have changed since the last update
	hostM, _ := s.Member(s.Host)
	title := fmt.Sprintf(LobbyTitleFmt, hostM.Name)
	ui.Text(dst, title, colLeftX, headerY, ui.Style{Face: ui.Title(), Color: ui.ColGold, Shadow: true})
	if info, ok := gameInfo(gameOf(s)); ok {
		ui.Text(dst, fmt.Sprintf(LobbyGameCountsFmt, info.Name, playerCounts(info)),
			colLeftX+ui.Width(ui.Title(), title)+16, headerY+10, ui.Style{Color: ui.ColDim})
	}
	ui.Text(dst, l.headerRight(a, s), ui.ScreenW-colLeftX, headerY+10, ui.Style{Color: l.headerColour(), Align: ui.AlignRight})
	drawStage(a, dst, s, l)
	l.drawColumns(a, dst, s)
	if m := mine(s, a); m.Want != "" && a.noticeLeft == 0 {
		ui.Text(dst, fmt.Sprintf(SwappedFmt, charName(a, m.Want), charName(a, m.Char)), ui.ScreenW/2, noticeY, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	}
	if l.mode == modeChar {
		l.drawPicker(a, dst, s)
	}
	l.drawHints(dst, s.Host == a.Me())
}

func (l *lobbyScreen) headerRight(a *App, s session.State) string {
	switch l.mode {
	case modePick:
		return fmt.Sprintf(LobbyPickingFmt, len(l.picked))
	case modeKick:
		return LobbyKicking
	}
	out := fmt.Sprintf(LobbyMembersFmt, len(s.Members), len(a.cfg.Cast))
	if b := bots(s); b > 0 {
		out += " · " + fmt.Sprintf(LobbyBotsFmt, b)
	}
	return out
}

func (l *lobbyScreen) headerColour() color.Color {
	if l.mode == modePick || l.mode == modeKick {
		return ui.ColGreen
	}
	return ui.ColDim
}

func (l *lobbyScreen) drawColumns(a *App, dst *ebiten.Image, s session.State) {
	host := s.Host == a.Me()
	for _, right := range []bool{false, true} {
		x := colLeftX
		head := LobbyMatchCol
		if !host {
			head = LobbyMatchRead
		}
		if right {
			x, head = colRightX, LobbyRoomCol
		}
		ui.Panel(dst, image.Rect(x, colsTop, x+colW, colsBot))
		ui.Text(dst, head, float64(x+colPad), colsTop+6, ui.Style{Color: ui.ColDim})
		y := colsTop + 28
		for i, r := range l.rows {
			if r.right != right {
				continue
			}
			l.drawRow(dst, r, i == l.list.Cursor && l.mode == modeRows, !host && !right, x+colPad, y, colW-2*colPad)
			y += ui.RowH
		}
		if right && !host {
			ui.Text(dst, guestStatus(s, a), float64(x+colPad), colsBot-24, ui.Style{Color: ui.ColDim})
		}
	}
}

// drawRow draws one row; readOnly rows are a guest's view of the host's
// choices: plain, not greyed out.
func (l *lobbyScreen) drawRow(dst *ebiten.Image, r row, cursor, readOnly bool, x, y, w int) {
	label, value := ui.ColText, ui.ColText
	switch {
	case readOnly:
		label = ui.ColDim
	case r.item.Disabled:
		label, value = ui.ColDisabled, ui.ColDisabled
	case cursor:
		label, value = ui.ColGold, ui.ColGold
		ui.Fill(dst, image.Rect(x-6, y-2, x+w+6, y+ui.RowH-4), ui.ColBevelHi)
		ui.Fill(dst, image.Rect(x-5, y-1, x+w+5, y+ui.RowH-5), ui.ColPanel)
	case r.kind == rowStart:
		label = ui.ColGold
	}
	ui.Text(dst, r.item.Label, float64(x), float64(y+2), ui.Style{Color: label})
	if r.item.Value != "" {
		ui.Text(dst, r.item.Value, float64(x+w), float64(y+2), ui.Style{Color: value, Align: ui.AlignRight})
	}
}

// guestStatus tells a guest what happens next.
func guestStatus(s session.State, a *App) string {
	if s.Match != nil {
		if info, ok := gameInfo(gameOf(s)); ok {
			return fmt.Sprintf(LobbyPlayingFmt, info.Name)
		}
	}
	if s.Game == "" {
		return LobbyWaiting
	}
	if slices.Contains(players(s, a), a.Me()) {
		return LobbyWaiting + " · " + LobbyYouPlay
	}
	return LobbyWaiting + " · " + LobbyYouWatch
}

func (l *lobbyScreen) drawHints(dst *ebiten.Image, host bool) {
	switch l.mode {
	case modePick:
		ui.DrawHints(dst, ui.Hint{Key: ui.KeyLeftRight, Does: DoPickOne}, ui.Hint{Key: ui.KeyConfirm, Does: DoToggle}, ui.Hint{Key: ui.KeyEsc, Does: DoDone})
	case modeKick:
		ui.DrawHints(dst, ui.Hint{Key: ui.KeyLeftRight, Does: DoPickOne}, ui.Hint{Key: ui.KeyConfirm, Does: DoKick}, ui.Hint{Key: ui.KeyEsc, Does: DoBack})
	case modeChar:
		ui.DrawHints(dst, ui.Hint{Key: ui.KeyMove, Does: DoChoose}, ui.Hint{Key: ui.KeyConfirm, Does: DoConfirm}, ui.Hint{Key: ui.KeyEsc, Does: DoCancel})
	default:
		hs := []ui.Hint{{Key: ui.KeyUpDown, Does: DoChoose}}
		if host {
			hs = append(hs, ui.Hint{Key: ui.KeyLeftRight, Does: DoAdjust})
		}
		hs = append(hs, ui.Hint{Key: ui.KeyConfirm, Does: DoConfirm}, ui.Hint{Key: ui.KeyEsc, Does: LobbyLeave})
		ui.DrawHints(dst, hs...)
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
