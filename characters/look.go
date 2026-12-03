package characters

import (
	"fmt"
	"image/color"
	"slices"
)

// Look is a character's identifying traits, which characters/avatar assembles
// into pixel art from hand-made parts [spec 15.2, 16.2]. Every field is
// optional in characters.json; a missing field takes DefaultLook's value.
// The character's top-level "shirt" colour is the outfit's main colour.
type Look struct {
	Hair         string     `json:"hair"`       // one of HairStyles
	HairColorHex string     `json:"hair_color"` // #rrggbb; also the beard colour
	HairColor    color.RGBA `json:"-"`
	Skin         string     `json:"skin"`    // one of SkinTones
	Glasses      string     `json:"glasses"` // one of GlassesStyles
	Beard        string     `json:"beard"`   // one of BeardStyles
	Outfit       string     `json:"outfit"`  // one of Outfits; coloured by the shirt colour
	Hat          string     `json:"hat"`     // one of Hats
	Pattern      string     `json:"pattern"` // one of Patterns, on the outfit
	Legwear      string     `json:"legwear"` // one of Legwear
	Expression   string     `json:"expression"`
	Accessories  []string   `json:"accessories"` // up to MaxAccessories of Accessories
	InnerHex     string     `json:"inner"`       // undershirt, hood lining, shirt under a jacket
	PatternHex   string     `json:"pattern_color"`
	PantsHex     string     `json:"pants"`
	ShoesHex     string     `json:"shoes"`
	AccentHex    string     `json:"accent"` // hat, headphones, scarf, lanyard, hair clip…
	Inner        color.RGBA `json:"-"`
	PatternColor color.RGBA `json:"-"`
	Pants        color.RGBA `json:"-"`
	Shoes        color.RGBA `json:"-"`
	Accent       color.RGBA `json:"-"`
}

// MaxAccessories keeps each character to a couple of signature items.
const MaxAccessories = 3

// Trait vocabularies. characters/avatar has a part for every value.
var (
	HairStyles = []string{
		"short", "buzz", "crop_up", "fringe", "side_part", "pompadour", "mop",
		"wavy", "bowl", "bald", "bob", "long_bangs", "long_center",
		"long_wavy", "ponytail", "bun",
	}
	SkinTones     = []string{"light", "medium", "tan", "brown"}
	GlassesStyles = []string{"none", "rect", "round", "shades"}
	BeardStyles   = []string{"none", "goatee", "full", "stubble", "moustache"}
	Outfits       = []string{"tee", "shirt", "polo", "hoodie", "blazer", "suit", "cardigan", "coat"}
	Hats          = []string{"none", "beanie", "cap"}
	Patterns      = []string{"solid", "stripes", "plaid"}
	LegwearStyles = []string{"pants", "shorts", "skirt"}
	Expressions   = []string{"neutral", "smile", "grin"}
	Accessories   = []string{
		"headphones", "earrings", "hoops", "watch", "gold_watch", "lanyard", "scarf",
		"fur_collar", "bag_strap", "hairclip", "necklace",
	}
)

// DefaultLook is the look of an entry without a "look" object.
func DefaultLook() Look {
	l, err := Look{}.resolve()
	if err != nil {
		panic(err) // the defaults are constants; this cannot fail
	}
	return l
}

var lookDefaults = Look{
	Hair: "short", HairColorHex: "#2a2226", Skin: "light", Glasses: "none", Beard: "none",
	Outfit: "tee", Hat: "none", Pattern: "solid", Legwear: "pants", Expression: "neutral",
	InnerHex: "#f4f4f4", PatternHex: "#283048", PantsHex: "#40465f", ShoesHex: "#3c2c28",
	AccentHex: "#e04848",
}

// resolve fills defaults, validates every trait and parses the colours.
// It returns a new Look; l is not modified.
func (l Look) resolve() (Look, error) {
	d := lookDefaults
	out := Look{
		Hair: orDef(l.Hair, d.Hair), HairColorHex: orDef(l.HairColorHex, d.HairColorHex),
		Skin: orDef(l.Skin, d.Skin), Glasses: orDef(l.Glasses, d.Glasses),
		Beard: orDef(l.Beard, d.Beard), Outfit: orDef(l.Outfit, d.Outfit),
		Hat: orDef(l.Hat, d.Hat), Pattern: orDef(l.Pattern, d.Pattern),
		Legwear: orDef(l.Legwear, d.Legwear), Expression: orDef(l.Expression, d.Expression),
		Accessories: slices.Clone(l.Accessories),
		InnerHex:    orDef(l.InnerHex, d.InnerHex), PatternHex: orDef(l.PatternHex, d.PatternHex),
		PantsHex: orDef(l.PantsHex, d.PantsHex), ShoesHex: orDef(l.ShoesHex, d.ShoesHex),
		AccentHex: orDef(l.AccentHex, d.AccentHex),
	}
	if err := out.checkVocab(); err != nil {
		return Look{}, err
	}
	if err := out.checkAccessories(); err != nil {
		return Look{}, err
	}
	colours := []struct {
		name string
		hex  string
		dst  *color.RGBA
	}{
		{"hair_color", out.HairColorHex, &out.HairColor},
		{"inner", out.InnerHex, &out.Inner},
		{"pattern_color", out.PatternHex, &out.PatternColor},
		{"pants", out.PantsHex, &out.Pants},
		{"shoes", out.ShoesHex, &out.Shoes},
		{"accent", out.AccentHex, &out.Accent},
	}
	for _, c := range colours {
		v, err := parseHex(c.hex)
		if err != nil {
			return Look{}, fmt.Errorf("%s: %w", c.name, err)
		}
		*c.dst = v
	}
	return out, nil
}

func (l Look) checkVocab() error {
	checks := []struct {
		trait, value string
		allowed      []string
	}{
		{"hair style", l.Hair, HairStyles},
		{"skin tone", l.Skin, SkinTones},
		{"glasses", l.Glasses, GlassesStyles},
		{"beard", l.Beard, BeardStyles},
		{"outfit", l.Outfit, Outfits},
		{"hat", l.Hat, Hats},
		{"pattern", l.Pattern, Patterns},
		{"legwear", l.Legwear, LegwearStyles},
		{"expression", l.Expression, Expressions},
	}
	for _, c := range checks {
		if !slices.Contains(c.allowed, c.value) {
			return fmt.Errorf("unknown %s %q (want one of %v)", c.trait, c.value, c.allowed)
		}
	}
	return nil
}

func (l Look) checkAccessories() error {
	if len(l.Accessories) > MaxAccessories {
		return fmt.Errorf("%d accessories %v, want at most %d", len(l.Accessories), l.Accessories, MaxAccessories)
	}
	for i, a := range l.Accessories {
		if !slices.Contains(Accessories, a) {
			return fmt.Errorf("unknown accessory %q (want one of %v)", a, Accessories)
		}
		if slices.Contains(l.Accessories[:i], a) {
			return fmt.Errorf("accessory %q listed twice", a)
		}
	}
	return nil
}

// Has reports whether the look includes accessory a.
func (l Look) Has(a string) bool { return slices.Contains(l.Accessories, a) }

// Key is a comparable summary of every trait, for telling looks apart.
func (l Look) Key() string { return fmt.Sprintf("%+v", l) }

func orDef(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
