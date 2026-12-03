package avatar

import (
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
)

// LineColours is every colour the outline pass can give a frame of cs or of
// a dog: a game testing its own poses' edges allows these plus the lines of
// the materials it paints with itself.
func LineColours(cs []characters.Character) (map[color.RGBA]bool, error) {
	set := map[color.RGBA]bool{glassFrame: true}
	mats := []Mat{eyeMat, mouthMat, White, tieMat, Gold, Silver, shadeLens, Tongue,
		noseMat, DogTieBlue, DogTieRed, furMat, furCream}
	for _, m := range skinMats {
		mats = append(mats, m)
	}
	for _, c := range cs {
		a, err := For(c)
		if err != nil {
			return nil, err
		}
		mats = append(mats, a.Hair, a.Top, a.Inner, a.PatternMat, a.Pants, a.Shoes, a.Accent, a.Stubble)
	}
	for _, m := range mats {
		set[m.Line] = true
	}
	return set, nil
}
