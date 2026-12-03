package party

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// A match runs on a protocol of its own, named after the room and the
// match's seed, so a player never reaches an old match by mistake.
func matchProto(roomID string, seed uint64) string {
	return fmt.Sprintf("/ybtb/match/%s/%x", roomID, seed)
}

// retryEvery is how soon a player whose link to the match's host dropped
// tries again, while the room says the match goes on [spec D14].
const retryEvery = time.Second

// matchRun is this player's part in the room's current match.
type matchRun struct {
	seed    uint64
	scene   *shell.Scene
	joining chan joinedMatch
	cancel  context.CancelFunc
	retryAt time.Time
	game    shell.Game
}

type joinedMatch struct {
	scene *shell.Scene
	err   error
}

// followMatch keeps this player's match and the room's in agreement,
// every frame, rather than trusting one message to get through: it starts,
// joins or leaves the match as the room says, and tells the room again
// what it has not taken in yet (a player who left still shown playing).
func (a *App) followMatch() {
	s := a.room.State()
	m := s.Match
	me := a.Me()
	if a.match != nil && (m == nil || m.Setup.Seed != a.match.seed || !m.Plays(me)) {
		// The room ended the match, started another, or has this player
		// out of it: leave this one.
		a.match.close()
		a.match = nil
	}
	if m == nil {
		return
	}
	if cmd, through := a.done[m.Setup.Seed]; through {
		if m.Plays(me) && time.Since(a.told) >= retryEvery {
			a.room.Send(cmd)
			a.told = time.Now()
		}
		return
	}
	if !m.Plays(me) {
		return
	}
	if a.match == nil {
		g, ok := shell.Lookup(m.Setup.Game)
		if !ok {
			return // a game this app does not have: it watches from the lobby
		}
		a.match = &matchRun{seed: m.Setup.Seed, game: g}
	}
	a.match.follow(a, *m)
}

func (r *matchRun) follow(a *App, m session.Running) {
	if r.scene != nil {
		return
	}
	if r.joining != nil {
		select {
		case j := <-r.joining:
			r.joining, r.cancel = nil, nil
			if j.err != nil {
				r.retryAt = time.Now().Add(retryEvery)
				return
			}
			r.start(j.scene)
		default:
		}
		return
	}
	if time.Now().Before(r.retryAt) {
		return
	}
	links := a.node.Protocol(matchProto(a.room.ID(), m.Setup.Seed))
	if m.Host == a.Me() {
		sc, err := shell.HostMatch(r.game, links, m.Setup)
		if err != nil {
			a.say(err.Error())
			a.through(r.seed, session.Command{Op: session.OpQuit})
			return
		}
		r.start(sc)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	ch := make(chan joinedMatch, 1)
	r.joining, r.cancel = ch, cancel
	me, g := a.Me(), r.game
	go func() {
		defer cancel()
		sc, err := shell.JoinMatch(ctx, g, links, m.Host, m.Setup, me)
		ch <- joinedMatch{sc, err}
	}()
}

func (r *matchRun) start(sc *shell.Scene) {
	r.scene = sc
	ebiten.SetTPS(r.game.TPS())
}

// update runs a frame of the match.
func (r *matchRun) update(a *App, in ui.Input) error {
	if err := r.scene.Update(in); err != nil {
		return err
	}
	out, done := r.scene.Done()
	if !done {
		return nil
	}
	ebiten.SetTPS(ebiten.DefaultTPS)
	r.scene = nil
	switch {
	case out.Over:
		a.through(r.seed, session.Command{Op: session.OpEnd, Result: out.Result})
	case out.Left:
		a.through(r.seed, r.leaving(a))
	case errors.Is(out.Err, shell.ErrHostLeft):
		// The link dropped: the match may go on without this player, who
		// joins again while the room says it does [spec D14]. If its host
		// is gone, the room ends it.
		a.say(MatchLostNotice)
		r.retryAt = time.Now().Add(retryEvery)
	default:
		a.through(r.seed, session.Command{Op: session.OpQuit})
		a.say(out.Err.Error())
	}
	return nil
}

// through records this player done with match seed and tells the room cmd;
// followMatch tells it again until the room shows it.
func (a *App) through(seed uint64, cmd session.Command) {
	a.done[seed] = cmd
	a.room.Send(cmd)
	a.told = time.Now()
}

// leaving is what this player leaving the match tells the room: a
// real-time match's host takes the match with them [spec D3]; anyone else
// just goes, and the match goes on until its last player has [spec Q4].
func (r *matchRun) leaving(a *App) session.Command {
	if m := a.room.State().Match; m != nil && m.Host == a.Me() && r.game.Info.Mode == game.Realtime {
		return session.Command{Op: session.OpEnd}
	}
	return session.Command{Op: session.OpQuit}
}

func (r *matchRun) close() {
	if r.cancel != nil {
		r.cancel()
	}
	if r.scene != nil {
		_ = r.scene.Close()
		r.scene = nil
		ebiten.SetTPS(ebiten.DefaultTPS)
	}
}
