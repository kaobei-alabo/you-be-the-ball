// Package screen is the counter's screen, apart from its rules so that
// programs using only the rules (the CLI) do not need Ebitengine.
package screen

import (
	"fmt"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/counter"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Game is the counter as the app registers it.
func Game() shell.Game { return shell.Turn(counter.Info, counter.Game{}, New) }

// View shows the counter; Confirm (Space or Enter) adds one. It draws with
// the app's fonts and keys (shell/ui), as any game may.
type View struct {
	m    shell.Match
	play shell.TurnPlay
	last string // the outcome of this player's last move
}

// New is the counter's screen for a match.
func New(m shell.Match, p shell.TurnPlay) (shell.TurnView, error) {
	return &View{m: m, play: p}, nil
}

func (v *View) Update(in ui.Input) error {
	if in.Is(ui.Confirm) {
		v.play.Play([]byte("inc"))
	}
	for _, r := range v.play.Results() {
		if r.Err != nil {
			v.last = r.Err.Error()
		} else {
			v.last = fmt.Sprintf("第 %d 步", r.Seq)
		}
	}
	return nil
}

func (v *View) Draw(dst *ebiten.Image) {
	dst.Fill(ui.ColBack)
	ui.Text(dst, counter.Info.Name, ui.ScreenW/2, 48, ui.Style{Face: ui.Title(), Color: ui.ColGold, Align: ui.AlignCenter})
	c := counter.Count(v.play.State())
	ui.Text(dst, strconv.Itoa(c.N), ui.ScreenW/2, 160, ui.Style{Face: ui.Scaled(ui.Font(), 4), Align: ui.AlignCenter})
	if c.Target > 0 {
		goal, col := fmt.Sprintf("目標 %d", c.Target), ui.ColDim
		if c.Done() {
			goal, col = "達到目標！", ui.ColGold
		}
		ui.Text(dst, goal, ui.ScreenW/2, 240, ui.Style{Color: col, Align: ui.AlignCenter})
	}
	ui.Text(dst, v.last, ui.ScreenW/2, 280, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	ui.DrawHints(dst, ui.Hint{Key: ui.KeyConfirm, Does: "加一"}, ui.Hint{Key: ui.KeyEsc, Does: "選單"})
}
