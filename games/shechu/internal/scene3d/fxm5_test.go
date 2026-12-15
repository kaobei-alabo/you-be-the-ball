package scene3d

import (
	"fmt"
	"os"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The M5 effect pictures: each camp idle and in a fight (the copier's
// sheets and jam, the mugs' gossip, the whiteboard's slam and its notes,
// the clock's warning and ring), and an enemy building's range outline,
// at both picture sizes.

// m5Frames is every M5 look as a frame.
func m5Frames() map[string]*view.Frame {
	fs := map[string]*view.Frame{"outline": view.SampleOutline()}
	for _, c := range []struct {
		name string
		k    world.CampKind
	}{{"copier", world.CampCopier}, {"mugs", world.CampMugs}, {"meeting", world.CampMeeting}, {"clock", world.CampClock}} {
		fs["camp-"+c.name+"-idle"] = view.SampleCamp(c.k, false, 0.2)
		fs["camp-"+c.name+"-fight"] = view.SampleCamp(c.k, true, 0.25)
	}
	fs["camp-clock-rung"] = view.SampleCamp(world.CampClock, true, view.ClockTellSecs+0.12)
	return fs
}

// TestCampLooksDraw: each camp look and the range outline draw at both
// picture sizes and change the picture. With SHECHU_FX_DIR set each is
// written there with the HUD over it.
func TestCampLooksDraw(t *testing.T) {
	r := testRenderer(t)
	defer r.SetDetail(1)
	dir := os.Getenv("SHECHU_FX_DIR")
	h := hud.New(nil)
	for name, f := range m5Frames() {
		for _, k := range []int{1, 2} {
			r.SetDetail(k)
			plain := *f
			plain.Zones, plain.Shots = nil, nil
			renderFx(r, &plain)
			before := fxGrab(r.cam.ColorTexture())
			renderFx(r, f)
			after := fxGrab(r.cam.ColorTexture())
			fighting := name == "outline" || len(f.Zones)+len(f.Shots) > 0
			if n := differ(before, after); fighting && n < 40*k*k {
				t.Errorf("%s k%d: the effects change only %d pixels", name, k, n)
			}
			if dir != "" {
				writeShot(t, dir, fmt.Sprintf("m5-%s-k%d", name, k), r, h, f, k)
			}
		}
	}
}

// TestCampLooksDrawFew: every camp look of M5 and two range outlines on
// screen at once still add at most the two effect draws.
func TestCampLooksDrawFew(t *testing.T) {
	r := testRenderer(t)
	r.SetDetail(2)
	defer func() { r.SetDetail(1); r.cam.DebugInfo.On = false }()
	r.cam.DebugInfo.On = true
	f := view.SampleOutline()
	for _, g := range m5Frames() {
		f.Zones = append(f.Zones, g.Zones...)
		f.Shots = append(f.Shots, g.Shots...)
	}
	plain := *f
	plain.Zones, plain.Shots = nil, nil
	renderFx(r, &plain)
	without := r.cam.DebugInfo.DrawnParts()
	renderFx(r, f)
	with := r.cam.DebugInfo.DrawnParts()
	t.Logf("%d zones and %d flying pieces: %d draws, %d without them", len(f.Zones), len(f.Shots), with, without)
	if with-without > 2 {
		t.Errorf("the camp looks take %d draws, over 2", with-without)
	}
}
