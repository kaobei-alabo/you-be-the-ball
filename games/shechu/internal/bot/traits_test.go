package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

// TestEveryRowHasAUse pins what each of the 42 rows is read as. The uses
// come from the rows (traits.go), so a row changed in the kit shows up
// here as a changed use, to be looked at, rather than as a computer
// player that silently never presses it.
func TestEveryRowHasAUse(t *testing.T) {
	want := map[kit.CharID][3]use{
		kit.CharManager:   {useShield, useBuff, useFoeArea},
		kit.CharService:   {useFoeArea, useFoe, useFoeArea},
		kit.CharSales:     {useFoe, useBuff, useBuff},
		kit.CharGeneral:   {useFoe, useFoeArea, useFoeArea},
		kit.CharIntern:    {useFoe, useEscape, useFoe},
		kit.CharEngineer:  {useFoe, useFoe, useBuff},
		kit.CharAccount:   {useFoe, useBuff, useFoeArea},
		kit.CharDesigner:  {useFoe, useFoe, useFoe},
		kit.CharHR:        {useHeal, useFoe, useHeal},
		kit.CharPM:        {useFoe, useAllyBuff, useGlobal},
		kit.CharLegal:     {useFoe, useFoe, useFoe},
		kit.CharMarketing: {useFoe, useEscape, useFoe},
		kit.CharSecretary: {useCleanse, useAllyBuff, useSummon},
		kit.CharAuditor:   {useFoe, useFlagged, useFoe},
	}
	for c := range kit.CharID(kit.NChars) {
		tr := traitsOf(c)
		for k := range 3 {
			if tr[k].use == useNone {
				t.Errorf("%s ability %d (%s) has no use", kit.Get(c).Name, k+1, kit.Get(c).Ab[k].Name)
			}
			if w, ok := want[c]; ok && tr[k].use != w[k] {
				t.Errorf("%s ability %d (%s): use %d, want %d", kit.Get(c).Name, k+1, kit.Get(c).Ab[k].Name, tr[k].use, w[k])
			}
			if tr[k].r <= 0 && tr[k].use != useBuff && tr[k].use != useEscape && tr[k].use != useGlobal {
				t.Errorf("%s ability %d: no distance to use it at", kit.Get(c).Name, k+1)
			}
		}
	}
	if len(want) != kit.NChars {
		t.Errorf("the table pins %d 社畜, the kit has %d", len(want), kit.NChars)
	}
}

// TestTraitDetails checks the parts of a trait beyond its use on rows
// that show each one.
func TestTraitDetails(t *testing.T) {
	cases := []struct {
		name                          string
		c                             kit.CharID
		k                             int
		heroOnly, moves, line, windUp bool
		recast                        bool
	}{
		{"陌生開發 dashes on a clear line", kit.CharSales, 0, false, true, true, false, false},
		{"轉正機會 only on a 社畜", kit.CharIntern, 2, true, true, true, false, false},
		{"準時下班 dashes away, not at", kit.CharIntern, 1, false, false, false, false, false},
		{"全棟停電 winds up", kit.CharGeneral, 2, false, false, false, true, false},
		{"法院傳票 lands late", kit.CharLegal, 0, false, false, false, true, false},
		{"Logo 再大一點 grows", kit.CharDesigner, 2, true, false, false, true, false},
		{"限時動態 has a return", kit.CharMarketing, 1, false, false, false, false, true},
		{"突擊檢查 warps", kit.CharAuditor, 1, false, true, false, false, false},
	}
	for _, c := range cases {
		tr := traitsOf(c.c)[c.k]
		got := [5]bool{tr.heroOnly, tr.moves, tr.line, tr.windUp, tr.recast}
		if want := [5]bool{c.heroOnly, c.moves, c.line, c.windUp, c.recast}; got != want {
			t.Errorf("%s: heroOnly, moves, line, windUp, recast = %v, want %v", c.name, got, want)
		}
	}
}
