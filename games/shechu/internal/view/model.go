package view

import (
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// Config is how the view is set up.
type Config struct {
	Detail int // 1 or 2 (architecture 6.2)
	Debug  Debug
}

// Debug turns on the debug aids of architecture 6.9.
type Debug struct {
	Walls       bool // every closed mask cell edge in red
	Feet        bool // every foot
	GhostFreeze bool // freeze the picture on a body not free, outlined in red
}

// Dir8 is a held direction: -1 none, 0..7 from east counter-clockwise.
type Dir8 int8

// DirNone is no direction held.
const DirNone Dir8 = -1

// Model is one player's view of a match. It is fed pictures and events in
// Update and asked for a Frame in Draw. M1 draws the 社畜 (smoothed, the own
// one predicted) and the camera; the fields of later milestones stay zero.
type Model struct {
	me     game.SeatID
	teams  []world.Team
	w      *world.World
	hg     worldgen.HeightGrid
	cfg    Config
	frame  Frame
	smooth *Smoother
	pred   *Predictor
	clock  RenderClock
	cam    Camera

	pic     rules.Picture // the newest picture, its Heroes copied into heroes
	heroes  []rules.HeroPic
	havePic bool
	dyn     []world.Box
	evq     []queued // events waiting for the render clock (M2 plays them)

	held    Dir8
	card    bool
	lastNow time.Duration
	haveNow bool
	warp    uint8 // the own 社畜's warp counter as last framed
	lastX   float64
	lastY   float64
}

// queued is an event and the tick of the picture it came with.
type queued struct {
	ev   rules.Event
	tick uint32
}

// NewModel is the view of seat me in a match with these teams.
func NewModel(me game.SeatID, teams []world.Team, w *world.World, hg worldgen.HeightGrid, cfg Config) *Model {
	return newModel(me, teams, w, hg, cfg, func() walls { return newWalls(w) })
}

// newModel is NewModel with the walls made by mk (tests use a fake).
func newModel(me game.SeatID, teams []world.Team, w *world.World, hg worldgen.HeightGrid, cfg Config, mk func() walls) *Model {
	m := &Model{me: me, teams: teams, w: w, hg: hg, cfg: cfg, held: DirNone,
		smooth: newSmoother(mk(), teams), pred: newPredictor(mk())}
	m.frame.Own = -1
	return m
}

// Push takes the picture the host sent and the events since the last one.
func (m *Model) Push(p rules.Picture, evs []rules.Event, now time.Duration) {
	for _, e := range evs {
		m.evq = append(m.evq, queued{ev: e, tick: p.Tick})
	}
	if m.havePic && p.Tick <= m.pic.Tick {
		return
	}
	m.heroes = append(m.heroes[:0], p.Heroes...)
	m.pic, m.havePic = p, true
	m.pic.Heroes = m.heroes
	m.pic.Minions, m.pic.Creatures, m.pic.Bldg, m.pic.Zones, m.pic.Pick = nil, nil, nil, nil, nil // not kept: they alias the framework's
	m.smooth.Push(&p, now)
	m.clock.Observe(p.Tick, now)
	if me := int(m.me); me >= 0 && me < len(p.Heroes) {
		m.dyn = dynBoxes(&p, m.dyn[:0])
		m.pred.Push(p.Heroes[me], p.Tick, m.dyn, now)
	}
}

// Held is the direction this player holds (from screen.Input, every
// frame), for prediction; card is whether X (the kit card) is held.
func (m *Model) Held(d Dir8, card bool) { m.held, m.card = d, card }

// Frame is what to draw at now. It reuses its slices: no per-frame
// allocation, and the result is valid until the next call.
func (m *Model) Frame(now time.Duration) *Frame {
	dt := 0.0
	if m.haveNow {
		dt = (now - m.lastNow).Seconds()
	}
	m.lastNow, m.haveNow = now, true
	f := &m.frame
	f.R = m.clock.Advance(dt)
	f.Phase = m.pic.Phase
	f.Units = m.smooth.At(f.R, f.Units[:0])
	f.Own = m.mark(f.Units)
	if f.Own >= 0 && m.pred.Ready() && f.Phase == rules.PhaseFight {
		u := &f.Units[f.Own]
		u.X, u.Y = m.pred.At(m.held, now)
		if m.held != DirNone && !noNudge(m.ownPic()) {
			u.Clip = clipWalk
		}
	}
	m.smooth.checkDrawn(f.Units)
	f.Cam = m.cam.Step(dt, m.camInput(f))
	f.HUD = m.hud()
	f.Mini.Frust = f.Cam.Ground(CamAspect)
	f.Mini.Dots = m.dots(f.Mini.Dots[:0], f.Units)
	m.dropPlayed(f.R)
	return f
}

// Frame is one drawn frame.
type Frame struct {
	Phase    rules.Phase
	R        float64 // render clock, ticks
	Units    []Unit
	Own      int // index of the own 社畜 in Units, or -1
	Cam      CameraPose
	Shots    []Shot
	Zones    []Zone
	Outlines []Outline
	Stamps   []Stamp
	Numbers  []Number
	HUD      HUDModel
	Mini     MiniModel
	Plate    *Plate
	Alerts   []Alert
	Sounds   []Cue
	Song     string
	Bldg     [14]BldShow
	Pick     *PickModel
	End      *EndModel
}

// Unit is one unit as drawn.
type Unit struct {
	ID         uint16
	Kind       world.BodyKind
	Char       kit.CharID
	Team       world.Team
	X, Y       float64 // map px
	Yaw        float32
	Clip       string
	ClipT      float32
	ClipSpeed  float32
	HP, MaxHP  int32
	Level      uint8
	Status     uint32
	Alpha      float32
	Mine, Ally bool
}
