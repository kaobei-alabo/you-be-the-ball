package scene3d

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// actor is one 社畜 standing on the studio's stage: its own node tree
// cloned from a close-up template, kept while the next shot wants the
// same model in the same place on the stage.
type actor struct {
	tmpl *template
	node tetra3d.INode
	ap   *tetra3d.AnimationPlayer
	clip *tetra3d.Animation
}

// stagePose is where and how one actor stands in a shot.
type stagePose struct {
	t       *template
	x, z    float64 // units
	yaw     float64 // radians; 0 faces the camera (+Z)
	clip    string
	clipT   float64
	present bool
}

// cast puts the poses on the stage, one actor each, reusing actors that
// already show the same template, and hides the rest.
func (s *Studio) cast(ps []stagePose) {
	for len(s.actors) < len(ps) {
		s.actors = append(s.actors, &actor{})
	}
	for i, a := range s.actors {
		if i >= len(ps) || !ps[i].present {
			if a.node != nil {
				a.node.SetVisible(false, false)
			}
			continue
		}
		p := ps[i]
		if a.tmpl != p.t {
			if a.node != nil {
				s.scene.Root.RemoveChildren(a.node)
			}
			a.tmpl, a.node, a.clip = p.t, p.t.proto.Clone(), nil
			a.ap = a.node.AnimationPlayer()
			a.ap.SetRoot(a.node)
			noCulling(a.node)
			s.scene.Root.AddChildren(a.node)
		}
		a.node.SetVisible(true, false)
		a.node.SetLocalPosition(float32(p.x), 0, float32(p.z))
		a.node.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, float32(p.yaw)))
		if c := p.t.clip(p.clip); c != nil {
			if c != a.clip {
				a.clip = c
				a.ap.Play(c)
			}
			a.ap.SetPlayhead(playhead(c, c.Name(), float32(p.clipT)))
		}
	}
}

// noCulling turns frustum culling off for every model under n: a skinned
// body's bounds sit round its feet, so a close-up of the head, with the
// feet out of the picture, would cull the whole 社畜.
func noCulling(n tetra3d.INode) {
	if m, ok := n.(*tetra3d.Model); ok {
		m.FrustumCulling = false
	}
	n.ForEachChild(true, func(c tetra3d.INode, _ int) bool {
		if m, ok := c.(*tetra3d.Model); ok {
			m.FrustumCulling = false
		}
		return true
	})
}

// camera is shot k's camera at w x h, made or resized only when its size
// changes.
func (s *Studio) camera(k studioShot, w, h int) *tetra3d.Camera {
	c := s.cams[k]
	if c == nil {
		c = tetra3d.NewCamera("studio", w, h)
		c.DebugInfo.On = false
		c.RenderDepth = true
		c.PerspectiveCorrectedTextureMapping = true
		c.SetNear(0.1)
		c.SetFar(60)
		s.cams[k] = c
	}
	if cw, ch := c.Size(); cw != w || ch != h {
		c.Resize(w, h)
	}
	return c
}

// frame aims cam straight along −Z at the band low..high units high
// around x, far enough back that the band and width units across fit.
func frame(cam *tetra3d.Camera, fov, x, low, high, width float64) {
	w, h := cam.Size()
	aspect := float64(w) / float64(max(h, 1))
	tf := halfFov(fov)
	d := max((high-low)/2/tf, width/2/(tf*aspect))
	cam.SetPerspective(true)
	cam.SetFieldOfView(float32(fov))
	cam.SetLocalPosition(float32(x), float32((low+high)/2), float32(d))
	cam.SetLocalRotation(tetra3d.NewMatrix4())
}

// render draws the stage through cam on a clear background.
func (s *Studio) render(cam *tetra3d.Camera) *ebiten.Image {
	cam.ClearWithColor(tetra3d.NewColor4(0, 0, 0, 0))
	cam.RenderScene(s.scene)
	return cam.ColorTexture()
}

// template is 社畜 c's close-up model in team t's colours, the one without
// a team while that is not loaded yet, or nil.
func (s *Studio) template(c kit.CharID, t world.Team) *template {
	if c >= kit.NChars {
		return nil
	}
	if tm := s.tmpls[closeSpec(c, t)]; tm != nil {
		return tm
	}
	return s.tmpls[closeSpec(c, world.TeamNeutral)]
}

// bake renders 社畜 c's portrait: head and shoulders, turned a little,
// rendered portraitBake times larger and halved twice onto the backdrop.
func (s *Studio) bake(c kit.CharID, t *template) {
	px := PortraitPx * portraitBake
	cam := s.camera(shotPortrait, px, px)
	h := float64(t.height)
	s.cast([]stagePose{{t: t, yaw: portraitYaw, clip: models.ClipIdle, present: true}})
	frame(cam, portraitFov, 0, portraitLow*h, portraitHigh*h, 0)
	big := s.render(cam)
	if s.half == nil {
		s.half = ebiten.NewImage(px/2, px/2)
	}
	s.half.Clear()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(0.5, 0.5)
	s.half.DrawImage(big, op)
	out := ebiten.NewImage(PortraitPx, PortraitPx)
	backdrop(out)
	out.DrawImage(s.half, op)
	if s.faces == nil {
		s.faces = map[kit.CharID]*ebiten.Image{}
	}
	s.faces[c] = out
	s.cast(nil)
}

// backdrop fills a portrait with its gradient, lighter at the top.
func backdrop(img *ebiten.Image) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		f := float64(y-b.Min.Y) / float64(max(b.Dy()-1, 1))
		c := portraitTop
		c.R = uint8(math.Round(float64(portraitTop.R)*(1-f) + float64(portraitBottom.R)*f))
		c.G = uint8(math.Round(float64(portraitTop.G)*(1-f) + float64(portraitBottom.G)*f))
		c.B = uint8(math.Round(float64(portraitTop.B)*(1-f) + float64(portraitBottom.B)*f))
		img.SubImage(image.Rect(b.Min.X, y, b.Max.X, y+1)).(*ebiten.Image).Fill(c)
	}
}

// Pick is the pick screen's turntable at w x h px: the 社畜 your seat
// hovers (or locked), whole, turning slowly, t seconds on the view's
// clock, in your team's colours; nil while its model is not loaded.
func (s *Studio) Pick(p *view.PickModel, t float64, w, h int) *ebiten.Image {
	if s.scene == nil || p == nil || p.Me < 0 || p.Me >= len(p.Seats) || w <= 0 || h <= 0 {
		return nil
	}
	me := p.Seats[p.Me]
	c := me.Cursor
	if me.Locked {
		c = me.Char
	}
	if c < 0 {
		return nil
	}
	tm := s.template(kit.CharID(c), me.Team)
	if tm == nil {
		return nil
	}
	cam := s.camera(shotPick, w, h)
	ht := float64(tm.height)
	s.cast([]stagePose{{t: tm, yaw: t * turnSpeed, clip: models.ClipIdle, clipT: t, present: true}})
	frame(cam, turnFov, 0, turnLow*ht, turnHigh*ht, 0)
	return s.render(cam)
}

// Lineup is the line-up at w x h px: every seat's locked 社畜, blue's on
// the left and red's on the right, each team turned toward the middle,
// in seat order; nil before any is loaded.
func (s *Studio) Lineup(p *view.PickModel, t float64, w, h int) *ebiten.Image {
	if s.scene == nil || p == nil || w <= 0 || h <= 0 {
		return nil
	}
	var ps []stagePose
	tall, n := 0.0, [2]int{}
	for _, seat := range p.Seats {
		if seat.Team > world.TeamRed {
			continue
		}
		n[seat.Team]++
	}
	var at [2]int
	for _, seat := range p.Seats {
		if seat.Team > world.TeamRed || seat.Char < 0 {
			continue
		}
		tm := s.template(kit.CharID(seat.Char), seat.Team)
		if tm == nil {
			continue
		}
		i := at[seat.Team]
		at[seat.Team]++
		x, yaw := lineupX(seat.Team, i, n[seat.Team])
		ps = append(ps, stagePose{t: tm, x: x, yaw: yaw, clip: models.ClipIdle, clipT: t + float64(len(ps))*0.37, present: true})
		tall = max(tall, float64(tm.height))
	}
	if len(ps) == 0 {
		return nil
	}
	k := 1
	if h < lineupSuperH {
		k = 2 // the small picture: render twice as large and halve, or the faces' textures speckle
	}
	cam := s.camera(shotLineup, w*k, h*k)
	s.cast(ps)
	most := float64(max(n[0], n[1]))
	frame(cam, lineupFov, 0, lineupLow*tall, lineupHigh*tall, lineupGap+2*most*lineupStep)
	img := s.render(cam)
	if k == 1 {
		return img
	}
	if s.lineupHalf == nil || s.lineupHalf.Bounds().Dx() != w || s.lineupHalf.Bounds().Dy() != h {
		s.lineupHalf = ebiten.NewImage(w, h)
	}
	s.lineupHalf.Clear()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(0.5, 0.5)
	s.lineupHalf.DrawImage(img, op)
	return s.lineupHalf
}

// lineupX is where the i-th of a team's n stands and how it turns: each
// team in seat order from left to right, as the panels under it list
// them, blue left of the middle and red right of it.
func lineupX(t world.Team, i, n int) (x, yaw float64) {
	if t == world.TeamBlue {
		return -(lineupGap/2 + lineupStep/2 + float64(n-1-i)*lineupStep), lineupYaw
	}
	return lineupGap/2 + lineupStep/2 + float64(i)*lineupStep, -lineupYaw
}

// MVP is the 本月最佳員工 close-up at w x h px: the best player's 社畜
// waist up in its team's colours, playing its win clip and swaying; nil
// when there is none or its model is not loaded.
func (s *Studio) MVP(c *view.ResultCard, t float64, w, h int) *ebiten.Image {
	if s.scene == nil || c == nil || c.MVP < 0 || w <= 0 || h <= 0 {
		return nil
	}
	for _, r := range c.Rows {
		if r.Seat != c.MVP {
			continue
		}
		tm := s.template(r.Char, r.Team)
		if tm == nil {
			return nil
		}
		cam := s.camera(shotMVP, w, h)
		ht := float64(tm.height)
		yaw := mvpSway * math.Sin(t*mvpSwaySpeed*2*math.Pi/4)
		s.cast([]stagePose{{t: tm, yaw: yaw, clip: models.ClipWin, clipT: t, present: true}})
		frame(cam, mvpFov, 0, mvpLow*ht, mvpHigh*ht, 0)
		return s.render(cam)
	}
	return nil
}
