package settings

import (
	"os"
	"path/filepath"
	"testing"
)

// vol is the defaults with the given volume levels.
func vol(music, sfx int) Settings {
	s := Default()
	s.Music, s.SFX = music, sfx
	return s
}

func TestLobbyDefaults(t *testing.T) {
	d := Default()
	if d.HeadCount != 8 || d.Char != "" || d.BallSpeed != 6 || d.BallSlowdown != 1 {
		t.Errorf("defaults = %+v, want head 8, no char, speed 6, slowdown 1", d)
	}
}

func TestLoadLobbyFields(t *testing.T) {
	tests := []struct {
		name string
		json string
		want func(*Settings)
	}{
		{"valid", `{"char":"amy","head_count":5,"ball_speed":7.5,"ball_slowdown":0.25}`,
			func(s *Settings) { s.Char, s.HeadCount, s.BallSpeed, s.BallSlowdown = "amy", 5, 7.5, 0.25 }},
		{"head count too small", `{"head_count":1}`, func(*Settings) {}},
		{"head count too big", `{"head_count":99}`, func(*Settings) {}},
		{"speed out of range", `{"ball_speed":99,"ball_slowdown":0.5}`, func(*Settings) {}}, // invalid rules reset as a pair
		{"slowdown negative", `{"ball_slowdown":-1}`, func(*Settings) {}},
		{"speed zero", `{"ball_speed":0}`, func(*Settings) {}},
		{"old file without lobby fields", `{"music":4,"sfx":5}`, func(s *Settings) { s.Music, s.SFX = 4, 5 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(tt.json), 0o644); err != nil {
				t.Fatal(err)
			}
			want := Default()
			tt.want(&want)
			if got := Load(path); got != want {
				t.Errorf("Load = %+v, want %+v", got, want)
			}
		})
	}
}

func TestLobbyRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	want := Default()
	want.Char, want.HeadCount, want.BallSpeed, want.BallSlowdown = "bob", 12, 9.5, 2.75
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != want {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
}

func TestRules(t *testing.T) {
	s := Default()
	s.BallSpeed, s.BallSlowdown = 8, 0.5
	if r := s.Rules(); r.BallSpeed != 8 || r.BallSlowdown != 0.5 {
		t.Errorf("Rules = %+v", r)
	}
}
