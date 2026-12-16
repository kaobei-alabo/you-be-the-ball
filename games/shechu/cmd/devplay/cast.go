package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// The cast: which 社畜 each scripted seat picks. -pick names them in seat
// order (seat 0 first, by job name or number); the seats it does not name
// take the six 社畜 that have their real models in M2, then the others.

// defaultCast is the order the unnamed seats pick in.
var defaultCast = []kit.CharID{kit.CharSales, kit.CharEngineer, kit.CharManager, kit.CharAccount,
	kit.CharService, kit.CharIntern, kit.CharGeneral, kit.CharDesigner, kit.CharHR, kit.CharPM,
	kit.CharLegal, kit.CharMarketing, kit.CharSecretary, kit.CharAuditor}

// castOf is one different 社畜 per seat: -pick's, then defaultCast's.
func castOf(pick string, seats int) ([]kit.CharID, error) {
	var out []kit.CharID
	taken := map[kit.CharID]bool{}
	if pick != "" {
		for _, f := range strings.Split(pick, ",") {
			c, err := charNamed(strings.TrimSpace(f))
			if err != nil {
				return nil, err
			}
			if taken[c] {
				return nil, fmt.Errorf("-pick: %s twice (a 社畜 is taken once per match)", kit.Get(c).Name)
			}
			taken[c] = true
			out = append(out, c)
		}
	}
	if len(out) > seats {
		return nil, fmt.Errorf("-pick names %d 社畜 for %d seats", len(out), seats)
	}
	for _, c := range defaultCast {
		if len(out) == seats {
			break
		}
		if !taken[c] {
			taken[c] = true
			out = append(out, c)
		}
	}
	return out, nil
}

// charNamed is the 社畜 called s: its job name (業務), its key, or its number.
func charNamed(s string) (kit.CharID, error) {
	if n, err := strconv.Atoi(s); err == nil && n >= 0 && n < kit.NChars {
		return kit.CharID(n), nil
	}
	for i := range kit.NChars {
		if c := kit.Get(kit.CharID(i)); c.Name == s || strings.EqualFold(c.Key, s) {
			return c.ID, nil
		}
	}
	return 0, fmt.Errorf("-pick: no 社畜 called %q", s)
}

// pickThen is a scripted seat: on the pick screen it waits wait frames,
// then moves its cursor to its 社畜 and locks it (through the real Pick
// phase, a press at a time: patientPicker); then it plays as d.
func pickThen(c kit.CharID, wait int, d devdrive.Driver) devdrive.Driver {
	return &picking{pick: patientPicker(c), then: d, wait: wait}
}

type picking struct {
	pick, then devdrive.Driver
	wait       int // frames of the Pick phase to wait before picking
}

func (p *picking) Next(pic *rules.Picture, me game.SeatID) rules.Input {
	if pic != nil && pic.Phase <= rules.PhaseLineup {
		if pic.Phase == rules.PhasePick && p.wait > 0 {
			p.wait--
			return rules.Input{}
		}
		return p.pick.Next(pic, me)
	}
	return p.then.Next(pic, me)
}
