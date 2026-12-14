// Command mapcheck checks 社畜亂打's map without the test suite: it runs
// world.Check, writes the walk masks as /tmp/shechu-mask.png (Walk white,
// MinionLane tinted, obstacles red, lots outlined, props as dots by class)
// and prints the shortest paths of map.md section 8 against the measured
// ones. It is a tool: never registered in the app.
//
//	go run ./games/shechu/cmd/mapcheck
package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

func main() {
	out := flag.String("png", "/tmp/shechu-mask.png", "where to write the mask picture")
	scale := flag.Int("scale", 2, "picture pixels per 4 px mask cell")
	flag.Parse()
	w := world.Get()
	if err := writePNG(w, *out, *scale); err != nil {
		fmt.Fprintln(os.Stderr, "mapcheck:", err)
		os.Exit(1)
	}
	fmt.Printf("mask picture: %s (%d x %d)\n", *out, world.MaskW**scale, world.MaskH**scale)
	fmt.Printf("open cells: Walk %d, MinionLane %d of %d; %d lots, %d props, %d areas, %d landmarks\n",
		w.Masks[world.LayerWalk].Count(), w.Masks[world.LayerMinionLane].Count(), world.MaskW*world.MaskH,
		len(w.Lots), len(w.Props), len(w.Areas), len(w.Landmarks))
	printPaths(w)
	errs := w.Check()
	for _, err := range errs {
		fmt.Fprintln(os.Stderr, "mapcheck:", err)
	}
	if len(errs) > 0 {
		fmt.Fprintf(os.Stderr, "mapcheck: %d problems\n", len(errs))
		os.Exit(1)
	}
	fmt.Println("world.Check: ok")
}

// printPaths prints map.md section 8's table against the measured walks.
func printPaths(w *world.World) {
	fmt.Println()
	fmt.Println("shortest walks from the blue respawn (px): map.md, measured as map.md did (8-way), 16-way, difference")
	for _, r := range w.Paths() {
		fmt.Printf("  %-34s %6.0f %6.0f %6.0f %+6.1f%%\n", r.Name, r.Want, r.Got, r.True, 100*(r.Got-r.Want)/r.Want)
	}
	fmt.Println()
}

func writePNG(w *world.World, path string, scale int) error {
	if scale < 1 || scale > 8 {
		return fmt.Errorf("scale %d: want 1 to 8", scale)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, picture(w, scale)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
