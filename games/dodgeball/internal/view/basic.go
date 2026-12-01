// Package view holds the pure (ebiten-free) presentation logic: how sim
// state maps to what the player sees and hears. Everything here is
// unit-tested; drawing lives in package render.
package view

import (
	"fmt"
	"math"
	"sort"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

// BlinkTicks is the half-period of the warning blink [spec 8.1].
const BlinkTicks = sim.TPS / 4

// Facing4For maps an 8-way facing to a 4-way sprite set; diagonals use the
// horizontal sprite.
func Facing4For(d sim.Dir8) art.Facing4 {
	switch d {
	case sim.DirUp:
		return art.FaceUp
	case sim.DirLeft, sim.DirUpLeft, sim.DirDownLeft:
		return art.FaceLeft
	case sim.DirRight, sim.DirUpRight, sim.DirDownRight:
		return art.FaceRight
	default:
		return art.FaceDown
	}
}

// DaysText is the HUD deadline text, e.g. "45 天".
func DaysText(days int) string { return fmt.Sprintf(ui.DaysFormat, days) }

// DaysStyle says how the deadline counter is drawn this frame.
type DaysStyle struct {
	Red     bool // at or below sim.WarningDays
	Visible bool // false during the "off" half of the warning blink
}

// DaysStyleFor applies the red-and-blinking rule [spec 8.1]. tick is any
// steadily increasing counter (sim.State.Tick).
func DaysStyleFor(days, tick int) DaysStyle {
	if days > sim.WarningDays {
		return DaysStyle{Visible: true}
	}
	return DaysStyle{Red: true, Visible: (tick/BlinkTicks)%2 == 0}
}

// CountdownLabel returns the big number for the 3-2-1 countdown and how much
// of the current second is left (1 → 0), for fade/pulse effects.
func CountdownLabel(phaseTicks int) (label string, frac float64) {
	n := (phaseTicks + sim.TPS - 1) / sim.TPS
	n = max(1, min(n, sim.CountdownTicks/sim.TPS))
	rem := phaseTicks - (n-1)*sim.TPS
	return fmt.Sprint(n), math.Max(0, math.Min(1, float64(rem)/sim.TPS))
}

// SoundFor maps a sim event to the sound it triggers.
func SoundFor(ev sim.Event) (audio.Sound, bool) {
	switch e := ev.(type) {
	case sim.EvCountdown:
		return audio.SoundCountdown, true
	case sim.EvGo:
		return audio.SoundGo, true
	case sim.EvLaunch:
		return audio.SoundLaunch, true
	case sim.EvHit:
		return audio.SoundHit, true
	case sim.EvCinematic:
		return audio.SoundCinematic, true
	case sim.EvLand, sim.EvOutOfBounds:
		return audio.SoundLand, true
	case sim.EvGameOver:
		if e.Result == sim.ResultInnerWin {
			return audio.SoundWin, true
		}
		return audio.SoundLose, true
	}
	return 0, false
}

// CueSound maps a menu cue to its sound.
func CueSound(c scene.Cue) (audio.Sound, bool) {
	switch c {
	case scene.CueMove:
		return audio.SoundMenuMove, true
	case scene.CueOK:
		return audio.SoundMenuOK, true
	case scene.CueBack:
		return audio.SoundMenuBack, true
	case scene.CuePause:
		return audio.SoundPause, true
	case scene.CueVolume:
		return audio.SoundMenuMove, true
	}
	return 0, false
}

// DrawOrder returns actor ids sorted back to front (by Y, ties by id).
func DrawOrder(actors []sim.Actor) []sim.ActorID {
	ids := make([]sim.ActorID, len(actors))
	for i := range ids {
		ids[i] = sim.ActorID(i)
	}
	sort.SliceStable(ids, func(a, b int) bool { return actors[ids[a]].Pos.Y < actors[ids[b]].Pos.Y })
	return ids
}

// RayExit returns the point where a ray from origin along dir leaves r
// through its far side. Used for the wind-up aim line.
func RayExit(r sim.Rect, origin, dir sim.Vec) sim.Vec {
	t := math.Inf(1)
	if dir.X > 0 {
		t = math.Min(t, (r.Right()-origin.X)/dir.X)
	} else if dir.X < 0 {
		t = math.Min(t, (r.X-origin.X)/dir.X)
	}
	if dir.Y > 0 {
		t = math.Min(t, (r.Bottom()-origin.Y)/dir.Y)
	} else if dir.Y < 0 {
		t = math.Min(t, (r.Y-origin.Y)/dir.Y)
	}
	if math.IsInf(t, 1) || t < 0 {
		return origin
	}
	return origin.Add(dir.Scale(t))
}

// PingPong maps a running frame counter onto n frames played forwards then
// backwards without repeating the ends: n=3 gives 0,1,2,1,0,1,2,1…
func PingPong(k, n int) int {
	if n <= 1 {
		return 0
	}
	period := 2*n - 2
	i := k % period
	if i < 0 {
		i += period
	}
	if i < n {
		return i
	}
	return period - i
}
