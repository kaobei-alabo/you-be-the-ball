package courtgen

import "image/color"

// screenKinds is how many different pictures a monitor or laptop can show.
const screenKinds = 8

var (
	white    = rgb(0xffffff)
	inkGrey  = rgb(0xd3d6e2)
	codeBg   = rgb(0x22273a)
	skyBlue  = rgb(0x8fd3f4)
	grassTop = rgb(0x6cc46a)
)

// screenPixel is pixel (x, y) of a w×h screen showing picture kind:
// a sunset wallpaper, code, a spreadsheet, a bar chart, a video call,
// space, a platform game or a design tool.
func screenPixel(kind, x, y, w, h int) color.RGBA {
	switch kind % screenKinds {
	case 0:
		return sunsetPixel(x, y, w, h)
	case 1:
		return codePixel(x, y)
	case 2:
		return sheetPixel(x, y)
	case 3:
		return chartPixel(x, y, h)
	case 4:
		return callPixel(x, y, w, h)
	case 5:
		return spacePixel(x, y, w)
	case 6:
		return gamePixel(x, y, w, h)
	}
	return designPixel(x, y, w)
}

func sunsetPixel(x, y, w, h int) color.RGBA {
	bands := []color.RGBA{rgb(0x5a4a9c), rgb(0x9a5aa8), rgb(0xe0709a), rgb(0xf7a46a), rgb(0xfbd27a)}
	col := bands[min(y*len(bands)/h, len(bands)-1)]
	if dx, dy := x-w*2/3, y-h/2; dx*dx+dy*dy <= 4 {
		col = rgb(0xfff1b0) // sun
	}
	if ridge := h - 2 - abs((x%9)-4)/2; y >= ridge {
		col = rgb(0x3a2d5c) // mountains
	}
	return col
}

func codePixel(x, y int) color.RGBA {
	if y%2 == 1 {
		return codeBg
	}
	line := y / 2
	indent := []int{1, 3, 3, 5, 3, 1}[line%6]
	length := 4 + int(noise(line, 0, 21)*10)
	if x < indent || x >= indent+length {
		return codeBg
	}
	cols := []color.RGBA{rgb(0x7cd38a), rgb(0xf0c674), rgb(0x81a2f0), rgb(0xe07a8a)}
	if x < indent+2 {
		return cols[(line+1)%len(cols)]
	}
	return cols[line%len(cols)]
}

func sheetPixel(x, y int) color.RGBA {
	switch {
	case y == 0:
		return rgb(0x3fa35a)
	case x%5 == 0 || y%2 == 0:
		return inkGrey
	case x < 5:
		return rgb(0xeef3ff)
	}
	return white
}

func chartPixel(x, y, h int) color.RGBA {
	bars := []color.RGBA{rgb(0x4a86e8), rgb(0xf29b38), rgb(0x52b86a), rgb(0xe0607a)}
	if y == h-1 {
		return inkGrey
	}
	if x%4 == 0 {
		return white
	}
	bar := x / 4
	height := 2 + int(noise(bar, 0, 22)*float64(h-2))
	if y >= h-1-height {
		return bars[bar%len(bars)]
	}
	return white
}

func callPixel(x, y, w, h int) color.RGBA {
	tile, lx := x*2/w, x%(w/2)
	bg := []color.RGBA{rgb(0x4c5b8a), rgb(0x6a4c7a)}[tile]
	skin := []color.RGBA{rgb(0xf2c7a0), rgb(0xa8704a)}[tile]
	hair := []color.RGBA{rgb(0x3a2a20), rgb(0x1e1a1a)}[tile]
	cx, cy := w/4, h/2
	dx, dy := lx-cx, y-cy
	switch {
	case lx == w/2-1 || lx == 0 && tile == 1:
		return rgb(0x1a1d2a)
	case dy <= -2 && abs(dx) <= 2 && y > 0:
		return hair
	case dx*dx+dy*dy <= 4:
		return skin
	case y >= h-2 && abs(dx) <= 3:
		return skin // shoulders
	}
	return bg
}

func spacePixel(x, y, w int) color.RGBA {
	if dx, dy := x-w/3, y-4; dx*dx+dy*dy <= 6 {
		if dx < 0 && dy < 0 {
			return rgb(0xffc08a)
		}
		return rgb(0xe07a4a) // planet
	}
	if noise(x, y, 23) < 0.12 {
		return white
	}
	return rgb(0x1a2150)
}

func gamePixel(x, y, w, h int) color.RGBA {
	ground := h - 2
	switch {
	case y >= ground:
		if y == ground {
			return grassTop
		}
		return rgb(0x9a6a3a)
	case x >= w/3 && x < w/3+2 && y >= ground-3:
		return rgb(0xe04a4a) // hero
	case x >= w*2/3 && x < w*2/3+3 && y == ground-4:
		return rgb(0xd09a50) // floating block
	case y == 1 && (x/3)%3 == 0:
		return white // clouds
	}
	return skyBlue
}

func designPixel(x, y, w int) color.RGBA {
	switch {
	case x < 3:
		return rgb(0x2c2c36) // tool bar
	case x >= w-3:
		return rgb(0xe9e9ef) // properties
	case y >= 1 && y <= 3 && x >= 5 && x <= 9:
		return rgb(0xa58cf0)
	case y >= 4 && y <= 6 && x >= 8 && x <= 13:
		return rgb(0xf5b84a)
	}
	return rgb(0xf6f6f9)
}
