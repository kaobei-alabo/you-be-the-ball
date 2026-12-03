// Package characters is the cast every game shares [spec Q15]: who a player
// is, picked once in the room's lobby and kept from game to game. A seat
// carries its player's character id in Seat.Look; each game draws the
// character in its own style from the traits here.
//
// It does not import Ebitengine, so rules and tests can use it.
package characters

import (
	"embed"
	"encoding/json"
	"fmt"
	"image/color"
	"io/fs"
	"strconv"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

// FS holds the cast and the extras. Photos are never embedded: they stay
// on the machine that draws the sprites.
//
//go:embed characters.json extras.json
var FS embed.FS

// The files in FS.
const (
	CastFile   = "characters.json"
	ExtrasFile = "extras.json"
)

// Character is one member of the cast.
type Character struct {
	ID     string     `json:"id"`
	NameEN string     `json:"name_en"`
	NameZH string     `json:"name_zh"`
	Shirt  color.RGBA `json:"-"`
	Photo  string     `json:"photo"` // the source photo's file name (not embedded)
	Look   Look       `json:"look"`  // traits each game draws the character from

	ShirtHex string `json:"shirt"`
}

// Load reads the embedded cast: the characters players pick from.
func Load() ([]Character, error) {
	return LoadFS(FS, CastFile)
}

// Extras reads the embedded extras: characters a game may draw (a boss, a
// referee) that players do not pick, so they never count against the
// room's cap [spec Q15]. The two dogs are extras too; having no person's
// traits, they are drawn from avatar.Dogs.
func Extras() ([]Character, error) {
	return LoadFS(FS, ExtrasFile)
}

// LoadFS reads and checks a cast file from fsys.
func LoadFS(fsys fs.FS, name string) ([]Character, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("characters: read %s: %w", name, err)
	}
	var cast []Character
	if err := json.Unmarshal(raw, &cast); err != nil {
		return nil, fmt.Errorf("characters: parse %s: %w", name, err)
	}
	ptrs := make([]*Character, len(cast))
	for i := range cast {
		ptrs[i] = &cast[i]
	}
	if err := Resolve(ptrs); err != nil {
		return nil, err
	}
	return cast, nil
}

// Resolve checks characters read from JSON and fills in their parsed
// colours and look defaults; ids must be unique. A game that keeps its own
// characters beside the cast (such as dodgeball's boss) checks them with it.
func Resolve(cast []*Character) error {
	seen := map[string]bool{}
	for i, c := range cast {
		if c.ID == "" || c.NameZH == "" {
			return fmt.Errorf("characters: entry %d needs id and name_zh", i)
		}
		if seen[c.ID] {
			return fmt.Errorf("characters: duplicate id %q", c.ID)
		}
		seen[c.ID] = true
		shirt, err := parseHex(c.ShirtHex)
		if err != nil {
			return fmt.Errorf("characters: %s: shirt: %w", c.ID, err)
		}
		c.Shirt = shirt
		look, err := c.Look.resolve()
		if err != nil {
			return fmt.Errorf("characters: %s: %w", c.ID, err)
		}
		c.Look = look
	}
	return nil
}

// Find returns the character with id.
func Find(cast []Character, id string) (Character, bool) {
	for _, c := range cast {
		if c.ID == id {
			return c, true
		}
	}
	return Character{}, false
}

// Of is the character id a seat's player picked ("" for a computer seat or
// a player who has none).
func Of(s game.Seat) string { return string(s.Look) }

// SeatLook is what a seat carries for character id.
func SeatLook(id string) []byte { return []byte(id) }

func parseHex(s string) (color.RGBA, error) {
	if len(s) != 7 || s[0] != '#' {
		return color.RGBA{}, fmt.Errorf("colour %q is not #rrggbb", s)
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("colour %q: %w", s, err)
	}
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}, nil
}
