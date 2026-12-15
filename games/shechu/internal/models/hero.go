package models

import (
	"math"
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// look is one 社畜 as data: colours, shape, haircut, face, how the torso
// is painted, the props and how the prop is held and swung. The six
// lifted 社畜 are in heroes_a.go and heroes_b.go, the other eight (M4) in
// heroes_c.go and heroes_d.go, with the hair, hats and worn things they
// share in hair.go.
type look struct {
	skin, hair, top, pants, shoes rgb
	cuff                          rgb // shirt cuff at the wrist; zero: none
	legSkin                       rgb // bare or stockinged legs under a skirt or shorts
	build                         shape
	shortSleeves                  bool
	legs                          legwear
	hairCut                       hairStyle
	noEars                        bool
	eyeY                          float64 // eye height on the face, -1..1
	// face parts painted over the skin, later ones winning (mouth,
	// moustache shadow, freckles); eyes are always there.
	face []facePart
	// torso paints the shirt front, tie, lapels, belt: a slot, or false
	// for the top colour (and the trousers below the belt).
	torso func(p *palette, az, y float64) (slot, bool)
	// extras adds the 社畜's own parts: props, glasses, headset.
	extras func(b *body)
	hold   map[int]v3 // the arms' pose holding the prop, added to every clip
	// holdAtk is how much of hold stays at the strike (1: all, 0: the
	// arm is freed to swing).
	holdAtk float64
	attack  attackStyle
}

// heroDetail is how fine a 社畜 is built: azimuths and rows of each part.
type heroDetail struct {
	fine                         bool // the close-up's extra rings, glints and mouths
	torso, limb, leg, shoe, neck []float64
	skirt, hand, ear, prop       []float64
	blobAround                   []float64
	headAround, headPolar        []float64
}

// looks is every 社畜's look, by CharID, made on first use (so an app run
// that never builds a model pays nothing) and shared read-only after.
var looks = sync.OnceValue(func() [kit.NChars]*look {
	var l [kit.NChars]*look
	l[kit.CharManager] = lookManager()
	l[kit.CharSales] = lookSales()
	l[kit.CharEngineer] = lookEngineer()
	l[kit.CharService] = lookService()
	l[kit.CharAccount] = lookAccountant()
	l[kit.CharIntern] = lookIntern()
	l[kit.CharGeneral] = lookGeneral()
	l[kit.CharAuditor] = lookAuditor()
	l[kit.CharDesigner] = lookDesigner()
	l[kit.CharHR] = lookHR()
	l[kit.CharPM] = lookPM()
	l[kit.CharLegal] = lookLegal()
	l[kit.CharMarketing] = lookMarketing()
	l[kit.CharSecretary] = lookSecretary()
	return l
})

// buildHero is 社畜 c as a rigged model at detail d.
func buildHero(c kit.CharID, d heroDetail) (*rigged, error) {
	l := looks()[c]
	b := &body{sk: rawSkeleton(), m: &mesh{}, p: newPalette(), l: l, d: d}
	b.top = b.p.c(l.top)
	b.head()
	b.torso()
	b.arms()
	b.legs()
	b.badge()
	if l.extras != nil {
		l.extras(b)
	}
	b.m.mapVerts(0, warpVert)
	hold := b.holdVec()
	r := &rigged{
		sk: heroSkeleton(), m: b.m, pal: b.p, height: heights[world.KindHero],
		clips: heroClips(l.attack, hold, l.holdAtk),
		hold:  heroBase(hold),
	}
	r.props = b.props
	return r, nil
}

// badge is the company ID card on the left chest in the team's colour,
// standing 2 cm proud of the shirt (never a decal on it), with the
// lanyard painted on the collar by torso.
func (b *body) badge() {
	z := 0.112 + b.l.build.chest*1.5 + b.l.build.belly*0.4
	lo, hi := v3{0.055, 1.05, z - 0.03}, v3{0.125, 1.13, z + badgeProud}
	b.m.box(lo, hi, nil, one(hSpine), without(faceNZ), func(f face) slot {
		if f == facePZ {
			return slotTeam
		}
		return slotTeamDark
	})
}

// prop adds a hand-held part: build makes it where it should be while the
// arm holds it (the base pose), in raw space; prop grows it by propScale
// about the hand, so a game prop reads at a few pixels, carries it back to
// where the hand is at rest and skins it rigidly to joint j. fitProps
// later shrinks it if some clip would swing it out of the foot.
func (b *body) prop(j int, build func(hand v3)) {
	base := heroBase(b.holdVec())
	mats := b.sk.skinMats(pose{rot: base})
	hand := b.heldHand(j, mats)
	start := len(b.m.v)
	build(hand)
	inv := rigidInverse(mats[j])
	b.m.mapVerts(start, func(v *vert) {
		v.p = inv(hand.add(v.p.sub(hand).mul(propScale)))
		v.w = one(propJoint(j))
	})
	b.props = append(b.props, propPart{from: start, to: len(b.m.v), j: propJoint(j), hand: inv(hand)})
}

// propPart is a prop's vertices, its joint and its hand point (rest).
type propPart struct {
	from, to, j int
	hand        v3
}

// fitProps shrinks each prop about its hand, after the warp, until no key
// of any of the clips carries it past limit ("long props get shortened",
// architecture 0 item 10). The clips are already damped so the body fits.
// It returns the smallest share kept.
func fitProps(r *rigged, clips []clip, limit float64) float64 {
	props := r.props
	var mats [][]m4
	for _, c := range clips {
		for _, t := range c.keyTimes() {
			mats = append(mats, r.sk.skinMats(pose{rot: c.rotAt(t)}))
		}
	}
	least := 1.0
	for _, p := range props {
		h := warpBody(p.hand)
		fits := func(s float64) bool {
			for _, ms := range mats {
				for k := p.from; k < p.to; k++ {
					q := ms[p.j].apply(h.add(r.m.v[k].p.sub(h).mul(s)))
					if math.Hypot(q[0], q[2]) > limit {
						return false
					}
				}
			}
			return true
		}
		s := 1.0
		if !fits(1) {
			lo, hi := 0.0, 1.0
			for range fitSteps {
				if m := (lo + hi) / 2; fits(m) {
					lo = m
				} else {
					hi = m
				}
			}
			s = lo
		}
		for k := p.from; k < p.to; k++ {
			r.m.v[k].p = h.add(r.m.v[k].p.sub(h).mul(s))
		}
		least = min(least, s)
	}
	return least
}

// heldHand is where joint j's hand is in the base pose.
func (b *body) heldHand(j int, mats []m4) v3 {
	h := rawHandL
	if j == hLowerArmR {
		h = rawHandR
	}
	return mats[j].apply(h)
}

// propJoint is the prop joint in the hand of forearm j.
func propJoint(j int) int {
	if j == hLowerArmR {
		return hPropR
	}
	return hPropL
}

func (b *body) holdVec() []v3 {
	hold := make([]v3, heroJoints)
	for j, v := range b.l.hold {
		hold[j] = v
	}
	return hold
}

// rigidInverse undoes a rotation-and-move matrix.
func rigidInverse(m m4) func(v3) v3 {
	return func(q v3) v3 {
		d := v3{q[0] - m[0][3], q[1] - m[1][3], q[2] - m[2][3]}
		return v3{
			m[0][0]*d[0] + m[1][0]*d[1] + m[2][0]*d[2],
			m[0][1]*d[0] + m[1][1]*d[1] + m[2][1]*d[2],
			m[0][2]*d[0] + m[1][2]*d[1] + m[2][2]*d[2],
		}
	}
}

// heroDetailOf is the detail of a LOD.
func heroDetailOf(lod LOD) heroDetail {
	if lod == LODClose {
		return detailHeroClose
	}
	return detailHeroPlay
}
