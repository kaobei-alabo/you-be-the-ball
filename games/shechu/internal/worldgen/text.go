package worldgen

import (
	"fmt"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// signFace is the face sign text is drawn with: the 12 px Fusion Pixel at
// 2x, so fascias stay crisp at the close camera.
func signFace(font12 []byte) (font.Face, error) {
	f, err := opentype.Parse(font12)
	if err != nil {
		return nil, fmt.Errorf("worldgen: sign font: %w", err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 24, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil, fmt.Errorf("worldgen: sign face: %w", err)
	}
	return face, nil
}
