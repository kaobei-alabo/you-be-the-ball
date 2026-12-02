package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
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

// outlineColours is every colour a material can hand to the outline pass.
func outlineColours(t *testing.T) map[color.RGBA]bool {
	t.Helper()
	set := map[color.RGBA]bool{eyeDark: true, glassFrame: true}
	mats := []Mat{eyeMat, mouthMat, whiteMat, tieMat, goldMat, silverMat, shadeLens, tongueMat,
		noseMat, dogTieBlue, dogTieRed, collarMat, studMat, gemMat, furMat, furCream,
		heroFur, heroApricot, heroFurBack}
	for _, m := range skinMats {
		mats = append(mats, m)
	}
	for _, c := range loadRoster(t) {
		a, err := AvatarFor(c)
		if err != nil {
			t.Fatal(err)
		}
		mats = append(mats, a.Hair, a.Top, a.Inner, a.PatternMat, a.Pants, a.Shoes, a.Accent, a.Stubble)
	}
	for _, m := range mats {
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

// TestCharacterFramesAreDetailed guards against the "MS Paint" look the
// v1.2 redraw replaced [spec 16]: a front idle frame must use many
// colours, and no single colour may cover a large share of the figure.
func TestCharacterFramesAreDetailed(t *testing.T) {
	files := sheets(t)
	for _, c := range loadRoster(t) {
		img := sub(files[c.ID+".png"], sheet.Idle(0))
		counts := map[color.RGBA]int{}
		total := 0
		b := img.Bounds()
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				if p := img.RGBAAt(x, y); p.A != 0 {
					counts[p]++
					total++
				}
			}
		}
		if len(counts) < 20 {
			t.Errorf("%s: front idle uses only %d colours", c.ID, len(counts))
		}
		for col, n := range counts {
			if n*100 > total*35 {
				t.Errorf("%s: colour %v covers %d of %d pixels (a big flat block)", c.ID, col, n, total)
			}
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

// TestCharacterFeetTouchTheGround: the renderer anchors sprites at
// bottom-centre, so standing frames must reach the second-last row (the
// last is the shoe outline).
func TestCharacterFeetTouchTheGround(t *testing.T) {
	files := sheets(t)
	for _, c := range loadRoster(t) {
		for d := 0; d < 4; d++ {
			img := sub(files[c.ID+".png"], sheet.Idle(d))
			last := -1
			for y := 0; y < sheet.CharH; y++ {
				for x := 0; x < sheet.CharW; x++ {
					if img.RGBAAt(x, y).A != 0 {
						last = y
					}
				}
			}
			if last != sheet.CharH-1 {
				t.Errorf("%s idle%d: lowest row %d, want %d", c.ID, d, last, sheet.CharH-1)
			}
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

func TestEveryRosterTraitHasAPart(t *testing.T) {
	for _, h := range characters.HairStyles {
		if _, ok := hairStyles[h]; !ok {
			t.Errorf("hair style %q has no part", h)
		}
	}
	for _, s := range characters.SkinTones {
		if _, ok := skinMats[s]; !ok {
			t.Errorf("skin tone %q has no material", s)
		}
	}
	for _, g := range characters.GlassesStyles {
		_, front := glassesFront[g]
		_, side := glassesSide[g]
		if g != "none" && (!front || !side) {
			t.Errorf("glasses %q: front part %v, side part %v", g, front, side)
		}
	}
	for _, b := range characters.BeardStyles {
		if _, ok := beardShapes(b, ViewFront); !ok && b != "none" {
			t.Errorf("beard %q has no part", b)
		}
	}
	vocab := []struct {
		name         string
		roster, here []string
	}{
		{"outfit", characters.Outfits, knownOutfits}, {"hat", characters.Hats, knownHats},
		{"legwear", characters.LegwearStyles, knownLegwear}, {"pattern", characters.Patterns, knownPatterns},
		{"expression", characters.Expressions, knownExpressions}, {"accessory", characters.Accessories, knownAccessories},
	}
	for _, v := range vocab {
		for _, s := range v.roster {
			if !slices.Contains(v.here, s) {
				t.Errorf("%s %q has no part", v.name, s)
			}
		}
	}
}

// variants renders every value of one trait on a base character and
// requires each to change the sheet, so no part silently draws nothing.
func variants(t *testing.T, trait string, values []string, set func(*characters.Look, string)) {
	t.Helper()
	base := loadRoster(t)[2]
	var prev *image.RGBA
	for _, v := range values {
		c := base
		c.Look.Accessories = nil
		set(&c.Look, v)
		a, err := AvatarFor(c)
		if err != nil {
			t.Fatalf("%s %q: %v", trait, v, err)
		}
		img := a.Sheet() // must not panic in any view
		if prev != nil && samePixels(prev, img) {
			t.Errorf("%s %q draws the same as the previous value", trait, v)
		}
		prev = img
	}
}

func TestEveryPartRendersAndShows(t *testing.T) {
	variants(t, "hair", characters.HairStyles, func(l *characters.Look, v string) { l.Hair = v })
	variants(t, "outfit", characters.Outfits, func(l *characters.Look, v string) { l.Outfit = v })
	variants(t, "hat", characters.Hats, func(l *characters.Look, v string) { l.Hat = v })
	variants(t, "legwear", characters.LegwearStyles, func(l *characters.Look, v string) { l.Legwear = v })
	variants(t, "pattern", characters.Patterns, func(l *characters.Look, v string) { l.Pattern = v })
	variants(t, "expression", characters.Expressions, func(l *characters.Look, v string) { l.Expression = v })
	variants(t, "glasses", characters.GlassesStyles, func(l *characters.Look, v string) { l.Glasses = v })
	variants(t, "beard", characters.BeardStyles, func(l *characters.Look, v string) { l.Beard = v })
	variants(t, "accessory", characters.Accessories, func(l *characters.Look, v string) { l.Accessories = []string{v} })
}

// TestLookalikesAreSeparated: the four characters that were near-identical
// in v1.1 (black short hair, light skin) must now differ at a glance:
// pairwise different hair style, outfit and outfit colour [spec 16.2].
func TestLookalikesAreSeparated(t *testing.T) {
	by := map[string]roster.Character{}
	for _, c := range loadRoster(t) {
		by[c.ID] = c
	}
	ids := []string{"champion", "chunyu", "anson", "wayne"}
	for i, a := range ids {
		for _, b := range ids[i+1:] {
			ca, cb := by[a], by[b]
			if ca.Look.Hair == cb.Look.Hair || ca.Look.Outfit == cb.Look.Outfit || ca.ShirtHex == cb.ShirtHex {
				t.Errorf("%s and %s share hair, outfit or outfit colour", a, b)
			}
			if slices.Equal(ca.Look.Accessories, cb.Look.Accessories) && ca.Look.Hat == cb.Look.Hat && ca.Look.Glasses == cb.Look.Glasses {
				t.Errorf("%s and %s have the same signature items", a, b)
			}
		}
	}
}

func TestBossWearsWhiteSuitRedTieAndGoatee(t *testing.T) {
	for _, c := range loadRoster(t) {
		if !c.Boss {
			continue
		}
		l := c.Look
		if l.Outfit != "suit" || l.Beard != "goatee" || luma(c.Shirt) < luma(rgb(0xe0e0e0)) {
			t.Errorf("boss look = %+v, shirt %v", l, c.Shirt)
		}
		if l.Accent.R < 0xb0 || l.Accent.G > 0x60 {
			t.Errorf("boss tie (accent) %v is not red", l.Accent)
		}
	}
}

func TestAvatarForRejectsUnknownPartNamingCharacter(t *testing.T) {
	c := loadRoster(t)[0]
	for _, bad := range []func(*characters.Look){
		func(l *characters.Look) { l.Hair = "mohawk" },
		func(l *characters.Look) { l.Hat = "mohawk" },
		func(l *characters.Look) { l.Accessories = []string{"mohawk"} },
	} {
		cc := c
		bad(&cc.Look)
		_, err := AvatarFor(cc)
		if err == nil || !strings.Contains(err.Error(), c.ID) || !strings.Contains(err.Error(), "mohawk") {
			t.Errorf("err = %v, want it to name %s and mohawk", err, c.ID)
		}
	}
}

func TestOutlinedAddsDarkRingWithRoundCorners(t *testing.T) {
	c := NewCanvas(5, 5)
	m := mat(0xffffff, 0xcccccc, 0x888888, 0x555555, 0x223344)
	c.Rect(1, 1, 3, 3, InkOf(m, ToneBase))
	img := c.Outlined().Image()
	if got := img.RGBAAt(2, 0); got != m.Line {
		t.Errorf("edge = %v, want outline %v", got, m.Line)
	}
	if got := img.RGBAAt(0, 0); got.A != 0 {
		t.Errorf("corner = %v, want transparent (round corners)", got)
	}
	if got := img.RGBAAt(2, 2); got != m.Base {
		t.Errorf("fill = %v, want %v", got, m.Base)
	}
}

func TestPainterLinesBetweenGroupsAndCreasesWithin(t *testing.T) {
	p := NewPainter(12, 6)
	low, high := mat(0xffffff, 0xcccccc, 0x999999, 0x666666, 0x333333), mat(0xffeeee, 0xcc8888, 0x995555, 0x663333, 0x330000)
	p.Add(rectS(0, 0, 11, 5), low, Opt{Group: 1})
	p.Add(rectS(4, 0, 5, 5), high, Opt{Group: 2})              // other group: outlined
	p.Add(rectS(8, 0, 9, 5), low, Opt{Group: 1, Strand: true}) // same group: crease
	c := p.Canvas()
	if got := c.At(3, 2); got != high.Line {
		t.Errorf("left of the other group's part = %v, want its line %v", got, high.Line)
	}
	if got := c.At(7, 2); got != low.Deep {
		t.Errorf("left of a strand = %v, want crease %v", got, low.Deep)
	}
}

func TestMatFromIsOrderedAndHueShifted(t *testing.T) {
	for _, base := range []color.RGBA{rgb(0xe05252), rgb(0x17141a), rgb(0xf4f4f4), rgb(0x6e4a32), rgb(0x3a2418), rgb(0xefe2cc)} {
		m := MatFrom(base)
		if !(luma(m.Hi) >= luma(m.Base) && luma(m.Base) > luma(m.Shade) && luma(m.Shade) > luma(m.Deep) && luma(m.Deep) > luma(m.Line)) {
			t.Errorf("material for %v is not hi >= base > shade > deep > line: %+v", base, m)
		}
		if m.Line == (color.RGBA{0, 0, 0, 0xff}) {
			t.Errorf("material for %v uses a pure black line", base)
		}
	}
	// a warm cream must not shade through magenta into pink
	if m := MatFrom(rgb(0xefe2cc)); m.Shade.R > m.Shade.G+30 {
		t.Errorf("cream shade %v drifted pink", m.Shade)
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
	ties := [2]Mat{heroTieBlue, heroTieRed}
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
		if n := counts[tongueMat.Base]; n < 10 {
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

// TestDogRunFramesWearTheirTie: the in-game dogs show their tie colour too.
func TestDogRunFramesWearTheirTie(t *testing.T) {
	files := sheets(t)
	for i, id := range sheet.DogIDs {
		own, other := dogLooks[i].Tie, dogLooks[1-i].Tie
		for f := 0; f < sheet.DogFrames; f++ {
			for _, r := range []image.Rectangle{sheet.DogRun(f), sheet.DogCarry(f)} {
				img := sub(files[id+".png"], r)
				n, bad := 0, 0
				for y := 0; y < r.Dy(); y++ {
					for x := 0; x < r.Dx(); x++ {
						switch img.RGBAAt(x, y) {
						case own.Hi, own.Base, own.Shade:
							n++
						case other.Hi, other.Base, other.Shade:
							bad++
						}
					}
				}
				if n < 6 || bad > 0 {
					t.Errorf("%s frame %v: %d own tie pixels, %d of the other dog's", id, r, n, bad)
				}
			}
		}
	}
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
