package screen

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/counter"
)

func TestTheCounterRegisters(t *testing.T) {
	g := Game()
	if err := g.Info.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestTheCounterReplays(t *testing.T) {
	g := gametest.NewTurn(t, counter.Game{}, gametest.Setup("counter", []string{"mia", "ziv"}, 0))
	for i := range 5 {
		if _, err := g.Play(game.SeatID(i%2), []byte("inc")); err != nil {
			t.Fatal(err)
		}
	}
	g.Replay()
}
