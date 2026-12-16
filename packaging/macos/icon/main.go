//go:build ignore

// Command icon draws the macOS app icon from the project's own pixel art:
// a made-up player (no one in the cast) drawn by characters/avatar, and a
// pixel dodgeball, on a rounded square. scripts/make-icon.sh runs it and
// packs packaging/macos/AppIcon.icns.
//
//	go run packaging/macos/icon/main.go -out DIR
//
// writes DIR/icon_1024.png (the source, kept beside the generator) and the
// iconset sizes (DIR/AppIcon.iconset/icon_*.png) that iconutil expects.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	xdraw "golang.org/x/image/draw"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
)

const (
	size = 1024
	// Apple's icon grid: an 824-pixel rounded square, inset 100, corner 185.
	inset, radius = 100, 185
	cell          = 16 // one art pixel, in icon pixels
)

func main() {
	out := flag.String("out", ".", "directory to write the icon PNGs to")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, "icon:", err)
		os.Exit(1)
	}
}

func run(dir string) error {
	img, err := draw()
	if err != nil {
		return err
	}
	if err := save(filepath.Join(dir, "icon_1024.png"), img); err != nil {
		return err
	}
	set := filepath.Join(dir, "AppIcon.iconset")
	if err := os.MkdirAll(set, 0o755); err != nil {
		return err
	}
	for _, s := range []int{16, 32, 128, 256, 512} {
		for _, k := range []int{1, 2} {
			name := fmt.Sprintf("icon_%dx%d.png", s, s)
			if k == 2 {
				name = fmt.Sprintf("icon_%dx%d@2x.png", s, s)
			}
			if err := save(filepath.Join(set, name), scale(img, s*k)); err != nil {
				return err
			}
		}
	}
	return nil
}

func draw() (*image.RGBA, error) {
	player := []*characters.Character{{
		ID: "icon", NameZH: "球", ShirtHex: "#f0a020",
		Look: characters.Look{
			Hair: "crop_up", HairColorHex: "#3a2418", Skin: "tan", Outfit: "hoodie",
			InnerHex: "#fff2d0", AccentHex: "#e8443c", Expression: "grin",
		},
	}}
	if err := characters.Resolve(player); err != nil {
		return nil, err
	}
	a, err := avatar.For(*player[0])
	if err != nil {
		return nil, err
	}
	face := a.Portrait()

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	// The background: a blue court wall in pixel bands, lighter at the top.
	top, bottom := color.RGBA{0x4a, 0x8c, 0xe0, 0xff}, color.RGBA{0x1f, 0x3c, 0x80, 0xff}
	for y := 0; y < size; y++ {
		band := float64((y-inset)/cell) / float64((size-2*inset)/cell)
		c := mix(top, bottom, math.Max(0, math.Min(1, band)))
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	// The player, shoulders on the bottom edge, a little left of centre.
	const faceScale = cell
	fx, fy := 512-avatar.PortraitW*faceScale/2-3*cell, size-inset-avatar.PortraitH*faceScale+2*cell
	blitScaled(img, face, fx, fy, faceScale)
	// The ball, in the top right corner, flying in at the player: you
	// be the ball.
	drawBall(img, 772, 268, 7)
	// Cut to the rounded square, antialiased.
	mask(img)
	return img, nil
}

// drawBall draws a pixel ball of r art pixels around icon pixel (cx, cy).
func drawBall(img *image.RGBA, cx, cy, r int) {
	var (
		line  = color.RGBA{0x4a, 0x10, 0x14, 0xff}
		shade = color.RGBA{0xb0, 0x24, 0x2c, 0xff}
		base  = color.RGBA{0xe8, 0x44, 0x3c, 0xff}
		light = color.RGBA{0xff, 0x8c, 0x6c, 0xff}
		shine = color.RGBA{0xff, 0xf4, 0xe8, 0xff}
	)
	for j := -r - 1; j <= r; j++ {
		for i := -r - 1; i <= r; i++ {
			// Centre of the art pixel, relative to the ball's centre.
			x, y := float64(i)+0.5, float64(j)+0.5
			d := math.Hypot(x, y)
			var c color.RGBA
			switch {
			case d > float64(r)+0.5:
				continue
			case d > float64(r)-0.7:
				c = line
			case x+y > float64(r)*0.55:
				c = shade
			case math.Hypot(x+float64(r)*0.38, y+float64(r)*0.38) < float64(r)*0.2:
				c = shine
			case math.Hypot(x+float64(r)*0.3, y+float64(r)*0.3) < float64(r)*0.48:
				c = light
			default:
				c = base
			}
			fill(img, cx+i*cell, cy+j*cell, cell, c)
		}
	}
}

func blitScaled(dst *image.RGBA, src *image.RGBA, x0, y0, k int) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			fill(dst, x0+(x-b.Min.X)*k, y0+(y-b.Min.Y)*k, k, c)
		}
	}
}

func fill(img *image.RGBA, x0, y0, k int, c color.RGBA) {
	for y := y0; y < y0+k; y++ {
		for x := x0; x < x0+k; x++ {
			if image.Pt(x, y).In(img.Rect) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

// mask keeps the rounded square, with 4×4 samples per pixel on its edge.
func mask(img *image.RGBA) {
	const n = 4
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			in := 0
			for sy := 0; sy < n; sy++ {
				for sx := 0; sx < n; sx++ {
					if inside(float64(x)+(float64(sx)+0.5)/n, float64(y)+(float64(sy)+0.5)/n) {
						in++
					}
				}
			}
			c := img.RGBAAt(x, y)
			f := float64(in) / (n * n)
			img.SetRGBA(x, y, color.RGBA{
				uint8(float64(c.R) * f), uint8(float64(c.G) * f), uint8(float64(c.B) * f), uint8(float64(c.A) * f),
			})
		}
	}
}

func inside(x, y float64) bool {
	lo, hi := float64(inset), float64(size-inset)
	if x < lo || x > hi || y < lo || y > hi {
		return false
	}
	cx := math.Max(lo+radius, math.Min(hi-radius, x))
	cy := math.Max(lo+radius, math.Min(hi-radius, y))
	return math.Hypot(x-cx, y-cy) <= radius
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(p, q uint8) uint8 { return uint8(math.Round(float64(p) + (float64(q)-float64(p))*t)) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xff}
}

func scale(src *image.RGBA, s int) *image.RGBA {
	if s == size {
		return src
	}
	dst := image.NewRGBA(image.Rect(0, 0, s, s))
	xdraw.CatmullRom.Scale(dst, dst.Rect, src, src.Rect, xdraw.Src, nil)
	return dst
}

func save(path string, img image.Image) error {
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
