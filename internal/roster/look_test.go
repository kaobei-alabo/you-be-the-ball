package roster

import (
	"image/color"
	"strings"
	"testing"
	"testing/fstest"
)

const lookFixture = `[
 {"id":"boss","name_zh":"甲","boss":true,"shirt":"#ffffff","look":LOOK},
 {"id":"b","name_zh":"乙","shirt":"#000000"}
]`

func loadLook(t *testing.T, look string) ([]Character, error) {
	t.Helper()
	body := strings.Replace(lookFixture, "LOOK", look, 1)
	return LoadFS(fstest.MapFS{"c.json": {Data: []byte(body)}}, "c.json")
}

func TestLookParsesTraits(t *testing.T) {
	chars, err := loadLook(t, `{"hair":"side_part","hair_color":"#2b1d14","skin":"tan","glasses":"rect","beard":"goatee","outfit":"suit"}`)
	if err != nil {
		t.Fatal(err)
	}
	got := chars[0].Look
	want := Look{Hair: "side_part", HairColorHex: "#2b1d14", HairColor: color.RGBA{0x2b, 0x1d, 0x14, 0xff},
		Skin: "tan", Glasses: "rect", Beard: "goatee", Outfit: "suit"}
	if got != want {
		t.Errorf("look = %+v, want %+v", got, want)
	}
}

func TestLookDefaultsWhenMissing(t *testing.T) {
	chars, err := loadLook(t, `{}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range chars {
		if c.Look != DefaultLook() {
			t.Errorf("%s look = %+v, want defaults %+v", c.ID, c.Look, DefaultLook())
		}
	}
}

func TestLookRejectsUnknownTraits(t *testing.T) {
	tests := map[string]struct{ look, mention string }{
		"hair":       {`{"hair":"mohawk"}`, "mohawk"},
		"hair color": {`{"hair_color":"brown"}`, "brown"},
		"skin":       {`{"skin":"green"}`, "green"},
		"glasses":    {`{"glasses":"monocle"}`, "monocle"},
		"beard":      {`{"beard":"braided"}`, "braided"},
		"outfit":     {`{"outfit":"cape"}`, "cape"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := loadLook(t, tc.look)
			if err == nil {
				t.Fatal("want error, got nil")
			}
			if !strings.Contains(err.Error(), "boss") || !strings.Contains(err.Error(), tc.mention) {
				t.Errorf("error %q should name the character and the bad value %q", err, tc.mention)
			}
		})
	}
}

func TestEmbeddedRosterHasDistinctLooks(t *testing.T) {
	chars, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[Look]string{}
	for _, c := range chars {
		if c.Look == DefaultLook() {
			t.Errorf("%s has no look traits", c.ID)
		}
		if other, dup := seen[c.Look]; dup {
			t.Errorf("%s and %s have identical looks", c.ID, other)
		}
		seen[c.Look] = c.ID
	}
}
