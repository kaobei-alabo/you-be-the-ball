// Package settings holds the player's persistent options (volumes) and
// saves them as JSON in the per-user data directory (~/.you-be-the-ball).
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/kaobei-alabo/you-be-the-ball/framework/home"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

const (
	// MaxLevel is the top of a volume bar; levels run 0..MaxLevel.
	MaxLevel = 10
	// DefaultMusic and DefaultSFX are the levels of a fresh install.
	DefaultMusic = 7
	DefaultSFX   = 8
	// MinHeadCount and MaxHeadCount bound the saved lobby head count; the
	// lobby narrows it further to the roster size.
	MinHeadCount     = 2
	MaxHeadCount     = sim.MaxActors - 1
	DefaultHeadCount = 8

	fileName = "settings.json"
	dirPerm  = 0o755
	filePerm = 0o644
)

// Settings are the player's options. Levels are 0..MaxLevel.
//
// The lobby fields remember the last lobby choices [spec 18.4]; they are
// only range-checked here, the lobby checks Char against the roster.
type Settings struct {
	Music int `json:"music"`
	SFX   int `json:"sfx"`

	Char         string  `json:"char"` // last character id; "" = random
	HeadCount    int     `json:"head_count"`
	BallSpeed    float64 `json:"ball_speed"`
	BallSlowdown float64 `json:"ball_slowdown"`
}

// Default returns the settings of a fresh install.
func Default() Settings {
	r := sim.DefaultRules()
	return Settings{
		Music: DefaultMusic, SFX: DefaultSFX,
		HeadCount: DefaultHeadCount, BallSpeed: r.BallSpeed, BallSlowdown: r.BallSlowdown,
	}
}

// Clamped returns s with both levels forced into 0..MaxLevel.
func (s Settings) Clamped() Settings {
	s.Music, s.SFX = ClampLevel(s.Music), ClampLevel(s.SFX)
	return s
}

// Rules is the saved difficulty as sim.Rules.
func (s Settings) Rules() sim.Rules {
	return sim.Rules{BallSpeed: s.BallSpeed, BallSlowdown: s.BallSlowdown}
}

// withValidLobby replaces lobby values that are out of range by defaults.
func (s Settings) withValidLobby() Settings {
	d := Default()
	if s.HeadCount < MinHeadCount || s.HeadCount > MaxHeadCount {
		s.HeadCount = d.HeadCount
	}
	if s.Rules().Validate() != nil {
		s.BallSpeed, s.BallSlowdown = d.BallSpeed, d.BallSlowdown
	}
	return s
}

// ClampLevel forces a level into 0..MaxLevel.
func ClampLevel(v int) int { return max(0, min(MaxLevel, v)) }

// Gain converts a level to a 0..1 volume.
func Gain(level int) float64 { return float64(ClampLevel(level)) / MaxLevel }

// DefaultPath is settings.json in the per-user data directory shared with
// the LAN CLI (~/.you-be-the-ball, see internal/home), next to config.json.
func DefaultPath() (string, error) {
	dir, err := home.Root()
	if err != nil {
		return "", fmt.Errorf("settings: %w", err)
	}
	return filepath.Join(dir, fileName), nil
}

// Load reads path. A missing file gives the defaults silently; a corrupt or
// unreadable one gives the defaults and a logged warning. Unknown fields
// are ignored, missing fields keep their defaults, levels are clamped.
func Load(path string) Settings {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default()
	}
	if err != nil {
		log.Printf("settings: cannot read %s, using defaults: %v", path, err)
		return Default()
	}
	s := Default() // fields absent from the file keep their defaults
	if err := json.Unmarshal(data, &s); err != nil {
		log.Printf("settings: corrupt %s, using defaults: %v", path, err)
		return Default()
	}
	return s.Clamped().withValidLobby()
}

// Save writes s to path, creating its directory.
func Save(path string, s Settings) error {
	data, err := json.MarshalIndent(s.Clamped().withValidLobby(), "", "  ")
	if err != nil {
		return fmt.Errorf("settings: encode: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return fmt.Errorf("settings: create dir: %w", err)
	}
	if err := os.WriteFile(path, data, filePerm); err != nil {
		return fmt.Errorf("settings: write %s: %w", path, err)
	}
	return nil
}
