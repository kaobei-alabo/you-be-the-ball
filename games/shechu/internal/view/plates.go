package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The area plate (map.md section 10): the name of the lane 段, alley,
// clearing or plaza you have just walked into, at the top left of the
// world view for PlateSecs. Only for a place you have not been in for
// PlateAgain seconds, and never within PlateCalm of dealing or taking
// damage, so stepping back and forth across 宵夜街 in a lane fight shows
// nothing. Lanes get a green road sign with both 總部 and the way to
// each, alleys and clearings a white-on-grey plate, 宵夜街 a yellow
// lantern.

// Plate is the area plate shown on entering a named area.
type Plate struct {
	Name  string
	Kind  uint8  // PlateLane, PlateAlley or PlateMarket: its look
	Sub   string // a camp's clearing: who lives there (「卡紙影印機」)
	Up    bool   // a lane sign on a street running north-south: the ways are ↓ and ↑, not ← and →
	Alpha float32
}

// The plate looks.
const (
	PlateAlley  uint8 = iota // white on dark grey: alleys, clearings, the base plazas
	PlateLane                // the green road sign: 「← 慣老闆科技總部｜大餅文化傳媒總部 →」 over the 段
	PlateMarket              // the yellow lantern: 宵夜街, its arches, plazas and roundabout
)

// The plates' words (zh-Hant): the two 總部 a lane sign points to, blue's
// way first, and who lives in each camp's clearing.
const (
	StrPlateBlueHQ = "慣老闆科技總部"
	StrPlateRedHQ  = "大餅文化傳媒總部"
)

// StrCampNames names each kind of camp (world.CampKind order).
var StrCampNames = [...]string{"卡紙影印機", "八卦馬克杯", "開不完的會", "打卡鐘"}

// plateTrack is what the plate remembers between frames.
type plateTrack struct {
	last   []float64 // render tick you were last in each named area, or -1
	in     int       // the area you are in, or -1
	shown  int       // the area whose plate shows, or -1
	at     float64   // render tick it began
	fight  float64   // render tick you last dealt or took damage, or -1
	plate  Plate
	inited bool
}

// init readies the track for w's areas.
func (p *plateTrack) init(w *world.World) {
	if p.inited {
		return
	}
	p.inited = true
	p.last = make([]float64, len(w.Areas))
	for i := range p.last {
		p.last[i] = -1
	}
	p.in, p.shown, p.fight = -1, -1, -1
}

// plateOf sets f.Plate at render clock r from where your 社畜 is drawn.
func (p *plateTrack) plateOf(f *Frame, r float64, w *world.World) {
	f.Plate = nil
	if w == nil {
		return
	}
	p.init(w)
	if f.Own < 0 || f.Own >= len(f.Units) {
		p.in = -1
		return
	}
	u := &f.Units[f.Own]
	i, _ := w.AreaAt(world.PX(u.X, u.Y))
	if i != p.in && i >= 0 {
		away := p.last[i] < 0 || (r-p.last[i])/tps >= PlateAgain
		calm := p.fight < 0 || (r-p.fight)/tps >= PlateCalm
		if away && calm {
			p.shown, p.at = i, r
		}
	}
	p.in = i
	if i >= 0 {
		p.last[i] = r
	}
	if p.fight >= 0 && (r-p.fight)/tps < PlateCalm {
		p.shown = -1 // a fight began: the plate goes at once
	}
	if p.shown < 0 {
		return
	}
	age := (r - p.at) / tps
	if age >= PlateSecs || age < 0 {
		p.shown = -1
		return
	}
	p.plate = plateFor(w, p.shown)
	p.plate.Alpha = float32(min(age/PlateFadeIn, (PlateSecs-age)/PlateFade, 1))
	f.Plate = &p.plate
}

// fought notes that you dealt or took damage at render tick t.
func (p *plateTrack) fought(t float64) { p.fight = max(p.fight, t) }

// PlateOf is the plate of the map's named area i, shown in full (for the
// HUD's test that every plate fits the corner arrows keep off).
func PlateOf(i int) Plate {
	p := plateFor(world.Get(), i)
	p.Alpha = 1
	return p
}

// plateFor is the plate of named area i.
func plateFor(w *world.World, i int) Plate {
	a := &w.Areas[i]
	pl := Plate{Name: a.Name}
	switch a.Kind {
	case world.ShapeStreet, world.ShapeRamp:
		pl.Kind = PlateLane
		pl.Up = a.Box.Y1-a.Box.Y0 > a.Box.X1-a.Box.X0 && a.Kind == world.ShapeStreet
	case world.ShapeMarket, world.ShapeMarketPlaza, world.ShapeRoundabout:
		pl.Kind = PlateMarket
	}
	for c := range w.Camps {
		cp := &w.Camps[c]
		if campName(w, cp) == a.Name && a.Name != "" {
			pl.Sub = StrCampNames[cp.Kind]
		}
	}
	return pl
}
