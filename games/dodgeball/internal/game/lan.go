package game

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/render"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// lan is the LAN side of the Game [spec 19]: at most one of browser, host,
// joining and guest is active at a time.
type lan struct {
	browser *netplay.Browser
	stop    context.CancelFunc
	rooms   []netplay.Room

	host *lanHost

	joining chan joinResult
	guest   *netplay.Guest
	gview   guestView
	gchars  []string // the match the guest renderer was built for
}

type joinResult struct {
	g   *netplay.Guest
	err error
}

// handleLANCmd runs the LAN side effects of one scene command. It reports
// whether cmd was a LAN command.
func (g *Game) handleLANCmd(out scene.Out) bool {
	switch out.Cmd {
	case scene.CmdLANOpen:
		g.startBrowse()
	case scene.CmdLANExit:
		g.stopBrowse()
	case scene.CmdLANHost:
		g.hostRoom()
	case scene.CmdLANJoin:
		if out.Index >= 0 && out.Index < len(g.net.rooms) {
			g.join(g.net.rooms[out.Index].Addr)
		}
	case scene.CmdLANJoinIP:
		g.join(out.Text)
	case scene.CmdLANLeave:
		g.leaveRoom()
	case scene.CmdLobbyReady:
		g.toggleReady()
	default:
		return false
	}
	return true
}

func (g *Game) startBrowse() {
	if g.net.browser != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	b, err := netplay.Browse(ctx, "")
	if err != nil {
		cancel()
		log.Printf("game: cannot list rooms (enter an IP instead): %v", err)
		return
	}
	g.net.browser, g.net.stop = b, cancel
}

func (g *Game) stopBrowse() {
	if g.net.stop != nil {
		g.net.stop()
	}
	g.net.browser, g.net.stop, g.net.rooms = nil, nil, nil
}

// hostRoom handles 建立房間: open the port, then the lobby as host.
func (g *Game) hostRoom() {
	h, err := openLANHost(netplay.HostConfig{}, g.seedFn)
	if err != nil {
		log.Printf("game: %v", err)
		g.flow = g.flow.ShowNotice(ui.LANHostFailed)
		return
	}
	if err := g.openLobby(); err != nil {
		h.close()
		log.Printf("game: %v", err)
		g.flow = g.flow.ShowNotice(ui.LANHostFailed)
		return
	}
	g.stopBrowse()
	g.net.host = h
	g.flow = g.flow.HostLobby()
}

// join dials in the background; pollJoin picks up the answer.
func (g *Game) join(addr string) {
	done := make(chan joinResult, 1)
	go func() {
		gst, err := netplay.Dial(context.Background(), addr)
		done <- joinResult{gst, err}
	}()
	g.net.joining = done
	g.flow = g.flow.Connecting()
}

func (g *Game) pollJoin() {
	if g.net.joining == nil {
		return
	}
	select {
	case r := <-g.net.joining:
		g.net.joining = nil
		if r.err != nil {
			log.Printf("game: join: %v", r.err)
			g.flow = g.flow.ShowNotice(reasonText(r.err))
			return
		}
		g.stopBrowse()
		g.net.guest, g.net.gview, g.net.gchars = r.g, guestView{}, nil
		g.flow = g.flow.GuestLobby()
	default:
	}
}

// leaveRoom closes the room (host) or leaves it (guest); back on the LAN
// list it browses again.
func (g *Game) leaveRoom() {
	if g.net.host != nil {
		g.net.host.close()
		g.net.host = nil
	}
	if g.net.guest != nil {
		if err := g.net.guest.Close(); err != nil {
			log.Printf("game: leave room: %v", err)
		}
		g.net.guest = nil
	}
	g.match = match{}
	if g.flow.Scene == scene.SceneLAN {
		g.startBrowse()
	}
}

// toggleReady sends the guest's 準備／取消準備.
func (g *Game) toggleReady() {
	if g.net.guest == nil {
		return
	}
	me := g.net.guest.Player()
	for _, s := range g.net.gview.lobby.Slots {
		if s.Player == me {
			g.net.guest.SendLobby(netplay.LobbyCmd{Op: netplay.OpSetReady, Ready: !s.Ready})
		}
	}
}

// reasonText is the notice for a failed join or a lost room.
func reasonText(err error) string {
	var rej netplay.RejectError
	if !errors.As(err, &rej) {
		return ui.RejectUnreachable
	}
	switch rej.Reason {
	case netplay.ReasonFull:
		return ui.RejectFull
	case netplay.ReasonInMatch:
		return ui.RejectInMatch
	case netplay.ReasonVersion:
		return ui.RejectVersion
	case netplay.ReasonHostClosed:
		return ui.RejectHostClosed
	case netplay.ReasonHostLost:
		return ui.RejectHostLost
	}
	return ui.RejectUnreachable
}

// refreshRooms copies the browser's list into the flow before input.
func (g *Game) refreshRooms() {
	if g.net.browser == nil {
		return
	}
	g.net.rooms = g.net.browser.Rooms()
	g.flow = g.flow.WithRooms(len(g.net.rooms))
}

// screenOf is what the host shows, as guests see it.
func screenOf(s scene.Scene) netplay.Screen {
	switch s {
	case scene.ScenePlay:
		return netplay.ScreenPlay
	case scene.ScenePause:
		return netplay.ScreenPause
	case scene.SceneResults:
		return netplay.ScreenResults
	}
	return netplay.ScreenLobby
}

// sceneOf is the guest scene that follows the host's screen; a pause keeps
// the guest on play (with an overlay).
func sceneOf(s netplay.Screen) scene.Scene {
	switch s {
	case netplay.ScreenPlay, netplay.ScreenPause:
		return scene.ScenePlay
	case netplay.ScreenResults:
		return scene.SceneResults
	}
	return scene.SceneLobby
}

// hostTick runs the room's side of one frame: guests' messages before the
// sim, the broadcast after it.
func (g *Game) hostTick(evs []sim.Event) {
	h := g.net.host
	if h == nil {
		return
	}
	g.lobby, g.match = h.pump(g.lobby, g.match, g.flow.Scene == scene.SceneLobby)
	h.broadcast(screenOf(g.flow.Scene), g.lobby, g.match, evs)
}

// guestTick sends the keys, shows the paced picture and follows the host.
func (g *Game) guestTick() error {
	gst := g.net.guest
	if gst == nil {
		return nil
	}
	if err := gst.Err(); err != nil {
		g.leaveRoom()
		g.flow = g.flow.ShowNotice(reasonText(err))
		return nil
	}
	in := sim.Input{}
	if g.flow.Scene == scene.ScenePlay {
		in = readInput()
	}
	gst.SendInput(in)
	v, evs := g.net.gview.tick(gst.Updates())
	g.net.gview = v
	if !v.seen {
		return nil
	}
	g.playEvents(evs)
	g.flow = g.flow.Follow(sceneOf(v.screen))
	return g.syncGuestRenderer()
}

// syncGuestRenderer rebuilds the match renderer when the host starts a new
// match with a different cast.
func (g *Game) syncGuestRenderer() error {
	chars := g.net.gview.chars
	if len(chars) == 0 || equalStrings(chars, g.net.gchars) {
		return nil
	}
	rnd, err := matchRenderer(g.lobbyRnd, g.chars, chars)
	if err != nil {
		return fmt.Errorf("game: guest renderer: %w", err)
	}
	g.rnd, g.net.gchars = rnd, chars
	return nil
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// lanView fills the LAN parts of the frame's View.
func (g *Game) lanView(v render.View) render.View {
	v.Rooms = roomRows(g.net.rooms, g)
	switch {
	case g.net.host != nil:
		v.HostIP = g.net.host.ip
		v.Tags, v.Me = tagsOf(seatsOf(g.match.cast), g.match.state.P1)
	case g.net.guest != nil:
		gv := g.net.gview
		me := g.net.guest.Player()
		v.Lobby, v.State, v.Fx, v.MyPlayer = gv.lobby, gv.state, gv.fx, me
		a, _ := gv.me(me)
		v.Tags, v.Me = tagsOf(gv.seats, a)
		v.HostPaused = gv.screen == netplay.ScreenPause
	}
	return v
}

func tagsOf(seats []netplay.Seat, me sim.ActorID) ([]render.Tag, sim.ActorID) {
	tags := make([]render.Tag, 0, len(seats))
	for _, s := range seats {
		tags = append(tags, render.Tag{Actor: s.Actor, Label: fmt.Sprintf("P%d", s.Player)})
	}
	return tags, me
}

func roomRows(rooms []netplay.Room, g *Game) []render.RoomRow {
	rows := make([]render.RoomRow, len(rooms))
	for i, r := range rooms {
		rows[i] = render.RoomRow{
			Title:    view.RoomTitle(g.charName(r.HostChar)),
			Count:    view.RoomCount(r.Humans, r.Seats),
			Joinable: r.Joinable,
		}
	}
	return rows
}

// charName is a character's Chinese name, or the id when unknown.
func (g *Game) charName(id string) string {
	for _, c := range g.chars {
		if c.ID == id {
			return c.NameZH
		}
	}
	return id
}
