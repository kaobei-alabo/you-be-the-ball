// Command courtpreview writes the generated court, scaled up with
// nearest-neighbour, to a PNG for eyeballing the art.
//
//	go run ./games/dodgeball/cmd/courtpreview [-o dist/court-preview.png] [-scale 2]
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/courtgen"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func main() {
	out := flag.String("o", "dist/court-preview.png", "output PNG path")
	scale := flag.Int("scale", 2, "integer upscale factor")
	flag.Parse()
	if err := run(*out, *scale); err != nil {
		fmt.Fprintln(os.Stderr, "courtpreview:", err)
		os.Exit(1)
	}
}

func run(path string, k int) error {
	if k < 1 {
		return fmt.Errorf("scale must be >= 1, got %d", k)
	}
	src := courtgen.Generate(sim.Court)
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx()*k, b.Dy()*k))
	for y := 0; y < dst.Bounds().Dy(); y++ {
		for x := 0; x < dst.Bounds().Dx(); x++ {
			dst.SetRGBA(x, y, src.RGBAAt(x/k, y/k))
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := png.Encode(f, dst); err != nil {
		f.Close()
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return f.Close()
}
