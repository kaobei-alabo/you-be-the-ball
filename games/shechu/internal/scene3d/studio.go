package scene3d

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

// Studio is the second small scene for pick, line-up and MVP close-ups;
// only one scene renders per frame (M7).
type Studio struct{}

// Studio is the renderer's studio.
func (r *Renderer) Studio() *Studio { return r.studio }

// Portraits are the 56x56 portraits baked from the models (M2).
func (r *Renderer) Portraits() map[kit.CharID]*ebiten.Image {
	panic("not built yet: scene3d.Renderer.Portraits")
}
