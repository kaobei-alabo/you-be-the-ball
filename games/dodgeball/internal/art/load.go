package art

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io/fs"

	"github.com/hajimehoshi/bitmapfont/v3"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/assets"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/courtgen"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// FontFile is the embedded CJK pixel font (Fusion Pixel 12px, Traditional
// Chinese, SIL OFL 1.1; see CREDITS.md). Its glyphs are designed for 12px.
const (
	FontFile = "fonts/fusion-pixel-12px-proportional-zh_hant.ttf"
	FontSize = 12
)

// Load builds the art for chars from the embedded sprites. A character (or
// dog, overlay, font) whose files are missing falls back to the flat-colour
// placeholder, so adding a roster entry before its sprite exists never
// crashes. A file that exists but is malformed is an error.
func Load(chars []roster.Character) (*Art, error) {
	return LoadFS(assets.FS, chars)
}

// LoadFS is Load over an arbitrary filesystem laid out like assets.FS.
func LoadFS(fsys fs.FS, chars []roster.Character) (*Art, error) {
	a := &Art{Characters: make([]Character, len(chars)), Court: courtImage()}
	for i, c := range chars {
		ch, ok, err := loadCharacter(fsys, c.ID)
		if err != nil {
			return nil, err
		}
		if !ok {
			ch = placeholderCharacter(c)
		}
		a.Characters[i] = ch
	}
	for i, id := range sheet.DogIDs {
		d, ok, err := loadDog(fsys, id)
		if err != nil {
			return nil, err
		}
		if !ok {
			d = placeholderDog(i)
		}
		a.Dogs[i] = d
	}
	if err := loadOverlays(fsys, a); err != nil {
		return nil, err
	}
	a.Font, a.FontSmall = loadFonts(fsys)
	return a, nil
}

func courtImage() *ebiten.Image {
	return ebiten.NewImageFromImage(courtgen.Generate(sim.Court))
}

// readSheet decodes sprites/<name>; ok=false means the file does not exist.
func readSheet(fsys fs.FS, name string, w, h int) (*image.RGBA, bool, error) {
	raw, err := fs.ReadFile(fsys, "sprites/"+name)
	if err != nil {
		return nil, false, nil //nolint:nilerr // missing sprite is the documented fallback case
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, false, fmt.Errorf("art: decode %s: %w", name, err)
	}
	if b := img.Bounds(); b.Dx() != w || b.Dy() != h {
		return nil, false, fmt.Errorf("art: %s is %dx%d, want %dx%d", name, b.Dx(), b.Dy(), w, h)
	}
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	return rgba, true, nil
}

func frame(sh *image.RGBA, r image.Rectangle) *ebiten.Image {
	return ebiten.NewImageFromImage(sh.SubImage(r))
}

func loadCharacter(fsys fs.FS, id string) (Character, bool, error) {
	sh, ok, err := readSheet(fsys, id+".png", sheet.CharSheetW, sheet.CharSheetH)
	if err != nil || !ok {
		return Character{}, false, err
	}
	var c Character
	for d := 0; d < 4; d++ {
		c.Idle[d] = frame(sh, sheet.Idle(d))
		for i := 0; i < sheet.WalkFrames; i++ {
			c.Walk[d] = append(c.Walk[d], frame(sh, sheet.Walk(d, i)))
		}
	}
	c.Ball = frame(sh, sheet.Ball())
	c.Carried = frame(sh, sheet.Carried())
	c.Portrait = frame(sh, sheet.Portrait())
	return c, true, nil
}

func loadDog(fsys fs.FS, id string) (Dog, bool, error) {
	sh, ok, err := readSheet(fsys, id+".png", sheet.DogSheetW, sheet.DogSheetH)
	if err != nil || !ok {
		return Dog{}, false, err
	}
	var d Dog
	for i := 0; i < sheet.DogFrames; i++ {
		d.Run = append(d.Run, frame(sh, sheet.DogRun(i)))
		d.Carry = append(d.Carry, frame(sh, sheet.DogCarry(i)))
	}
	d.Hero = frame(sh, sheet.DogHero())
	return d, true, nil
}

func loadOverlays(fsys fs.FS, a *Art) error {
	sh, ok, err := readSheet(fsys, sheet.OverlayFile, sheet.OverlaySheetW, sheet.OverlaySheetH)
	if err != nil {
		return err
	}
	if !ok {
		a.Crown, a.Collar = placeholderCrown(), placeholderCollar()
		return nil
	}
	a.Crown = frame(sh, sheet.Crown())
	a.Collar = frame(sh, sheet.Collar())
	return nil
}

// loadFont returns the embedded pixel font, or bitmapfont if it is missing
// or unreadable (CJK still renders, just in a different style).
func loadFont(fsys fs.FS) text.Face {
	raw, err := fs.ReadFile(fsys, FontFile)
	if err == nil {
		src, err := text.NewGoTextFaceSource(bytes.NewReader(raw))
		if err == nil {
			return &text.GoTextFace{Source: src, Size: FontSize}
		}
	}
	return text.NewGoXFace(bitmapfont.Face)
}
