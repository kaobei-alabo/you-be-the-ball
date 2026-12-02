package render

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
)

// ForMatch returns a renderer whose art and names are indexed by a match's
// ActorIDs (the order of ids), not by roster position as base's are.
func ForMatch(base *Renderer, ids []string) (*Renderer, error) {
	idx := make(map[string]int, len(base.Chars))
	for i, c := range base.Chars {
		idx[c.ID] = i
	}
	a := *base.Art
	a.Characters = make([]art.Character, len(ids))
	chars := make([]roster.Character, len(ids))
	for i, id := range ids {
		j, ok := idx[id]
		if !ok {
			return nil, fmt.Errorf("match renderer: unknown character %q", id)
		}
		a.Characters[i], chars[i] = base.Art.Characters[j], base.Chars[j]
	}
	return &Renderer{Art: &a, Chars: chars}, nil
}
