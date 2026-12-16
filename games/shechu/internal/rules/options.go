package rules

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

// Option keys and their choices (design.md "Flow").
const (
	OptTeams = "teams" // 分隊
	OptPick  = "pick"  // 選角時間
	OptPace  = "pace"  // 節奏
	// OptStrength is 電腦強度, read by package bot (its OptStrength, which
	// a bot test checks against this one); the rules themselves ignore it.
	OptStrength = "strength"
)

// The choices of OptTeams, in order.
const (
	TeamsAlternate = iota // 輪流: by seat parity
	TeamsHalves           // 前後: first half blue
	TeamsRandom           // 隨機: a seeded balanced shuffle
)

// pickTimes are OptPick's choices, in order. The labels the lobby shows
// are made from them, so a label and the time the match uses cannot drift.
var pickTimes = [...]kit.Sec{20, 30, 45}

// pickLabels are pickTimes as the lobby shows them: 「20 秒」 ….
func pickLabels() []string {
	out := make([]string, len(pickTimes))
	for i, s := range pickTimes {
		out[i] = fmt.Sprintf("%d 秒", int(s))
	}
	return out
}

func options() []game.Option {
	return []game.Option{
		{Key: OptTeams, Label: "分隊", Choices: []string{"輪流", "前後", "隨機"}},
		{Key: OptPick, Label: "選角時間", Choices: pickLabels()},
		{Key: OptPace, Label: "節奏", Choices: []string{"標準", "加班"}},
		{Key: OptStrength, Label: "電腦強度", Choices: []string{"簡單", "普通"}}, // default 0: 簡單
	}
}
