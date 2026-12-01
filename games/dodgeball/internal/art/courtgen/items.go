package courtgen

import "image/color"

// Item colours.
var (
	bezelDark  = Ramp{rgb(0x55576c), rgb(0x34364a), rgb(0x26283a), outlineCol}
	bezelWhite = Ramp{rgb(0xffffff), rgb(0xe6e7ef), rgb(0xc3c5d3), outlineCol}
	silver     = Ramp{rgb(0xeef0f5), rgb(0xcfd2dc), rgb(0xa8acbc), outlineCol}
	kbWhite    = Ramp{rgb(0xfbfbfe), rgb(0xe1e3ec), rgb(0xb7bacb), outlineCol}
	kbDark     = Ramp{rgb(0x8a8da3), rgb(0x5d6078), rgb(0x3d3f52), outlineCol}
	powerLED   = rgb(0x6af08a)

	// backShells are the colours a monitor's back can be.
	backShells = []Ramp{
		{rgb(0xb4b8ca), rgb(0x8f93a8), rgb(0x6f7388), outlineCol}, // grey
		{rgb(0xffffff), rgb(0xe2e4ec), rgb(0xb9bccb), outlineCol}, // white
		bezelDark,
	}
)

// monitorFront is a monitor facing the viewer: bezel, a picture, a chin
// with a power light, a neck and a foot.
func monitorFront(kind int, b Ramp) sprite {
	const w, sw, sh = 20, 18, 8
	p := newPen(w, 14)
	p.rect(0, 0, w, 11, b.Mid)
	p.rect(0, 0, w, 1, b.Light)
	p.rect(0, 0, 1, 11, b.Light)
	p.rect(0, 10, w, 1, b.Dark)
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			p.px(1+x, 1+y, screenPixel(kind, x, y, sw, sh))
		}
	}
	p.px(sw-2, 2, mix(p.img.RGBAAt(sw-2, 2), white, 0.5)) // glare
	p.px(sw-1, 1, mix(p.img.RGBAAt(sw-1, 1), white, 0.5))
	p.px(w-3, 9, powerLED)
	p.rect(8, 11, 4, 2, b.Dark)
	p.rect(8, 11, 1, 2, b.Mid)
	p.rect(5, 13, 10, 1, b.Mid)
	return p.finish()
}

// monitorBack is a monitor seen from behind: a shell with vents and a logo
// on a stand.
func monitorBack(b Ramp) sprite {
	p := newPen(20, 12)
	p.round(0, 0, 20, 9, b.Mid)
	p.rect(1, 0, 18, 1, b.Light)
	p.rect(1, 8, 18, 1, b.Dark)
	for x := 6; x < 14; x += 2 {
		p.px(x, 2, b.Dark)
		p.px(x, 6, b.Dark)
	}
	p.round(8, 3, 4, 3, b.Light) // round back plate
	p.px(9, 4, b.Dark)
	p.rect(8, 9, 4, 2, b.Dark)
	p.rect(5, 11, 10, 1, b.Mid)
	return p.finish()
}

// monitorSide is a monitor in profile with its screen facing west: a
// panel with a glowing edge, a bulging back, a neck and a foot.
func monitorSide(kind int, b Ramp) sprite {
	p := newPen(7, 16)
	p.rect(0, 0, 1, 12, screenPixel(kind, 1, 1, 18, 8))
	p.rect(1, 0, 1, 12, screenPixel(kind, 9, 5, 18, 8))
	p.rect(2, 0, 1, 12, b.Dark)
	p.rect(3, 0, 2, 12, b.Mid)
	p.rect(3, 0, 2, 1, b.Light)
	p.rect(5, 3, 1, 6, b.Mid)
	p.rect(5, 8, 1, 1, b.Dark)
	p.rect(3, 12, 2, 3, b.Dark)
	p.rect(0, 15, 7, 1, b.Mid)
	return p.finish()
}

// laptopFront is an open laptop facing the viewer.
func laptopFront(kind int) sprite {
	const sw, sh = 14, 7
	p := newPen(18, 12)
	p.rect(1, 0, 16, 9, bezelDark.Mid)
	p.rect(1, 0, 16, 1, bezelDark.Light)
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			p.px(2+x, 1+y, screenPixel(kind, x, y, sw, sh))
		}
	}
	p.rect(0, 9, 18, 3, silver.Mid)
	p.rect(0, 9, 18, 1, silver.Dark)
	for x := 2; x < 16; x += 2 {
		p.px(x, 10, silver.Dark)
	}
	p.rect(7, 11, 4, 1, silver.Light) // touchpad
	return p.finish()
}

// laptopBack is an open laptop seen from behind: the lid with a logo.
func laptopBack() sprite {
	p := newPen(16, 11)
	p.rect(0, 0, 16, 9, silver.Mid)
	p.rect(0, 0, 16, 1, silver.Light)
	p.rect(0, 8, 16, 1, silver.Dark)
	p.round(6, 3, 4, 3, silver.Light)
	p.rect(1, 9, 14, 2, silver.Dark)
	return p.finish()
}

// laptopSide is an open laptop facing west: the keyboard deck seen from
// above and the lid standing up on the east side.
func laptopSide(kind int) sprite {
	p := newPen(12, 12)
	p.rect(0, 3, 10, 8, silver.Mid)
	p.rect(0, 3, 10, 1, silver.Light)
	for y := 4; y < 10; y++ {
		for x := 1; x < 7; x += 2 {
			p.px(x+(y%2), y, silver.Dark)
		}
	}
	p.rect(10, 0, 1, 11, screenPixel(kind, 3, 3, 14, 7))
	p.rect(11, 0, 1, 11, silver.Dark)
	return p.finish()
}

// keyboard is a full keyboard seen from above: rows of keys and a space
// bar. Vertical keyboards are turned 90° for the end-line desks.
func keyboard(k Ramp, vertical bool) sprite {
	const w, h = 18, 5
	at := func(x, y int) color.RGBA {
		switch {
		case y == 0:
			return k.Light
		case y == h-1 && x >= 5 && x < 13:
			return k.Light // space bar
		case y == h-1 || x == 0 || x == w-1 || (x+y)%3 == 0:
			return k.Dark
		}
		return k.Light
	}
	if vertical {
		p := newPen(h, w)
		for y := 0; y < w; y++ {
			for x := 0; x < h; x++ {
				p.px(x, y, at(y, h-1-x))
			}
		}
		return p.finish()
	}
	p := newPen(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p.px(x, y, at(x, y))
		}
	}
	return p.finish()
}

func mouse(k Ramp) sprite {
	p := newPen(3, 4)
	p.round(0, 0, 3, 4, k.Light)
	p.px(1, 0, k.Dark)
	p.px(1, 1, k.Dark)
	p.px(2, 3, k.Dark)
	return p.finish()
}
