package party

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

// SettingsFile is where a profile keeps the app's settings.
const SettingsFile = "party.json"

// Volume steps: 0 is off, VolumeSteps full.
const (
	VolumeSteps   = 10
	DefaultVolume = 7
)

// Settings are the player's, kept from run to run.
type Settings struct {
	Name  string `json:"name"`
	Char  string `json:"char,omitempty"` // the character they would like
	Music int    `json:"music"`
	SFX   int    `json:"sfx"`
	// Options are each game's options as last chosen, by game ID [spec Q17].
	Options map[string]game.Options `json:"options,omitempty"`
}

// DefaultSettings are a first run's.
func DefaultSettings() Settings {
	return Settings{Music: DefaultVolume, SFX: DefaultVolume}
}

// LoadSettings reads dir's settings; none yet are the defaults.
func LoadSettings(dir string) (Settings, error) {
	s := DefaultSettings()
	raw, err := os.ReadFile(filepath.Join(dir, SettingsFile))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return DefaultSettings(), err
	}
	s.Music = min(max(s.Music, 0), VolumeSteps)
	s.SFX = min(max(s.SFX, 0), VolumeSteps)
	return s, nil
}

// Save writes s to dir, whole or not at all.
func (s Settings) Save(dir string) error {
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".party-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, SettingsFile))
}
