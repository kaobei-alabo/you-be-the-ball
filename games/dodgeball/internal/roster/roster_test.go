package roster

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"testing/fstest"
)

func TestLoadEmbeddedRoster(t *testing.T) {
	chars, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(chars) != 14 {
		t.Errorf("got %d characters, want 14", len(chars))
	}
	if !chars[0].Boss || chars[0].NameZH != "魔塔斯" {
		t.Errorf("first entry = %+v, want boss 魔塔斯", chars[0])
	}
	for _, c := range chars[1:] {
		if c.Boss {
			t.Errorf("%s from the shared cast is a boss", c.ID)
		}
	}
}

// TestBossIsNotInTheSharedCast: players pick from the shared cast, and the
// boss is always the computer's, so the two never overlap [spec Q15].
func TestBossIsNotInTheSharedCast(t *testing.T) {
	cast, err := characters.Load()
	if err != nil {
		t.Fatal(err)
	}
	chars, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	boss, ok := Boss(chars)
	if !ok {
		t.Fatal("no boss")
	}
	if _, ok := characters.Find(cast, boss.ID); ok {
		t.Errorf("boss %s is also in the shared cast", boss.ID)
	}
	if len(chars) != len(cast)+1 {
		t.Errorf("roster has %d, want the cast's %d plus the boss", len(chars), len(cast))
	}
}

func TestEmbeddedRosterHasDistinctLooks(t *testing.T) {
	chars, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, c := range chars {
		if other, dup := seen[c.Look.Key()]; dup {
			t.Errorf("%s and %s have identical looks", c.ID, other)
		}
		seen[c.Look.Key()] = c.ID
	}
}

func TestLoadFSRejectsBadData(t *testing.T) {
	tests := map[string]string{
		"not json":     `{`,
		"missing name": `[{"id":"a","boss":true,"shirt":"#000000"}]`,
		"duplicate id": `[{"id":"a","name_zh":"甲","boss":true,"shirt":"#000000"},{"id":"a","name_zh":"乙","shirt":"#000000"}]`,
		"bad colour":   `[{"id":"a","name_zh":"甲","boss":true,"shirt":"red"},{"id":"b","name_zh":"乙","shirt":"#000000"}]`,
		"no boss":      `[{"id":"a","name_zh":"甲","shirt":"#000000"}]`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{"c.json": {Data: []byte(body)}}
			if _, err := LoadFS(fsys, "c.json"); err == nil {
				t.Error("want error, got nil")
			}
		})
	}
}
