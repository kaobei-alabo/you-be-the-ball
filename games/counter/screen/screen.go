// Package screen is the counter's screen, apart from its rules so that
// programs using only the rules (the CLI) do not need Ebitengine.
package screen

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/kaobei-alabo/you-be-the-ball/games/counter"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
)

// Game is the counter as the app registers it.
func Game() shell.Game { return shell.Turn(counter.Info, counter.Game{}, New) }

// View shows the counter; Space adds one.
type View struct {
	m    shell.Match
	play shell.TurnPlay
	last string // the outcome of this player's last move
}

// New is the counter's screen for a match.
func New(m shell.Match, p shell.TurnPlay) (shell.TurnView, error) {
	return &View{m: m, play: p}, nil
}

func (v *View) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		v.play.Play([]byte("inc"))
	}
	for _, r := range v.play.Results() {
		if r.Err != nil {
			v.last = r.Err.Error()
		} else {
			v.last = fmt.Sprint("counted at step ", r.Seq)
		}
	}
	return nil
}

func (v *View) Draw(dst *ebiten.Image) {
	ebitenutil.DebugPrint(dst, fmt.Sprintf("counter = %s\nSpace: +1   ESC: menu\n%s", v.play.State(), v.last))
}
