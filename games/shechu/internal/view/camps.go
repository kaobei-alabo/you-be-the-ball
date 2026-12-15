package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The eight neutral camps as the pictures show them (map.md section 6):
// which creature belongs to which camp (its id says: rules.CampOf),
// whether a camp is up, idle or being fought, and whether its copier is
// jammed (the record's Act is rules.AnimJam), for the minimap, the big
// map and the creature looks.

// CampShow is one camp as the minimap and the big map draw it.
type CampShow struct {
	Kind  world.CampKind
	Half  world.Team // the half it stands on (the clocks: the plaza's side)
	X, Y  float64    // its home, map px
	State uint8      // CampGone, CampIdle or CampAwake
	Name  string     // its clearing or plaza (「通宵影印室」, 「南夜市廣場」)
}

// The values of CampShow.State. A camp is Gone before it first appears at
// 1:00 and while it waits to come back: map.md draws nothing for it then
// and gives no time to wait, since the wait stretches while a 社畜 stands
// in its area.
const (
	CampGone uint8 = iota
	CampIdle
	CampAwake // a creature fights: the picture's awake flag, or hit in the last CampFightSecs
)

// MaxCreatures is how many creatures the camps hold (map.md: 16).
const MaxCreatures = 16

// creatureSeen is one creature of the newest picture.
type creatureSeen struct {
	id    uint16
	kind  world.BodyKind
	camp  int8
	x, y  float64
	awake bool
	jam   bool // a copier's 卡紙 (Act rules.AnimJam)
	warp  uint8
}

// campTrack is what fxState knows of the camps.
type campTrack struct {
	seen   [MaxCreatures]creatureSeen
	n      int
	hitAt  [8]float64 // render-clock tick a creature of each camp was last hit, or -1
	shows  [8]CampShow
	jamAt  [8]float64 // picture tick each camp's copier was first pictured jammed, or -1
	inited bool
}

// init readies the track from the world's camps.
func (c *campTrack) init(w *world.World) {
	if c.inited {
		return
	}
	c.inited = true
	for i := range c.hitAt {
		c.hitAt[i], c.jamAt[i] = -1, -1
		cp := &w.Camps[i]
		x, y := cp.Home.PxF()
		c.shows[i] = CampShow{Kind: cp.Kind, Half: cp.Half, X: x, Y: y, Name: campName(w, cp)}
	}
}

// campName is the name of a camp's clearing (its area's first shape).
func campName(w *world.World, cp *world.Camp) string {
	if len(cp.Area) > 0 && cp.Area[0] >= 0 && cp.Area[0] < len(w.Shapes) {
		return w.Shapes[cp.Area[0]].Name
	}
	return ""
}

// push reads the creatures of picture p.
func (c *campTrack) push(p *rules.Picture, w *world.World) {
	c.init(w)
	c.n = 0
	var jammed [8]bool
	for i := range p.NCreatures() {
		r := p.Creature(i)
		if c.n == MaxCreatures || r.Kind < world.KindCopier {
			continue
		}
		x, y := float64(r.X), float64(r.Y)
		camp, _, ok := rules.CampOf(r.ID)
		if !ok || camp >= len(w.Camps) || !hasMember(&w.Camps[camp], r.Kind) {
			camp = nearestCamp(w, r.Kind, x, y) // a picture from a test or a small world
		}
		cs := creatureSeen{id: r.ID, kind: r.Kind, camp: int8(camp), x: x, y: y,
			awake: r.Status&rules.UnitAwake != 0, jam: r.Kind == world.KindCopier && r.Act == rules.AnimJam, warp: r.Warp}
		if cs.jam && camp >= 0 {
			jammed[camp] = true
			if c.jamAt[camp] < 0 {
				c.jamAt[camp] = float64(p.Tick)
			}
		}
		c.seen[c.n] = cs
		c.n++
	}
	for i := range c.jamAt {
		if !jammed[i] {
			c.jamAt[i] = -1
		}
	}
}

// nearestCamp is the camp a creature of kind k at (x, y) belongs to by
// where it stands (the nearest home with its kind among its members;
// creatures stay inside their leash, and twins are far apart), or -1.
func nearestCamp(w *world.World, k world.BodyKind, x, y float64) int {
	best, bd := -1, math.Inf(1)
	for i := range w.Camps {
		cp := &w.Camps[i]
		if !hasMember(cp, k) {
			continue
		}
		hx, hy := cp.Home.PxF()
		if d := math.Hypot(hx-x, hy-y); d < bd {
			best, bd = i, d
		}
	}
	return best
}

func hasMember(cp *world.Camp, k world.BodyKind) bool {
	for _, m := range cp.Members {
		if m == k {
			return true
		}
	}
	return false
}

// creature is the newest picture's creature with id, or nil.
func (c *campTrack) creature(id uint16) *creatureSeen {
	for i := range c.n {
		if c.seen[i].id == id {
			return &c.seen[i]
		}
	}
	return nil
}

// states fills each camp's State at render clock r.
func (c *campTrack) states(r float64) *[8]CampShow {
	for i := range c.shows {
		c.shows[i].State = CampGone
	}
	for i := range c.n {
		s := &c.seen[i]
		if s.camp < 0 {
			continue
		}
		sh := &c.shows[s.camp]
		switch {
		case s.awake:
			sh.State = CampAwake
		case sh.State == CampGone:
			sh.State = CampIdle
		}
	}
	for i := range c.shows {
		if c.shows[i].State == CampIdle && c.hitAt[i] >= 0 && (r-c.hitAt[i])/tps < CampFightSecs {
			c.shows[i].State = CampAwake
		}
	}
	return &c.shows
}

// awake is whether camp i is fighting now (after states).
func (c *campTrack) awake(i int8) bool {
	return i >= 0 && int(i) < len(c.shows) && c.shows[i].State == CampAwake
}

// hit notes a blow on creature id at tick t.
func (c *campTrack) hit(id uint16, t float64) {
	if s := c.creature(id); s != nil && s.camp >= 0 {
		c.hitAt[s.camp] = t
	}
}

// jammed is how far into its jam camp i's copier is at render clock r
// (seconds; a jam the render clock has not reached yet counts as just
// begun), or -1 when it is not jammed.
func (c *campTrack) jammed(i int8, r float64) float64 {
	if i < 0 || int(i) >= len(c.jamAt) || c.jamAt[i] < 0 {
		return -1
	}
	return max((r-c.jamAt[i])/tps, 0)
}
