package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// heals is the healing part of step 3 of 4.3: every living 社畜 regenerates
// (its kit's Regen, regenerate); beside its own standing
// 總公司 a 社畜 regains 8% of its most health a second (the place to go back
// and heal, design.md); 人資's aura gives allied 社畜 within 80 px 4
// (+0.5 a level) a second. Both run every tick in seat order, a sixtieth at
// a time. A heal from a teammate makes an assist on the kills of the one
// healed for the next 5 s.
func (s *State) heals() {
	w := world.Get()
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if !h.inPlay() || h.HP <= 0 {
			continue
		}
		if !s.noRegen {
			h.regenerate()
		}
		hq := world.HQ(h.Team)
		if !s.Bldg[hq].Fallen && boxDist(h.Body.Pos(), w.Buildings[hq].Box) <= HQHealR {
			h.HP = min(h.MaxHP, h.HP+HQHealPct*h.MaxHP/TPS)
		}
	}
	for i := range s.NHeroes {
		if src := &s.Heroes[i]; src.inPlay() && src.HP > 0 {
			if a := kit.Get(src.Char).Aura; a != nil && a.Op == kit.OpHeal {
				s.aura(src, a)
			}
		}
	}
}

// aura is one 社畜's healing aura for this tick.
func (s *State) aura(src *Hero, a *kit.Effect) {
	per := (a.Base + a.Lvl*float64(src.Level-1)) / TPS
	at := src.Body.Pos()
	for j := range s.NHeroes {
		h := &s.Heroes[j]
		if h.Team != src.Team || !h.inPlay() || h.HP <= 0 || h.HP >= h.MaxHP || world.DistPx(at, h.Body.Pos()) > a.R {
			continue
		}
		to := min(h.MaxHP, h.HP+per)
		got := to - h.HP
		h.HP = to
		src.Stats.Healing += got
		if h != src {
			h.Helped[src.Seat] = s.Clock + Ticks(AssistTime)
		}
	}
}

// regenUnit is how many of the units Hero.Regen counts make one HP: one
// kit.RegenStep of regeneration (0.05 HP/s) adds exactly one unit a tick,
// so 1200 at 60 ticks a second.
const regenUnit = int32(TPS / kit.RegenStep)

// regenerate adds a tick of the 社畜's own regeneration (design.md "Health
// regeneration"): RegenAt(level) HP/s, counted in whole 1/1200 HP in
// Hero.Regen and moved into HP a whole HP at a time, so no fraction is
// lost and the sum over any time is exact; never above the most health (at
// full health the count starts again from 0). It is not healing done by
// anyone: no Stats.Healing, no EvHeal, no floating number.
func (h *Hero) regenerate() {
	if h.HP >= h.MaxHP {
		h.Regen = 0
		return
	}
	per := kit.Get(h.Char).RegenAt(int(h.Level)) / kit.RegenStep
	h.Regen += int32(per + 0.5)
	if whole := h.Regen / regenUnit; whole > 0 {
		h.HP = min(h.MaxHP, h.HP+float64(whole))
		h.Regen -= whole * regenUnit
	}
}
