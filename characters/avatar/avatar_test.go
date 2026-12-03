package avatar

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
)

// maxFrameColours is the per-frame palette budget [spec 16.2]. At 40×56
// with 4–5 tones per material, skin, hair, outfit, inner layer, pattern,
// pants, shoes and an accent take ~5 each; eyes, mouth, glasses and metal
// share the rest. Still far from a photo's thousands of colours.
const maxFrameColours = 56

// people is the cast and the extras: everyone the shared layer draws.
func people(t *testing.T) []characters.Character {
	t.Helper()
	cast, err := characters.Load()
	if err != nil {
		t.Fatal(err)
	}
	extras, err := characters.Extras()
	if err != nil {
		t.Fatal(err)
	}
	return append(cast, extras...)
}

func avatarOf(t *testing.T, c characters.Character) Avatar {
	t.Helper()
	a, err := For(c)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// frames is every frame the shared layer draws: each person standing in
// every direction and their portrait, and each dog running and carrying.
func frames(t *testing.T) map[string]*image.RGBA {
	t.Helper()
	out := map[string]*image.RGBA{}
	for _, c := range people(t) {
		a := avatarOf(t, c)
		for _, d := range Dirs {
			out[c.ID+"/idle"+string(rune('0'+d))] = a.Idle(d)
		}
		out[c.ID+"/portrait"] = a.Portrait()
	}
	for _, d := range Dogs {
		for i, g := range RunCycle {
			out[d.ID+"/run"+string(rune('0'+i))] = d.Frame(g, false)
			out[d.ID+"/carry"+string(rune('0'+i))] = d.Frame(g, true)
		}
	}
	return out
}

func TestFramesAreOutlinedHardEdgedAndSmallPalette(t *testing.T) {
	ok, err := LineColours(people(t))
	if err != nil {
		t.Fatal(err)
	}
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

// TestCharacterFramesAreDetailed guards against the "MS Paint" look the
// v1.2 redraw replaced [spec 16]: a front idle frame must use many
// colours, and no single colour may cover a large share of the figure.
func TestCharacterFramesAreDetailed(t *testing.T) {
	for _, c := range people(t) {
		img := avatarOf(t, c).Idle(Down)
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

// TestCharacterFeetTouchTheGround: games anchor people at bottom-centre, so
// standing frames must reach the second-last row (the last is the shoe
// outline).
func TestCharacterFeetTouchTheGround(t *testing.T) {
	for _, c := range people(t) {
		a := avatarOf(t, c)
		for _, d := range Dirs {
			img := a.Idle(d)
			last := -1
			for y := 0; y < FrameH; y++ {
				for x := 0; x < FrameW; x++ {
					if img.RGBAAt(x, y).A != 0 {
						last = y
					}
				}
			}
			if last != FrameH-1 {
				t.Errorf("%s idle%d: lowest row %d, want %d", c.ID, d, last, FrameH-1)
			}
		}
	}
}

func TestFrameSizes(t *testing.T) {
	a := avatarOf(t, people(t)[0])
	if got := a.Idle(Left).Bounds().Size(); got != image.Pt(FrameW, FrameH) {
		t.Errorf("idle is %v, want %dx%d", got, FrameW, FrameH)
	}
	if got := a.Portrait().Bounds().Size(); got != image.Pt(PortraitW, PortraitH) {
		t.Errorf("portrait is %v, want %dx%d", got, PortraitW, PortraitH)
	}
	if got := Dogs[0].Frame(RunCycle[0], false).Bounds().Size(); got != image.Pt(DogW, DogH) {
		t.Errorf("dog frame is %v, want %dx%d", got, DogW, DogH)
	}
}

func TestFacingLeftIsFacingRightMirrored(t *testing.T) {
	a := avatarOf(t, people(t)[0])
	left, right := a.Idle(Left), FlipH(a.Idle(Right))
	if !slices.Equal(left.Pix, right.Pix) {
		t.Error("idle left is not idle right mirrored")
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

func TestEveryCastTraitHasAPart(t *testing.T) {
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
		name       string
		cast, here []string
	}{
		{"outfit", characters.Outfits, knownOutfits}, {"hat", characters.Hats, knownHats},
		{"legwear", characters.LegwearStyles, knownLegwear}, {"pattern", characters.Patterns, knownPatterns},
		{"expression", characters.Expressions, knownExpressions}, {"accessory", characters.Accessories, knownAccessories},
	}
	for _, v := range vocab {
		for _, s := range v.cast {
			if !slices.Contains(v.here, s) {
				t.Errorf("%s %q has no part", v.name, s)
			}
		}
	}
}

// poses draws c in every pose the shared layer has and in the side views a
// game composes from Frame, side by side.
func poses(a Avatar) *image.RGBA {
	parts := []*image.RGBA{a.Portrait()}
	for _, d := range Dirs {
		parts = append(parts, a.Idle(d))
	}
	out := image.NewRGBA(image.Rect(0, 0, FrameW*len(parts), FrameH))
	for i, p := range parts {
		Blit(out, p, i*FrameW, 0)
	}
	return out
}

// variants renders every value of one trait on a base character and
// requires each to change the drawing, so no part silently draws nothing.
func variants(t *testing.T, trait string, values []string, set func(*characters.Look, string)) {
	t.Helper()
	base := people(t)[1]
	var prev *image.RGBA
	for _, v := range values {
		c := base
		c.Look.Accessories = nil
		set(&c.Look, v)
		a, err := For(c)
		if err != nil {
			t.Fatalf("%s %q: %v", trait, v, err)
		}
		img := poses(a) // must not panic in any view
		if prev != nil && slices.Equal(prev.Pix, img.Pix) {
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
	by := map[string]characters.Character{}
	for _, c := range people(t) {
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

func TestAGoldWatchIsGold(t *testing.T) {
	c := people(t)[0]
	c.Look.Accessories = []string{"watch"}
	silver := avatarOf(t, c)
	c.Look.Accessories = []string{"gold_watch"}
	gold := avatarOf(t, c)
	if silver.WatchMat != Silver || gold.WatchMat != Gold {
		t.Errorf("watch materials %v and %v, want silver and gold", silver.WatchMat, gold.WatchMat)
	}
	if slices.Equal(poses(silver).Pix, poses(gold).Pix) {
		t.Error("a gold watch draws the same as a silver one")
	}
}

func TestForRejectsUnknownPartNamingCharacter(t *testing.T) {
	c := people(t)[0]
	for _, bad := range []func(*characters.Look){
		func(l *characters.Look) { l.Hair = "mohawk" },
		func(l *characters.Look) { l.Hat = "mohawk" },
		func(l *characters.Look) { l.Accessories = []string{"mohawk"} },
	} {
		cc := c
		bad(&cc.Look)
		_, err := For(cc)
		if err == nil || !strings.Contains(err.Error(), c.ID) || !strings.Contains(err.Error(), "mohawk") {
			t.Errorf("err = %v, want it to name %s and mohawk", err, c.ID)
		}
	}
}

// TestDogFramesWearTheirTie: the tie colour tells the dogs apart.
func TestDogFramesWearTheirTie(t *testing.T) {
	for i, d := range Dogs {
		own, other := d.Tie, Dogs[1-i].Tie
		for f, g := range RunCycle {
			for _, carrying := range []bool{false, true} {
				img := d.Frame(g, carrying)
				n, bad := 0, 0
				b := img.Bounds()
				for y := 0; y < b.Dy(); y++ {
					for x := 0; x < b.Dx(); x++ {
						switch img.RGBAAt(x, y) {
						case own.Hi, own.Base, own.Shade:
							n++
						case other.Hi, other.Base, other.Shade:
							bad++
						}
					}
				}
				if n < 6 || bad > 0 {
					t.Errorf("%s frame %d carrying %v: %d own tie pixels, %d of the other dog's", d.ID, f, carrying, n, bad)
				}
			}
		}
	}
}

func TestOutlinedAddsDarkRingWithRoundCorners(t *testing.T) {
	c := NewCanvas(5, 5)
	m := NewMat(0xffffff, 0xcccccc, 0x888888, 0x555555, 0x223344)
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
	low, high := NewMat(0xffffff, 0xcccccc, 0x999999, 0x666666, 0x333333), NewMat(0xffeeee, 0xcc8888, 0x995555, 0x663333, 0x330000)
	p.Add(Box(0, 0, 11, 5), low, Opt{Group: 1})
	p.Add(Box(4, 0, 5, 5), high, Opt{Group: 2})              // other group: outlined
	p.Add(Box(8, 0, 9, 5), low, Opt{Group: 1, Strand: true}) // same group: crease
	c := p.Canvas()
	if got := c.At(3, 2); got != high.Line {
		t.Errorf("left of the other group's part = %v, want its line %v", got, high.Line)
	}
	if got := c.At(7, 2); got != low.Deep {
		t.Errorf("left of a strand = %v, want crease %v", got, low.Deep)
	}
}

func TestMatFromIsOrderedAndHueShifted(t *testing.T) {
	for _, base := range []color.RGBA{RGB(0xe05252), RGB(0x17141a), RGB(0xf4f4f4), RGB(0x6e4a32), RGB(0x3a2418), RGB(0xefe2cc)} {
		m := MatFrom(base)
		if !(luma(m.Hi) >= luma(m.Base) && luma(m.Base) > luma(m.Shade) && luma(m.Shade) > luma(m.Deep) && luma(m.Deep) > luma(m.Line)) {
			t.Errorf("material for %v is not hi >= base > shade > deep > line: %+v", base, m)
		}
		if m.Line == (color.RGBA{0, 0, 0, 0xff}) {
			t.Errorf("material for %v uses a pure black line", base)
		}
	}
	// a warm cream must not shade through magenta into pink
	if m := MatFrom(RGB(0xefe2cc)); m.Shade.R > m.Shade.G+30 {
		t.Errorf("cream shade %v drifted pink", m.Shade)
	}
}
