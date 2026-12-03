// Command avatar builds dodgeball's character, dog and overlay sprite
// sheets with the shared drawing layer (characters/avatar), from the "look"
// traits of the cast (characters/characters.json) and of the boss, an
// extra (characters/extras.json) [spec 15.2, Q15]. It reads no photos:
// likeness comes from exaggerated traits, not downscaled pixels.
//
//	go run ./games/dodgeball/cmd/avatar          # write games/dodgeball/assets/sprites/*.png
//	go run ./games/dodgeball/cmd/avatar -preview dist/preview.png  # also write a review sheet
//	go run ./games/dodgeball/cmd/avatar -hero-preview dist/hero-preview.png  # cinematic dogs
//
// The sprite-sheet layout is documented in internal/art/sheet.
package main

import (
	"flag"
	"fmt"
	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
)

func main() {
	castDir := flag.String("characters", "characters", "the shared characters' directory, holding "+characters.CastFile+" and "+characters.ExtrasFile)
	out := flag.String("out", "games/dodgeball/assets/sprites", "output directory for sprite sheets")
	preview := flag.String("preview", "", "if set, also write a review contact sheet to this PNG")
	heroPreview := flag.String("hero-preview", "", "if set, also write the cinematic hero mock-up to this PNG")
	flag.Parse()
	if err := run(*castDir, *out, *preview, *heroPreview); err != nil {
		fmt.Fprintln(os.Stderr, "avatar:", err)
		os.Exit(1)
	}
}

func run(castDir, outDir, previewPath, heroPreviewPath string) error {
	chars, err := roster.LoadFrom(os.DirFS(castDir))
	if err != nil {
		return err
	}
	if err := generate(chars, outDir); err != nil {
		return err
	}
	if heroPreviewPath != "" {
		if err := writeHeroPreview(outDir, heroPreviewPath); err != nil {
			return err
		}
	}
	if previewPath == "" {
		return nil
	}
	return writePreview(chars, outDir, previewPath)
}

// Sheets renders every sprite file, keyed by file name under sprites/.
func Sheets(chars []roster.Character) (map[string]*image.RGBA, error) {
	files := map[string]*image.RGBA{}
	for _, c := range chars {
		a, err := avatar.For(c.Character)
		if err != nil {
			return nil, err
		}
		files[c.ID+".png"] = charSheet(a)
	}
	for i, d := range avatar.Dogs {
		files[d.ID+".png"] = dogSheet(d, heroStyles[i])
	}
	files[sheet.OverlayFile] = Overlays()
	return files, nil
}

func generate(chars []roster.Character, outDir string) error {
	files, err := Sheets(chars)
	if err != nil {
		return err
	}
	for name, img := range files {
		if err := writePNG(filepath.Join(outDir, name), img); err != nil {
			return err
		}
	}
	return nil
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir for %s: %w", path, err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}

func readPNG(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	out := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	avatar.Blit(out, img, 0, 0)
	return out, nil
}
