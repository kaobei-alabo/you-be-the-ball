package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

// regenT is a fight scene with regeneration on: seat 0 the 社畜 under
// test, at 宵夜圓環 (far from every heal), seat 1 its foe far off.
func regenT(t *testing.T, c kit.CharID) *State {
	t.Helper()
	foe := kit.CharDesigner
	if c == foe {
		foe = kit.CharManager
	}
	s := fightT(t, 0, c, foe)
	s.noRegen = false
	put(t, s, 0, centre)
	return s
}

// setLevel puts h at level lvl with its most health for that level.
func setLevel(h *Hero, lvl int) {
	h.Level = int32(lvl)
	h.MaxHP = kit.Get(h.Char).HPAt(lvl)
}

// TestRegeneration: every 社畜 regains its kit's regeneration by itself,
// exactly (design.md "Health regeneration"): over 10 s a tank 主管 6.0
// HP/s at level 1 (60 HP) and 6.0 + 4 × 0.6 at level 5 (84); a ranged
// 設計師 2.4 at level 1 (24) and 2.4 + 7 × 0.25 at level 8 (41.5: the
// half HP waits in the fixed-point count, so 41 shows and nothing is lost);
// 業務 0.45 a level (4.5 + 2 × 0.45 = 5.4 at level 3: 54). It is no
// healing stat and makes no EvHeal (no floating number).
func TestRegeneration(t *testing.T) {
	for _, c := range []struct {
		name string
		char kit.CharID
		lvl  int
		want float64 // HP gained in 10 s, as shown
	}{
		{"主管 tank, level 1", kit.CharManager, 1, 60},
		{"主管 tank, level 5", kit.CharManager, 5, 84},
		{"設計師 ranged, level 1", kit.CharDesigner, 1, 24},
		{"設計師 ranged, level 8", kit.CharDesigner, 8, 41},
		{"業務, level 3", kit.CharSales, 3, 54},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := regenT(t, c.char)
			h := &s.Heroes[0]
			setLevel(h, c.lvl)
			h.HP = 100
			for _, e := range hold(t, s, [6]Keys{}, 10*TPS) {
				if e.K == EvHeal {
					t.Fatalf("regeneration made an EvHeal: %+v", e)
				}
			}
			if got := h.HP - 100; got != c.want {
				t.Errorf("gained %v HP in 10 s, want %v", got, c.want)
			}
			if h.Stats.Healing != 0 {
				t.Errorf("regeneration counted as %v healing", h.Stats.Healing)
			}
		})
	}
	t.Run("fractions add up over 20 s", func(t *testing.T) {
		s := regenT(t, kit.CharDesigner)
		h := &s.Heroes[0]
		setLevel(h, 8) // 4.15 HP/s
		h.HP = 100
		hold(t, s, [6]Keys{}, 20*TPS)
		if h.HP != 183 || h.Regen != 0 {
			t.Errorf("HP %v (count %d) after 20 s at 4.15 HP/s, want 183 and 0", h.HP, h.Regen)
		}
	})
}

// TestRegenerationStops: none at full health (and nothing banked there to
// spill over later), never above the most health, none while dead or
// away, and it stacks with the 總公司's 8% a second.
func TestRegenerationStops(t *testing.T) {
	t.Run("at full health", func(t *testing.T) {
		s := regenT(t, kit.CharManager)
		h := &s.Heroes[0]
		hold(t, s, [6]Keys{}, 10*TPS)
		if h.HP != h.MaxHP || h.Regen != 0 {
			t.Errorf("HP %v of %v, count %d", h.HP, h.MaxHP, h.Regen)
		}
		h.HP = h.MaxHP - 1
		hold(t, s, [6]Keys{}, 10*TPS)
		if h.HP != h.MaxHP {
			t.Errorf("HP %v above or below the most %v", h.HP, h.MaxHP)
		}
	})
	t.Run("while dead", func(t *testing.T) {
		s := regenT(t, kit.CharManager)
		h := &s.Heroes[0]
		kill(s, 0, 1)
		stepT(t, s, [6]Keys{})
		hold(t, s, [6]Keys{}, int(h.Respawn)-1)
		if !h.Dead || h.HP != 0 || h.Regen != 0 {
			t.Errorf("dead: HP %v, count %d, dead %v", h.HP, h.Regen, h.Dead)
		}
	})
	t.Run("stacks with the 總公司", func(t *testing.T) {
		s := regenT(t, kit.CharManager)
		h := &s.Heroes[0]
		teleport(s, 0, s.homeOf(0))
		h.HP = 100
		hold(t, s, [6]Keys{}, TPS)
		if want := 100 + 0.08*1100 + 6; !near(h.HP, want) {
			t.Errorf("HP %v after 1 s at home, want %v", h.HP, want)
		}
	})
}
