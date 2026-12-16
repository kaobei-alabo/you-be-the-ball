package party

import (
	"fmt"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
)

// teams is a real-time game of two even teams: 2, 4 or 6 seats, no computer.
// teamBots is one whose empty seats the computer fills.
var (
	teamsInfo    = game.Info{ID: "teams", Name: "分隊遊戲", Version: "1", MinPlayers: 2, MaxPlayers: 6, PlayerStep: 2, Mode: game.Realtime}
	teamBotsInfo = game.Info{ID: "team-bots", Name: "分隊電腦遊戲", Version: "1", MinPlayers: 2, MaxPlayers: 6, PlayerStep: 2, Bots: true, Mode: game.Realtime}
)

func init() {
	for _, info := range []game.Info{teamsInfo, teamBotsInfo} {
		shell.Register(shell.Realtime[int, noInput, int](info, still{}, func(shell.Match) (shell.RealtimeView[int, noInput, int], error) {
			return stillView{}, nil
		}))
	}
}

func withBots(s session.State, n int) session.State { s.Bots = n; return s }

// room is a state of n members, none of them away, with id chosen.
func room(id string, n int) session.State {
	s := session.State{Host: "p0", Game: id}
	for i := range n {
		s.Members = append(s.Members, session.Member{Peer: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("P%d", i)})
	}
	return s
}

func TestAnEvenGameSaysSoBeforeStarting(t *testing.T) {
	a := newApp(t, &board{})
	for name, c := range map[string]struct {
		s    session.State
		want string
	}{
		"5 present":            {room(teamsInfo.ID, 5), "5 人上場（要雙數）"},
		"6 present":            {room(teamsInfo.ID, 6), "6 人上場"},
		"7 present: 6 play":    {room(teamsInfo.ID, 7), "6 人上場"},
		"3 picked of 7":        {func() session.State { s := room(teamsInfo.ID, 7); s.Picked = []string{"p0", "p1", "p2"}; return s }(), "3 人上場（要雙數）"},
		"3 at a game any size": {room(stillInfo.ID, 3), "3 人上場"},
		// Counted as the room counts: the computer fills in to the least.
		"1 alone, filled to 2":  {room(teamBotsInfo.ID, 1), "1 人上場"},
		"1 and 2 computers":     {withBots(room(teamBotsInfo.ID, 1), 2), "1 人 + 電腦 2（要雙數）"},
		"3 and 1 computer":      {withBots(room(teamBotsInfo.ID, 3), 1), "3 人 + 電腦 1"},
		"3 computers, unwanted": {withBots(room(teamsInfo.ID, 4), 3), "4 人上場"},
	} {
		if got := startSummary(c.s, a); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	if got, want := refusal(session.ErrPlayerStep), "還不能開始：人數要能平分（雙數）"; got != want {
		t.Errorf("refusal %q, want %q", got, want)
	}
}

func TestTheHeaderListsEvenCounts(t *testing.T) {
	for _, c := range []struct {
		info game.Info
		want string
	}{
		{teamsInfo, "分隊遊戲 · 2、4、6 人"},
		{stillInfo, "即時遊戲 · 2–4 人"},
		{pairInfo, "兩人遊戲 · 2–2 人"},
	} {
		if got := fmt.Sprintf(LobbyGameCountsFmt, c.info.Name, playerCounts(c.info)); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}
