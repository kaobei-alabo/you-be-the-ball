// Package counter is an example game, not part of the room protocol: every
// player adds one to a shared count. It shows a game's options [spec Q17]:
// with a target, the match ends when the count reaches it.
package counter

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

type Game struct{}

// OptTarget is the target option's key. Its first choice is 「不限」: no
// target, the count goes on until the players stop.
const OptTarget = "target"

// targets are the target option's choices; 0 is none.
var targets = []int{0, 10, 20, 50}

// Info describes the counter to a room.
var Info = game.Info{ID: "counter", Name: "計數器", Version: "1", MinPlayers: 2, MaxPlayers: game.MaxSeats, Mode: game.Turn,
	Options: []game.Option{{Key: OptTarget, Label: "目標", Choices: []string{"不限", "10", "20", "50"}}}}

// The state is the count, "7", or with a target the count and the target,
// "7/20".

func (Game) Initial() []byte { return []byte("0") }

// Start implements game.Starter: the first state, with the target the
// room chose.
func (Game) Start(setup game.MatchSetup) ([]byte, error) {
	if t := targets[Info.Resolve(setup.Options)[OptTarget]]; t > 0 {
		return fmt.Appendf(nil, "0/%d", t), nil
	}
	return []byte("0"), nil
}

func (Game) Decide(state []byte, _ string, cmd []byte) ([]byte, error) {
	if string(cmd) != "inc" {
		return nil, errors.New("expected inc")
	}
	if Count(state).Done() {
		return nil, errors.New("the target is reached")
	}
	return []byte("+1"), nil
}

func (Game) Apply(state, event []byte) ([]byte, error) {
	c := Count(state)
	if c.N < 0 || string(event) != "+1" {
		return nil, errors.New("invalid counter event")
	}
	c.N++
	return []byte(c.String()), nil
}

// Finished implements game.Finisher: a count with a target ends there.
func (Game) Finished(state []byte) bool { return Count(state).Done() }

// Counted is a state read: the count and the target (0: none). N is -1
// for a state that is not a counter's.
type Counted struct{ N, Target int }

// Count reads a state.
func Count(state []byte) Counted {
	n, t, has := strings.Cut(string(state), "/")
	c := Counted{N: -1}
	var err error
	if c.N, err = strconv.Atoi(n); err != nil {
		return Counted{N: -1}
	}
	if has {
		if c.Target, err = strconv.Atoi(t); err != nil || c.Target <= 0 {
			return Counted{N: -1}
		}
	}
	return c
}

// Done is whether a target is reached.
func (c Counted) Done() bool { return c.Target > 0 && c.N >= c.Target }

func (c Counted) String() string {
	if c.Target > 0 {
		return fmt.Sprintf("%d/%d", c.N, c.Target)
	}
	return strconv.Itoa(c.N)
}
