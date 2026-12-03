package ui

import (
	"strings"
	"testing"
)

func TestAListSkipsDisabledItemsAndWraps(t *testing.T) {
	l := List{Items: []Item{{Label: "a"}, {Label: "b", Disabled: true}, {Label: "c"}}}
	l.Update(Press(Down))
	if l.Cursor != 2 {
		t.Fatalf("cursor %d, want 2: b is disabled", l.Cursor)
	}
	l.Update(Press(Down))
	if l.Cursor != 0 {
		t.Fatalf("cursor %d, want 0: wraps", l.Cursor)
	}
	l.Update(Press(Up))
	if i, ok := l.Update(Press(Confirm)); !ok || i != 2 {
		t.Fatalf("chose %d, %v", i, ok)
	}
	l.Cursor = 1
	if _, ok := l.Update(Press(Confirm)); ok && l.Cursor == 1 {
		t.Error("a disabled item was chosen")
	}
}

func TestAFieldTypesPastesAndErases(t *testing.T) {
	f := Field{Max: 4}
	f.Update(Input{Chars: []rune("小明")}, "")
	f.Update(Input{Paste: true}, "ab\ncd")
	if f.Text != "小明ab" {
		t.Fatalf("text %q: a paste drops newlines and stops at Max", f.Text)
	}
	f.Update(Input{Backspace: true}, "")
	f.Update(Input{Backspace: true}, "")
	f.Update(Input{Backspace: true}, "")
	if f.Text != "小" {
		t.Fatalf("text %q: Backspace erases a whole character", f.Text)
	}
}

func TestHintsReadTheSameEverywhere(t *testing.T) {
	got := Hints(Hint{KeyConfirm, "確認"}, Hint{KeyEsc, "返回"})
	if got != "空白鍵 確認　ESC 返回" {
		t.Fatal(got)
	}
}

func TestTheFontHasChinese(t *testing.T) {
	raw, err := Fonts.ReadFile(FontFile)
	if err != nil || len(raw) < 1<<20 {
		t.Fatalf("the 12 px font: %d bytes, %v", len(raw), err)
	}
	for _, s := range []string{"房間大廳", "選角色", "暫停全場"} {
		if w := Width(Font(), s); w < float64(len([]rune(s))*FontSize)/2 {
			t.Errorf("%q measures %v wide: missing glyphs", s, w)
		}
	}
	if _, err := Fonts.ReadFile("fonts/OFL.txt"); err != nil || !strings.HasSuffix(FontSmallFile, ".ttf") {
		t.Error("the font licence must ship with the fonts")
	}
}
