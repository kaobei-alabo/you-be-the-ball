package view

import (
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

func TestLANWindow(t *testing.T) {
	tests := []struct {
		name          string
		items, cursor int
		wantFirst     int
		wantCount     int
	}{
		{"all fit", 4, 3, 0, 4},
		{"exactly fits", LANMaxVisible, LANMaxVisible - 1, 0, LANMaxVisible},
		{"top of a long list", 20, 0, 0, LANMaxVisible},
		{"cursor near top stays", 20, LANMaxVisible - 1, 0, LANMaxVisible},
		{"cursor scrolls", 20, LANMaxVisible, 1, LANMaxVisible},
		{"cursor at the end", 20, 19, 20 - LANMaxVisible, LANMaxVisible},
		{"cursor out of range clamps", 20, 99, 20 - LANMaxVisible, LANMaxVisible},
		{"empty", 0, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first, n := LANWindow(tt.items, tt.cursor)
			if first != tt.wantFirst || n != tt.wantCount {
				t.Errorf("LANWindow(%d, %d) = %d, %d; want %d, %d", tt.items, tt.cursor, first, n, tt.wantFirst, tt.wantCount)
			}
			if tt.items > 0 && (tt.cursor < tt.items) && (tt.cursor < first || tt.cursor >= first+n) {
				t.Errorf("cursor %d not visible in [%d, %d)", tt.cursor, first, first+n)
			}
		})
	}
}

func TestLANRowsFitAboveHint(t *testing.T) {
	last := LANRowY(LANMaxVisible - 1)
	if last+LANRowPitch > LANHintY {
		t.Errorf("last row at %v overlaps the hint at %v", last, LANHintY)
	}
	if LANRowY(0) <= LANTitleY {
		t.Error("rows must start below the title")
	}
}

func TestRoomTexts(t *testing.T) {
	if got := RoomTitle("小明"); got != "小明的房間" {
		t.Errorf("RoomTitle = %q", got)
	}
	if got := RoomCount(3, 8); got != "3/8 人" {
		t.Errorf("RoomCount = %q", got)
	}
}

func TestGuestLobbyHint(t *testing.T) {
	card, btn := GuestLobbyHintFor(scene.GuestCard), GuestLobbyHintFor(scene.GuestReady)
	if !strings.Contains(card, ui.HintPickChar) {
		t.Errorf("card hint %q should say how to pick a character", card)
	}
	if card == btn || GuestLobbyHintFor(scene.GuestLeave) != btn {
		t.Errorf("hints: card %q, buttons %q", card, btn)
	}
}
