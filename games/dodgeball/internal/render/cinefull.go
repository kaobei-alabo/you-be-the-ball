package render

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// Full-screen cinematic layout [spec 15.5]. The technique follows
// pokesurvivor's judgment cinematic (dark screen, rotating rays, gold
// double ring, white silhouette, glowing title); the ring motif is bones
// and paw prints instead of gems.
const (
	cineCX         = sim.ScreenW / 2
	cineCY         = 80.0 * u // ring centre (160 at 768×432)
	cineR          = 64.0 * u // outer ring radius: wide enough for a pair of ~104×120 dogs
	cineInnerRatio = 0.82     // inner ring radius / outer
	cineHeroRise   = 0.3      // entry offset, in ring radii
	cineRays       = 16
	cineRayHalfW   = 0.045 // radians
	cineRayLen     = sim.ScreenW * 1.2
	cineRayAlpha   = 0.55
	cineDecor      = 12
	cineDecorSpin  = 0.7 // decorations spin at this fraction of the rays
	cineTitleScale = textHeading
	cineTitleGap   = 6.0 * u // ring bottom → title top
	cineSubGap     = 4.0 * u
	cineLetterPop  = 1.8 // initial extra scale of a dropping letter

	haloSize     = 256       // px of the radial gradient texture
	cinePairGap  = 2.0 * u   // art px between the two sitting dogs
	cineHeroArea = 2 * cineR // the pair must fit the square around the outer ring
	haloReach    = 0.75      // halo radius / hero longer side
	haloBase     = 0.55      // halo alpha without the pulse
	haloPulse    = 0.35      // extra halo alpha at the pulse peak
)

var (
	colCineDark = color.NRGBA{10, 6, 2, 0xff}
	colRay      = [3]float32{1, 0.84, 0.43}
	colCream    = color.RGBA{0xff, 0xf3, 0xc8, 0xff}
	// Bone and paw colours around the ring.
	decorColors = []color.RGBA{
		{0xff, 0xf3, 0xc8, 0xff}, // cream
		{0xff, 0x9a, 0xb8, 0xff}, // pink
		{0x8c, 0xd0, 0xff, 0xff}, // sky
		{0xff, 0xb0, 0x4a, 0xff}, // orange
	}
)

// cineState holds lazily built images used by the cinematic.
type cineState struct {
	white *ebiten.Image
	halo  *ebiten.Image
}

func (c *cineState) whitePixel() *ebiten.Image {
	if c.white == nil {
		c.white = ebiten.NewImage(1, 1)
		c.white.Fill(color.White)
	}
	return c.white
}

// haloImage is a white radial gradient (opaque centre, transparent edge)
// of haloSize px, tinted and scaled when drawn.
func (c *cineState) haloImage() *ebiten.Image {
	if c.halo != nil {
		return c.halo
	}
	pix := make([]byte, 4*haloSize*haloSize)
	mid := float64(haloSize-1) / 2
	for y := 0; y < haloSize; y++ {
		for x := 0; x < haloSize; x++ {
			d := math.Hypot(float64(x)-mid, float64(y)-mid) / mid
			a := math.Pow(math.Max(0, 1-d), 2) // smooth falloff
			v := byte(255 * a)
			o := 4 * (y*haloSize + x)
			pix[o], pix[o+1], pix[o+2], pix[o+3] = v, v, v, v // premultiplied
		}
	}
	c.halo = ebiten.NewImage(haloSize, haloSize)
	c.halo.WritePixels(pix)
	return c.halo
}

// heroImage is the dog's cinematic image, or its first run frame when the
// art has no Hero yet.
func (r *Renderer) heroImage(dog int) *ebiten.Image {
	if dog < 0 || dog >= len(r.Art.Dogs) {
		return nil
	}
	d := r.Art.Dogs[dog]
	if d.Hero != nil {
		return d.Hero
	}
	if len(d.Run) > 0 {
		return d.Run[0]
	}
	return nil
}

// drawCineFull paints the full-screen part: darkness, rays, ring, hero and
// title. f.Dark is also applied during the carry part by the caller.
func (r *Renderer) drawCineFull(dst *ebiten.Image, f view.CineFrame, hit sim.HitInfo, paused bool) {
	if f.RayAlpha > 0 {
		r.drawRays(dst, f)
	}
	if f.RingAlpha > 0 {
		drawRing(dst, f)
	}
	if f.HeroAlpha > 0 {
		r.drawHeroes(dst, f)
	}
	if f.TitleAlpha > 0 && !paused {
		r.drawCineTitle(dst, f, r.Chars[hit.Victim].NameZH)
	}
}

// drawRays fans cineRays light rays out from the ring centre, fading
// towards the screen edge.
func (r *Renderer) drawRays(dst *ebiten.Image, f view.CineFrame) {
	vs := make([]ebiten.Vertex, 0, cineRays*3)
	is := make([]uint16, 0, cineRays*3)
	a := float32(cineRayAlpha * f.RayAlpha)
	vtx := func(x, y float64, alpha float32) ebiten.Vertex {
		return ebiten.Vertex{
			DstX: float32(x), DstY: float32(y), SrcX: 0, SrcY: 0,
			ColorR: colRay[0] * alpha, ColorG: colRay[1] * alpha, ColorB: colRay[2] * alpha, ColorA: alpha,
		}
	}
	for i := 0; i < cineRays; i++ {
		th := f.RayAngle + 2*math.Pi*float64(i)/cineRays
		base := uint16(len(vs))
		vs = append(vs,
			vtx(cineCX, cineCY, a),
			vtx(cineCX+math.Cos(th-cineRayHalfW)*cineRayLen, cineCY+math.Sin(th-cineRayHalfW)*cineRayLen, 0),
			vtx(cineCX+math.Cos(th+cineRayHalfW)*cineRayLen, cineCY+math.Sin(th+cineRayHalfW)*cineRayLen, 0),
		)
		is = append(is, base, base+1, base+2)
	}
	dst.DrawTriangles(vs, is, r.cine.whitePixel(), nil)
}

func withAlpha(c color.RGBA, a float64) color.NRGBA {
	return color.NRGBA{c.R, c.G, c.B, uint8(255 * math.Max(0, math.Min(1, a)))}
}

// drawRing paints the gold double ring and the bone and paw decorations
// between its two circles.
func drawRing(dst *ebiten.Image, f view.CineFrame) {
	R := cineR * f.RingScale
	if R < 2*u {
		return
	}
	glow := withAlpha(colGold, f.RingAlpha*(0.15+0.2*f.Glow))
	vector.StrokeCircle(dst, cineCX, cineCY, float32(R), 6*u, glow, false)
	gold := withAlpha(colGold, f.RingAlpha)
	vector.StrokeCircle(dst, cineCX, cineCY, float32(R), 2*u, gold, false)
	inner := R * cineInnerRatio
	vector.StrokeCircle(dst, cineCX, cineCY, float32(inner), u, gold, false)
	mid := (R + inner) / 2
	k := f.RingScale * u
	for i := 0; i < cineDecor; i++ {
		th := f.RayAngle*cineDecorSpin + 2*math.Pi*float64(i)/cineDecor
		x, y := cineCX+math.Cos(th)*mid, cineCY+math.Sin(th)*mid
		col := withAlpha(decorColors[(i/2)%len(decorColors)], f.RingAlpha)
		if i%2 == 0 {
			drawBone(dst, x, y, th+math.Pi/2, k, col)
		} else {
			drawPaw(dst, x, y, th+math.Pi/2, k, col)
		}
	}
}

// rot rotates the local offset (lx, ly) by ang.
func rot(lx, ly, ang float64) (float64, float64) {
	s, c := math.Sincos(ang)
	return lx*c - ly*s, lx*s + ly*c
}

func dot(dst *ebiten.Image, cx, cy, lx, ly, ang, rad float64, col color.NRGBA) {
	dx, dy := rot(lx, ly, ang)
	vector.FillCircle(dst, float32(cx+dx), float32(cy+dy), float32(math.Max(rad, 0.5)), col, false)
}

// drawBone paints a bone: a bar with two knobs at each end.
func drawBone(dst *ebiten.Image, cx, cy, ang, k float64, col color.NRGBA) {
	x0, y0 := rot(-3.5*k, 0, ang)
	x1, y1 := rot(3.5*k, 0, ang)
	vector.StrokeLine(dst, float32(cx+x0), float32(cy+y0), float32(cx+x1), float32(cy+y1), float32(math.Max(1, 2*k)), col, false)
	for _, end := range []float64{-4, 4} {
		for _, side := range []float64{-1.2, 1.2} {
			dot(dst, cx, cy, end*k, side*k, ang, 1.3*k, col)
		}
	}
}

// drawPaw paints a paw print: one pad and four toes.
func drawPaw(dst *ebiten.Image, cx, cy, ang, k float64, col color.NRGBA) {
	dot(dst, cx, cy, 0, 1.2*k, ang, 2.2*k, col)
	for _, t := range [][2]float64{{-2.6, -1.2}, {-0.9, -2.9}, {0.9, -2.9}, {2.6, -1.2}} {
		dot(dst, cx, cy, t[0]*k, t[1]*k, ang, 1.1*k, col)
	}
}

// drawHeroes paints both dogs sitting side by side in their real colours
// (dog 0 with the blue tie on the left, dog 1 with the red tie on the right),
// on one ground line, over a soft gold/white glow halo that pulses.
func (r *Renderer) drawHeroes(dst *ebiten.Image, f view.CineFrame) {
	left, right := r.heroImage(0), r.heroImage(1)
	if left == nil || right == nil {
		return
	}
	lb, rb := left.Bounds(), right.Bounds()
	p := view.PairLayout(lb.Dx(), lb.Dy(), rb.Dx(), rb.Dy(), cinePairGap, cineHeroArea)
	// Whole-pixel positions keep the scaled pixel art crisp.
	x := math.Round(cineCX - p.TotalW/2)
	bottom := math.Round(cineCY + p.MaxH/2 + f.HeroRise*cineR*cineHeroRise)
	r.drawHalo(dst, f, cineCX, bottom-p.MaxH/2, math.Max(p.TotalW, p.MaxH))
	for _, d := range []struct {
		img *ebiten.Image
		dx  float64
	}{{left, p.X0}, {right, p.X1}} {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(p.Scale, p.Scale)
		op.GeoM.Translate(x+d.dx, bottom-float64(d.img.Bounds().Dy())*p.Scale)
		op.ColorScale.ScaleAlpha(float32(f.HeroAlpha))
		dst.DrawImage(d.img, op)
	}
}

// drawHalo paints the pulsing gold and cream glow centred on (cx, cy),
// sized to an object whose longer side is size px.
func (r *Renderer) drawHalo(dst *ebiten.Image, f view.CineFrame, cx, cy, size float64) {
	halo := r.cine.haloImage()
	hs := 2 * size * haloReach / haloSize
	ha := f.HeroAlpha * (haloBase + haloPulse*f.Glow)
	for _, layer := range []struct {
		k   float64
		col color.RGBA
		a   float64
	}{
		{1.0, colGold, 0.8},
		{0.6, colCream, 0.7},
	} {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-haloSize/2, -haloSize/2)
		op.GeoM.Scale(hs*layer.k, hs*layer.k)
		op.GeoM.Translate(cx, cy)
		op.ColorScale.ScaleWithColor(layer.col)
		op.ColorScale.ScaleAlpha(float32(ha * layer.a))
		dst.DrawImage(halo, op)
	}
}

// drawCineTitle paints 「魔塔斯的狗」 letter by letter, then the subtitle.
func (r *Renderer) drawCineTitle(dst *ebiten.Image, f view.CineFrame, victim string) {
	face := r.Art.Font
	runes := []rune(ui.CineTitle)
	widths := make([]float64, len(runes))
	total := 0.0
	for i, ch := range runes {
		widths[i] = textWidth(face, string(ch)) * cineTitleScale
		total += widths[i]
	}
	lh := float64(textLineHeight(face))
	top := cineCY + cineR + cineTitleGap
	x := cineCX - total/2
	for i, ch := range runes {
		if p := f.LetterAt(i); p > 0 {
			r.drawGoldLetter(dst, string(ch), x+widths[i]/2, top+lh*cineTitleScale/2,
				cineTitleScale*(1+(1-p)*cineLetterPop), f.TitleAlpha*p, f.Glow)
		}
		x += widths[i]
	}
	sub := fmt.Sprintf(ui.CineSubFormat, victim)
	drawShadowed(dst, face, sub, cineCX, top+lh*cineTitleScale+cineSubGap, style(colCream).faded(f.SubAlpha))
}

// drawGoldLetter paints one glyph centred on (cx, cy) with a dark outline
// and a pulsing gold glow.
func (r *Renderer) drawGoldLetter(dst *ebiten.Image, s string, cx, cy, scale, alpha, glow float64) {
	face := r.Art.Font
	w, _ := text.Measure(s, face, 0)
	lh := float64(textLineHeight(face))
	put := func(dx, dy, sc float64, col color.Color, a float64) {
		op := &text.DrawOptions{}
		op.GeoM.Translate(-w/2, -lh/2)
		op.GeoM.Scale(sc, sc)
		op.GeoM.Translate(cx+dx, cy+dy)
		op.ColorScale.ScaleWithColor(col)
		op.ColorScale.ScaleAlpha(float32(a))
		text.Draw(dst, s, face, op)
	}
	o := math.Max(1, scale/2)
	for _, d := range [][2]float64{{-o, 0}, {o, 0}, {0, -o}, {0, o}, {-o, -o}, {o, -o}, {-o, o}, {o, o}} {
		put(d[0], d[1], scale, colShadow, alpha)
	}
	put(0, 0, scale*(1.08+0.06*glow), colGold, alpha*(0.18+0.22*glow))
	put(0, 0, scale, colGold, alpha)
	put(0, -1, scale, colCream, alpha*0.35)
}

// drawCarry paints the dog dragging the victim out on the court.
func (r *Renderer) drawCarry(dst *ebiten.Image, v View, p float64) {
	s := v.State
	pose := view.CinematicPose(view.CarryProgress(p), victimPos(v))
	r.drawVictim(dst, s.LastHit.Victim, pose)
	r.drawDog(dst, s, pose, s.LastHit.Dog)
}
