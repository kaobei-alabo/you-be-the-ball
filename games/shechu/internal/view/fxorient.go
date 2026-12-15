package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The M5 parts of the frame and the HUD model, played by fxState from the
// Model's hooks (frame, hud, push, event), which run in this order in
// Model.Frame: frame (after the units, shots and camera of the frame
// before), then the alert lines, the camera and hudOf, then hud. So frame
// keeps the Frame it is given and hud reads the camera of this frame from
// it.

// world is the map: the one the Model passed with its events, else the
// one definition.
func (s *fxState) world() *world.World {
	if s.w == nil {
		s.w = world.Get()
	}
	return s.w
}

// useWorld takes w as the map from now on (the Model's, which comes with
// its first event; a test's may be a small one): what was read from
// another map is forgotten.
func (s *fxState) useWorld(w *world.World) {
	s.w, s.plates, s.camps = w, plateTrack{}, campTrack{}
}

// fought notes, for the area plate, that event e at tick t has the own
// 社畜 (id own) dealing or taking damage.
func (s *fxState) fought(e rules.Event, t float64, own uint16) {
	if e.K == rules.EvHit && own != 0 && (uint16(e.A) == own || uint16(e.B) == own) {
		s.plates.fought(t)
	}
}

// orientFrame adds M5's part of the frame at render clock r: the camps by
// state for the minimap, the creatures' pieces and looks, the range
// outlines and the area plate.
func (s *fxState) orientFrame(f *Frame, r float64) {
	s.f = f
	w := s.world()
	f.Mini.Camps = *s.camps.states(r)
	s.campFlights(f, r)
	lasting := len(f.Zones)
	s.campLooks(f, r)
	if f.Phase != rules.PhaseFight {
		f.Outlines, f.Plate = f.Outlines[:0], nil
		s.keepBudget(f, lasting)
		return
	}
	outlines(f, w)
	s.plates.plateOf(f, r, w)
	s.keepBudget(f, lasting)
}

// orientHUD fills M5's lines of the HUD model: the edge arrows in the
// fight, the big map while X is held, and what each alert line is about.
func (s *fxState) orientHUD(h *HUDModel, r float64, card bool) {
	h.Arrows, h.Map = nil, false
	f := s.f
	if f == nil || &f.HUD != h {
		return // a bare HUD model (tests): no frame to read
	}
	s.tags.mark(f.Alerts, s.world())
	h.Map = card && f.Pick == nil && f.Phase >= rules.PhaseCountdown && f.Phase <= rules.PhaseFight
	if f.Phase != rules.PhaseFight {
		return
	}
	s.arrows = arrows(s.arrows[:0], arrowIn{cam: f.Cam, units: f.Units, own: f.Own, team: h.Team,
		bldg: &f.Bldg, flagged: s.flagged, r: r, w: s.world(), plate: f.Plate != nil && f.Plate.Alpha > 0})
	h.Arrows = s.arrows
}
