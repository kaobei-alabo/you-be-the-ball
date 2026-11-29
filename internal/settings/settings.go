// Package settings holds the player's persistent options (volumes) and
// saves them as JSON in the user config directory.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

const (
	// MaxLevel is the top of a volume bar; levels run 0..MaxLevel.
	MaxLevel = 10
	// DefaultMusic and DefaultSFX are the levels of a fresh install.
	DefaultMusic = 7
	DefaultSFX   = 8

	dirName  = "you-be-the-ball-cpn"
	fileName = "settings.json"
	dirPerm  = 0o755
	filePerm = 0o644
)

// Settings are the player's options. Levels are 0..MaxLevel.
type Settings struct {
	Music int `json:"music"`
	SFX   int `json:"sfx"`
}

// Default returns the settings of a fresh install.
func Default() Settings { return Settings{Music: DefaultMusic, SFX: DefaultSFX} }

// Clamped returns s with both levels forced into 0..MaxLevel.
func (s Settings) Clamped() Settings {
	return Settings{Music: ClampLevel(s.Music), SFX: ClampLevel(s.SFX)}
}

// ClampLevel forces a level into 0..MaxLevel.
func ClampLevel(v int) int { return max(0, min(MaxLevel, v)) }

// Gain converts a level to a 0..1 volume.
func Gain(level int) float64 { return float64(ClampLevel(level)) / MaxLevel }

// DefaultPath is os.UserConfigDir()/you-be-the-ball-cpn/settings.json.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("settings: config dir: %w", err)
	}
	return filepath.Join(dir, dirName, fileName), nil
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
	return s.Clamped()
}

// Save writes s to path, creating its directory.
func Save(path string, s Settings) error {
	data, err := json.MarshalIndent(s.Clamped(), "", "  ")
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
