package view

import "you-be-the-ball-cpn/internal/ui"

// Settings page layout [spec 15.4] on the 384×216 screen with the 12 px font.
const (
	SettingsTextX    = 20.0 // left edge of the text column
	SettingsBulletW  = 10.0 // indent of paragraph text behind the bullet
	SettingsTextW    = 344.0
	SettingsLineH    = 14.0
	SettingsTopY     = 34.0 // first body line
	SettingsMaxLines = 11   // body lines that fit above the footer
)

// SettingsLine is one wrapped line; Bullet marks the first line of a
// paragraph.
type SettingsLine struct {
	Text   string
	Bullet bool
}

// SettingsLines wraps a page's paragraphs to the text column using measure
// (pixel width of a string in the body font).
func SettingsLines(p ui.SettingsPage, measure func(string) float64) []SettingsLine {
	var lines []SettingsLine
	for _, para := range p.Body {
		for i, l := range WrapLines(para, SettingsTextW-SettingsBulletW, measure) {
			lines = append(lines, SettingsLine{Text: l, Bullet: i == 0})
		}
	}
	return lines
}
