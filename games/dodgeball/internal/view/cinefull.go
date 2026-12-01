package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Full-screen dog cinematic timeline [spec 15.5], ported in technique from
// pokesurvivor's judgment cinematic: darken, rotating rays, a gold ring that
// scales in, a white silhouette, then a gold title.
//
// The whole of PhaseCinematic is progress p in 0..1. The first FullEnd()
// of it is the full-screen part; the rest is the dog dragging the victim to
// the outfield on the court. All times below are fractions q of the
// full-screen part.
const (
	// FullMaxSeconds caps the full-screen part. When CinematicTicks is too
	// short, it takes at most FullMaxShare of the phase so the carry still
	// gets time.
	FullMaxSeconds = 3.0
	FullMaxShare   = 0.65

	cineRaySpeed   = 0.5  // rad/s the rays rotate
	cineGlowHz     = 1.5  // silhouette glow pulses per second
	cineDarkPeak   = 0.88 // screen darkness during the full-screen part
	cineDarkCarry  = 0.4  // darkness right after the full-screen part ends
	cineDarkInEnd  = 0.18 // q: darkness reaches its peak
	cineFadeOutAt  = 0.88 // q: everything starts to fade out
	cineRayInEnd   = 0.30
	cineRingStart  = 0.08
	cineRingEnd    = 0.34
	cineHeroStart  = 0.16
	cineHeroEnd    = 0.40
	CineTitleStart = 0.38 // q: first title letter starts to drop in
	cineLetterGap  = 0.04 // q between letters
	cineLetterLen  = 0.12 // q a letter takes to settle
	cineSubStart   = 0.62
	cineSubLen     = 0.12
)

// CineFrame is everything the full-screen cinematic needs at one moment.
type CineFrame struct {
	Full       bool    // inside the full-screen part
	Dark       float64 // screen darkness 0..1 (also during the carry)
	RayAngle   float64 // radians, grows steadily
	RayAlpha   float64
	RingScale  float64 // 0..1
	RingAlpha  float64
	HeroAlpha  float64
	HeroRise   float64 // 1..0: fraction of the entry offset still to travel
	Glow       float64 // 0..1 pulse
	TitleAlpha float64 // overall fade of the title block
	SubAlpha   float64
	q          float64
}

// FullEnd is the progress at which the full-screen part ends.
func FullEnd() float64 {
	total := float64(sim.CinematicTicks) / sim.TPS
	return math.Min(FullMaxSeconds, FullMaxShare*total) / total
}

// CarryProgress maps overall progress to 0..1 over the on-court carry part.
func CarryProgress(p float64) float64 {
	e := FullEnd()
	return clamp01((p - e) / (1 - e))
}

// CineFrameAt computes the full-screen cinematic at overall progress p.
func CineFrameAt(p float64) CineFrame {
	p = clamp01(p)
	e := FullEnd()
	secs := p * float64(sim.CinematicTicks) / sim.TPS
	q := clamp01(p / e)
	out := clamp01((1 - q) / (1 - cineFadeOutAt)) // 1 → 0 over the fade-out
	f := CineFrame{
		Full:     p < e,
		RayAngle: cineRaySpeed * secs,
		Glow:     0.5 + 0.5*math.Sin(2*math.Pi*cineGlowHz*secs),
		q:        q,
	}
	if p >= e {
		f.Dark = cineDarkCarry * (1 - CarryProgress(p))
		return f
	}
	f.Dark = cineDarkPeak * clamp01(q/cineDarkInEnd) * (1 - (1-cineDarkCarry/cineDarkPeak)*(1-out))
	f.RayAlpha = clamp01(q/cineRayInEnd) * out
	f.RingScale = easeOutCubic(clamp01((q - cineRingStart) / (cineRingEnd - cineRingStart)))
	f.RingAlpha = clamp01((q-cineRingStart)/0.1) * out
	h := clamp01((q - cineHeroStart) / (cineHeroEnd - cineHeroStart))
	f.HeroAlpha, f.HeroRise = h*out, 1-easeOutCubic(h)
	f.TitleAlpha = clamp01((q-CineTitleStart)/0.05) * out
	f.SubAlpha = clamp01((q-cineSubStart)/cineSubLen) * out
	return f
}

// LetterAt is how far title letter i has landed: 0 (not started) to 1
// (settled). Letters drop in one after another.
func (f CineFrame) LetterAt(i int) float64 {
	return clamp01((f.q - CineTitleStart - float64(i)*cineLetterGap) / cineLetterLen)
}

// ThemeFor is the background music of a scene [spec 15.6]. Pause keeps the
// match theme playing, and so does a guest's menu (the match runs on).
func ThemeFor(s scene.Scene) audio.Theme {
	switch s {
	case scene.ScenePlay, scene.ScenePause, scene.SceneGuestMenu:
		return audio.ThemeMatch
	default:
		return audio.ThemeMenu
	}
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func easeOutCubic(t float64) float64 { u := 1 - t; return 1 - u*u*u }

// Pair is how the two cinematic dogs sit side by side: one integer scale,
// each dog's left edge relative to the pair's left edge, and the pair's size.
// Both dogs share the bottom edge (the same ground line).
type Pair struct {
	Scale        float64
	X0, X1       float64
	TotalW, MaxH float64
}

// PairLayout fits two images of sizes (w0,h0) and (w1,h1), separated by gap
// art pixels, into a square of area px at the largest whole-number scale
// (never below 1; whole steps keep the pixel art crisp).
func PairLayout(w0, h0, w1, h1 int, gap, area float64) Pair {
	rawW := float64(w0) + gap + float64(w1)
	rawH := math.Max(float64(h0), float64(h1))
	sc := 1.0
	if side := math.Max(rawW, rawH); side > 0 {
		sc = math.Max(1, math.Floor(area/side))
	}
	return Pair{
		Scale:  sc,
		X0:     0,
		X1:     (float64(w0) + gap) * sc,
		TotalW: rawW * sc,
		MaxH:   rawH * sc,
	}
}
