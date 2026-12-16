package view

import (
	"math"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// walkMatch runs a model of seat 0 through ticks pictures of two 社畜, seat
// 0 walking east (held) and seat 1 standing, one picture and one frame a
// tick; it returns the model and the last frame.
func walkMatch(t *testing.T, ticks int) (*Model, *Frame, *host) {
	t.Helper()
	ws := fakeField()
	m := newModel(0, teams2(), &world.World{}, worldgen.HeightGrid{}, Config{Detail: 1}, func() walls { return fakeField() })
	h := &host{ws: ws, pos: world.PX(500, 300), speed: 80}
	var f *Frame
	for tk := range ticks {
		now := tickAt(uint32(tk))
		m.Push(*picOf(uint32(tk), h.pic(), hp(100, 900, 0)), nil, now)
		m.Held(0, false)
		f = m.Frame(now)
		h.step(0)
	}
	return m, f, h
}

// TestModelFrame: the frame draws both 社畜, marks the own one, draws it
// predicted ahead of the smoothed others, and points the camera at it.
func TestModelFrame(t *testing.T) {
	_, f, h := walkMatch(t, 120)
	if f.Phase != rules.PhaseFight || len(f.Units) != 2 || f.Own != 0 {
		t.Fatalf("phase %d, %d units, own %d", f.Phase, len(f.Units), f.Own)
	}
	me, other := f.Units[0], f.Units[1]
	if !me.Mine || !me.Ally || other.Mine || other.Ally || other.Team != world.TeamRed {
		t.Errorf("marks: me %+v, other %+v", me, other)
	}
	if me.Clip != clipWalk || other.Clip != clipIdle {
		t.Errorf("clips %q and %q", me.Clip, other.Clip)
	}
	// The host is now at tick 120's position; the newest picture is 119 and
	// the predictor draws one tick ahead of it.
	hx, _ := h.pos.PxF()
	if math.Abs(me.X-hx) > 1 {
		t.Errorf("own 社畜 drawn at x %.2f, the host has it at %.2f", me.X, hx)
	}
	if f.Cam.FX < me.X || f.Cam.FX > me.X+LookFaceX+20 {
		t.Errorf("camera x %.1f does not follow the own 社畜 at %.1f", f.Cam.FX, me.X)
	}
	if f.HUD.HP != 100 || f.HUD.MaxHP != 100 {
		t.Errorf("HUD %+v", f.HUD)
	}
	if len(f.Mini.Dots) != 2 || f.Mini.Frust[0][1] >= f.Mini.Frust[2][1] {
		t.Errorf("minimap %+v", f.Mini)
	}
}

// TestModelFrameDoesNotAllocate: Frame reuses its slices (architecture 2.7).
func TestModelFrameDoesNotAllocate(t *testing.T) {
	m, _, _ := walkMatch(t, 30)
	now := tickAt(30)
	if n := testing.AllocsPerRun(100, func() {
		now += time.Millisecond
		m.Frame(now)
	}); n != 0 {
		t.Errorf("Frame allocates %.1f times", n)
	}
}

// TestModelMeetingAndCountdown: at a meeting the own 社畜 is not drawn and
// the camera goes to the own 總公司; before the fight it sits on the
// respawn point.
func TestModelMeetingAndCountdown(t *testing.T) {
	w := &world.World{Respawn: [2]world.Pt{world.PX(296, 1144), world.PX(2264, 296)}}
	w.Buildings[6].Box = pxBox(140, 1100, 260, 1300)
	m := newModel(0, teams2(), w, worldgen.HeightGrid{}, Config{}, func() walls { return fakeField() })
	p := picOf(1, hp(500, 100, 0), hp(300, 300, 0))
	p.Phase = rules.PhaseCountdown
	m.Push(*p, nil, tickAt(1))
	f := m.Frame(tickAt(1))
	if f.Cam.FX != CamMinX || f.Cam.FY != 1144+32 {
		t.Errorf("countdown: camera (%.1f,%.1f), want the clamped respawn (%d,1176)", f.Cam.FX, f.Cam.FY, CamMinX)
	}
	away := hp(500, 100, 0)
	away.Flags = heroAway
	for tk := uint32(2); tk < 20; tk++ { // until the render clock shows the meeting
		m.Push(*picOf(tk, away, hp(300, 300, 0)), nil, tickAt(tk))
		f = m.Frame(tickAt(tk))
	}
	if f.Own != -1 || len(f.Units) != 1 {
		t.Errorf("meeting: own %d, %d units", f.Own, len(f.Units))
	}
	if f.Cam.FX != CamMinX || f.Cam.FY != 1232 {
		t.Errorf("meeting: camera (%.1f,%.1f), want the 總公司 (%d,1232)", f.Cam.FX, f.Cam.FY, CamMinX)
	}
}

// TestModelGuardStaysClean: a normal walk never meets a pictured point
// that is not free.
func TestModelGuardStaysClean(t *testing.T) {
	_, bad0 := GuardCount()
	d0 := DrawnCount()
	walkMatch(t, 600) // into the thin wall at x 800 and along it
	if _, bad := GuardCount(); bad != bad0 {
		t.Errorf("%d pictured points not free", bad-bad0)
	}
	if d := DrawnCount(); d != d0 {
		t.Errorf("%d drawn points not free", d-d0)
	}
}
