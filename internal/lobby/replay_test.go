package lobby

import (
	"reflect"
	"testing"
)

// command is one lobby command as the host would order it on a LAN.
type command func(State) (State, error)

func script() []command {
	join := func(s State) (State, error) { s, _, err := Join(s); return s, err }
	return []command{
		join,
		join,
		func(s State) (State, error) { return Cycle(s, Host, 1) },
		func(s State) (State, error) { return Cycle(s, 2, -1) },
		func(s State) (State, error) { return Pick(s, 3, s.Slots[4].Char) },
		func(s State) (State, error) { return SetHeadCount(s, Host, 9) },
		func(s State) (State, error) { return Pick(s, Host, s.Slots[7].Char) },
		func(s State) (State, error) { return SetReady(s, 2, true) },
		func(s State) (State, error) { return Leave(s, 3) },
		join,
		func(s State) (State, error) { return SetHeadCount(s, Host, 4) },
		func(s State) (State, error) { return SetRules(s, Host, Preset(DiffHard)) },
		func(s State) (State, error) { return SetHeadCount(s, Host, 12) },
		func(s State) (State, error) { return Pick(s, 2, s.Slots[11].Char) },
	}
}

// play runs the script, checking that no command mutates its input.
func play(t *testing.T, seed uint64) []State {
	t.Helper()
	s := mustNew(t, 13, 6, seed)
	states := []State{s}
	for i, cmd := range script() {
		before := cloneSlots(s.Slots)
		next, err := cmd(s)
		if err != nil {
			t.Fatalf("seed %d cmd %d: %v", seed, i, err)
		}
		if !reflect.DeepEqual(s.Slots, before) {
			t.Fatalf("seed %d cmd %d mutated its input slots", seed, i)
		}
		checkInvariants(t, next)
		s = next
		states = append(states, s)
	}
	return states
}

func TestReplayIsDeterministic(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		a, b := play(t, seed), play(t, seed)
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("seed %d: replays diverged", seed)
		}
	}
}

// Every command on a shared prefix state must leave that state intact, so
// branching from it (as undo or a second peer would) is safe.
func TestCommandsDoNotAliasInputs(t *testing.T) {
	base := mustJoin(t, mustNew(t, 13, 5, 9), 1)
	snap := cloneSlots(base.Slots)
	cmds := []command{
		func(s State) (State, error) { s, _, err := Join(s); return s, err },
		func(s State) (State, error) { return Leave(s, 2) },
		func(s State) (State, error) { return Pick(s, Host, s.Slots[3].Char) },
		func(s State) (State, error) { return Cycle(s, 2, 1) },
		func(s State) (State, error) { return SetReady(s, 2, true) },
		func(s State) (State, error) { return SetHeadCount(s, Host, 3) },
		func(s State) (State, error) { return SetHeadCount(s, Host, 9) },
	}
	for i, cmd := range cmds {
		got, err := cmd(base)
		if err != nil {
			continue
		}
		if len(got.Slots) > 0 && len(base.Slots) > 0 {
			got.Slots[0].Char = "poison"
		}
		if !reflect.DeepEqual(base.Slots, snap) {
			t.Fatalf("cmd %d: result shares the input's backing array", i)
		}
	}
}
