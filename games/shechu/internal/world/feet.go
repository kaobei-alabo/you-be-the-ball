package world

// BodyKind is what kind of thing a body is, for its foot and its layer.
type BodyKind uint8

const (
	KindHero     BodyKind = iota // a 社畜
	KindDispatch                 // 派遣人員, melee minion
	KindTemp                     // 工讀生, ranged minion
	KindDecoy                    // 董事長立牌
	KindCopier                   // 卡紙影印機
	KindMug                      // 八卦馬克杯
	KindBoard                    // 白板怪
	KindNote                     // 便利貼
	KindClock                    // 打卡鐘
	kindCount
)

// Foot is the half sizes of a body's ground box, in 1/16 px.
type Foot struct{ HW, HH int32 }

// feet is the one table of foot sizes (architecture 3.4), in whole pixels.
// The 3D models are scaled to fit it and tested to stay inside it.
var feet = [kindCount][2]int32{
	KindHero:     {24, 24},
	KindDispatch: {24, 24},
	KindTemp:     {24, 24},
	KindDecoy:    {24, 24},
	KindCopier:   {40, 32},
	KindMug:      {24, 24},
	KindBoard:    {40, 24},
	KindNote:     {16, 16},
	KindClock:    {32, 24},
}

// FootOf is the foot of a kind of body.
func FootOf(k BodyKind) Foot {
	if k >= kindCount {
		panic("world: unknown body kind")
	}
	s := feet[k]
	return Foot{HW: s[0] * Sub / 2, HH: s[1] * Sub / 2}
}

// FixedKind is whether bodies of kind k never move: the copier, the
// whiteboard and the clock, which are also solid boxes while they live
// (the owner's hard rule: a creature that stands still is itself a solid
// thing). Knockbacks, pulls and swaps skip them.
func FixedKind(k BodyKind) bool { return k == KindCopier || k == KindBoard || k == KindClock }

// Box is the foot standing at p.
func (f Foot) Box(p Pt) Box { return Box{p.X - f.HW, p.Y - f.HH, p.X + f.HW, p.Y + f.HH} }
