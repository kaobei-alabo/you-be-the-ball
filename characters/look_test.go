package characters

import (
	"image/color"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const lookFixture = `[
 {"id":"first","name_zh":"甲","shirt":"#ffffff","look":LOOK},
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
	want := DefaultLook()
	want.Hair, want.HairColorHex, want.HairColor = "side_part", "#2b1d14", color.RGBA{0x2b, 0x1d, 0x14, 0xff}
	want.Skin, want.Glasses, want.Beard, want.Outfit = "tan", "rect", "goatee", "suit"
	if !reflect.DeepEqual(got, want) {
		t.Errorf("look = %+v, want %+v", got, want)
	}
}

func TestLookParsesExtendedTraits(t *testing.T) {
	chars, err := loadLook(t, `{"hat":"cap","pattern":"plaid","legwear":"shorts","expression":"grin",
		"accessories":["watch","lanyard"],"inner":"#101010","pattern_color":"#202020",
		"pants":"#303030","shoes":"#404040","accent":"#505050"}`)
	if err != nil {
		t.Fatal(err)
	}
	l := chars[0].Look
	if l.Hat != "cap" || l.Pattern != "plaid" || l.Legwear != "shorts" || l.Expression != "grin" {
		t.Errorf("look = %+v", l)
	}
	if !l.Has("watch") || !l.Has("lanyard") || l.Has("scarf") {
		t.Errorf("accessories = %v", l.Accessories)
	}
	want := []color.RGBA{{0x10, 0x10, 0x10, 0xff}, {0x20, 0x20, 0x20, 0xff}, {0x30, 0x30, 0x30, 0xff},
		{0x40, 0x40, 0x40, 0xff}, {0x50, 0x50, 0x50, 0xff}}
	got := []color.RGBA{l.Inner, l.PatternColor, l.Pants, l.Shoes, l.Accent}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("colours = %v, want %v", got, want)
	}
}

func TestLookDefaultsWhenMissing(t *testing.T) {
	chars, err := loadLook(t, `{}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range chars {
		if !reflect.DeepEqual(c.Look, DefaultLook()) {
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
		"hat":        {`{"hat":"tophat"}`, "tophat"},
		"pattern":    {`{"pattern":"paisley"}`, "paisley"},
		"legwear":    {`{"legwear":"kilt"}`, "kilt"},
		"expression": {`{"expression":"wink"}`, "wink"},
		"accessory":  {`{"accessories":["cape"]}`, "cape"},
		"duplicate":  {`{"accessories":["watch","watch"]}`, "watch"},
		"too many":   {`{"accessories":["watch","scarf","lanyard","hoops"]}`, "hoops"},
		"accent":     {`{"accent":"red"}`, "red"},
		"pants":      {`{"pants":"#12345"}`, "#12345"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := loadLook(t, tc.look)
			if err == nil {
				t.Fatal("want error, got nil")
			}
			if !strings.Contains(err.Error(), "first") || !strings.Contains(err.Error(), tc.mention) {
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
	extras, err := Extras()
	if err != nil {
		t.Fatal(err)
	}
	chars = append(chars, extras...)
	seen := map[string]string{}
	for _, c := range chars {
		if reflect.DeepEqual(c.Look, DefaultLook()) {
			t.Errorf("%s has no look traits", c.ID)
		}
		if other, dup := seen[c.Look.Key()]; dup {
			t.Errorf("%s and %s have identical looks", c.ID, other)
		}
		seen[c.Look.Key()] = c.ID
		if len(c.Look.Accessories) == 0 && c.Look.Glasses == "none" && c.Look.Hat == "none" {
			t.Errorf("%s has no signature accessory, glasses or hat", c.ID)
		}
	}
}

// TestExtrasAreApartFromTheCast: an extra is never picked, so it must not
// share an id with someone who can be [spec Q15].
func TestExtrasAreApartFromTheCast(t *testing.T) {
	cast, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	extras, err := Extras()
	if err != nil {
		t.Fatal(err)
	}
	if len(extras) == 0 {
		t.Fatal("no extras")
	}
	for _, e := range extras {
		if _, ok := Find(cast, e.ID); ok {
			t.Errorf("extra %s is also in the cast", e.ID)
		}
	}
}
