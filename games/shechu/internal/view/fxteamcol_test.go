package view

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Red and blue mean the teams (architecture 6.7): an effect that is not
// tinted by its caster's team must not use a colour that reads as one.

// hsvOf is c's hue (degrees), saturation and value (0..1).
func hsvOf(c color.NRGBA) (h, s, v float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := max(r, g, b), min(r, g, b)
	if mx == 0 {
		return 0, 0, 0
	}
	d := mx - mn
	s, v = d/mx, mx
	switch {
	case d == 0:
		return 0, s, v
	case mx == r:
		h = math.Mod((g-b)/d, 6)
	case mx == g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, v
}

// teamHueGap is how near in hue (degrees) to each team's ring colour a
// bright, coloured effect colour may not come: wider for blue, whose cyans
// and sky blues all read as the blue team at night; narrower for red,
// whose neighbours (orange, peach) read as warm light, not as a team.
var teamHueGap = [2]float64{world.TeamBlue: 25, world.TeamRed: 17}

// readsAsTeam is whether c, bright and coloured enough to be seen as a
// colour, has a hue within teamHueGap of team t's ring.
func readsAsTeam(c color.NRGBA, t world.Team) bool {
	h, s, v := hsvOf(c)
	th, _, _ := hsvOf(teamCol(t))
	gap := math.Abs(h - th)
	gap = min(gap, 360-gap)
	return s >= 0.3 && v >= 0.5 && gap < teamHueGap[t]
}

// TestEffectsKeepOffTheTeamColours: no part of any cast, status or lasting
// look that is not team-tinted has a colour that reads as blue or red,
// and neither does the carpet under the 董事長立牌 (a big ground decal
// beside a team ring).
func TestEffectsKeepOffTheTeamColours(t *testing.T) {
	check := func(name string, p *FxPart) {
		if p.Team {
			return
		}
		for _, c := range []color.NRGBA{p.Col, p.Col2} {
			for _, tm := range []world.Team{world.TeamBlue, world.TeamRed} {
				if c.A != 0 && readsAsTeam(c, tm) {
					t.Errorf("%s: colour %02x%02x%02x reads as team %d", name, c.R, c.G, c.B, tm)
				}
			}
		}
	}
	for c := range kit.CharID(kit.NChars) {
		for k := range 3 {
			r := RecipeOf(c, k)
			for st, parts := range r.Stages {
				for i := range parts {
					check(fmt.Sprintf("%s stage %d", kit.Get(c).Ab[k].Name, st), &parts[i])
				}
			}
			for i := range r.Lasting {
				check(kit.Get(c).Ab[k].Name+" lasting", &r.Lasting[i])
			}
		}
	}
	for j := range statusList {
		for i := range statusList[j].Parts {
			check(fmt.Sprintf("status look %d", j), &statusList[j].Parts[i])
		}
	}
	for _, tm := range []world.Team{world.TeamBlue, world.TeamRed} {
		if readsAsTeam(fxCarpet, tm) {
			t.Errorf("the carpet reads as team %d", tm)
		}
	}
}
