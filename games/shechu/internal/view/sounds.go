package view

// Cue is a sound to play this frame, with where it happened so the player
// can fade it with distance (architecture 6.8).
type Cue struct {
	Name   string
	X, Y   float64 // map px
	Global bool    // own and global cues always play at full volume
}
