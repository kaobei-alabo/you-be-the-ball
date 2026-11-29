package main

// Ellipse fills an ellipse centred at (cx, cy) with ramp r, shaded as a
// ball lit from the top-left. Pixel centres decide coverage, so edges stay
// hard (no anti-aliasing).
func (c *Canvas) Ellipse(cx, cy, rx, ry float64, r Ramp) {
	c.ellipse(cx, cy, rx, ry, func(u, v float64) Ink {
		l := -(0.55*u + 0.85*v)
		switch {
		case l > 0.45:
			return InkOf(r, ToneLight)
		case l < -0.4:
			return InkOf(r, ToneDark)
		}
		return InkOf(r, ToneMid)
	})
}

// FlatEllipse fills an ellipse with a single ink.
func (c *Canvas) FlatEllipse(cx, cy, rx, ry float64, k Ink) {
	c.ellipse(cx, cy, rx, ry, func(float64, float64) Ink { return k })
}

func (c *Canvas) ellipse(cx, cy, rx, ry float64, ink func(u, v float64) Ink) {
	for y := int(cy - ry - 1); y <= int(cy+ry+1); y++ {
		for x := int(cx - rx - 1); x <= int(cx+rx+1); x++ {
			u := (float64(x) + 0.5 - cx) / rx
			v := (float64(y) + 0.5 - cy) / ry
			if u*u+v*v <= 1 {
				c.Put(x, y, ink(u, v))
			}
		}
	}
}
