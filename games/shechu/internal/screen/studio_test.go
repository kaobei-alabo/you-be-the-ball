package screen

import (
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// TestAutoFallback (architecture 6.2): at k = 2, Draws 30 ms apart for
// longer than the window fall to k = 1 once, with the notice and the menu
// saying 省電; a second match of the run never falls again by itself,
// and SHECHU_DETAIL keeps it off.
func TestAutoFallback(t *testing.T) {
	res := NewResources()
	v, _ := New(twoSeats(), res)
	defer v.Close()
	v.detail, v.resolved = 2, true
	at := time.Duration(0)
	for range 400 {
		at += 30 * time.Millisecond
		v.watchQualityAt(at, v.Detail())
	}
	if v.Detail() != 1 || v.fellAt < 0 {
		t.Fatalf("after slow Draws: detail %d, notice at %v", v.Detail(), v.fellAt)
	}
	if got := v.MenuItems()[0].Label; got != hud.StrDetailLow {
		t.Errorf("menu says %q", got)
	}
	v.MenuItems()[0].Do() // the player wants the larger picture back
	for range 400 {
		at += 30 * time.Millisecond
		v.watchQualityAt(at, v.Detail())
	}
	if v.Detail() != 2 {
		t.Error("the fall came back after the player chose the larger picture")
	}
	w, _ := New(twoSeats(), res)
	defer w.Close()
	w.detail, w.resolved = 2, true
	for range 400 {
		at += 30 * time.Millisecond
		w.watchQualityAt(at, w.Detail())
	}
	if w.Detail() != 1 || w.fellAt >= 0 {
		t.Errorf("a second match after the fall: detail %d (want the smaller picture kept), notice at %v (want none: once per run)", w.Detail(), w.fellAt)
	}
	c, _ := New(twoSeats(), NewResources())
	defer c.Close()
	c.SetDetail(2) // devplay -detail 2, or the menu before any fall
	for range 400 {
		at += 30 * time.Millisecond
		c.watchQualityAt(at, c.Detail())
	}
	if c.Detail() != 2 || c.fellAt >= 0 {
		t.Error("a size chosen with SetDetail fell")
	}
	t.Setenv("SHECHU_DETAIL", "2")
	e, _ := New(twoSeats(), NewResources())
	defer e.Close()
	for range 400 {
		at += 30 * time.Millisecond
		e.watchQualityAt(at, e.Detail())
	}
	if e.Detail() != 2 {
		t.Error("SHECHU_DETAIL=2 fell")
	}
	if view.StrQualityFell == "" {
		t.Error("no notice words")
	}
}

// TestNoticeDraws: the fall's notice is drawn at both sizes, then goes.
func TestNoticeDraws(t *testing.T) {
	v, _ := New(twoSeats(), NewResources())
	defer v.Close()
	for _, k := range []int{1, 2} {
		dst := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
		v.fellAt = v.now()
		v.drawNotice(dst, k)
		if c := colourCount(dst); c < 3 {
			t.Errorf("k=%d: the notice drew %d colours", k, c)
		}
		v.fellAt = v.now() - NoticeSecs - time.Second
		v.drawNotice(dst, k)
		if v.fellAt >= 0 {
			t.Errorf("k=%d: the notice never ends", k)
		}
	}
}

// colourCount is how many colours dst holds.
func colourCount(dst *ebiten.Image) int {
	b := dst.Bounds()
	px := make([]byte, 4*b.Dx()*b.Dy())
	dst.ReadPixels(px)
	seen := map[[4]byte]bool{}
	for i := 0; i+3 < len(px); i += 4 {
		seen[[4]byte{px[i], px[i+1], px[i+2], px[i+3]}] = true
	}
	return len(seen)
}
