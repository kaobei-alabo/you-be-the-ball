package node

import (
	"encoding/base64"
	"encoding/json"
	"errors"

	"github.com/libp2p/go-libp2p/core/peer"
)

// maxInvite bounds a pasted invite before it is decoded.
const maxInvite = 16384

// Invite is what a player pastes to join a room mDNS does not find: the
// room, where its host is, and for a private room its secret.
type Invite struct {
	Room   string
	Host   peer.AddrInfo
	Secret string `json:",omitempty"`
}

// Encode is the invite as text to paste.
func (i Invite) Encode() (string, error) {
	b, err := json.Marshal(&i)
	return base64.RawURLEncoding.EncodeToString(b), err
}

// ErrInvite: the pasted text is not a whole invite.
var ErrInvite = errors.New("invalid invite; paste the entire token")

// ParseInvite reads an invite pasted as text.
func ParseInvite(text string) (Invite, error) {
	var i Invite
	if len(text) > maxInvite {
		return i, ErrInvite
	}
	b, err := base64.RawURLEncoding.DecodeString(text)
	if err == nil {
		err = json.Unmarshal(b, &i)
	}
	if err != nil || i.Room == "" || i.Host.ID == "" || len(i.Host.Addrs) == 0 {
		return Invite{}, ErrInvite
	}
	return i, nil
}
