package roster

import (
	"testing"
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
