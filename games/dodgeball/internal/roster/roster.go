// Package roster is the cast of a dodgeball match: the shared characters
// every player picks from [spec Q15], plus dodgeball's own boss (魔塔斯),
// whom the computer always plays. It turns them into a sim.Setup. Adding a
// character is one JSON entry plus one processed sprite — no code changes
// [spec 9].
package roster

import (
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// BossID is the extra dodgeball's boss is [spec Q15].
const BossID = "moataz"

// Character is one roster entry. Index in the slice returned by Load is the
// character's sim.ActorID outside a match (art, the lobby).
type Character struct {
	characters.Character
	Boss bool `json:"boss"`
}

// Load is the boss followed by the shared cast.
func Load() ([]Character, error) {
	return LoadFrom(characters.FS)
}

// LoadFrom reads the boss from the extras and the cast from fsys, laid out
// like characters.FS (cmd/avatar reads it from disk).
func LoadFrom(fsys fs.FS) ([]Character, error) {
	extras, err := characters.LoadFS(fsys, characters.ExtrasFile)
	if err != nil {
		return nil, fmt.Errorf("roster: %w", err)
	}
	boss, ok := characters.Find(extras, BossID)
	if !ok {
		return nil, fmt.Errorf("roster: no extra %q to be the boss", BossID)
	}
	cast, err := characters.LoadFS(fsys, characters.CastFile)
	if err != nil {
		return nil, fmt.Errorf("roster: %w", err)
	}
	own := []Character{{Character: boss, Boss: true}}
	for _, c := range cast {
		own = append(own, Character{Character: c})
	}
	return check(own)
}

// LoadFS reads and checks one roster file, entries marked "boss" included.
func LoadFS(fsys fs.FS, name string) ([]Character, error) {
	chars, err := parse(fsys, name)
	if err != nil {
		return nil, err
	}
	return check(chars)
}

func parse(fsys fs.FS, name string) ([]Character, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("roster: read %s: %w", name, err)
	}
	var chars []Character
	if err := json.Unmarshal(raw, &chars); err != nil {
		return nil, fmt.Errorf("roster: parse %s: %w", name, err)
	}
	return chars, nil
}

// check resolves every entry and makes sure a match can be built from them.
func check(chars []Character) ([]Character, error) {
	ptrs := make([]*characters.Character, len(chars))
	for i := range chars {
		ptrs[i] = &chars[i].Character
	}
	if err := characters.Resolve(ptrs); err != nil {
		return nil, fmt.Errorf("roster: %w", err)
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

// Boss is the roster's boss.
func Boss(chars []Character) (Character, bool) {
	for _, c := range chars {
		if c.Boss {
			return c, true
		}
	}
	return Character{}, false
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
