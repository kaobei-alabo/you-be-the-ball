package art

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

func TestTitlesAreTheAppFontAtTwiceItsSize(t *testing.T) {
	g, ok := TitleFace(ui.Font()).(*text.GoTextFace)
	if !ok || g.Size != ui.FontSize*FontTitleScale {
		t.Fatalf("TitleFace = %#v, want a %d px GoTextFace", g, ui.FontSize*FontTitleScale)
	}
	if ui.Font().(*text.GoTextFace).Size != ui.FontSize {
		t.Error("scaling changed the app's font")
	}
}
