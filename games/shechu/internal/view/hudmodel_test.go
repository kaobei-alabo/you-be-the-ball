package view

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestCardOf: the result card reads the result's teams, reason, seats and
// MVP, takes names by seat, and survives a short name list or no seats.
func TestCardOf(t *testing.T) {
	r, err := rules.DecodeResult([]byte(`{"winner":"red","reason":"lights","seconds":1200,"mvp":1,
		"teams":["blue","red"],"seats":[{"seat":0,"char":2,"team":"blue","kills":1,"deaths":3,"level":6},
		{"seat":1,"char":40,"team":"red","kills":3,"deaths":1,"level":8}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		r     rules.Result
		names []string
		check func(ResultCard) bool
	}{
		{"teams and reason", r, []string{"mia", "ziv"}, func(c ResultCard) bool {
			return c.Winner == world.TeamRed && c.Reason == rules.EndLights && c.Seconds == 1200 && c.MVP == 1
		}},
		{"rows", r, []string{"mia", "ziv"}, func(c ResultCard) bool {
			return len(c.Rows) == 2 && c.Rows[0].Name == "mia" && c.Rows[1].Team == world.TeamRed &&
				c.Rows[0].Char == kit.CharSales && c.Rows[1].Level == 8 && c.Rows[0].Deaths == 3
		}},
		{"a char out of range is clamped", r, nil, func(c ResultCard) bool { return c.Rows[1].Char == kit.NChars-1 }},
		{"missing names are blank", r, []string{"mia"}, func(c ResultCard) bool { return c.Rows[1].Name == "" }},
		{"no seats, no MVP", rules.Result{Winner: "", Reason: "draw"}, nil, func(c ResultCard) bool {
			return c.Winner == world.TeamNeutral && c.Reason == rules.EndDraw && c.MVP == -1
		}},
	} {
		if got := CardOf(c.r, c.names, 0); !c.check(got) {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

// TestSamplesAreWhole: the example values cover what the HUD must show —
// every building state, a locked building, a hit ring, a 0 number, your
// own 社畜, a pick with taken and free cards, a result with an MVP.
func TestSamplesAreWhole(t *testing.T) {
	f := SampleFrame(false)
	var states [4]bool
	locked, hit := false, false
	for _, b := range f.Bldg {
		states[b.State] = true
		locked = locked || b.Locked
		hit = hit || b.Hit
	}
	zero := false
	for _, n := range f.Numbers {
		zero = zero || n.N == 0
	}
	if states != [4]bool{true, true, true, true} || !locked || !hit || !zero || f.Own < 0 || !f.Units[f.Own].Mine {
		t.Errorf("the sample frame misses a case: states %v locked %v hit %v zero %v", states, locked, hit, zero)
	}
	p := SamplePick(true)
	taken := 0
	for _, s := range p.Seats {
		if s.Locked {
			taken++
		}
		if s.Name != LongName {
			t.Error("long names not used")
		}
	}
	if len(p.Seats) != 6 || taken == 0 || taken == 6 {
		t.Errorf("the sample pick has %d seats, %d locked", len(p.Seats), taken)
	}
	if c := SampleCard(false); c.MVP < 0 || len(c.Rows) != 6 {
		t.Errorf("the sample card: %+v", c)
	}
}
