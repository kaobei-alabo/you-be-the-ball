package courtgen

import "image/color"

// Prop colours (desk items and the office props around the court).
var (
	propEdge  = rgb(0x1a1622)
	bezel     = rgb(0x34323f)
	bezelHi   = rgb(0x4c4a5a)
	keyLight  = rgb(0xe8e8f0)
	keyMid    = rgb(0xb4b4c6)
	paper     = rgb(0xf6f3e8)
	paperDim  = rgb(0xd8d4c6)
	inkLine   = rgb(0x98a2c0)
	coffee    = rgb(0x5a341c)
	leafLight = rgb(0x7cc45a)
	leafMid   = rgb(0x45943f)
	leafDark  = rgb(0x2f6b2c)
	potMid    = rgb(0xc0663e)
	potDark   = rgb(0x8a4026)
	noteY     = rgb(0xf6dc5c)
	noteYDark = rgb(0xd0ae2e)
	notePink  = rgb(0xf39ac0)
)

func screen(light, mid, dark color.RGBA) map[byte]color.RGBA {
	return map[byte]color.RGBA{
		'b': bezel, 'h': bezelHi, 'S': light, 's': mid, 'd': dark, 'k': keyLight, 'K': keyMid,
	}
}

var (
	monitorRows = []string{
		"hbbbbbbbbb",
		"bSSssssssb",
		"bSsssssssb",
		"bsssssssdb",
		"bbbbbbbbbb",
		"....bb....",
		"kkkkkkkkkk",
		"KKKKKKKKKK",
	}
	codeRows = []string{
		"hbbbbbbbbb",
		"bSSSs.ssdb",
		"bdSSSSsddb",
		"bSSdSSSsdb",
		"bbbbbbbbbb",
		"....bb....",
		"kkkkkkkkkk",
		"KKKKKKKKKK",
	}

	sprMonitorBlue = newSprite(propEdge, screen(rgb(0xc8f4ff), rgb(0x5cc8ec), rgb(0x2f86c0)), monitorRows...)
	sprMonitorTeal = newSprite(propEdge, screen(rgb(0xc8ffe8), rgb(0x48c0a0), rgb(0x2a8a78)), monitorRows...)
	sprMonitorCode = newSprite(propEdge, map[byte]color.RGBA{
		'b': bezel, 'h': bezelHi, 'S': rgb(0x7cf08a), 's': rgb(0xf0e070), 'd': rgb(0x243040),
		'k': keyLight, 'K': keyMid,
	}, fillDots(codeRows, 'd')...)

	sprLaptop = newSprite(propEdge, screen(rgb(0xe0d8ff), rgb(0x9a8ae0), rgb(0x6a5ab8)),
		".bbbbbbbb.",
		".bSssssdb.",
		".bssssssb.",
		"kkkkkkkkkk",
		"kKKKKKKKKk",
	)

	sprMug = newSprite(propEdge, map[byte]color.RGBA{'w': paper, 'W': paperDim, 'c': coffee},
		"wwww.",
		"wccwW",
		"wwwwW",
		"WWWW.",
	)

	sprPapers = newSprite(propEdge, map[byte]color.RGBA{'p': paper, 'P': paperDim, 'l': inkLine},
		"pppppP",
		"pllllP",
		"ppppPP",
		"plllPP",
		"PPPPPP",
	)

	sprNotes = newSprite(propEdge, map[byte]color.RGBA{'y': noteY, 'Y': noteYDark, 'r': notePink},
		"yyy.",
		"yyYrr",
		"YYYrr",
	)

	sprDeskPlant = newSprite(propEdge, map[byte]color.RGBA{
		'L': leafLight, 'M': leafMid, 'D': leafDark, 't': potMid, 'T': potDark,
	},
		".LML.",
		"LMLMD",
		"MDMDM",
		".DMD.",
		".tTt.",
		".tTT.",
	)
)

// fillDots turns the transparent pixels inside a screen into key k, so the
// code-editor monitor has no holes.
func fillDots(rows []string, k byte) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		b := []byte(r)
		if i >= 1 && i <= 3 {
			for j := range b {
				if b[j] == '.' {
					b[j] = k
				}
			}
		}
		out[i] = string(b)
	}
	return out
}

// placed is a sprite placed on a desk surface: centred horizontally and
// bottom-aligned, then nudged by (dx, dy).
type placed struct {
	spr    sprite
	dx, dy int
}

// monitorSet is the first tile of every desk: a monitor and keyboard.
func monitorSet(h float64) []placed {
	switch {
	case h < 0.45:
		return []placed{{sprMonitorBlue, 0, 0}}
	case h < 0.75:
		return []placed{{sprMonitorTeal, 0, 0}}
	default:
		return []placed{{sprMonitorCode, 0, 0}}
	}
}

// clutterSet is the second tile of a desk: small things, picked by h.
func clutterSet(h float64) []placed {
	switch {
	case h < 0.22:
		return []placed{{sprPapers, -3, -1}, {sprMug, 3, 0}}
	case h < 0.42:
		return []placed{{sprDeskPlant, 0, 0}}
	case h < 0.60:
		return []placed{{sprLaptop, 0, 0}}
	case h < 0.80:
		return []placed{{sprNotes, -3, -3}, {sprMug, 3, 0}}
	default:
		return []placed{{sprPapers, -2, 0}, {sprDeskPlant, 4, 0}}
	}
}
