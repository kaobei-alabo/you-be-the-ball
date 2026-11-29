package roster

import (
	"fmt"
	"image/color"
	"slices"
)

// Look is a character's identifying traits, which tools/avatar assembles
// into pixel art from hand-made parts [spec 15.2]. Every field is optional in
// characters.json; a missing field takes DefaultLook's value.
type Look struct {
	Hair         string     `json:"hair"`       // one of HairStyles
	HairColorHex string     `json:"hair_color"` // #rrggbb; also the beard and beanie colour
	HairColor    color.RGBA `json:"-"`
	Skin         string     `json:"skin"`    // one of SkinTones
	Glasses      string     `json:"glasses"` // one of GlassesStyles
	Beard        string     `json:"beard"`   // one of BeardStyles
	Outfit       string     `json:"outfit"`  // one of Outfits; coloured by the shirt colour
}

// Trait vocabularies. tools/avatar has a part for every value.
var (
	HairStyles = []string{
		"short", "buzz", "crop_up", "fringe", "side_part", "pompadour", "mop",
		"wavy", "bowl", "bald", "beanie", "bob", "long_bangs", "long_center",
		"long_wavy", "ponytail", "bun",
	}
	SkinTones     = []string{"light", "medium", "tan", "brown"}
	GlassesStyles = []string{"none", "rect", "round", "shades"}
	BeardStyles   = []string{"none", "goatee", "full", "stubble", "moustache"}
	Outfits       = []string{"tee", "suit", "blazer", "hoodie", "shirt"}
)

// DefaultLook is the look of an entry without a "look" object.
func DefaultLook() Look {
	return Look{
		Hair: "short", HairColorHex: "#2a2226", HairColor: color.RGBA{0x2a, 0x22, 0x26, 0xff},
		Skin: "light", Glasses: "none", Beard: "none", Outfit: "tee",
	}
}

// resolve fills defaults, validates every trait and parses the hair colour.
// It returns a new Look; l is not modified.
func (l Look) resolve() (Look, error) {
	d := DefaultLook()
	out := Look{
		Hair:         or(l.Hair, d.Hair),
		HairColorHex: or(l.HairColorHex, d.HairColorHex),
		Skin:         or(l.Skin, d.Skin),
		Glasses:      or(l.Glasses, d.Glasses),
		Beard:        or(l.Beard, d.Beard),
		Outfit:       or(l.Outfit, d.Outfit),
	}
	checks := []struct {
		trait, value string
		allowed      []string
	}{
		{"hair style", out.Hair, HairStyles},
		{"skin tone", out.Skin, SkinTones},
		{"glasses", out.Glasses, GlassesStyles},
		{"beard", out.Beard, BeardStyles},
		{"outfit", out.Outfit, Outfits},
	}
	for _, c := range checks {
		if !slices.Contains(c.allowed, c.value) {
			return Look{}, fmt.Errorf("unknown %s %q (want one of %v)", c.trait, c.value, c.allowed)
		}
	}
	hc, err := parseHex(out.HairColorHex)
	if err != nil {
		return Look{}, fmt.Errorf("hair_color: %w", err)
	}
	out.HairColor = hc
	return out, nil
}

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
