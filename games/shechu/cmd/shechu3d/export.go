package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
)

// export writes every generated model as .glb and the ground tiles and the
// minimap as PNG into dir, for review in other tools (nothing is committed).
func export(a *scene3d.Assets, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, s := range a.Specs {
		p := filepath.Join(dir, s.Name()+".glb")
		if err := os.WriteFile(p, a.Models[s].GLB, 0o644); err != nil {
			return err
		}
	}
	for i, img := range a.World.Ground {
		if err := writePNG(filepath.Join(dir, fmt.Sprintf("ground%d.png", i)), img); err != nil {
			return err
		}
	}
	if err := writePNG(filepath.Join(dir, "minimap.png"), a.World.Minimap); err != nil {
		return err
	}
	fmt.Printf("wrote %d models, 4 ground tiles and the minimap to %s\n", len(a.Specs), dir)
	return nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
