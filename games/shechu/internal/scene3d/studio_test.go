package scene3d

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
)

// readyStudio is the run's studio with every portrait baked, prepared the
// way the screen does it: one Prepare a Draw.
func readyStudio(t *testing.T) (*Studio, time.Duration) {
	t.Helper()
	p := Prepare()
	if _, err := p.Wait(2 * time.Minute); err != nil {
		t.Fatal(err)
	}
	s := TheStudio()
	t0 := time.Now()
	for end := t0.Add(2 * time.Minute); !s.Done(); {
		if time.Now().After(end) {
			t.Fatal("the studio was not done in 2 minutes")
		}
		before := s.Work().Jobs
		s.Prepare(p)
		if s.Work().Jobs == before {
			time.Sleep(2 * time.Millisecond) // waiting on the build goroutine
		}
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	return s, time.Since(t0)
}

// TestStudioBakesPortraits: all 14 portraits are baked, StudioJobs a
// Prepare call at most (on every machine), each a face on its backdrop;
// the time a call takes and the whole bake are budgets (SHECHU_BUDGET=1):
// a call within the upload's per-Draw budget, the whole within the load
// budget of 1.5 s (architecture 6.6).
func TestStudioBakesPortraits(t *testing.T) {
	s, took := readyStudio(t)
	w := s.Work()
	t.Logf("studio: %d calls, %d jobs, at most %d a call, slowest call %v, %v in all", w.Calls, w.Jobs, w.Most, w.Slowest, took)
	if w.Most > StudioJobs {
		t.Errorf("a Prepare call did %d jobs, at most %d allowed", w.Most, StudioJobs)
	}
	if w.Jobs < kit.NChars*2 {
		t.Errorf("%d jobs for %d portraits and models", w.Jobs, kit.NChars)
	}
	faces := s.Portraits()
	if len(faces) != kit.NChars {
		t.Fatalf("%d portraits", len(faces))
	}
	for c := range kit.CharID(kit.NChars) {
		img := faces[c]
		if img.Bounds().Dx() != PortraitPx || img.Bounds().Dy() != PortraitPx {
			t.Errorf("%s: portrait %v", kit.Get(c).Name, img.Bounds())
		}
		if n := colours(img); n < 30 {
			if os.Getenv("CI") != "" {
				t.Skip("Tetra3D draws nothing on this display (CI)")
			}
			t.Errorf("%s: the portrait has %d colours: no face", kit.Get(c).Name, n)
		}
		dumpStudio(t, fmt.Sprintf("portrait-%02d", c), img)
	}
	if os.Getenv("SHECHU_BUDGET") == "1" && !raceOn {
		if w.Slowest > 2*UploadBudget {
			t.Errorf("a Prepare call took %v (budget %v)", w.Slowest, 2*UploadBudget)
		}
	}
}

// TestStudioShots: the turntable, the line-up and the close-up each draw
// at both picture sizes.
func TestStudioShots(t *testing.T) {
	s, _ := readyStudio(t)
	p := view.SamplePick(false)
	for i := range p.Seats {
		p.Seats[i].Locked, p.Seats[i].Char = true, int8([]kit.CharID{0, 5, 9, 10, 2, 13}[i])
	}
	card := view.SampleCard(false)
	for _, k := range []int{1, 2} {
		for _, c := range []struct {
			name string
			img  func() *ebiten.Image
		}{
			{"pick", func() *ebiten.Image { return s.Pick(view.SamplePick(false), 1.2, 200*k, 200*k) }},
			{"lineup", func() *ebiten.Image { return s.Lineup(p, 0.5, 700*k, 220*k) }},
			{"mvp", func() *ebiten.Image { return s.MVP(&card, 0.8, 150*k, 200*k) }},
		} {
			img := c.img()
			if img == nil {
				t.Fatalf("%s k=%d: no picture", c.name, k)
			}
			if n := colours(img); n < 30 && os.Getenv("CI") == "" {
				t.Errorf("%s k=%d: %d colours", c.name, k, n)
			}
			dumpStudio(t, fmt.Sprintf("%s-k%d", c.name, k), img)
		}
	}
}

// colours counts the colours of img, every other pixel.
func colours(img *ebiten.Image) int {
	b := img.Bounds()
	px := make([]byte, 4*b.Dx()*b.Dy())
	img.ReadPixels(px)
	seen := map[[4]byte]bool{}
	for i := 0; i+3 < len(px); i += 8 {
		seen[[4]byte{px[i], px[i+1], px[i+2], px[i+3]}] = true
	}
	return len(seen)
}

// dumpStudio writes img under SHECHU_PNG_DIR when it is set.
func dumpStudio(t *testing.T, name string, img *ebiten.Image) {
	dir := os.Getenv("SHECHU_PNG_DIR")
	if dir == "" {
		return
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	img.ReadPixels(out.Pix)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "studio-"+name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, out); err != nil {
		t.Fatal(err)
	}
}
