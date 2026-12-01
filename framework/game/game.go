// Package game defines what a game supplies to a room. The room orders and
// replicates events; only the game knows what they mean.
package game

import (
	"context"
	"errors"
)

// Game callbacks must be quick and must not re-enter the room. Apply must be
// deterministic: every player's copy runs it on the same events in the same order.
// Decide runs only on the host, so it may use a clock or a die as long as the
// chosen value is recorded in the event it returns.
type Game interface {
	Initial() []byte
	Decide(state []byte, actor string, command []byte) ([]byte, error)
	Apply(state []byte, event []byte) ([]byte, error)
}

// Finisher is optional. A game that implements it ends itself: once Finished
// reports true the room accepts no more commands. It must be deterministic.
type Finisher interface {
	Finished(state []byte) bool
}

// Resulter is optional. When a game is over, a player's record keeps what
// Result returns, such as the score, in place of the whole final state.
type Resulter interface {
	Result(state []byte) []byte
}

// ErrNoHost is what Sync.Submit returns when the move could not reach the
// host. The move may still have been played: retry with the same ID.
var ErrNoHost = errors.New("no host reachable; retry with the same ID")

// Sync is how a turn-based game's match screen plays, whichever way the
// match is kept in step: framework/turn (the host decides and sends everyone
// the game after each step) or framework/consensus/lan (Raft). The screen
// never needs to know which [spec D13].
type Sync interface {
	// Submit plays a command with an ID the caller chose; retrying the same
	// ID returns the original step number instead of playing it twice. An
	// error that is ErrNoHost (errors.Is) means: retry.
	Submit(ctx context.Context, id string, cmd []byte) (int, error)
	// State is the game's current state.
	State() []byte
	// Changes is signalled after the state changes.
	Changes() <-chan struct{}
}
