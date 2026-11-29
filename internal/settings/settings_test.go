package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClamped(t *testing.T) {
	tests := []struct{ in, want Settings }{
		{Settings{5, 5}, Settings{5, 5}},
		{Settings{-3, 99}, Settings{0, MaxLevel}},
		{Settings{MaxLevel, 0}, Settings{MaxLevel, 0}},
	}
	for _, tt := range tests {
		if got := tt.in.Clamped(); got != tt.want {
			t.Errorf("%+v.Clamped() = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestGain(t *testing.T) {
	tests := []struct {
		level int
		want  float64
	}{{0, 0}, {5, 0.5}, {10, 1}, {-1, 0}, {50, 1}}
	for _, tt := range tests {
		if got := Gain(tt.level); got != tt.want {
			t.Errorf("Gain(%d) = %v, want %v", tt.level, got, tt.want)
		}
	}
}

func TestDefaults(t *testing.T) {
	if d := Default(); d.Music != 7 || d.SFX != 8 {
		t.Errorf("defaults = %+v, want music 7 sfx 8", d)
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		content *string // nil: no file
		want    Settings
	}{
		{"missing", nil, Default()},
		{"valid", ptr(`{"music":3,"sfx":10}`), Settings{3, 10}},
		{"clamped", ptr(`{"music":-5,"sfx":40}`), Settings{0, MaxLevel}},
		{"unknown fields ignored", ptr(`{"music":2,"sfx":4,"theme":"x"}`), Settings{2, 4}},
		{"missing field keeps default", ptr(`{"music":1}`), Settings{1, DefaultSFX}},
		{"corrupt", ptr(`{not json`), Default()},
		{"wrong type", ptr(`{"music":"loud"}`), Default()},
		{"empty", ptr(``), Default()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if tt.content != nil {
				if err := os.WriteFile(path, []byte(*tt.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := Load(path); got != tt.want {
				t.Errorf("Load = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "dir", "settings.json")
	want := Settings{Music: 2, SFX: 9}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != want {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
}

func TestSaveError(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Save(filepath.Join(blocker, "settings.json"), Default()); err == nil {
		t.Error("saving below a regular file should fail")
	}
}

func TestDefaultPath(t *testing.T) {
	p, err := DefaultPath()
	if err != nil {
		t.Skip("no user config dir:", err)
	}
	if filepath.Base(p) != "settings.json" || filepath.Base(filepath.Dir(p)) != "you-be-the-ball-cpn" {
		t.Errorf("unexpected path %s", p)
	}
}

func ptr(s string) *string { return &s }
