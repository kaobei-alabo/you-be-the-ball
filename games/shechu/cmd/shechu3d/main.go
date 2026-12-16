// Command shechu3d looks at 社畜亂打's generated 3D world and models outside
// a match: -view flies over the map, -export dir writes .glb files, PNG
// textures and the minimap for review (nothing is committed), -shot dir
// renders fixed frames from the game camera, -mask shows the picture-test
// (ID colour, top-down) view and -walls draws the Walk mask's edges in red
// over the 3D world. It is a tool: never registered in the app.
//
//	go run ./games/shechu/cmd/shechu3d -view
//	go run ./games/shechu/cmd/shechu3d -shot /tmp/shots -walls
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// opts are the command's flags.
type opts struct {
	view    bool
	export  string
	shot    string
	cast    string
	mask    bool
	walls   bool
	detail  int
	seconds time.Duration
	at      string
}

func main() {
	var o opts
	flag.BoolVar(&o.view, "view", false, "fly over the map (arrows or WASD move, J/K zoom the speed)")
	flag.StringVar(&o.export, "export", "", "write .glb, textures and the minimap to this directory, then exit")
	flag.StringVar(&o.shot, "shot", "", "render the fixed frames into this directory, then exit")
	flag.StringVar(&o.cast, "cast", "", "render all 14 社畜 and both 董事長立牌 standing together from the game camera (idle, cast, walk, from behind) into this directory, then exit")
	flag.BoolVar(&o.mask, "mask", false, "the picture-test view: solids and units in ID colours, straight down")
	flag.BoolVar(&o.walls, "walls", false, "draw the Walk mask's edges in red over the 3D world")
	flag.IntVar(&o.detail, "detail", 2, "picture size: 1 (768x432) or 2 (1536x864)")
	flag.DurationVar(&o.seconds, "seconds", 0, "with -view: exit after this long (0: when the window closes)")
	flag.StringVar(&o.at, "at", "", "with -view: start over this map point, x,y px")
	flag.Parse()
	if err := run(o); err != nil {
		fmt.Fprintln(os.Stderr, "shechu3d:", err)
		os.Exit(1)
	}
}

func run(o opts) error {
	if !o.view && o.export == "" && o.shot == "" && o.cast == "" && !o.mask {
		flag.Usage()
		return errors.New("say -view, -export, -shot, -cast or -mask")
	}
	t0 := time.Now()
	a, err := scene3d.Prepare().Wait(60 * time.Second)
	if err != nil {
		return err
	}
	fmt.Printf("assets: models %v, world %v (%d meshes, %d triangles), in all %v\n",
		a.ModelsTook.Round(time.Millisecond), a.WorldTook.Round(time.Millisecond),
		a.World.Stats.Meshes, a.World.Stats.Tris, time.Since(t0).Round(time.Millisecond))
	if o.export != "" {
		return export(a, o.export)
	}
	g := newTool(a, o)
	k := max(1, min(o.detail, 2))
	ebiten.SetWindowSize(ui.ScreenW*k, ui.ScreenH*k)
	ebiten.SetWindowTitle("shechu3d")
	ebiten.SetRunnableOnUnfocused(true)
	if err := ebiten.RunGame(g); err != nil && !errors.Is(err, ebiten.Termination) {
		return err
	}
	return g.err
}
