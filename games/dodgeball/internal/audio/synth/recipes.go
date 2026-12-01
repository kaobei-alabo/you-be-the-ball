package synth

// Recipes ported from pokesurvivor js/core/audio.js (SFX table), Copyright
// 2026 JPTER78 (https://github.com/JPTER78/pokesurvivor), PolyForm
// Noncommercial License 1.0.0. Each comment quotes the original.

func cat(parts ...[]Layer) Recipe {
	var out []Layer
	for _, p := range parts {
		out = append(out, p...)
	}
	return Recipe{Layers: out}
}

func one(l Layer) []Layer { return []Layer{l} }

var (
	// select: tone('square', 990, 1180, 0.04, 0.045)
	Select = cat(one(Layer{Wave: Square, F0: 990, F1: 1180, Dur: 0.04, Vol: 0.045}))

	// confirm: arp('triangle', [784, 988, 1319], 0.05, 0.12, 0.09)
	Confirm = cat(Arp(Triangle, []float64{784, 988, 1319}, 0.05, 0.12, 0.09))

	// ball: tone('triangle', 220, 70, 0.12, 0.12); hiss(0.08, 0.06, 'lowpass', 800)
	Ball = cat(
		one(Layer{Wave: Triangle, F0: 220, F1: 70, Dur: 0.12, Vol: 0.12}),
		one(Layer{Kind: Noise, Filter: Lowpass, F0: 800, Dur: 0.08, Vol: 0.06}),
	)

	// hurt: tone('square', 150, 70, 0.14, 0.06); hiss(0.1, 0.06, 'lowpass', 900)
	Hurt = cat(
		one(Layer{Wave: Square, F0: 150, F1: 70, Dur: 0.14, Vol: 0.06}),
		one(Layer{Kind: Noise, Filter: Lowpass, F0: 900, Dur: 0.1, Vol: 0.06}),
	)

	// boss: three sawtooth drones (f -> f*0.98, 1.3 s, 0.05) + INST.kick
	// (sine 150 -> 42 over 0.13 s, gain 0.55 decaying to 0.001 over 0.22 s).
	Boss = cat(
		one(Layer{Wave: Sawtooth, F0: 82, F1: 82 * 0.98, Dur: 1.3, Vol: 0.05}),
		one(Layer{Wave: Sawtooth, F0: 123, F1: 123 * 0.98, Dur: 1.3, Vol: 0.05}),
		one(Layer{Wave: Sawtooth, F0: 165, F1: 165 * 0.98, Dur: 1.3, Vol: 0.05}),
		one(Layer{Wave: Sine, F0: 150, F1: 42, Dur: 0.22, Vol: 0.55, NoAttack: true}),
	)

	// shake: tone('square', 420, 380, 0.04, 0.05)
	Shake = cat(one(Layer{Wave: Square, F0: 420, F1: 380, Dur: 0.04, Vol: 0.05}))

	// levelup: arp('square', [523, 659, 784, 1047], 0.07, 0.14, 0.05);
	//          arp('triangle', [1047, 1319, 1568], 0.07, 0.3, 0.05)
	LevelUp = cat(
		Arp(Square, []float64{523, 659, 784, 1047}, 0.07, 0.14, 0.05),
		Arp(Triangle, []float64{1047, 1319, 1568}, 0.07, 0.3, 0.05),
	)

	// gameover: arp('triangle', [523, 440, 349, 262], 0.2, 0.35, 0.08)
	GameOver = cat(Arp(Triangle, []float64{523, 440, 349, 262}, 0.2, 0.35, 0.08))

	// click: tone('square', 660, 990, 0.05, 0.06)
	Click = cat(one(Layer{Wave: Square, F0: 660, F1: 990, Dur: 0.05, Vol: 0.06}))

	// back: tone('square', 880, 520, 0.07, 0.05)
	Back = cat(one(Layer{Wave: Square, F0: 880, F1: 520, Dur: 0.07, Vol: 0.05}))

	// pause: arp('square', [784, 523], 0.06, 0.07, 0.04)
	Pause = cat(Arp(Square, []float64{784, 523}, 0.06, 0.07, 0.04))
)

// Cinematic is the dog-cinematic sting: pokesurvivor's legend
// (arp('square', [523, 659, 784, 1047, 1319, 1568], 0.08, 0.3, 0.05)) over the
// shiny bell run (INST.bell at 2093..4186 Hz every 0.07 s, approximated with
// decaying sines) and judge (tone('sine', 1760, 700, 0.45, 0.04);
// hiss(0.35, 0.07, 'highpass', 1800, 6000); tone('triangle', 120, 50, 0.3, 0.1)).
var Cinematic = func() Recipe {
	layers := Arp(Square, []float64{523, 659, 784, 1047, 1319, 1568}, 0.08, 0.3, 0.05)
	for i, f := range []float64{2093, 2637, 3136, 2349, 3520, 4186} {
		layers = append(layers, Layer{Wave: Sine, F0: f, F1: f, Dur: 0.5, Vol: 0.1, At: float64(i) * 0.07})
	}
	layers = append(layers,
		Layer{Wave: Sine, F0: 1760, F1: 700, Dur: 0.45, Vol: 0.04},
		Layer{Kind: Noise, Filter: Highpass, F0: 1800, F1: 6000, Dur: 0.35, Vol: 0.07},
		Layer{Wave: Triangle, F0: 120, F1: 50, Dur: 0.3, Vol: 0.1},
	)
	return Recipe{Layers: layers}
}()
