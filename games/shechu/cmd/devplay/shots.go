package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// shotAt is when one screenshot is due: a time of match play from the
// first host tick, or a time into a phase ("pick+3s", "fight+40s",
// "ending+7s"), or "result" for the dismissable result after the match.
type shotAt struct {
	label  string
	phase  rules.Phase
	byName bool // relative to the phase's first picture
	result bool
	at     time.Duration
}

// phaseNames are the phases -shot-at may name.
var phaseNames = map[string]rules.Phase{
	"gather": rules.PhaseGather, "pick": rules.PhasePick, "lineup": rules.PhaseLineup,
	"countdown": rules.PhaseCountdown, "fight": rules.PhaseFight, "ending": rules.PhaseEnding,
}

// parseShot reads one -shot-at item.
func parseShot(s string) (shotAt, error) {
	s = strings.TrimSpace(s)
	if s == "result" {
		return shotAt{label: s, result: true}, nil
	}
	name, off, rel := strings.Cut(s, "+")
	if ph, ok := phaseNames[name]; ok {
		d := time.Duration(0)
		if rel {
			var err error
			if d, err = time.ParseDuration(off); err != nil {
				return shotAt{}, fmt.Errorf("-shot-at %q: %w", s, err)
			}
		}
		return shotAt{label: strings.ReplaceAll(s, "+", "-"), phase: ph, byName: true, at: d}, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return shotAt{}, fmt.Errorf("-shot-at %q: a time (12s), a phase and time (fight+30s) or result: %w", s, err)
	}
	return shotAt{label: fmt.Sprintf("%06.2fs", d.Seconds()), at: d}, nil
}

// due is whether the shot should be taken now: the host has stepped ticks,
// the window has run afterOver frames since the match ended (0: not yet;
// the host steps no more then), and phaseAt tells when a phase began.
func (s shotAt) due(ticks, tps, afterOver int, phaseAt func(rules.Phase) (int, bool)) bool {
	at := int(s.at.Seconds() * float64(tps))
	switch {
	case s.result:
		return afterOver >= max(tps/2, 1) // the result has been on screen a moment
	case s.byName:
		t, ok := phaseAt(s.phase)
		return ok && ticks >= t+at
	}
	return ticks >= at
}
