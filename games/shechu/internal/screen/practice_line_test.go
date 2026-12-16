package screen

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// TestPracticeLine: the line-up and the result card say how hard the
// computer players play, the teammates' strength too when it differs,
// and nothing in a room of people only.
func TestPracticeLine(t *testing.T) {
	cases := []struct {
		name   string
		people []string
		bots   int
		str    int
		want   string
	}{
		{"practice at 簡單", []string{"me"}, 5, bot.StrengthEasy, "對手電腦：簡單　隊友電腦：普通"},
		{"practice at 普通", []string{"me"}, 5, bot.StrengthNormal, "電腦強度：普通"},
		{"two people, one each side", []string{"a", "b"}, 4, bot.StrengthEasy, "電腦強度：簡單"},
		{"people only", []string{"a", "b"}, 0, bot.StrengthEasy, ""},
	}
	for _, k := range cases {
		s := gametest.Setup(rules.Info.ID, k.people, k.bots)
		s.Options = game.Options{bot.OptStrength: k.str}
		if got := practiceLine(s); got != k.want {
			t.Errorf("%s: %q, want %q", k.name, got, k.want)
		}
	}
}
