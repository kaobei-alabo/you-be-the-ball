package netplay

import (
	"encoding/gob"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// tuning holds the network timers. Hosts, guests and browsers copy tune when
// they start; tests shorten it once in TestMain.
type tuning struct {
	timeout   time.Duration // silence that counts as a dropped link
	heartbeat time.Duration // a guest resends its input at least this often
	announce  time.Duration // discovery broadcast period
}

var tune = tuning{timeout: Timeout, heartbeat: Heartbeat, announce: time.Second}

func init() {
	for _, e := range []sim.Event{
		sim.EvCountdown{}, sim.EvGo{}, sim.EvWindUp{}, sim.EvLaunch{},
		sim.EvLand{}, sim.EvOutOfBounds{}, sim.EvHit{}, sim.EvCinematic{},
		sim.EvReassign{}, sim.EvGameOver{},
	} {
		gob.Register(e)
	}
}

// validLobbyCmd accepts only commands the lobby understands.
func validLobbyCmd(c LobbyCmd) bool {
	switch c.Op {
	case OpCycle:
		return c.Dir == 1 || c.Dir == -1
	case OpSetReady:
		return true
	}
	return false
}

// validUpdate checks what a guest decoded before the UI sees it.
func validUpdate(u *Update) bool {
	if u == nil || u.Screen < ScreenLobby || u.Screen > ScreenResults {
		return false
	}
	if (u.Screen == ScreenLobby) != (u.Match == nil) {
		return false
	}
	if u.Match == nil {
		return true
	}
	for _, e := range u.Match.Events {
		if e == nil {
			return false
		}
	}
	for _, s := range u.Match.Seats {
		if s.Actor < 0 || int(s.Actor) >= len(u.Match.State.Actors) {
			return false
		}
	}
	return true
}

// validRejectReason maps an untrusted wire Reason to a known one.
func validRejectReason(r Reason) Reason {
	if r < ReasonFull || r > ReasonHostLost {
		return ReasonNone
	}
	return r
}
