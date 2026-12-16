// Package party is the party app's screens [spec P6]: the home screen,
// finding rooms, the room's lobby (characters, the game, who plays) and its
// matches. It runs any game registered with package shell; cmd/party is the
// program around it.
//
// Every screen takes one frame's keys (ui.Input) and draws separately, so
// the whole app can be driven by tests without a window.
package party

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/framework/turn"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/music"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Config is what the app is run with.
type Config struct {
	Dir    string // the profile: identity and settings
	App    string // the app's version; only the same one plays together
	Listen string // where the node listens; empty is every interface
	Cast   []characters.Character
	// Clipboard is the system's when nil.
	Clipboard Clipboard
	// Timeout and Hold override the room's (tests).
	Timeout, Hold time.Duration
}

// noticeFor is how long a notice shows, in frames.
const noticeFor = 4 * 60

// App is the party app: an ebiten.Game.
type App struct {
	cfg      Config
	node     *node.Node
	settings Settings
	screen   screen
	clip     Clipboard

	room  *session.Room
	match *matchRun
	// done are the matches, by seed, this player is through with, and what
	// the room must hear about it (it ended, or they left); they are not
	// joined again, and the room is told until it shows it.
	done    map[uint64]session.Command
	told    time.Time // when the room was last told
	joining chan joined
	browse  *browser

	notice      string
	noticeLeft  int
	tab         bool
	leaveArmed  bool
	setFullscrn func()
	// playing is whether the last frame was a match's (inMatch), so the
	// app's song stops once as a match starts.
	playing bool
	// overlay holds the app's screens, notices and Tab cards while the
	// screen is larger than the app's (shell.Detailed).
	overlay shell.Overlay
}

// screen is one of the app's screens.
type screen interface {
	update(a *App, in ui.Input)
	draw(a *App, dst *ebiten.Image)
}

type joined struct {
	room *session.Room
	err  error
}

// New starts the app: its node, with the profile's identity, and its
// settings.
func New(cfg Config) (*App, error) {
	if cfg.Listen == "" {
		cfg.Listen = "/ip4/0.0.0.0/tcp/0"
	}
	if cfg.Clipboard == nil {
		cfg.Clipboard = SystemClipboard{}
	}
	n, err := node.Open(cfg.Dir, cfg.Listen)
	if err != nil {
		return nil, fmt.Errorf("party: %w", err)
	}
	st, err := LoadSettings(cfg.Dir)
	if err != nil {
		st = DefaultSettings() // an unreadable file is started over
	}
	a := &App{cfg: cfg, node: n, settings: st, clip: cfg.Clipboard, done: map[uint64]session.Command{},
		setFullscrn: func() { ebiten.SetFullscreen(!ebiten.IsFullscreen()) }}
	a.applyVolumes()
	if st.Name == "" {
		a.screen = newNameScreen(true)
	} else {
		a.goHome()
	}
	return a, nil
}

// Me is this player's peer.
func (a *App) Me() string { return a.node.ID() }

// Room is the room this player is in, if any.
func (a *App) Room() *session.Room { return a.room }

// Update implements ebiten.Game.
func (a *App) Update() error { return a.Step(ui.Read()) }

// Layout implements ebiten.Game: the app's screen, or a larger one while a
// match's view is shell.Detailed and asks for it.
func (a *App) Layout(int, int) (int, int) {
	k := 1
	if a.inMatch() {
		k = a.match.scene.Detail()
	}
	return ui.ScreenW * k, ui.ScreenH * k
}

// Step runs one frame with in.
func (a *App) Step(in ui.Input) error {
	a.tab = in.Tab
	if in.F11 {
		a.setFullscrn()
	}
	if a.noticeLeft > 0 {
		a.noticeLeft--
	}
	a.takeJoin()
	if a.room != nil && a.room.Err() != nil {
		a.lostRoom()
	}
	if a.room != nil {
		a.followMatch()
	}
	if a.inMatch() && !a.playing {
		sound.PlayMusic("") // the app's song stops before the game's first frame
	}
	var err error
	if a.inMatch() {
		err = a.match.update(a, in)
	} else {
		a.screen.update(a, in)
	}
	if a.playing = a.inMatch(); !a.playing {
		sound.PlayMusic(music.Village)
	}
	return err
}

// inMatch is whether the player's screen is a match's. The music follows
// it: the app's song on the app's screens; in a match the game's own, or
// none [spec Q18].
func (a *App) inMatch() bool { return a.match != nil && a.match.scene != nil }

// noticeY is where a notice shows: just over the key hints, clear of every
// screen's panels.
const noticeY = ui.ScreenH - 42

// Draw implements ebiten.Game. dst can be any size Layout gave, even with
// no match: Ebitengine asks Layout before Update, so a detailed match that
// ends inside Step leaves one frame on its larger screen. So only the match
// draws on dst; the app's own screens, the notice and the Tab cards are
// drawn at 1x through the overlay, which at 1x is dst itself.
func (a *App) Draw(dst *ebiten.Image) {
	if a.inMatch() {
		a.match.scene.Draw(dst)
	}
	o := a.overlay.Begin(dst)
	if !a.inMatch() {
		o.Fill(ui.ColBack)
		a.screen.draw(a, o)
	}
	if a.noticeLeft > 0 && a.notice != "" {
		ui.Text(o, a.notice, ui.ScreenW/2, noticeY, ui.Style{Color: ui.ColGold, Align: ui.AlignCenter, Shadow: true})
	}
	if a.membersShown() {
		drawMembers(a, o)
	}
	a.overlay.End(dst)
}

// membersShown is whether the Tab overlay is up: held during a match, whose
// screen is the game's [spec Q19]. The lobby's stage already shows everyone.
func (a *App) membersShown() bool { return a.tab && a.room != nil && a.inMatch() }

// Close leaves the room and stops the node.
func (a *App) Close() error {
	a.stopBrowsing()
	if a.match != nil {
		a.match.close()
	}
	if a.room != nil {
		_ = a.room.Close()
	}
	return a.node.Close()
}

func (a *App) say(s string) { a.notice, a.noticeLeft = s, noticeFor }

func (a *App) goHome() {
	a.leaveArmed = false
	a.screen = newHomeScreen()
}

func (a *App) save() {
	if err := a.settings.Save(a.cfg.Dir); err != nil {
		a.say(err.Error())
	}
}

func (a *App) applyVolumes() {
	sound.SetVolumes(float64(a.settings.Music)/VolumeSteps, float64(a.settings.SFX)/VolumeSteps)
}

// ---- rooms -------------------------------------------------------------------

func (a *App) cast() []string {
	ids := make([]string, len(a.cfg.Cast))
	for i, c := range a.cfg.Cast {
		ids[i] = c.ID
	}
	return ids
}

func (a *App) sessionConfig() session.Config {
	return session.Config{Node: a.node, App: a.cfg.App, Cast: a.cast(), Games: findGame,
		Name: a.settings.Name, Char: a.settings.Char, Timeout: a.cfg.Timeout, Hold: a.cfg.Hold}
}

func findGame(id string) (game.Info, bool) {
	g, ok := shell.Lookup(id)
	return g.Info, ok
}

// createRoom opens a room hosted here.
func (a *App) createRoom() {
	r, err := session.Create(a.sessionConfig())
	if err != nil {
		a.say(fmt.Sprintf(ErrJoinFmt, err))
		return
	}
	a.enterRoom(r)
}

// joinRoom joins the room an invite points to, without blocking a frame.
func (a *App) joinRoom(inv node.Invite) {
	if a.joining != nil {
		return
	}
	ch := make(chan joined, 1)
	a.joining = ch
	cfg := a.sessionConfig()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		r, err := session.Join(ctx, cfg, inv)
		ch <- joined{r, err}
	}()
	a.screen = &joiningScreen{back: a.screen}
}

func (a *App) takeJoin() {
	if a.joining == nil {
		return
	}
	select {
	case j := <-a.joining:
		a.joining = nil
		if j.err != nil {
			a.say(fmt.Sprintf(ErrJoinFmt, joinError(j.err)))
			if js, ok := a.screen.(*joiningScreen); ok {
				a.screen = js.back
			}
			return
		}
		a.enterRoom(j.room)
	default:
	}
}

func joinError(err error) string {
	switch {
	case errors.Is(err, session.ErrFull):
		return "房間已滿"
	case errors.Is(err, session.ErrBanned):
		return "你被這個房間請出去過"
	case errors.Is(err, session.ErrVersion):
		return "對方的 app 版本不同"
	}
	return "連不到房主"
}

func (a *App) enterRoom(r *session.Room) {
	a.stopBrowsing()
	a.room = r
	a.leaveArmed = false
	a.screen = newLobbyScreen()
}

// leaveRoom leaves the room for the home screen.
func (a *App) leaveRoom() {
	if a.match != nil {
		a.match.close()
		a.match = nil
	}
	if a.room != nil {
		_ = a.room.Close()
		a.room = nil
	}
	a.goHome()
}

// lostRoom: the room ended for this player (kicked, or nobody left).
func (a *App) lostRoom() {
	msg := RoomEndedNotice
	if errors.Is(a.room.Err(), turn.ErrKicked) {
		msg = KickedNotice
	}
	a.leaveRoom()
	a.say(msg)
}

// ---- finding rooms --------------------------------------------------------

// browser keeps the rooms nearby up to date.
type browser struct {
	cancel context.CancelFunc
	mu     sync.Mutex
	rooms  map[string]seen // by host
}

type seen struct {
	l    session.Listing
	when time.Time
}

// Listings older than stale are dropped: the room closed or moved. Browse
// hears from every room's host every couple of seconds.
const stale = 6 * time.Second

func (a *App) startBrowsing() {
	if a.browse != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	b := &browser{cancel: cancel, rooms: map[string]seen{}}
	a.browse = b
	n := a.node
	go func() { _ = session.Browse(ctx, n, b.put) }()
}

func (a *App) stopBrowsing() {
	if a.browse != nil {
		a.browse.cancel()
		a.browse = nil
	}
}

func (b *browser) put(l session.Listing) {
	b.mu.Lock()
	b.rooms[l.Invite.Host.ID.String()] = seen{l, time.Now()}
	b.mu.Unlock()
}

// list is the rooms seen lately, by host name.
func (b *browser) list() []session.Listing {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []session.Listing
	for h, s := range b.rooms {
		if time.Since(s.when) > stale {
			delete(b.rooms, h)
			continue
		}
		out = append(out, s.l)
	}
	slices.SortFunc(out, func(x, y session.Listing) int {
		if x.HostName != y.HostName {
			if x.HostName < y.HostName {
				return -1
			}
			return 1
		}
		if x.Invite.Room < y.Invite.Room {
			return -1
		}
		return 1
	})
	return out
}
