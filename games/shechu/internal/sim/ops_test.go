package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// selfOps are the ops whose unit is the caster (or an ally): the test
// below aims them at the caster, every other op at an enemy 社畜.
var selfOps = map[kit.Op]bool{
	kit.OpHeal: true, kit.OpHealFull: true, kit.OpShield: true, kit.OpHaste: true, kit.OpAtkInterval: true,
	kit.OpReach: true, kit.OpLifesteal: true, kit.OpReflect: true, kit.OpNextAttackPct: true,
	kit.OpExtraTarget: true, kit.OpImmune: true, kit.OpFreeCast: true, kit.OpCDOverride: true,
	kit.OpInstantAttack: true, kit.OpHalveCDIfNoHero: true, kit.OpConsumeFlag: true,
}

// TestEveryOpHasACase: every kit.Op is handled by the interpreter
// (architecture 4.7: "sim has a test that every Op constant has a case"):
// delivered by a blue 社畜 on the unit it is for, in a state set up so it
// has something to do (hurt, on cooldown, shielded, stunned, flagging,
// beside a building), it changes the state (its Hash) or queues a hit. A
// new Op without a case fails here, not in play.
func TestEveryOpHasACase(t *testing.T) {
	bi := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneMid)
	for op := kit.Op(0); op < kit.NOps; op++ {
		s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(60, 0))
		me, foe := &s.Heroes[0], &s.Heroes[1]
		e := kit.Effect{Op: op, Base: 50, Pct: 0.5, Dur: 2, Value: 2, R: 200}
		if _, ok := controlKind[op]; ok {
			e.Class = kit.ClassControl
		}
		to := foe.ID
		switch {
		case selfOps[op]:
			to = me.ID
		case op == kit.OpAggro: // minions and creatures only
			to = addMinionT(t, s, world.TeamRed, world.KindDispatch, at(-60, 0), 0).ID
		}
		me.HP, foe.HP = 500, 500
		me.AtkT, me.CD, foe.CD = 30, [3]int32{100, 100, 0}, [3]int32{100, 0, 0}
		me.Flag.On, me.Flag.Left = foe.ID, 99
		foe.St.add(Status{Kind: SKShield, Class: kit.ClassShield, Src: 9, Left: 99, Mag: 40})
		s.control(&foe.Core, ctl(SKSilence, 40, 9))
		before, hits := s.Hash(), len(s.Hits)
		ctx := s.ctxOf(me, 0, to)
		if op == kit.OpBuildingDisable {
			ctx.centre = boxCentre(world.Get().Buildings[bi].Box)
		}
		s.deliver(&ctx, &kit.Ability{Hits: []kit.Effect{e}}, to)
		s.settleDisplacements()
		if s.Hash() == before && len(s.Hits) == hits {
			t.Errorf("op %d did nothing", op)
		}
	}
}

// TestPicturedKindsFit: every status kind is one bit of HeroPic.Status
// below bit 31 (趕打卡's), and the ability kinds fit below the markers.
func TestPicturedKindsFit(t *testing.T) {
	if SKAggro >= 31 {
		t.Fatalf("%d status kinds do not fit 31 bits", SKAggro+1)
	}
	if abilityKind(kit.NChars-1, 2) >= KindDecoy {
		t.Fatal("ability kinds run into the markers")
	}
}
