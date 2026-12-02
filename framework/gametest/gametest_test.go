package gametest

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

type tally struct{}

func (tally) Initial() []byte { return []byte("0") }
func (tally) Decide(_ []byte, _ string, cmd []byte) ([]byte, error) {
	if string(cmd) != "add" {
		return nil, errors.New("tally: unknown move")
	}
	return cmd, nil
}
func (tally) Apply(state, _ []byte) ([]byte, error) {
	n, _ := strconv.Atoi(string(state))
	return []byte(strconv.Itoa(n + 1)), nil
}
func (tally) Finished(s []byte) bool { return string(s) == "2" }

func TestTurn(t *testing.T) {
	g := NewTurn(t, tally{}, Setup("tally", []string{"mia", "ziv"}, 0))
	if seq, err := g.Play(1, []byte("add")); err != nil || seq != 2 {
		t.Fatal(seq, err)
	}
	if _, err := g.Play(0, []byte("jump")); err == nil || err.Error() != "tally: unknown move" {
		t.Fatal("refusal:", err)
	}
	g.Play(0, []byte("add"))
	if done, result := g.Over(); !done || string(result) != "2" {
		t.Fatal(done, string(result))
	}
	g.Replay()
}

type steps struct{}

func (steps) TPS() int { return 60 }
func (steps) NewMatch(s game.MatchSetup) (game.RealtimeMatch[int, bool, string], error) {
	return &stepsMatch{}, nil
}

type stepsMatch struct{ n int }

func (m *stepsMatch) Step(in map[game.SeatID]bool) (int, []string) {
	if in[0] {
		m.n++
		return m.n, []string{"step"}
	}
	return m.n, nil
}
func (m *stepsMatch) Away(game.SeatID)     {}
func (m *stepsMatch) Back(game.SeatID)     {}
func (m *stepsMatch) Over() (bool, []byte) { return m.n >= 3, []byte("done") }

func TestRealtime(t *testing.T) {
	r := NewRealtime[int, bool, string](t, steps{}, Setup("steps", []string{"mia"}, 2))
	r.Run(5, nil)
	if r.State != 0 || r.Frame != 5 {
		t.Fatal(r.State, r.Frame)
	}
	result := r.RunUntilOver(10, func(int) map[game.SeatID]bool { return map[game.SeatID]bool{0: true} })
	if string(result) != "done" || r.State != 3 || !slices.Equal(r.Seen, []string{"step", "step", "step"}) {
		t.Fatal(string(result), r.State, r.Seen)
	}
}
