package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// The M3 lines of the HUD model: the ability slots (cooldown seconds, the
// locked ability 3, a refused press, coming ready), every 社畜's shield
// for the bars, your statuses and the kit card. fxState fills them,
// because the flashes live on the render clock with the effects.

// hud fills h's M3 lines at render clock r from your 社畜 in the newest
// picture (own), every seat's (heroes, for the shields) and whether X is
// held (card).
func (s *fxState) hud(h *HUDModel, r float64, own rules.HeroPic, heroes []rules.HeroPic, card bool) {
	s.reset()
	s.orientHUD(h, r, card)
	h.Card = card && own.Char >= 0
	h.Status, h.Shield = own.Status, int32(max(own.Shield, 0))
	for i := range h.Shields {
		h.Shields[i] = 0
		if i < len(heroes) {
			h.Shields[i] = int32(max(heroes[i].Shield, 0))
		}
	}
	if own.Char < 0 || int(own.Char) >= kit.NChars {
		h.Slots = [3]SlotModel{}
		return
	}
	ch := kit.Get(kit.CharID(own.Char))
	for k := range h.Slots {
		cd := own.CD[k]
		if cd == 0 && s.lastCD[k] > 0 {
			s.ready[k] = r
		}
		s.lastCD[k] = cd
		// HeroPic.CD is tenths up to 20 s, whole seconds above, and
		// rules.CDLocked for an ability 3 not yet open: CDSecs reads it.
		h.Slots[k] = SlotModel{Name: ch.Ab[k].Name, CD: float32(max(rules.CDSecs(cd), 0)), Full: float32(ch.Ab[k].CD),
			Locked: cd == rules.CDLocked || (k == 2 && own.Lvl < SlotLockLevel), Free: own.Flags&rules.HeroFreeCast != 0 && k < 2,
			NoTarget: flash(s.noTgt[k], r, NoTargetSecs), Fresh: flash(s.ready[k], r, FreshSecs),
			Recast: own.Flags&rules.HeroRecast != 0 && RecipeOf(ch.ID, k).LastKind == rules.ZoneKindMarker}
	}
}

// flash is 1 at tick t0 fading to 0 over secs, 0 when t0 < 0 or past.
func flash(t0, r float64, secs float64) float32 {
	if t0 < 0 {
		return 0
	}
	age := (r - t0) / tps
	if age < 0 || age >= secs {
		return 0
	}
	return float32(1 - age/secs)
}
