package scene

// LAN list rows [spec 19.2]: 建立房間, then Flow.Rooms room rows, then
// 輸入 IP and 返回.
const (
	lanItemHost  = 0
	lanTailItems = 2 // 輸入 IP, 返回
	// IPMaxLen is the longest address SceneIPEntry accepts:
	// "255.255.255.255:65535".
	IPMaxLen = 21
)

// LANItemIP is the cursor of 輸入 IP for a list of rooms rows.
func LANItemIP(rooms int) int { return rooms + 1 }

// LANItemBack is the cursor of 返回 for a list of rooms rows.
func LANItemBack(rooms int) int { return rooms + 2 }

// lanItems is the number of rows of the LAN list.
func (f Flow) lanItems() int { return f.Rooms + 1 + lanTailItems }

// WithRooms sets the room count of the LAN list. On SceneLAN the cursor
// keeps its item: 輸入 IP and 返回 move with the list, and a room row that
// vanished clamps to the last room left (or 建立房間 when none is left).
func (f Flow) WithRooms(n int) Flow {
	n = max(0, n)
	if f.Scene == SceneLAN {
		switch {
		case f.Cursor > f.Rooms:
			f.Cursor += n - f.Rooms
		case f.Cursor > n:
			f.Cursor = n
		}
	}
	f.Rooms = n
	return f
}

// updateLAN handles the LAN scenes; ok is false for every other scene.
func (f Flow) updateLAN(k Keys) (next Flow, out Out, ok bool) {
	switch f.Scene {
	case SceneLAN:
		next, out = f.updateLANList(k)
	case SceneIPEntry:
		next, out = f.updateIPEntry(k)
	case SceneConnecting:
		next = f
	case SceneNotice:
		next = f
		if k.Confirm || k.Esc {
			next, out = f.goTo(SceneLAN), Out{Cue: CueBack}
		}
	default:
		return f, Out{}, false
	}
	return next, out, true
}

func (f Flow) updateLANList(k Keys) (Flow, Out) {
	n := f.lanItems()
	switch {
	case k.Esc:
		return f.exitLAN()
	case k.Down:
		f.Cursor = (f.Cursor + 1) % n
		return f, Out{Cue: CueMove}
	case k.Up:
		f.Cursor = (f.Cursor + n - 1) % n
		return f, Out{Cue: CueMove}
	case !k.Confirm:
		return f, Out{}
	}
	switch c := f.Cursor; {
	case c == lanItemHost:
		return f, Out{Cmd: CmdLANHost, Cue: CueOK}
	case c <= f.Rooms:
		return f, Out{Cmd: CmdLANJoin, Cue: CueOK, Index: c - 1}
	case c == LANItemIP(f.Rooms):
		return f.goTo(SceneIPEntry), Out{Cue: CueOK}
	}
	return f.exitLAN()
}

func (f Flow) exitLAN() (Flow, Out) {
	return f.leaveTo(SceneTitle, itemTitleLAN), Out{Cmd: CmdLANExit, Cue: CueBack}
}

// updateIPEntry edits Flow.Text; Confirm joins, Esc returns to the list.
func (f Flow) updateIPEntry(k Keys) (Flow, Out) {
	if k.Esc {
		return f.goToAt(SceneLAN, LANItemIP(f.Rooms)), Out{Cue: CueBack}
	}
	f.Text = editIP(f.Text, k)
	if !k.Confirm {
		return f, Out{}
	}
	if f.Text == "" {
		return f, Out{Cue: CueBack}
	}
	return f, Out{Cmd: CmdLANJoinIP, Cue: CueOK, Text: f.Text}
}

// editIP applies Backspace, then the typed characters that may appear in
// an address (0-9 . :), up to IPMaxLen. Every kept character is ASCII, so
// bytes and runes coincide.
func editIP(s string, k Keys) string {
	b := []byte(s)
	if k.Backspace && len(b) > 0 {
		b = b[:len(b)-1]
	}
	for _, r := range k.Text {
		if len(b) < IPMaxLen && ipRune(r) {
			b = append(b, byte(r))
		}
	}
	return string(b)
}

func ipRune(r rune) bool { return (r >= '0' && r <= '9') || r == '.' || r == ':' }
