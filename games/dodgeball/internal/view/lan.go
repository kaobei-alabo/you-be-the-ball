package view

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

// LAN screens layout [spec 19.2] on the 768×432 screen: a heading, the
// list rows (2× text) and a hint line. A long room list scrolls so the
// cursor stays visible.
const (
	LANTitleY     = 32.0
	lanRowsTop    = 96.0
	LANRowPitch   = 30.0
	LANMaxVisible = 9
	LANHintY      = 400.0
	// The centred message screens (IP entry, connecting, notice).
	LANMessageY = 168.0
	LANNoteY    = 236.0
	IPBoxW      = 360.0
	IPBoxH      = 40.0
	IPBoxY      = 172.0
	// ResultsWaitY is 「等待房主…」 above a guest's results button.
	ResultsWaitY = ResultsButtonY - 30.0
	// 「房間 IP：…」 sits beside the lobby's setting rows, right of the
	// values, level with their middle (below them the button row is too
	// close for a line of text).
	LobbyHostIPCX = 652.0
	LobbyHostIPY  = lobbyRowsTop + (LobbyRowCount-1)*LobbyRowPitch/2
)

// LANRowY is the top Y of visible list row i.
func LANRowY(i int) float64 { return lanRowsTop + float64(i)*LANRowPitch }

// LANWindow is the slice [first, first+n) of a list of items rows that is
// drawn: everything when it fits, else LANMaxVisible rows that keep the
// cursor in view (scrolling only as far as needed).
func LANWindow(items, cursor int) (first, n int) {
	if items <= LANMaxVisible {
		return 0, max(0, items)
	}
	cursor = min(max(cursor, 0), items-1)
	first = max(0, cursor-LANMaxVisible+1)
	return first, LANMaxVisible
}

// RoomTitle is a room's name in the list: 〈房主角色〉的房間.
func RoomTitle(hostChar string) string { return fmt.Sprintf(ui.RoomTitleFmt, hostChar) }

// RoomCount is a room's head count in the list, e.g. 3/8 人.
func RoomCount(humans, total int) string { return fmt.Sprintf(ui.RoomCountFmt, humans, total) }

// GuestLobbyHintFor is the bottom hint line of a guest's lobby.
func GuestLobbyHintFor(focus int) string {
	if focus == scene.GuestCard {
		return ui.HintGuestCard
	}
	return ui.HintGuestButton
}
