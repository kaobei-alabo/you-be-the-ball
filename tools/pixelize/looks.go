package main

import "image"

func box(x, y, s int) image.Rectangle { return image.Rect(x, y, x+s, y+s) }

// looks maps a character id to its face crop (in 256×256 source-photo
// pixels) and traits. Photos are not uniformly framed (one is a full-body
// pool shot), so crops are hand-tuned; a new character without an entry
// falls back to defaultLook, a centred head-and-shoulders crop.
var looks = map[string]Look{
	"moataz":   {Crop: box(55, 10, 145), Beard: 2},
	"champion": {Crop: box(38, 5, 190)},
	"ziv":      {Crop: box(24, 0, 232)},
	"ted":      {Crop: box(158, 28, 85), Shades: true},
	"chunyu":   {Crop: box(35, 0, 215)},
	"sheryl":   {Crop: box(60, 35, 190), Hair: 2},
	"melody":   {Crop: box(35, 10, 190), Hair: 2},
	"mia":      {Crop: box(30, 5, 195), Hair: 2},
	"salim":    {Crop: box(20, 0, 215), Glasses: true, Beard: 1},
	"wayne":    {Crop: box(60, 10, 150)},
	"sean":     {Crop: box(50, 0, 190)},
	"anson":    {Crop: box(40, 5, 165)},
	"alice":    {Crop: box(65, 0, 190), Hair: 1},
	"roy":      {Crop: box(65, 10, 135), Glasses: true},
}

var defaultLook = Look{Crop: box(40, 10, 176)}

func lookFor(id string) Look {
	if l, ok := looks[id]; ok {
		return l
	}
	return defaultLook
}
