// Command sprites draws the cast's shared sheets (characters/sprites) with
// characters/avatar, from the looks in characters/characters.json.
//
//	go run ./characters/cmd/sprites
package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"github.com/kaobei-alabo/you-be-the-ball/characters/sprites"
)

func main() {
	out := flag.String("out", "characters/sprites", "directory to write the sheets to")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, "sprites:", err)
		os.Exit(1)
	}
}

func run(dir string) error {
	cast, err := characters.Load()
	if err != nil {
		return err
	}
	for _, c := range cast {
		a, err := avatar.For(c)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, sprites.File(c.ID))
		f, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("create %s: %w", path, err)
		}
		if err := png.Encode(f, sprites.Draw(a)); err != nil {
			f.Close()
			return fmt.Errorf("encode %s: %w", path, err)
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("close %s: %w", path, err)
		}
	}
	return nil
}
