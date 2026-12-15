package hud

import (
	"fmt"
	"image"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// TestNeedsTeammateMark: in a 1v1 each 社畜 that needs teammates carries
// the small badge in its card's corner (clear of the face) and the line
// about a hovered one says 「需要隊友」 whole; in a 3v3 neither shows.
func TestNeedsTeammateMark(t *testing.T) {
	for _, solo := range []bool{true, false} {
		for _, k := range []int{1, 2} {
			p := view.SamplePick(false)
			p.Seats[0].Cursor = int8(kit.CharHR) // you hover 人資
			if solo {
				p.Seats, p.Solo = p.Seats[:2], true
			}
			var log []textRec
			h := New(nil)
			h.log = &log
			dst := plain(k)
			h.DrawPick(dst, p, k)
			dump(t, fmt.Sprintf("pick-mate-solo%v-k%d", solo, k), dst)
			said := false
			for _, r := range log {
				said = said || r.s == "　"+StrNeedMate
			}
			if said != solo {
				t.Errorf("solo %v k%d: the line says 「需要隊友」 %v", solo, k, said)
			}
			px := pixels(dst)
			for c := range kit.CharID(kit.NChars) {
				cr := cardRect(int(c))
				badge := image.Rect(cr.Max.X-3-mateW, cr.Min.Y+3, cr.Max.X-3, cr.Min.Y+3+mateH)
				hasBadge := px.RGBAAt((badge.Min.X+1)*k, (badge.Min.Y)*k) == colNeutral
				if want := solo && kit.Get(c).NeedsTeammate; hasBadge != want {
					t.Errorf("solo %v k%d %s: badge %v, want %v", solo, k, kit.Get(c).Name, hasBadge, want)
				}
				face := image.Rect(cr.Min.X+(cardW-faceSz)/2, cr.Min.Y+6, cr.Min.X+(cardW+faceSz)/2, cr.Min.Y+6+faceSz)
				if overlap := badge.Intersect(face); overlap.Dx()*overlap.Dy() > mateW*mateH/2 {
					t.Errorf("the badge covers %v of the face", overlap)
				}
			}
		}
	}
	if ui.Width(ui.Font(), StrNeedMate) == 0 {
		t.Error("no width for the words")
	}
}
