package main

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
)

// TestBotsFlags: -bots marks the last seats as the room's computer seats
// and keeps the shown seat a person; -strength takes 電腦強度's choices.
func TestBotsFlags(t *testing.T) {
	cases := []struct {
		seats, bots int
		as, str     string
		ok          bool
	}{
		{6, 5, "host", "簡單", true},
		{6, 5, "host", "普通", true},
		{2, 1, "host", "簡單", true},
		{6, 6, "host", "簡單", false},
		{6, 5, "guest", "簡單", false},
		{6, 4, "guest", "普通", true},
		{4, 1, "host", "困難", false},
	}
	for _, c := range cases {
		err := checkBots(opts{seats: c.seats, bots: c.bots, as: c.as, strength: c.str})
		if (err == nil) != c.ok {
			t.Errorf("%d seats, -bots %d, -as %s, -strength %s: error %v", c.seats, c.bots, c.as, c.str, err)
		}
		if err != nil {
			continue
		}
		s := setupFor(c.seats, c.bots, 1)
		if err := s.Validate(); err != nil {
			t.Fatal(err)
		}
		if got := len(s.Seats) - len(s.Humans()); got != c.bots {
			t.Errorf("%d computer seats, want %d", got, c.bots)
		}
	}
}

// TestStrengthInTheSetup: -strength reaches the setup's 電腦強度, so the
// line-up and the result card say the strength the computer players play.
func TestStrengthInTheSetup(t *testing.T) {
	for i, name := range bot.StrengthChoices {
		s := withStrength(setupFor(6, 5, 1), name)
		if foes, _, has := bot.Strengths(s); foes != i || !has {
			t.Errorf("-strength %s: the setup says %d (computer seats %v)", name, foes, has)
		}
	}
}
