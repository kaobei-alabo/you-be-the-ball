// Command pixelize turns the private coworker photos into the processed
// pixel art the game embeds.
//
//	go run ./tools/pixelize -raw assets/raw -out assets/sprites
//	go run ./tools/pixelize -preview dist/preview.png      (after generating)
//
// The sprite-sheet layout is documented in internal/art/sheet. Raw photos
// are only ever read, never copied or embedded.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg" // photo decoders
	"image/png"
	"os"
	"path/filepath"

	"you-be-the-ball-cpn/internal/art/sheet"
)

type entry struct {
	ID    string `json:"id"`
	Boss  bool   `json:"boss"`
	Shirt string `json:"shirt"`
	Photo string `json:"photo"`
}

func main() {
	raw := flag.String("raw", "assets/raw", "directory with the original photos (read-only)")
	out := flag.String("out", "assets/sprites", "output directory for processed sprite sheets")
	chars := flag.String("characters", "assets/characters.json", "roster file")
	preview := flag.String("preview", "", "if set, only write a contact sheet of -out and the court to this PNG")
	flag.Parse()
	var err error
	if *preview != "" {
		err = writePreview(*chars, *out, *preview)
	} else {
		err = generate(*raw, *out, *chars)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "pixelize:", err)
		os.Exit(1)
	}
}

func loadRoster(path string) ([]entry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var es []entry
	if err := json.Unmarshal(b, &es); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return es, nil
}

func generate(rawDir, outDir, charsPath string) error {
	es, err := loadRoster(charsPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for _, e := range es {
		photo, err := readImage(filepath.Join(rawDir, e.Photo))
		if err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
		shirt, err := parseHex(e.Shirt)
		if err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
		head := BuildHead(photo, lookFor(e.ID))
		sh := BuildCharacter(head, Outfit{Shirt: shirt, Boss: e.Boss})
		if err := writePNG(filepath.Join(outDir, e.ID+".png"), sh); err != nil {
			return err
		}
	}
	return generateDogs(rawDir, outDir)
}

func generateDogs(rawDir, outDir string) error {
	ties := [2]struct{ file string }{{"dog1_boss.png"}, {"dog2_banwan.png"}}
	tieCols := [2]string{"#3d8be8", "#e0403f"} // blue / red hair ties, per photos
	for i, d := range ties {
		photo, err := readImage(filepath.Join(rawDir, d.file))
		if err != nil {
			return fmt.Errorf("%s: %w", d.file, err)
		}
		tie, err := parseHex(tieCols[i])
		if err != nil {
			return err
		}
		sh := BuildDog(DogLook{Fur: SampleDogFur(photo), Tie: tie})
		if err := writePNG(filepath.Join(outDir, sheet.DogIDs[i]+".png"), sh); err != nil {
			return err
		}
	}
	return writePNG(filepath.Join(outDir, sheet.OverlayFile), BuildOverlays())
}

func readImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return img, nil
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return f.Close()
}
