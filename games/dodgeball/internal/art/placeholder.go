package art

import (
	"image/color"

	"github.com/hajimehoshi/bitmapfont/v3"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

var (
	colCarpet = color.RGBA{0x5a, 0x6e, 0x9c, 0xff}
	colDesk   = color.RGBA{0xb0, 0x84, 0x52, 0xff}
	colFloor  = color.RGBA{0x2e, 0x2a, 0x33, 0xff}
	colSkin   = color.RGBA{0xf1, 0xc2, 0x9a, 0xff}
	colDog    = color.RGBA{0xf4, 0xf0, 0xe6, 0xff}
	dogTies   = [2]color.RGBA{{0x5b, 0xa8, 0xf0, 0xff}, {0xe0, 0x4a, 0x4a, 0xff}}
	colGold   = color.RGBA{0xff, 0xd2, 0x5e, 0xff}
	colCollar = color.RGBA{0xd0, 0x30, 0x30, 0xff}
)

// placeholder draws flat-colour stand-ins so the game runs before the real
// pixel art exists: a shirt-coloured body with a skin-coloured head.
func placeholder(chars []roster.Character) (*Art, error) {
	a := &Art{
		Characters: make([]Character, len(chars)),
		Crown:      placeholderCrown(),
		Collar:     placeholderCollar(),
		Court:      court(),
		Font:       text.NewGoXFace(bitmapfont.Face),
		FontSmall:  text.NewGoXFace(bitmapfont.Face),
	}
	for i, c := range chars {
		a.Characters[i] = placeholderCharacter(c)
	}
	for i := range a.Dogs {
		a.Dogs[i] = placeholderDog(i)
	}
	return a, nil
}

func placeholderCrown() *ebiten.Image  { return box(PortraitW, PortraitH/4, colGold) }
func placeholderCollar() *ebiten.Image { return box(PortraitW, 3, colCollar) }

func placeholderCharacter(c roster.Character) Character {
	body := person(c.Shirt)
	walk := []*ebiten.Image{body, body}
	return Character{
		Idle:     [4]*ebiten.Image{body, body, body, body},
		Walk:     [4][]*ebiten.Image{walk, walk, walk, walk},
		Ball:     box(CharH, CharW/2, c.Shirt),
		Carried:  body,
		Portrait: box(PortraitW, PortraitH, c.Shirt),
	}
}

func placeholderDog(i int) Dog {
	d := dog(dogTies[i])
	return Dog{Run: []*ebiten.Image{d, d, d, d}, Carry: []*ebiten.Image{d, d, d, d}, Hero: box(HeroW, HeroH, colDog)}
}

func box(w, h int, c color.Color) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	img.Fill(c)
	return img
}

func person(shirt color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(CharW, CharH)
	vector.FillRect(img, 6, 12, 12, 20, shirt, false)
	vector.FillCircle(img, CharW/2, 8, 6, colSkin, false)
	return img
}

func dog(tie color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(DogW, DogH)
	vector.FillRect(img, 4, 10, 22, 10, colDog, false)
	vector.FillCircle(img, 26, 9, 6, colDog, false)
	vector.FillRect(img, 24, 2, 4, 3, tie, false)
	return img
}

func court() *ebiten.Image {
	img := ebiten.NewImage(sim.ScreenW, sim.ScreenH)
	img.Fill(colFloor)
	in := sim.Court.Inner
	vector.FillRect(img, float32(in.X), float32(in.Y), float32(in.W), float32(in.H), colCarpet, false)
	for _, o := range sim.Court.Out {
		for _, d := range o.Desks {
			vector.FillRect(img, float32(d.X), float32(d.Y), float32(d.W), float32(d.H), colDesk, false)
		}
	}
	return img
}
