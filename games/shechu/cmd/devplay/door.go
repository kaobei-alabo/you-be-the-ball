package main

import (
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// door is -scene door: on the fight's first picture seat 0's 社畜 is put
// (through phys, so the hard rule holds) on red's 中路 door spot, where
// red's waves walk out of their 總公司, and kept at full health there; the
// camera follows it, so the screenshots show a wave coming out round an
// enemy 社畜 at the door (a ringless ghost nothing can hit until its clear
// line, then solid). As sim's TestHeroAtEnemyDoor, on screen.
func door() func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
	placed := false
	return func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
		s := rules.StateOf(m)
		if s == nil || p.Phase != rules.PhaseFight || s.NHeroes == 0 {
			return
		}
		h := &s.Heroes[0]
		if !placed {
			want := world.Get().WaveSlots[world.TeamRed][world.LaneMid][world.SlotTemp]
			at := s.Space.PlaceNear(world.LayerWalk, world.FootOf(world.KindHero), want, want)
			s.Space.Place(&h.Body, at, h.Body.Pos(), s.Tick)
			placed = true
		}
		h.HP = h.MaxHP
	}
}
