package courtgen

import "image/color"

// Shared colours for small desk things and floor props.
var (
	leafLight = rgb(0x8fd46a)
	leafMid   = rgb(0x57a84a)
	leafDark  = rgb(0x357a3a)
	potLight  = rgb(0xf3f0ea)
	potMid    = rgb(0xd9d4ca)
	potDark   = rgb(0xb0a998)
	terraMid  = rgb(0xd07a4e)
	terraDark = rgb(0x9c5232)
	paper     = rgb(0xfbfaf4)
	paperDim  = rgb(0xdedbd0)
	inkLine   = rgb(0x9aa6c8)
	coffee    = rgb(0x5a341c)
)

func pal(kv ...any) map[byte]color.RGBA {
	m := map[byte]color.RGBA{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i].(byte)] = kv[i+1].(color.RGBA)
	}
	return m
}

// mug is a coffee mug in 3/4 view in body colour b.
func mug(b color.RGBA) sprite {
	return charSprite(pal(byte('r'), mix(b, white, 0.5), byte('c'), coffee, byte('b'), b, byte('B'), shade(b, 0.78)),
		"rrrr..",
		"rccr..",
		"bbbBBB",
		"bbbB.B",
		"bbbBBB",
		"bbbB..",
	)
}

var (
	sprPlantSmall = charSprite(pal(byte('L'), leafLight, byte('M'), leafMid, byte('D'), leafDark,
		byte('p'), potLight, byte('P'), potMid, byte('q'), potDark),
		"..L...L...",
		".LML.LML..",
		"LMMDLMDML.",
		".DMLMMLMDL",
		"LMDMDMDMM.",
		".DDMLMDD..",
		"..pppppp..",
		"..pPPPPq..",
		"...PPPq...",
	)
	sprSucculent = charSprite(pal(byte('L'), leafLight, byte('M'), leafMid, byte('D'), leafDark,
		byte('t'), terraMid, byte('T'), terraDark),
		".L.L.",
		"LMLML",
		"DMDMD",
		"ttttT",
		".ttT.",
	)
	sprPapers = charSprite(pal(byte('w'), paper, byte('d'), paperDim, byte('i'), inkLine),
		"wwwwwww...",
		"wiiiiww...",
		"wwwwwwwdd.",
		"wiiiwwwdd.",
		"wwwwwwwdd.",
		"wiiiiwwdd.",
		".dddddddd.",
	)
	sprGamepad = charSprite(pal(byte('g'), rgb(0x4a4c60), byte('G'), rgb(0x6a6d86),
		byte('r'), rgb(0xe8505a), byte('b'), rgb(0x4a9ae8), byte('k'), rgb(0x2a2b38)),
		".GGGGGGGG.",
		"GgkgggrgbG",
		"gkkkgggbgg",
		"ggkggbgrgg",
		".ggg..ggg.",
	)
	sprLamp = charSprite(pal(byte('s'), rgb(0xf5c45a), byte('S'), rgb(0xd99a30), byte('l'), rgb(0xfff3c0),
		byte('a'), rgb(0x6d7088), byte('A'), rgb(0x4b4e64)),
		"..ssss.",
		".sssSSS",
		"..llll.",
		".a.....",
		".a.....",
		"a......",
		"a......",
		"AAAA...",
	)
	sprBooks = charSprite(pal(byte('r'), rgb(0xd45a5a), byte('b'), rgb(0x4a78c8), byte('g'), rgb(0x5aac6a),
		byte('w'), paper, byte('y'), rgb(0xf0c04a)),
		"rrrrrrrw.",
		"bbbbbbbbw",
		"wwwwwwwww",
		".ggggggw.",
		".yyyyyyyw",
	)
	sprPhone = charSprite(pal(byte('k'), rgb(0x2a2b38), byte('s'), rgb(0x7ab8f0), byte('S'), rgb(0xb8e0ff)),
		"kkkk",
		"kSsk",
		"kssk",
		"kssk",
		"kkkk",
	)
	sprHeadphones = charSprite(pal(byte('h'), rgb(0x3e4056), byte('H'), rgb(0x66698a), byte('c'), rgb(0xe26a8a)),
		".HHHHH.",
		"H.....h",
		"h.....h",
		"cc...cc",
		"cc...cc",
	)
	sprPenCup = charSprite(pal(byte('r'), rgb(0xe05050), byte('b'), rgb(0x4a7ae0), byte('y'), rgb(0xf0c040),
		byte('c'), rgb(0x8ab0d8), byte('C'), rgb(0x6a90b8)),
		"r.y.",
		"rby.",
		"cccC",
		"cccC",
		"cccC",
	)
	sprBottle = charSprite(pal(byte('k'), rgb(0x4a4c60), byte('a'), rgb(0x9fd8f5), byte('A'), rgb(0x5eaee0)),
		".kk.",
		"aaaA",
		"aAaA",
		"aaaA",
		"aaaA",
		"AAAA",
	)
	sprNotes = charSprite(pal(byte('y'), rgb(0xf8de62), byte('Y'), rgb(0xd8b83a), byte('p'), rgb(0xf5a0c4)),
		"ppp..",
		"pyyyy",
		"pyyyy",
		".YYYY",
	)
	sprCube = charSprite(pal(byte('r'), rgb(0xe05050), byte('g'), rgb(0x52b86a), byte('b'), rgb(0x4a7ae0),
		byte('y'), rgb(0xf0d040), byte('w'), white),
		"rgb",
		"ywr",
		"bry",
	)

	// sprPlantBig is a leafy potted plant for corner desks.
	sprPlantBig = charSprite(pal(byte('L'), leafLight, byte('M'), leafMid, byte('D'), leafDark,
		byte('p'), potLight, byte('P'), potMid, byte('q'), potDark),
		"....L..L.....",
		"..LLM.LML.L..",
		".LMMDLMMDLML.",
		"LMMDMMDMMLMDL",
		".DMLDMMLDMMD.",
		"LMDMMLDMMDML.",
		".DLMDMMDMLDD.",
		"..DDMDMDMDD..",
		"...pppppppp..",
		"...pPPPPPPq..",
		"....PPPPPq...",
		"....PPPPPq...",
		".....qqqq....",
	)
	// sprPrinter is a desktop printer with a sheet coming out.
	sprPrinter = charSprite(pal(byte('w'), paper, byte('i'), inkLine, byte('g'), rgb(0xe4e6ee),
		byte('G'), rgb(0xb4b8c8), byte('d'), rgb(0x3e4052), byte('l'), powerLED),
		"...wwwww...",
		"...wiiiw...",
		"ggggggggggg",
		"gdddddddddG",
		"gGGGGGGGGGG",
		"glGGGGGGGGG",
		"GGGGGGGGGGG",
	)
	// sprCoffeeMaker is a small espresso machine.
	sprCoffeeMaker = charSprite(pal(byte('k'), rgb(0x3e4052), byte('K'), rgb(0x5a5d74), byte('s'), silver.Mid,
		byte('S'), silver.Light, byte('r'), rgb(0xe05050), byte('c'), white),
		"SSSSSSS",
		"sKKKKKs",
		"sKr.rKs",
		"sK...Ks",
		"sK.c.Ks",
		"skkkkks",
		"sssssss",
	)
)

// mugColours are the colours a mug can be.
var mugColours = []color.RGBA{rgb(0xe05a5a), white, rgb(0x5ab0c8), rgb(0xf2c44a), rgb(0x8a7ad8)}

// smallItems is every small desk thing the hash can pick, in any seat.
var smallItems = func() []sprite {
	items := []sprite{sprPlantSmall, sprSucculent, sprPapers, sprGamepad, sprLamp,
		sprBooks, sprPhone, sprHeadphones, sprPenCup, sprBottle, sprNotes, sprCube}
	for _, c := range mugColours {
		items = append(items, mug(c))
	}
	return items
}()

// cornerItems is what can stand on a corner desk.
var cornerItems = []sprite{sprPlantBig, sprPrinter, sprCoffeeMaker, sprPlantBig}
