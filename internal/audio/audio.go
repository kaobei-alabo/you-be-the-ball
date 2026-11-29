// Package audio plays the game's sound effects [spec 11]. Effects are
// synthesised in Go from parameters ported from pokesurvivor
// (PolyForm Noncommercial — see CREDITS.md); there are no audio files.
package audio

// Sound names a sound effect. The comment gives the pokesurvivor effect it
// is ported from.
type Sound int

const (
	SoundCountdown Sound = iota // select  — 3, 2, 1
	SoundGo                     // confirm — GO
	SoundLaunch                 // ball
	SoundHit                    // hurt
	SoundDog                    // boss    — dog cinematic starts
	SoundLand                   // shake   — landing / out-of-bounds respawn
	SoundWin                    // levelup — employees survive the deadline
	SoundLose                   // gameover
	SoundMenuMove               // click
	SoundMenuOK                 // confirm
	SoundMenuBack               // back
	SoundPause                  // pause
	soundCount
)

// Player plays sound effects.
type Player struct{}

// New creates the audio player.
//
// TODO(agent-audio): create the ebiten audio context, pre-render every
// Sound to PCM with the ported synth, and return any setup error.
func New() (*Player, error) {
	return &Player{}, nil
}

// Play starts s without blocking. Unknown sounds are ignored.
//
// TODO(agent-audio): play the pre-rendered buffer; rate-limit repeats.
func (p *Player) Play(s Sound) {}
