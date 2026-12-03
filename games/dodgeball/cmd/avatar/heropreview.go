package main

import (
	"fmt"
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"image"
	"image/draw"
	"math"
	"path/filepath"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// Hero preview mock-up of the cinematic ring (internal/render/cinefull.go),
// in game pixels before scaling. The ring is sized to hold the pair.
const (
	heroRingR     = 132.0 // outer gold ring radius
	heroRingInner = 0.86  // inner ring radius / outer
	heroPanel     = 280   // the ring panel's side
	heroPairGap   = 0     // px between the two hero frames (each has margins)
	heroPad       = 16    // px between preview cells
)

var (
	heroPreviewBG = avatar.RGB(0x14101e)
	heroRingGold  = avatar.RGB(0xf8c840)
)

// writeHeroPreview shows the committed heroes on a dark background: each
// dog alone at 1×, 2× and 3×, then the pair sitting side by side in a gold
// ring mock-up at 1× and 3×.
func writeHeroPreview(spritesDir, outPath string) error {
	var heroes []*image.RGBA
	for _, id := range sheet.DogIDs {
		sh, err := readPNG(filepath.Join(spritesDir, id+".png"))
		if err != nil {
			return err
		}
		heroes = append(heroes, sub(sh, sheet.DogHero()))
	}
	ring := heroRingPanel(heroes)
	var singles []*image.RGBA
	for k := 1; k <= 3; k++ {
		for _, h := range heroes {
			singles = append(singles, scaled(h, k))
		}
	}
	out := stackRows([][]*image.RGBA{singles, {ring, scaled(ring, 3)}})
	if err := writePNG(outPath, out); err != nil {
		return fmt.Errorf("hero preview: %w", err)
	}
	return nil
}

// stackRows packs each row's images left to right, bottom-aligned, and
// the rows top to bottom.
func stackRows(rows [][]*image.RGBA) *image.RGBA {
	w, h := 0, heroPad
	heights := make([]int, len(rows))
	for i, row := range rows {
		rw := heroPad
		for _, img := range row {
			rw += img.Bounds().Dx() + heroPad
			heights[i] = max(heights[i], img.Bounds().Dy())
		}
		w, h = max(w, rw), h+heights[i]+heroPad
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.NewUniform(heroPreviewBG), image.Point{}, draw.Src)
	y := heroPad
	for i, row := range rows {
		x := heroPad
		for _, img := range row {
			avatar.Blit(out, img, x, y+heights[i]-img.Bounds().Dy())
			x += img.Bounds().Dx() + heroPad
		}
		y += heights[i] + heroPad
	}
	return out
}

// heroRingPanel draws the double gold ring with the heroes sitting side by
// side at its centre, sharing one ground line.
func heroRingPanel(heroes []*image.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, heroPanel, heroPanel))
	draw.Draw(img, img.Bounds(), image.NewUniform(heroPreviewBG), image.Point{}, draw.Src)
	c := float64(heroPanel) / 2
	inner := heroRingR * heroRingInner
	for y := 0; y < heroPanel; y++ {
		for x := 0; x < heroPanel; x++ {
			d := math.Hypot(float64(x)+0.5-c, float64(y)+0.5-c)
			if math.Abs(d-heroRingR) <= 1 || math.Abs(d-inner) <= 0.5 {
				img.SetRGBA(x, y, heroRingGold)
			}
		}
	}
	total := heroPairGap * (len(heroes) - 1)
	for _, h := range heroes {
		total += h.Bounds().Dx()
	}
	x := (heroPanel - total) / 2
	for _, h := range heroes {
		b := h.Bounds()
		avatar.Blit(img, h, x, (heroPanel-b.Dy())/2)
		x += b.Dx() + heroPairGap
	}
	return img
}
