package game

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// Debug scene tunables.
const (
	debugSeed       = 7
	debugWarnDays   = 4                   // days left on the clock in the "hud" scene
	debugWindUp     = 12                  // ticks left of the demo wind-up
	debugPx         = sim.ScreenW / 384.0 // scale of the 384×216 hand-tuned values
	debugVictimX    = 200.0 * debugPx
	debugVictimY    = 110.0 * debugPx
	debugBallSpeed  = 4.0 * debugPx
	debugResultsOut = 9 // employees already out in the results scenes
)

// debugBuilder edits a fresh state (a private copy) into a showcase scene.
type debugBuilder struct {
	scene scene.Scene
	build func(s *sim.State, fx *view.Fx)
}

var debugBuilders = map[string]debugBuilder{
	"hud":         {scene.ScenePlay, buildHUD},
	"countdown":   {scene.ScenePlay, buildCountdown},
	"hitstop":     {scene.ScenePlay, buildHitStop},
	"cinematic":   {scene.ScenePlay, buildCinematic},
	"cinecarry":   {scene.ScenePlay, buildCineCarry},
	"settings":    {scene.SceneSettings, func(*sim.State, *view.Fx) {}},
	"lobby":       {scene.SceneLobby, func(*sim.State, *view.Fx) {}},
	"roster20":    {scene.ScenePlay, buildHUD},
	"results":     {scene.SceneResults, func(s *sim.State, _ *view.Fx) { buildResults(s, sim.ResultInnerWin) }},
	"resultslose": {scene.SceneResults, func(s *sim.State, _ *view.Fx) { buildResults(s, sim.ResultOuterWin) }},
}

// DebugScenes lists the names accepted by New's debug argument.
func DebugScenes() string {
	names := make([]string, 0, len(debugBuilders))
	for n := range debugBuilders {
		names = append(names, n)
	}
	sort.Strings(names)
	return strings.Join(names, "|")
}

// debugChars pads the roster to sim.MaxActors for the "roster20" scene by
// repeating employees under new ids; every other scene keeps chars as is.
func debugChars(name string, chars []roster.Character) []roster.Character {
	if name != "roster20" || len(chars) == 0 {
		return chars
	}
	out := append([]roster.Character(nil), chars...)
	for i := 0; len(out) < sim.MaxActors; i++ {
		c := chars[1+i%(len(chars)-1)]
		c.ID = fmt.Sprintf("%s_dbg%d", c.ID, i)
		out = append(out, c)
	}
	return out
}

func (g *Game) enterDebug(name string) error {
	m, sc, err := debugMatch(name, g.chars)
	if err != nil {
		return fmt.Errorf("game: %w", err)
	}
	g.match, g.flow = m, scene.Flow{Scene: sc}
	return nil
}

// debugMatch builds the named scene. Its step function only advances the
// tick and loops the current phase timer, so scenes animate without the sim.
func debugMatch(name string, chars []roster.Character) (match, scene.Scene, error) {
	chars = debugChars(name, chars)
	b, ok := debugBuilders[name]
	if !ok {
		return match{}, 0, fmt.Errorf("unknown debug scene %q (want %s)", name, DebugScenes())
	}
	st, err := sim.New(roster.SetupFor(chars, debugSeed, roster.Employees(chars)[0], sim.DefaultRules()))
	if err != nil {
		return match{}, 0, fmt.Errorf("debug scene: %w", err)
	}
	m := match{state: st.Clone(), ctrls: nil}
	b.build(&m.state, &m.fx)
	m.step = loopStep(m.state.PhaseTicks)
	return m, b.scene, nil
}

// loopStep returns a step that increments Tick and counts PhaseTicks down,
// restarting at period so a timed phase repeats forever. period <= 0 keeps
// PhaseTicks untouched.
func loopStep(period int) stepFunc {
	return func(s sim.State, _ sim.Frame) (sim.State, []sim.Event) {
		s = s.Clone()
		s.Tick++
		if period > 0 {
			s.PhaseTicks--
			if s.PhaseTicks <= 0 {
				s.PhaseTicks = period
			}
		}
		return s, nil
	}
}

// employeesExceptP1 lists employee ids other than P1, in roster order.
func employeesExceptP1(s *sim.State) []sim.ActorID {
	var ids []sim.ActorID
	for i, a := range s.Actors {
		if a.Role == sim.RoleEmployee && sim.ActorID(i) != s.P1 {
			ids = append(ids, sim.ActorID(i))
		}
	}
	return ids
}

// toOutfield moves actor id onto side's path at fraction f (0..1), facing in.
func toOutfield(s *sim.State, id sim.ActorID, side sim.Side, f float64, outDay int) {
	path := sim.Court.Out[side].Path
	a := &s.Actors[id]
	a.Zone, a.Side, a.PathS = sim.ZoneOuter, side, path.Len()*f
	a.Pos = path.At(a.PathS)
	a.Facing = nearestDir(path.Normal(a.PathS))
	a.Act, a.OutDay = sim.ActIdle, outDay
}

func nearestDir(v sim.Vec) sim.Dir8 {
	best, bestDot := sim.DirDown, -2.0
	for d := sim.Dir8(0); d < 8; d++ {
		if dot := d.Vec().Dot(v); dot > bestDot {
			best, bestDot = d, dot
		}
	}
	return best
}

func bossID(s *sim.State) sim.ActorID {
	for i, a := range s.Actors {
		if a.Role == sim.RoleBoss {
			return sim.ActorID(i)
		}
	}
	return 0
}

func buildCountdown(s *sim.State, _ *view.Fx) {
	s.Phase, s.PhaseTicks = sim.PhaseCountdown, sim.CountdownTicks
}

func buildHUD(s *sim.State, _ *view.Fx) {
	s.Phase, s.PhaseTicks = sim.PhasePlaying, 0
	s.PlayTicks = sim.GameTicks - debugWarnDays*sim.TicksPerDay + 10
	boss := bossID(s)
	toOutfield(s, boss, sim.SideLeft, 0.5, -1)
	s.Actors[boss].Act, s.Actors[boss].ActTicks = sim.ActWindUp, debugWindUp
	ids := employeesExceptP1(s)
	toOutfield(s, ids[0], sim.SideRight, 0.3, 30) // dog stunned after landing
	s.Actors[ids[0]].Act, s.Actors[ids[0]].ActTicks = sim.ActRecover, sim.RecoverTicks
	toOutfield(s, ids[1], sim.SideRight, 0.7, 20) // dog flying across
	flying := &s.Actors[ids[1]]
	flying.Act, flying.Vel = sim.ActFlying, sim.Vec{X: -debugBallSpeed, Y: -debugBallSpeed / 3}
	flying.Pos = sim.Court.Inner.Center()
	s.Actors[ids[2]].Moving = true
}

func buildHitStop(s *sim.State, fx *view.Fx) {
	victim := hitVictim(s, fx)
	s.Phase, s.PhaseTicks = sim.PhaseHitStop, sim.HitStopTicks
	s.LastHit = sim.HitInfo{Victim: victim, By: bossID(s), Day: s.DaysLeft()}
}

// buildCineCarry starts the cinematic at the on-court dog carry and loops
// only that part, to inspect the hand-over from the full-screen sequence.
func buildCineCarry(s *sim.State, fx *view.Fx) {
	buildCinematic(s, fx)
	s.PhaseTicks = int(float64(sim.CinematicTicks) * (1 - view.FullEnd()))
}

func buildCinematic(s *sim.State, fx *view.Fx) {
	victim := hitVictim(s, fx)
	toOutfield(s, employeesExceptP1(s)[1], sim.SideRight, 0.4, 35)
	s.Phase, s.PhaseTicks = sim.PhaseCinematic, sim.CinematicTicks
	s.LastHit = sim.HitInfo{Victim: victim, By: bossID(s), Day: s.DaysLeft(), Dog: 1}
	s.HasHit = true
	fx.Skippable = true
}

// hitVictim places a non-P1 employee mid-court and records the impact spot.
func hitVictim(s *sim.State, fx *view.Fx) sim.ActorID {
	v := employeesExceptP1(s)[0]
	s.Actors[v].Pos = sim.Vec{X: debugVictimX, Y: debugVictimY}
	fx.HitPos, fx.HasHitPos = s.Actors[v].Pos, true
	return v
}

func buildResults(s *sim.State, res sim.Result) {
	s.Phase, s.Result = sim.PhaseOver, res
	s.PlayTicks = sim.GameTicks - 12*sim.TicksPerDay
	boss := bossID(s)
	s.Actors[boss].Hits = 4
	ids := employeesExceptP1(s)
	n := min(debugResultsOut, len(ids))
	for i, id := range ids[:n] {
		toOutfield(s, id, sim.Side(i%2), 0.1+0.08*float64(i), sim.TotalDays-5*(i+1))
		s.Actors[id].Hits = (n - i) / 3
	}
	if res == sim.ResultOuterWin {
		toOutfield(s, s.P1, sim.SideLeft, 0.9, 2)
		for _, id := range ids[n:] {
			toOutfield(s, id, sim.SideRight, 0.9, 1)
		}
	}
}
