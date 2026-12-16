package screen

import (
	"fmt"
	"image"
	"os"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// DebugFlags are the debug aids of architecture 6.9.
type DebugFlags struct {
	Walls       bool // every closed mask cell edge in red over the 3D picture
	Feet        bool // every foot
	GhostFreeze bool // freeze on a body not free, outlined in red
}

// Debug is set by cmd/devplay or from SHECHU_DEBUG (walls, feet).
var Debug DebugFlags

// View is one player's screen of a match.
type View struct {
	m       shell.Match
	res     *Resources
	pending *scene3d.Pending
	start   time.Time // the view's own time line, for every now
	debug   DebugFlags

	detail   int           // 1 or 2 (architecture 6.2)
	forced   bool          // SHECHU_DETAIL, the menu or SetDetail chose it: no automatic fall
	resolved bool          // the default was read from the monitor
	fellAt   time.Duration // when the automatic fall happened, for its notice; < 0 none

	portraits bool // the baked portraits are with the HUD and the model

	model *view.Model // made with the first picture
	rend  *scene3d.Renderer
	ready bool // the upload is done
	hud   *hud.HUD
	err   error // generation or upload failed: shown instead of the world

	held      view.Dir8
	card      bool
	atk       bool          // Attack held
	inputSeen bool          // Input ran since the last Update (it does not while the menu is open)
	lastPhase rules.Phase   // the newest picture's phase
	pic       rules.Picture // a copy of the newest picture in the view's own buffers, for tools (Picture)
	heights   bool          // the model has the generated height grid

	perf  *Perf    // nil unless Measure was called
	stand standIns // the seats a computer plays for their dropped person (standin.go)
}

// New must return quickly and touch no GPU: on the host it runs inside the
// party app's frame before the host listens, on a guest inside JoinMatch's
// goroutine. It calls r.Start() (scene3d.Prepare) and stores the Pending;
// the view model is made with the first picture and the renderer once the
// assets are ready, in Draw.
func New(m shell.Match, r *Resources) (*View, error) {
	v := &View{m: m, res: r, pending: r.Start(), start: time.Now(), detail: 1, held: view.DirNone,
		hud: hud.New(nil), debug: Debug, fellAt: -1}
	v.readEnv()
	r.quality.NewClock() // this View's times start at 0
	v.hud.SetSeats(seatNames(m), int(m.Me))
	v.hud.SetPractice(practiceLine(m.Setup))
	return v, nil
}

// practiceLine is how hard the room's computer players play, as the
// line-up and the result card say it: the room's 電腦強度, and the
// teammates' too when they play another (a lone person's teammates play
// 普通 even at 簡單); "" with no computer seats.
func practiceLine(setup game.MatchSetup) string {
	foes, mates, has := bot.Strengths(setup)
	switch {
	case !has:
		return ""
	case foes != mates:
		return fmt.Sprintf(hud.StrPracticeMateFmt, bot.StrengthChoices[foes], bot.StrengthChoices[mates])
	}
	return fmt.Sprintf(hud.StrPracticeFmt, bot.StrengthChoices[foes])
}

// seatNames is the names by seat, as the room shows them: a person's
// nickname, a computer seat 「電腦 1」, 「電腦 2」 … (bot.Names), on the
// pick screen, the line-up and the result card alike (over the heads the
// 社畜's job is shown, for people and computer seats alike).
func seatNames(m shell.Match) []string { return bot.Names(m.Setup) }

// readEnv applies SHECHU_DETAIL=1|2 and SHECHU_DEBUG=walls,feet.
func (v *View) readEnv() {
	switch os.Getenv("SHECHU_DETAIL") {
	case "1":
		v.detail, v.forced = 1, true
	case "2":
		v.detail, v.forced = 2, true
	}
	for _, s := range strings.Split(os.Getenv("SHECHU_DEBUG"), ",") {
		switch strings.TrimSpace(s) {
		case "walls":
			v.debug.Walls = true
		case "feet":
			v.debug.Feet = true
		}
	}
}

// now is the time on the view's one steady time line.
func (v *View) now() time.Duration { return time.Since(v.start) }

// Update takes the newest picture and the events since the last: the held
// keys and both go to the view model, which smooths and predicts.
func (v *View) Update(p rules.Picture, evs []rules.Event) {
	if v.model == nil {
		cfg := view.Config{Detail: v.detail, Debug: view.Debug{Walls: v.debug.Walls, Feet: v.debug.Feet, GhostFreeze: v.debug.GhostFreeze}}
		v.model = view.NewModel(v.m.Me, rules.TeamsOf(v.m.Setup), scene3d.World(), scene3d.Heights(v.pending), cfg)
		v.model.SetSeats(v.seatNamesNow())
	}
	v.watchStandIns(&p)
	if !v.heights && v.pending.Ready() {
		v.heights = true // shot arcs over the roofs from here on
		v.model.SetHeights(scene3d.Heights(v.pending))
	}
	if !v.inputSeen {
		v.held, v.card, v.atk = view.DirNone, false, false // the menu has the keys
	}
	v.inputSeen = false
	v.model.Held(v.held, v.card)
	v.model.HeldAttack(v.atk)
	v.model.Push(p, evs, v.now())
	v.model.SetPortraits(v.portraits)
	v.playSounds(&p, evs)
	v.lastPhase = p.Phase
	copyPicture(&v.pic, &p)
}

// copyPicture copies p into dst, reusing dst's own slices: a Picture's
// slices are the framework's memory and are not to be kept (view.Model.Push
// drops them the same way), so the view keeps its own copy.
func copyPicture(dst, p *rules.Picture) {
	h, mi, cr, b, z, pk, sc := dst.Heroes, dst.Minions, dst.Creatures, dst.Bldg, dst.Zones, dst.Pick, dst.Score
	*dst = *p
	dst.Heroes = append(h[:0], p.Heroes...)
	dst.Minions = append(mi[:0], p.Minions...)
	dst.Creatures = append(cr[:0], p.Creatures...)
	dst.Bldg = append(b[:0], p.Bldg...)
	dst.Zones = append(z[:0], p.Zones...)
	dst.Pick = append(pk[:0], p.Pick...)
	dst.Score = append(sc[:0], p.Score...)
}

// Detail implements shell.Detailed: 2 on a Retina screen unless forced or
// chosen in the menu, else 1 (architecture 6.2). The monitor is asked on
// the first call, which is on the game loop. Once the automatic fall has
// happened in this run, every later match keeps the smaller picture too,
// unless someone chooses the size.
func (v *View) Detail() int {
	if !v.forced && !v.resolved {
		v.resolved = true
		if mon := ebiten.Monitor(); mon != nil && mon.DeviceScaleFactor() >= 2 {
			v.detail = 2
		}
	}
	if !v.forced && v.res != nil && v.res.quality.Fell() {
		v.detail = 1
	}
	return v.detail
}

// SetDetail forces the picture size (devplay -detail, the menu).
func (v *View) SetDetail(k int) { v.detail, v.forced = max(1, min(k, 2)), true }

// MenuItems adds the picture size to the match menu: the label is the
// setting now, and choosing it switches to the other.
func (v *View) MenuItems() []shell.MenuItem {
	label := hud.StrDetailLow
	if v.Detail() >= 2 {
		label = hud.StrDetailHigh
	}
	return []shell.MenuItem{{Label: label, Do: func() { v.SetDetail(3 - v.Detail()) }}}
}

// DrawResult draws the result card as a still, over the last picture.
func (v *View) DrawResult(dst *ebiten.Image, result []byte) {
	k := scaleOf(dst)
	r, err := rules.DecodeResult(result)
	if err != nil {
		v.hud.DrawNoResult(dst, k)
		return
	}
	v.hud.DrawResult(dst, r, k)
}

// Close frees the match's state; the generated and uploaded assets stay for
// rematches.
func (v *View) Close() {
	v.stopSounds()
	if v.rend != nil {
		v.rend.Close()
	}
}

// scaleOf is the scale dst is drawn at: 1 or 2.
func scaleOf(dst *ebiten.Image) int {
	b := dst.Bounds()
	return max(1, min(b.Dx()/ui.ScreenW, b.Dy()/ui.ScreenH, shell.MaxDetail))
}

// worldRect is the world view on a dst at scale k.
func worldRect(k int) image.Rectangle {
	return image.Rect(0, scene3d.ViewTop*k, scene3d.ViewW*k, (scene3d.ViewTop+scene3d.ViewH)*k)
}

// View is every optional view interface the shell asks for.
var (
	_ shell.RealtimeView[rules.Picture, rules.Input, rules.Event] = (*View)(nil)
	_ shell.Detailed                                              = (*View)(nil)
	_ shell.Menu                                                  = (*View)(nil)
	_ shell.ResultView                                            = (*View)(nil)
	_ shell.Closer                                                = (*View)(nil)
)
