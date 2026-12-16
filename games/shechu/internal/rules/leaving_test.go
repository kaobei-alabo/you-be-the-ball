package rules

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestLeavingInThePicture: a wave on its way out of its 總公司 travels
// with the record's Fade bit (Leaving), so a guest can draw it apart from
// the picture alone, and the bit clears once it reaches its clear line;
// the record stays 8 bytes.
func TestLeavingInThePicture(t *testing.T) {
	r := start(t, New(Picks(kit.CharSales, kit.CharManager)), players(2))
	toFight(t, r)
	sawOut, sawClear := false, false
	for range 15 * 60 {
		stepSolid(t, r, nil)
		p := r.State
		if len(p.Minions) != p.NMinions()*unitRecBytes || unitRecBytes != 8 {
			t.Fatalf("%d bytes for %d minions", len(p.Minions), p.NMinions())
		}
		for i := range p.NMinions() {
			u := p.Minion(i)
			if u.Leaving() {
				sawOut = true
			} else if sawOut {
				sawClear = true
			}
			if u.Leaving() != u.Fade || (u.Kind != world.KindDispatch && u.Kind != world.KindTemp) {
				t.Fatalf("record %+v", u)
			}
		}
	}
	if !sawOut || !sawClear {
		t.Errorf("leaving seen %v, cleared seen %v", sawOut, sawClear)
	}
}
