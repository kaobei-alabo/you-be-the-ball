package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"you-be-the-ball-cpn/internal/art/sheet"
	"you-be-the-ball-cpn/internal/roster"
)

// maxFrameColours is the per-frame palette budget [spec 15.2: ~16]. Skin,
// hair and shirt take 4 each (3 tones + outline); pants, shoes, eyes and
// the suit's shirt and tie share the rest.
const maxFrameColours = 20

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

// outlineColours is every colour a material can hand to the outline pass.
func outlineColours(t *testing.T) map[color.RGBA]bool {
	t.Helper()
	set := map[color.RGBA]bool{eyeDark: true, glassFrame: true}
	for _, m := range []heroMat{heroFur, heroApricot, heroFurBack, heroTieBlue, heroTieRed} {
		set[m.Line] = true
	}
	ramps := []Ramp{pantsRamp, shoeRamp, whiteRamp, tieRamp, furRamp, furCream, noseRamp,
		tongueRamp, dogTieBlue, dogTieRed, goldRamp, collarRamp, studRamp, gemRamp}
	for _, r := range skinRamps {
		ramps = append(ramps, r)
	}
	for _, c := range loadRoster(t) {
		ramps = append(ramps, RampFrom(c.Shirt), RampFrom(c.Look.HairColor))
	}
	for _, r := range ramps {
		set[r.Outline] = true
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

func TestFramesAreNotEmptyAndFitTheirCell(t *testing.T) {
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
		if n < 20 {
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
// `go run ./tools/avatar` was not re-run.
func TestCommittedSpritesAreUpToDate(t *testing.T) {
	for name, img := range sheets(t) {
		path := filepath.Join("..", "..", "assets", "sprites", name)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v (run go run ./tools/avatar)", name, err)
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
			t.Errorf("%s is stale; run go run ./tools/avatar", name)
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

func TestEveryRosterTraitHasAPart(t *testing.T) {
	for _, h := range roster.HairStyles {
		if _, ok := hairStyles[h]; !ok {
			t.Errorf("hair style %q has no part", h)
		}
	}
	for _, s := range roster.SkinTones {
		if _, ok := skinRamps[s]; !ok {
			t.Errorf("skin tone %q has no ramp", s)
		}
	}
	for _, g := range roster.GlassesStyles {
		if _, ok := glassesFront[g]; !ok && g != "none" {
			t.Errorf("glasses %q has no part", g)
		}
		if _, ok := glassesSide[g]; !ok && g != "none" {
			t.Errorf("glasses %q has no side part", g)
		}
	}
	for _, b := range roster.BeardStyles {
		if _, ok := beardFront[b]; !ok && b != "none" {
			t.Errorf("beard %q has no part", b)
		}
		if _, ok := beardSide[b]; !ok && b != "none" {
			t.Errorf("beard %q has no side part", b)
		}
	}
	for _, o := range roster.Outfits {
		if !knownOutfit(o) {
			t.Errorf("outfit %q has no part", o)
		}
	}
}

func TestEveryHairStyleRendersAllViews(t *testing.T) {
	base := loadRoster(t)[1]
	for name, h := range hairStyles {
		for _, rows := range [][]string{h.Front, h.Side, h.backMask()} {
			for _, r := range rows {
				if len(r) > HeadW {
					t.Errorf("%s: mask row %q is wider than %d", name, r, HeadW)
				}
			}
		}
		c := base
		c.Look.Hair = name
		a, err := AvatarFor(c)
		if err != nil {
			t.Fatal(err)
		}
		_ = a.Sheet() // must not panic on any mask character
	}
}

func TestAvatarForRejectsUnknownPartNamingCharacter(t *testing.T) {
	c := loadRoster(t)[0]
	c.Look.Hair = "mohawk"
	_, err := AvatarFor(c)
	if err == nil || !strings.Contains(err.Error(), c.ID) || !strings.Contains(err.Error(), "mohawk") {
		t.Errorf("err = %v, want it to name %s and mohawk", err, c.ID)
	}
}

func TestOutlinedAddsDarkRingWithRoundCorners(t *testing.T) {
	c := NewCanvas(5, 5)
	r := ramp(0xffffff, 0xcccccc, 0x888888, 0x223344)
	c.Rect(1, 1, 3, 3, InkOf(r, ToneMid))
	img := c.Outlined().Image()
	if got := img.RGBAAt(2, 0); got != r.Outline {
		t.Errorf("edge = %v, want outline %v", got, r.Outline)
	}
	if got := img.RGBAAt(0, 0); got.A != 0 {
		t.Errorf("corner = %v, want transparent (round corners)", got)
	}
	if got := img.RGBAAt(2, 2); got != r.Mid {
		t.Errorf("fill = %v, want %v", got, r.Mid)
	}
}

func TestRampFromIsOrderedAndHueShifted(t *testing.T) {
	for _, base := range []color.RGBA{rgb(0xe05252), rgb(0x17141a), rgb(0xf4f4f4), rgb(0x6e4a32)} {
		r := RampFrom(base)
		if !(luma(r.Light) > luma(r.Mid) && luma(r.Mid) > luma(r.Dark) && luma(r.Dark) > luma(r.Outline)) {
			t.Errorf("ramp for %v is not light > mid > dark > outline: %+v", base, r)
		}
		if r.Outline == (color.RGBA{0, 0, 0, 0xff}) {
			t.Errorf("ramp for %v uses pure black outline", base)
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
	ties := [2]heroMat{heroTieBlue, heroTieRed}
	for i, id := range sheet.DogIDs {
		r := sheet.DogHero()
		if r.Dx() != sheet.HeroW || r.Dy() != sheet.HeroH {
			t.Fatalf("%s: hero frame %v, want %dx%d", id, r, sheet.HeroW, sheet.HeroH)
		}
		hero := sub(files[id+".png"], r)
		if dogLooks[i].Hero().Bounds().Size() != r.Size() {
			t.Errorf("%s: Hero() is %v", id, dogLooks[i].Hero().Bounds())
		}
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
		if edges < 100 {
			t.Errorf("%s: only %d outline pixels", id, edges)
		}
		own, other := ties[i], ties[1-i]
		if n := counts[own.Base] + counts[own.Hi] + counts[own.Shade]; n < 20 {
			t.Errorf("%s: only %d pixels of its own tie colour", id, n)
		}
		if n := counts[other.Base] + counts[other.Hi] + counts[other.Shade]; n != 0 {
			t.Errorf("%s: %d pixels of the other dog's tie colour", id, n)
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
