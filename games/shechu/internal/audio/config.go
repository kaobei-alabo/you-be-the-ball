package audio

import "time"

// The numbers of architecture 6.8.
const (
	// MaxVoices is how many effects may sound at once, so a 60-unit fight
	// stays a fight and not noise.
	MaxVoices = 12
	// RepeatGap is the shortest time between two plays of the same cue.
	RepeatGap = 40 * time.Millisecond
	// NearUnits is the distance from the focus within which a cue is at
	// full level; FarUnits where it has fallen to FarGain; beyond it, nothing.
	NearUnits = 12.0
	FarUnits  = 30.0
	FarGain   = 0.15
	// PxPerUnit is world.PxPerUnit (audio may not import world).
	PxPerUnit = 32.0
	// BusMax is the loudest all the voices together may peak at (1 is
	// full scale); BusFloor the least share of its volume a positional cue
	// may be cut to before it is dropped instead (Player.bus).
	BusMax   = 0.9
	BusFloor = 0.25
	// masterVolume scales every effect under the app's effects volume.
	masterVolume = 0.8
	// noiseSeed makes the rendered noise the same on every run.
	noiseSeed = 11
	// MaxRenderSamples is the load budget as work: every sound together
	// may not be longer than this many samples (40 s at 48 kHz).
	MaxRenderSamples = 40 * 48000
	// MaxSoundSecs is the longest any one sound may be.
	MaxSoundSecs = 2.5
	// RenderBudget is the load budget in time (checked only with
	// SHECHU_BUDGET=1): rendering every sound, on one core.
	RenderBudget = 400 * time.Millisecond
)
