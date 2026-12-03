package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"github.com/kaobei-alabo/you-be-the-ball/characters/sprites"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
)

// maxFrameColours is the per-frame palette budget [spec 16.2]. At 40×56
// with 4–5 tones per material, skin, hair, outfit, inner layer, pattern,
// pants, shoes and an accent take ~5 each; eyes, mouth, glasses and metal
// share the rest. Still far from a photo's thousands of colours.
const maxFrameColours = 56

func loadRoster(t *testing.T) []roster.Character {
	t.Helper()
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	return chars
}

func sheets(t *testing.T) map[string]*image.RGBA {
	t.Helper()
	files, err := Sheets(loadRoster(t))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// frames lists every frame of every generated sheet.
func frames(t *testing.T) map[string]*image.RGBA {
	t.Helper()
	files := sheets(t)
	out := map[string]*image.RGBA{}
	for _, c := range loadRoster(t) {
		for name, r := range sheet.CharFrames() {
			out[c.ID+"/"+name] = sub(files[c.ID+".png"], r)
		}
	}
	for _, id := range sheet.DogIDs {
		for i := 0; i < sheet.DogFrames; i++ {
			out[id+"/run"+string(rune('0'+i))] = sub(files[id+".png"], sheet.DogRun(i))
			out[id+"/carry"+string(rune('0'+i))] = sub(files[id+".png"], sheet.DogCarry(i))
		}
		out[id+"/hero"] = sub(files[id+".png"], sheet.DogHero())
	}
	ov := files[sheet.OverlayFile]
	out["crown"], out["collar"] = sub(ov, sheet.Crown()), sub(ov, sheet.Collar())
	return out
}

// outlineColours is every colour the outline pass can give a frame: the
// shared layer's, and those of dodgeball's own materials.
func outlineColours(t *testing.T) map[color.RGBA]bool {
	t.Helper()
	chars := loadRoster(t)
	people := make([]characters.Character, len(chars))
	for i, c := range chars {
		people[i] = c.Character
	}
	set, err := avatar.LineColours(people)
	if err != nil {
		t.Fatal(err)
	}
	set[eyeDark] = true
	for _, m := range []avatar.Mat{collarMat, studMat, gemMat, heroFur, heroApricot, heroFurBack} {
		set[m.Line] = true
	}
	return set
}

func TestFramesAreOutlinedHardEdgedAndSmallPalette(t *testing.T) {
	ok := outlineColours(t)
	for name, img := range frames(t) {
		b := img.Bounds()
		colours := map[color.RGBA]bool{}
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				c := img.RGBAAt(x, y)
				if c.A != 0 && c.A != 0xff {
					t.Fatalf("%s: semi-transparent pixel at (%d,%d) alpha %d", name, x, y, c.A)
				}
				if c.A == 0 {
					continue
				}
				colours[c] = true
				if touchesTransparent(img, x, y) && !ok[c] {
					t.Errorf("%s: edge pixel (%d,%d) %v is not an outline colour", name, x, y, c)
					break
				}
				if c.R == 0 && c.G == 0 && c.B == 0 {
					t.Errorf("%s: pure black at (%d,%d); outlines must be a dark hue", name, x, y)
				}
			}
		}
		if len(colours) > maxFrameColours {
			t.Errorf("%s: %d colours, want <= %d", name, len(colours), maxFrameColours)
		}
	}
}

func touchesTransparent(img *image.RGBA, x, y int) bool {
	b := img.Bounds()
	for _, d := range []image.Point{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
		p := image.Pt(x+d.X, y+d.Y)
		if p.In(b) && img.RGBAAt(p.X, p.Y).A == 0 {
			return true
		}
	}
	return false
}

func TestFramesAreNotEmpty(t *testing.T) {
	for name, img := range frames(t) {
		n := 0
		b := img.Bounds()
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				if img.RGBAAt(x, y).A != 0 {
					n++
				}
			}
		}
		if n < 80 {
			t.Errorf("%s: only %d opaque pixels", name, n)
		}
	}
}

func TestSheetsMatchLayout(t *testing.T) {
	want := map[string]image.Point{sheet.OverlayFile: {sheet.OverlaySheetW, sheet.OverlaySheetH}}
	for _, c := range loadRoster(t) {
		want[c.ID+".png"] = image.Pt(sheet.CharSheetW, sheet.CharSheetH)
	}
	for _, id := range sheet.DogIDs {
		want[id+".png"] = image.Pt(sheet.DogSheetW, sheet.DogSheetH)
	}
	got := sheets(t)
	if len(got) != len(want) {
		t.Errorf("got %d sheets, want %d", len(got), len(want))
	}
	for name, size := range want {
		img, ok := got[name]
		if !ok {
			t.Errorf("missing sheet %s", name)
			continue
		}
		if img.Bounds().Size() != size {
			t.Errorf("%s is %v, want %v", name, img.Bounds().Size(), size)
		}
	}
}

// TestCommittedSpritesAreUpToDate fails when parts or traits changed but
// `go run ./cmd/avatar` was not re-run.
func TestCommittedSpritesAreUpToDate(t *testing.T) {
	for name, img := range sheets(t) {
		path := filepath.Join("..", "..", "assets", "sprites", name)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v (run go run ./cmd/avatar)", name, err)
			continue
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		disk, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		fresh, _ := png.Decode(&buf)
		if !samePixels(disk, fresh) {
			t.Errorf("%s is stale; run go run ./cmd/avatar", name)
		}
	}
}

func samePixels(a, b image.Image) bool {
	if a.Bounds().Size() != b.Bounds().Size() {
		return false
	}
	ab, bb := a.Bounds(), b.Bounds()
	for y := 0; y < ab.Dy(); y++ {
		for x := 0; x < ab.Dx(); x++ {
			if color.RGBAModel.Convert(a.At(ab.Min.X+x, ab.Min.Y+y)) != color.RGBAModel.Convert(b.At(bb.Min.X+x, bb.Min.Y+y)) {
				return false
			}
		}
	}
	return true
}

func TestBossWearsWhiteSuitRedTieGoateeAndGoldWatch(t *testing.T) {
	for _, c := range loadRoster(t) {
		if !c.Boss {
			continue
		}
		l := c.Look
		if l.Outfit != "suit" || l.Beard != "goatee" || luma(c.Shirt) < luma(avatar.RGB(0xe0e0e0)) || !l.Has("gold_watch") {
			t.Errorf("boss look = %+v, shirt %v", l, c.Shirt)
		}
		if l.Accent.R < 0xb0 || l.Accent.G > 0x60 {
			t.Errorf("boss tie (accent) %v is not red", l.Accent)
		}
	}
}

func TestPreviewWrites(t *testing.T) {
	dir := t.TempDir()
	chars := loadRoster(t)
	if err := generate(chars, dir); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "preview.png")
	if err := writePreview(chars, dir, out); err != nil {
		t.Fatal(err)
	}
	img, err := readPNG(out)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() < sceneW*sceneScale {
		t.Errorf("preview is %v, narrower than the scene", img.Bounds())
	}
}

// TestHeroesAreOutlinedPortraitsWithTheirTie checks the cinematic portraits:
// frame size, a dark outline all round, hard edges, and the hair tie that
// tells the dogs apart (dog1 blue, dog2 red) with none of the other's.
func TestHeroesAreOutlinedPortraitsWithTheirTie(t *testing.T) {
	files := sheets(t)
	ties := [2]avatar.Mat{heroTieBlue, heroTieRed}
	for i, id := range sheet.DogIDs {
		r := sheet.DogHero()
		if r.Dx() != sheet.HeroW || r.Dy() != sheet.HeroH {
			t.Fatalf("%s: hero frame %v, want %dx%d", id, r, sheet.HeroW, sheet.HeroH)
		}
		hero := sub(files[id+".png"], r)
		counts := map[color.RGBA]int{}
		edges := 0
		b := hero.Bounds()
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				c := hero.RGBAAt(x, y)
				if c.A != 0 && c.A != 0xff {
					t.Fatalf("%s: semi-transparent hero pixel at (%d,%d)", id, x, y)
				}
				if c.A == 0 {
					continue
				}
				counts[c]++
				if touchesTransparent(hero, x, y) {
					edges++
					if c != heroFur.Line && c != ties[i].Line && c != eyeDark {
						t.Errorf("%s: hero edge (%d,%d) %v is not a dark outline", id, x, y, c)
					}
				}
			}
		}
		if edges < 300 {
			t.Errorf("%s: only %d outline pixels", id, edges)
		}
		if len(counts) < 20 {
			t.Errorf("%s: hero uses only %d colours", id, len(counts))
		}
		own, other := ties[i], ties[1-i]
		if n := counts[own.Hi] + counts[own.Base] + counts[own.Shade]; n < 60 {
			t.Errorf("%s: only %d pixels of its own tie colour", id, n)
		}
		if n := counts[other.Hi] + counts[other.Base] + counts[other.Shade] + counts[other.Deep]; n != 0 {
			t.Errorf("%s: %d pixels of the other dog's tie colour", id, n)
		}
		if n := counts[avatar.Tongue.Base]; n < 10 {
			t.Errorf("%s: only %d pixels of pink tongue", id, n)
		}
		if x0, x1 := opaqueSpan(hero); x0 < 2 || x1 > b.Dx()-3 {
			t.Errorf("%s: hero spans x %d..%d; keep a side margin to sit beside the other dog", id, x0, x1)
		}
	}
}

// opaqueSpan is the leftmost and rightmost painted column.
func opaqueSpan(img *image.RGBA) (int, int) {
	b := img.Bounds()
	x0, x1 := b.Dx(), -1
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if img.RGBAAt(x, y).A != 0 {
				x0, x1 = min(x0, x), max(x1, x)
			}
		}
	}
	return x0, x1
}

func TestHeroPreviewWrites(t *testing.T) {
	dir := t.TempDir()
	if err := generate(loadRoster(t), dir); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "hero.png")
	if err := writeHeroPreview(dir, out); err != nil {
		t.Fatal(err)
	}
	img, err := readPNG(out)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() < 3*heroPanel {
		t.Errorf("hero preview is %v, narrower than the 3x ring", img.Bounds())
	}
}

func luma(c color.RGBA) int { return 299*int(c.R) + 587*int(c.G) + 114*int(c.B) }

// TestSharedSheetsMatchDodgeballs: a person standing and their portrait
// look the same in dodgeball as in the app's lobby (characters/sprites).
func TestSharedSheetsMatchDodgeballs(t *testing.T) {
	files := sheets(t)
	for _, c := range loadRoster(t) {
		if c.Boss {
			continue // an extra: not on the shared sheets
		}
		shared, err := sprites.Load(c.ID)
		if err != nil {
			t.Fatal(err)
		}
		own := files[c.ID+".png"]
		cells := map[image.Rectangle]image.Rectangle{sprites.Portrait(): sheet.Portrait()}
		for _, d := range avatar.Dirs {
			cells[sprites.Idle(d)] = sheet.Idle(int(d))
		}
		for from, to := range cells {
			if !samePixels(sub(toRGBA(shared), from), sub(own, to)) {
				t.Errorf("%s: shared cell %v differs from dodgeball's %v", c.ID, from, to)
			}
		}
	}
}

func toRGBA(img image.Image) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	avatar.Blit(out, img, 0, 0)
	return out
}
