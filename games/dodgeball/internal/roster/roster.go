// Package roster loads the character list from assets/characters.json and
// turns it into a sim.Setup. Adding a character is one JSON entry plus one
// processed sprite — no code changes [spec 9].
package roster

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io/fs"
	"strconv"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/assets"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Character is one roster entry. Index in the slice returned by Load is the
// character's sim.ActorID.
type Character struct {
	ID     string     `json:"id"`
	NameEN string     `json:"name_en"`
	NameZH string     `json:"name_zh"`
	Boss   bool       `json:"boss"`
	Shirt  color.RGBA `json:"-"`
	Photo  string     `json:"photo"` // file name under assets/raw (not embedded)
	Look   Look       `json:"look"`  // traits for cmd/avatar [spec 15.2]

	ShirtHex string `json:"shirt"`
}

// Load reads and validates the embedded roster.
func Load() ([]Character, error) {
	return LoadFS(assets.FS, "characters.json")
}

// LoadFS reads and validates a roster file from fsys.
func LoadFS(fsys fs.FS, name string) ([]Character, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("roster: read %s: %w", name, err)
	}
	var chars []Character
	if err := json.Unmarshal(raw, &chars); err != nil {
		return nil, fmt.Errorf("roster: parse %s: %w", name, err)
	}
	seen := map[string]bool{}
	for i := range chars {
		c := &chars[i]
		if c.ID == "" || c.NameZH == "" {
			return nil, fmt.Errorf("roster: entry %d needs id and name_zh", i)
		}
		if seen[c.ID] {
			return nil, fmt.Errorf("roster: duplicate id %q", c.ID)
		}
		seen[c.ID] = true
		shirt, err := parseHex(c.ShirtHex)
		if err != nil {
			return nil, fmt.Errorf("roster: %s: shirt: %w", c.ID, err)
		}
		c.Shirt = shirt
		look, err := c.Look.resolve()
		if err != nil {
			return nil, fmt.Errorf("roster: %s: %w", c.ID, err)
		}
		c.Look = look
	}
	emps := Employees(chars)
	if len(emps) == 0 {
		return nil, fmt.Errorf("roster: no employees")
	}
	if _, err := sim.New(SetupFor(chars, 0, emps[0], sim.DefaultRules())); err != nil {
		return nil, fmt.Errorf("roster: %w", err)
	}
	return chars, nil
}

// Employees lists the ActorIDs of chars that are not the boss.
func Employees(chars []Character) []sim.ActorID {
	var out []sim.ActorID
	for i, c := range chars {
		if !c.Boss {
			out = append(out, sim.ActorID(i))
		}
	}
	return out
}

// SetupFor builds the sim setup for chars: ActorID i is chars[i], p1 is the
// local human's actor and rules the match's difficulty.
func SetupFor(chars []Character, seed uint64, p1 sim.ActorID, rules sim.Rules) sim.Setup {
	roles := make([]sim.Role, len(chars))
	for i, c := range chars {
		if c.Boss {
			roles[i] = sim.RoleBoss
		}
	}
	return sim.Setup{Seed: seed, Roles: roles, P1: p1, Rules: rules}
}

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
