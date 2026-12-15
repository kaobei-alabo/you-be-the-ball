package kit

import (
	"reflect"
	"testing"
)

func TestValidate(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLevelOf(t *testing.T) {
	for _, tc := range []struct{ xp, want int }{
		{0, 1}, {99, 1}, {100, 2}, {219, 2}, {220, 3}, {359, 3}, {360, 4}, {520, 5}, {700, 6}, {900, 7},
		{1119, 7}, {1120, 8}, {5000, 8},
	} {
		if got := LevelOf(tc.xp); got != tc.want {
			t.Errorf("LevelOf(%d) = %d, want %d", tc.xp, got, tc.want)
		}
	}
}

// TestGrowth: health and attack grow by one step per level above the
// first (design.md "Each level: more HP and attack").
func TestGrowth(t *testing.T) {
	for _, tc := range []struct {
		c       CharID
		lvl     int
		hp, dmg float64
	}{
		{CharManager, 1, 1100, 40}, {CharManager, 2, 1220, 44}, {CharManager, 8, 1100 + 7*120, 40 + 7*4},
		{CharIntern, 5, 640 + 4*62, 56 + 4*6}, {CharSecretary, 3, 680 + 2*60, 32 + 2*3},
		{CharAuditor, 0, 700, 56}, // below 1 counts as 1
	} {
		c := Get(tc.c)
		if hp, dmg := c.HPAt(tc.lvl), c.Atk.DmgAt(tc.lvl); hp != tc.hp || dmg != tc.dmg {
			t.Errorf("%s level %d: HP %v dmg %v, want %v %v", c.Name, tc.lvl, hp, dmg, tc.hp, tc.dmg)
		}
	}
}

// TestRiders pins every attack's rider to design.md's text, by hand.
func TestRiders(t *testing.T) {
	pct := func(p float64) []Effect { return []Effect{{Op: OpDamage, Pct: p}} }
	want := map[CharID][]Passive{
		CharSales:    {{Every: 3, Effects: []Effect{{Op: OpDamage, Base: 20, Lvl: 3}}}},
		CharGeneral:  {{If: CondMinion, Effects: pct(0.30)}},
		CharEngineer: {{Every: 4, Effects: []Effect{{Op: OpDoT, Class: ClassDebuff, Base: 24, Dur: 2}}}},
		CharPM:       {{Every: 3, Row: true, Effects: []Effect{{Op: OpSlow, Class: ClassSlow, Pct: 0.20, Dur: 1}}}},
		CharLegal: {{If: CondControlled, Effects: pct(0.30)},
			{If: CondInZone, InZone: CharLegal, ZoneAb: 2, Effects: pct(0.30)}},
		CharMarketing: {{Effects: []Effect{{Op: OpDamage, Pct: 0.05, Scale: ScaleCombo, Max: 0.25}}}},
		CharAuditor:   {{If: CondIsolated, Effects: []Effect{{Op: OpDamage, Pct: 0.25, R: 120}}}},
	}
	for _, c := range All() {
		if got := c.Atk.Passive; !reflect.DeepEqual(got, want[c.ID]) {
			t.Errorf("%s: riders %+v, want %+v", c.Name, got, want[c.ID])
		}
		if (c.Aura != nil) != (c.ID == CharHR) {
			t.Errorf("%s: aura %v", c.Name, c.Aura)
		}
	}
	if a := Get(CharHR).Aura; !reflect.DeepEqual(*a, Effect{Op: OpHeal, Who: WhoAllyHeroes, R: 80, Base: 4, Lvl: 0.5}) {
		t.Errorf("人資's aura %+v", *a)
	}
}
