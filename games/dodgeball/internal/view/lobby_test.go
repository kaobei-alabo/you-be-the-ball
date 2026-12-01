package view

import (
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

func TestLobbyCardsFitScreen(t *testing.T) {
	for n := 1; n <= 13; n++ {
		cards := LobbyCards(n)
		if len(cards) != n {
			t.Fatalf("n=%d: got %d cards", n, len(cards))
		}
		for i, c := range cards {
			r := c.Rect
			if r.X < 0 || r.Y < 0 || r.X+r.W > sim.ScreenW || r.Y+r.H > LobbyCardsBottom {
				t.Errorf("n=%d card %d outside the card area: %+v", n, i, r)
			}
			p := c.Portrait
			if p.X < r.X || p.X+LobbyPortraitPx > r.X+r.W || p.Y < r.Y || p.Y+LobbyPortraitPx > r.Y+r.H {
				t.Errorf("n=%d card %d portrait outside its card", n, i)
			}
			for j := 0; j < i; j++ {
				if overlaps(r, cards[j].Rect) {
					t.Errorf("n=%d cards %d and %d overlap", n, j, i)
				}
			}
		}
	}
}

func overlaps(a, b sim.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func TestLobbyCardRows(t *testing.T) {
	tests := []struct {
		n    int
		rows [][]int // card indices per row
	}{
		{2, [][]int{{0, 1}}},
		{7, [][]int{{0, 1, 2, 3, 4, 5, 6}}},
		{8, [][]int{{0, 1, 2, 3}, {4, 5, 6, 7}}},
		{13, [][]int{{0, 1, 2, 3, 4, 5, 6}, {7, 8, 9, 10, 11, 12}}},
	}
	for _, tt := range tests {
		cards := LobbyCards(tt.n)
		for ri, row := range tt.rows {
			y := cards[row[0]].Rect.Y
			for k, idx := range row {
				c := cards[idx].Rect
				if c.Y != y {
					t.Errorf("n=%d row %d: card %d not on the row's y", tt.n, ri, idx)
				}
				if k > 0 && c.X <= cards[row[k-1]].Rect.X {
					t.Errorf("n=%d row %d: cards not left to right", tt.n, ri)
				}
			}
			// each row is centred on the screen
			first, last := cards[row[0]].Rect, cards[row[len(row)-1]].Rect
			if l, r := first.X, sim.ScreenW-(last.X+last.W); l-r > 1 || r-l > 1 {
				t.Errorf("n=%d row %d off-centre: left %v right %v", tt.n, ri, l, r)
			}
		}
		if len(tt.rows) == 2 && cards[tt.rows[1][0]].Rect.Y <= cards[0].Rect.Y {
			t.Errorf("n=%d second row not below the first", tt.n)
		}
	}
}

func TestLobbyCardsEmpty(t *testing.T) {
	if got := LobbyCards(0); len(got) != 0 {
		t.Errorf("0 seats gave %d cards", len(got))
	}
}

func TestLobbyRowsBelowCards(t *testing.T) {
	if LobbyRowY(0) < LobbyCardsBottom {
		t.Error("settings rows overlap the card area")
	}
	if LobbyRowY(LobbyRowCount-1)+LobbyRowPitch > LobbyButtonY || LobbyButtonY+24 > LobbyHintY {
		t.Error("rows, buttons and hint must stack without overlap")
	}
	if LobbyHintY+FontPx > sim.ScreenH {
		t.Error("hint is off screen")
	}
}

func TestStepBallSpeed(t *testing.T) {
	tests := []struct {
		name   string
		from   float64
		dir    int
		want   float64
		wantOK bool
	}{
		{"up", 6, 1, 6.5, true},
		{"down", 6, -1, 5.5, true},
		{"at max", sim.MaxBallSpeed, 1, sim.MaxBallSpeed, false},
		{"at min", sim.MinBallSpeed, -1, sim.MinBallSpeed, false},
		{"into max", sim.MaxBallSpeed - 0.5, 1, sim.MaxBallSpeed, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := StepBallSpeed(sim.Rules{BallSpeed: tt.from, BallSlowdown: 1}, tt.dir)
			if ok != tt.wantOK || got.BallSpeed != tt.want || got.BallSlowdown != 1 {
				t.Errorf("got %+v %v, want speed %v %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestStepSlowdown(t *testing.T) {
	tests := []struct {
		name   string
		from   float64
		dir    int
		want   float64
		wantOK bool
	}{
		{"up", 1, 1, 1.25, true},
		{"down", 1, -1, 0.75, true},
		{"at zero", 0, -1, 0, false},
		{"at max", sim.MaxBallSlowdown, 1, sim.MaxBallSlowdown, false},
		{"into zero", 0.25, -1, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := StepSlowdown(sim.Rules{BallSpeed: 6, BallSlowdown: tt.from}, tt.dir)
			if ok != tt.wantOK || got.BallSlowdown != tt.want || got.BallSpeed != 6 {
				t.Errorf("got %+v %v, want slowdown %v %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestNextPreset(t *testing.T) {
	tests := []struct {
		name   string
		from   lobby.Difficulty
		dir    int
		want   lobby.Difficulty
		wantOK bool
	}{
		{"easy to normal", lobby.DiffEasy, 1, lobby.DiffNormal, true},
		{"normal to hard", lobby.DiffNormal, 1, lobby.DiffHard, true},
		{"hard is the right end", lobby.DiffHard, 1, lobby.DiffHard, false},
		{"easy is the left end", lobby.DiffEasy, -1, lobby.DiffEasy, false},
		{"hard to normal", lobby.DiffHard, -1, lobby.DiffNormal, true},
		{"custom steps left to hard", lobby.DiffCustom, -1, lobby.DiffHard, true},
		{"custom right is denied", lobby.DiffCustom, 1, lobby.DiffCustom, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := NextPreset(tt.from, tt.dir)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("got %v %v, want %v %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestLobbyNumberText(t *testing.T) {
	tests := []struct {
		fn   func(float64) string
		in   float64
		want string
	}{
		{SpeedText, 6, "6.0"},
		{SpeedText, 6.5, "6.5"},
		{SlowdownText, 1, "1.0"},
		{SlowdownText, 1.25, "1.25"},
		{SlowdownText, 0.5, "0.5"},
		{SlowdownText, 0, "0.0"},
	}
	for _, tt := range tests {
		if got := tt.fn(tt.in); got != tt.want {
			t.Errorf("text(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSeatLabel(t *testing.T) {
	tests := []struct {
		p    lobby.PlayerNo
		want string
	}{{0, "電腦"}, {1, "P1"}, {3, "P3"}}
	for _, tt := range tests {
		if got := SeatLabel(tt.p); got != tt.want {
			t.Errorf("SeatLabel(%d) = %q, want %q", tt.p, got, tt.want)
		}
	}
}

func TestLobbyPickArrowsFlankTheName(t *testing.T) {
	for _, n := range []int{2, 7, 13} {
		for i, c := range LobbyCards(n) {
			l, r := LobbyPickArrows(c)
			if l.Y != r.Y || l.Y < c.Name.Y || l.Y > c.Name.Y+c.Name.H {
				t.Errorf("n=%d card %d: arrows at y %v/%v outside the name line", n, i, l.Y, r.Y)
			}
			if l.X-PickArrowW/2 < c.Rect.X || r.X+PickArrowW/2 > c.Rect.Right() || r.X-l.X < c.Rect.W/2 {
				t.Errorf("n=%d card %d: arrows %v %v not at the card's sides %+v", n, i, l, r, c.Rect)
			}
		}
	}
}

func TestLobbyHintFollowsFocus(t *testing.T) {
	card, row, btn := LobbyHintFor(scene.LobbyCard), LobbyHintFor(scene.LobbyHeadCount), LobbyHintFor(scene.LobbyStart)
	if !strings.Contains(card, ui.HintPickChar) {
		t.Errorf("card hint %q should say how to pick a character", card)
	}
	if card == row || row == btn || card == btn {
		t.Errorf("hints should differ by focus: %q / %q / %q", card, row, btn)
	}
}
